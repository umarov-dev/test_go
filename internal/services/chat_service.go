package services

import (
	"errors"
	"strings"
	"test_api/internal/database"
	"test_api/internal/models"
)

// Класс для работы с чатами
type ChatService struct{}

// Создаем новый экземпляр ChatService
func NewChatService() *ChatService {
	return &ChatService{}
}

// Создаем новый чат
func (s *ChatService) CreateChat(title string) (*models.Chat, error) {
	title = strings.TrimSpace(title)

	if err := validateTitle(title); err != nil {
		return nil, err
	}

	chat := &models.Chat{
		Title: title,
	}

	if err := database.DB.Create(chat).Error; err != nil {
		return nil, err
	}

	return chat, nil
}

// Получаем чат по ID с последними N сообщениями
func (s *ChatService) GetChatByID(id uint, limit int) (*models.Chat, error) {
	var chat models.Chat

	if err := database.DB.First(&chat, id).Error; err != nil {
		return nil, err
	}

	if err := database.DB.
		Where("chat_id = ?", id).
		Order("created_at DESC").
		Limit(limit).
		Find(&chat.Messages).Error; err != nil {
		return nil, err
	}

	for i, j := 0, len(chat.Messages)-1; i < j; i, j = i+1, j-1 {
		chat.Messages[i], chat.Messages[j] = chat.Messages[j], chat.Messages[i]
	}

	return &chat, nil
}

// Удаляем чат (сообщения удалятся каскадно)
func (s *ChatService) DeleteChat(id uint) error {
	var chat models.Chat
	if err := database.DB.First(&chat, id).Error; err != nil {
		return err
	}

	if err := database.DB.Unscoped().Delete(&chat).Error; err != nil {
		return err
	}

	return nil
}

// Проверяем существование чата
func (s *ChatService) ChatExists(id uint) bool {
	var count int64
	database.DB.Model(&models.Chat{}).Where("id = ?", id).Count(&count)
	return count > 0
}

// Валидируем заголовок чата
func validateTitle(title string) error {
	if title == "" {
		return errors.New("title cannot be empty")
	}
	if len(title) < 1 || len(title) > 200 {
		return errors.New("title length must be between 1 and 200 characters")
	}
	return nil
}
