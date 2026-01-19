package helpers

import "os"

// Получаем значение переменной окружения или возвращаем значение по умолчанию
func GetEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}
