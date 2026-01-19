package handlers

import (
	"encoding/json"
	"log"
	"net/http"
	"strconv"

	"test_api/internal/services"

	"github.com/gorilla/mux"
)

// Класс для обработки HTTP запросов для чатов
type ChatHandler struct {
	chatService    *services.ChatService
	messageService *services.MessageService
}

// Создает новый экземпляр ChatHandler
func NewChatHandler() *ChatHandler {
	return &ChatHandler{
		chatService:    services.NewChatService(),
		messageService: services.NewMessageService(),
	}
}

// Запрос на создание чата
type CreateChatRequest struct {
	Title string `json:"title"`
}

// Запрос на создание сообщения
type CreateMessageRequest struct {
	Text string `json:"text"`
}

// Обрабатывает POST /chats/
func (h *ChatHandler) CreateChat(w http.ResponseWriter, r *http.Request) {
	var req CreateChatRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		log.Printf("Error decoding request: %v", err)
		respondWithError(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	chat, err := h.chatService.CreateChat(req.Title)
	if err != nil {
		log.Printf("Error creating chat: %v", err)
		respondWithError(w, http.StatusBadRequest, err.Error())
		return
	}

	respondWithJSON(w, http.StatusCreated, chat)
}

// Обрабатывает GET /chats/{id}
func (h *ChatHandler) GetChat(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id, err := strconv.ParseUint(vars["id"], 10, 32)
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid chat ID")
		return
	}

	limit := 20
	if limitStr := r.URL.Query().Get("limit"); limitStr != "" {
		parsedLimit, err := strconv.Atoi(limitStr)
		if err != nil {
			respondWithError(w, http.StatusBadRequest, "Invalid limit parameter")
			return
		}
		if parsedLimit < 1 || parsedLimit > 100 {
			respondWithError(w, http.StatusBadRequest, "Limit must be between 1 and 100")
			return
		}
		limit = parsedLimit
	}

	chat, err := h.chatService.GetChatByID(uint(id), limit)
	if err != nil {
		log.Printf("Error getting chat: %v", err)
		respondWithError(w, http.StatusNotFound, "Chat not found")
		return
	}

	respondWithJSON(w, http.StatusOK, chat)
}

// Обрабатывает DELETE /chats/{id}
func (h *ChatHandler) DeleteChat(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id, err := strconv.ParseUint(vars["id"], 10, 32)
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid chat ID")
		return
	}

	if err := h.chatService.DeleteChat(uint(id)); err != nil {
		log.Printf("Error deleting chat: %v", err)
		respondWithError(w, http.StatusNotFound, "Chat not found")
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

// Обрабатывает POST /chats/{id}/messages/
func (h *ChatHandler) CreateMessage(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	chatID, err := strconv.ParseUint(vars["id"], 10, 32)
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid chat ID")
		return
	}

	var req CreateMessageRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		log.Printf("Error decoding request: %v", err)
		respondWithError(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	message, err := h.messageService.CreateMessage(uint(chatID), req.Text)
	if err != nil {
		log.Printf("Error creating message: %v", err)
		if err.Error() == "chat not found" {
			respondWithError(w, http.StatusNotFound, err.Error())
		} else {
			respondWithError(w, http.StatusBadRequest, err.Error())
		}
		return
	}

	respondWithJSON(w, http.StatusCreated, message)
}

// Отправляет JSON ответ
func respondWithJSON(w http.ResponseWriter, code int, payload interface{}) {
	response, err := json.Marshal(payload)
	if err != nil {
		log.Printf("Error marshaling JSON: %v", err)
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	w.Write(response)
}

// Отправляет JSON ответ с ошибкой
func respondWithError(w http.ResponseWriter, code int, message string) {
	respondWithJSON(w, code, map[string]string{"error": message})
}
