package handlers_test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strconv"
	"testing"

	"test_api/internal/database"
	"test_api/internal/handlers"
	"test_api/internal/models"

	"github.com/gorilla/mux"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func setupTestDB(t *testing.T) *gorm.DB {
	dsn := "host=localhost user=postgres password=postgres dbname=chats_db port=5432 sslmode=disable"
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	require.NoError(t, err, "Не удалось подключиться к БД")

	// Проверяем подключение к БД
	sqlDB, err := db.DB()
	require.NoError(t, err, "Не удалось получить подключение к БД")

	err = sqlDB.Ping()
	require.NoError(t, err, "Не удалось выполнить ping к БД")

	t.Log("Подключение к базе данных успешно")

	// Создаем таблицы если их нет
	err = db.AutoMigrate(&models.Chat{}, &models.Message{})
	require.NoError(t, err, "Не удалось создать таблицы")

	return db
}

func cleanupTestDB(t *testing.T, db *gorm.DB) {
	// Очищаем тестовые данные
	db.Exec("DELETE FROM messages WHERE chat_id IN (SELECT id FROM chats WHERE title LIKE 'Test Chat%')")
	db.Exec("DELETE FROM chats WHERE title LIKE 'Test Chat%'")
}

// Интеграционный тест проверяет полный цикл работы с чатом и сообщениями
func TestChatMessagesIntegration(t *testing.T) {
	// 1. Проверяем подключение к базе данных
	db := setupTestDB(t)
	database.DB = db
	defer cleanupTestDB(t, db)

	handler := handlers.NewChatHandler()

	// 2. Создаем чат через хендлер CreateChat
	t.Log("Шаг 1: Создание чата через CreateChat handler")
	chatPayload := handlers.CreateChatRequest{
		Title: "Test Chat Integration",
	}
	chatBody, _ := json.Marshal(chatPayload)
	chatReq := httptest.NewRequest("POST", "/chats/", bytes.NewBuffer(chatBody))
	chatReq.Header.Set("Content-Type", "application/json")
	chatRR := httptest.NewRecorder()

	handler.CreateChat(chatRR, chatReq)

	require.Equal(t, http.StatusCreated, chatRR.Code, "Чат должен быть создан")

	var createdChat models.Chat
	err := json.Unmarshal(chatRR.Body.Bytes(), &createdChat)
	require.NoError(t, err, "Ответ должен содержать данные чата")
	require.NotZero(t, createdChat.ID, "ID чата должен быть установлен")
	require.Equal(t, chatPayload.Title, createdChat.Title, "Название чата должно совпадать")
	t.Logf("Чат создан с ID: %d", createdChat.ID)

	// 3. Создаем несколько сообщений в этом чате через хендлер CreateMessage
	t.Log("Шаг 2: Создание сообщений через CreateMessage handler")
	chatIDStr := strconv.FormatUint(uint64(createdChat.ID), 10)
	messageTexts := []string{
		"Первое тестовое сообщение",
		"Второе тестовое сообщение",
		"Третье тестовое сообщение",
	}

	createdMessageIDs := make([]uint, 0)
	for i, text := range messageTexts {
		msgPayload := handlers.CreateMessageRequest{Text: text}
		msgBody, _ := json.Marshal(msgPayload)
		msgReq := httptest.NewRequest("POST", "/chats/"+chatIDStr+"/messages/", bytes.NewBuffer(msgBody))
		msgReq.Header.Set("Content-Type", "application/json")
		msgReq = mux.SetURLVars(msgReq, map[string]string{"id": chatIDStr})
		msgRR := httptest.NewRecorder()

		handler.CreateMessage(msgRR, msgReq)

		require.Equal(t, http.StatusCreated, msgRR.Code, "Сообщение %d должно быть создано", i+1)

		var createdMessage models.Message
		err := json.Unmarshal(msgRR.Body.Bytes(), &createdMessage)
		require.NoError(t, err, "Ответ должен содержать данные сообщения")
		require.NotZero(t, createdMessage.ID, "ID сообщения должен быть установлен")
		require.Equal(t, text, createdMessage.Text, "Текст сообщения должен совпадать")
		require.Equal(t, createdChat.ID, createdMessage.ChatID, "ChatID должен совпадать")

		createdMessageIDs = append(createdMessageIDs, createdMessage.ID)
		t.Logf("Сообщение %d создано с ID: %d", i+1, createdMessage.ID)
	}

	// 4. Проверяем, что данные создались - получаем чат с сообщениями через GetChat
	t.Log("Шаг 3: Получение чата с сообщениями через GetChat handler")
	getReq := httptest.NewRequest("GET", "/chats/"+chatIDStr, nil)
	getReq = mux.SetURLVars(getReq, map[string]string{"id": chatIDStr})
	getRR := httptest.NewRecorder()

	handler.GetChat(getRR, getReq)

	require.Equal(t, http.StatusOK, getRR.Code, "Чат должен быть найден")

	var fetchedChat models.Chat
	err = json.Unmarshal(getRR.Body.Bytes(), &fetchedChat)
	require.NoError(t, err, "Ответ должен содержать данные чата")
	require.Equal(t, createdChat.ID, fetchedChat.ID, "ID чата должен совпадать")
	require.Equal(t, createdChat.Title, fetchedChat.Title, "Название чата должно совпадать")
	require.Len(t, fetchedChat.Messages, len(messageTexts), "Количество сообщений должно совпадать")

	t.Logf("Чат получен с %d сообщениями", len(fetchedChat.Messages))

	// Проверяем содержимое сообщений
	for i, msg := range fetchedChat.Messages {
		assert.Equal(t, messageTexts[i], msg.Text, "Текст сообщения %d должен совпадать", i+1)
		assert.Equal(t, createdChat.ID, msg.ChatID, "ChatID сообщения %d должен совпадать", i+1)
		t.Logf("  - Сообщение %d: %s", i+1, msg.Text)
	}

	// 5. Удаляем чат через DeleteChat
	t.Log("Шаг 4: Удаление чата через DeleteChat handler")
	delReq := httptest.NewRequest("DELETE", "/chats/"+chatIDStr, nil)
	delReq = mux.SetURLVars(delReq, map[string]string{"id": chatIDStr})
	delRR := httptest.NewRecorder()

	handler.DeleteChat(delRR, delReq)

	require.Equal(t, http.StatusNoContent, delRR.Code, "Чат должен быть удален")
	t.Log("Чат удален")

	// 6. Проверяем каскадное удаление - пытаемся получить удаленный чат
	t.Log("Шаг 5: Проверка каскадного удаления")
	getDeletedReq := httptest.NewRequest("GET", "/chats/"+chatIDStr, nil)
	getDeletedReq = mux.SetURLVars(getDeletedReq, map[string]string{"id": chatIDStr})
	getDeletedRR := httptest.NewRecorder()

	handler.GetChat(getDeletedRR, getDeletedReq)

	require.Equal(t, http.StatusNotFound, getDeletedRR.Code, "Удаленный чат не должен быть найден")
	t.Log("Чат не найден (удален)")

	// 7. Проверяем, что сообщения тоже удалены (каскадное удаление)
	var messageCount int64
	db.Model(&models.Message{}).Where("chat_id = ?", createdChat.ID).Count(&messageCount)
	assert.Equal(t, int64(0), messageCount, "Все сообщения должны быть удалены каскадно")
	t.Log("Все сообщения удалены каскадно")

	t.Log("\n--- Интеграционный тест завершен успешно ---")
}
