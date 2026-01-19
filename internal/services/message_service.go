package services

import (
	"errors"
	"strings"
	"test_api/internal/database"
	"test_api/internal/models"
)

// Класс для работы с сообщениями
type MessageService struct{}

// Создаем новый экземпляр MessageService
func NewMessageService() *MessageService {
	return &MessageService{}
}

// Создаем новое сообщение в чате
func (s *MessageService) CreateMessage(chatID uint, text string) (*models.Message, error) {
	text = strings.TrimSpace(text)

	if err := validateText(text); err != nil {
		return nil, err
	}

	var chat models.Chat
	if err := database.DB.First(&chat, chatID).Error; err != nil {
		return nil, errors.New("chat not found")
	}

	message := &models.Message{
		ChatID: chatID,
		Text:   text,
	}

	if err := database.DB.Create(message).Error; err != nil {
		return nil, err
	}

	return message, nil
}

// Валидируем текст сообщения
func validateText(text string) error {
	if text == "" {
		return errors.New("text cannot be empty")
	}
	if len(text) < 1 || len(text) > 1000 {
		return errors.New("text length must be between 1 and 1000 characters")
	}
	return nil
}
