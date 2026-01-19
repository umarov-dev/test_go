package database

import (
	"fmt"
	"log"

	"test_api/internal/helpers"
	"test_api/internal/models"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

var DB *gorm.DB

// Инициализируем подключение к базе данных
func InitDB() error {
	dsn := fmt.Sprintf(
		"host=%s user=%s password=%s dbname=%s port=%s sslmode=disable",
		helpers.GetEnv("DB_HOST", "localhost"),
		helpers.GetEnv("DB_USER", "postgres"),
		helpers.GetEnv("DB_PASSWORD", "postgres"),
		helpers.GetEnv("DB_NAME", "chats_db"),
		helpers.GetEnv("DB_PORT", "5432"),
	)

	var err error
	DB, err = gorm.Open(postgres.Open(dsn), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Info),
	})

	if err != nil {
		return fmt.Errorf("Ошибка подключения к базе данных: %w", err)
	}

	log.Println("Подключение к базе данных прошло успешно")

	if err := CheckMigrations(); err != nil {
		log.Printf("Ошибка проверки версии миграции: %v", err)
	}

	if err := DB.AutoMigrate(&models.Chat{}, &models.Message{}); err != nil {
		return fmt.Errorf("Ошибка миграции: %w", err)
	}

	log.Println("База данных создана успешно")

	return nil
}
