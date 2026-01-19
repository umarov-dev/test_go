package main

import (
	"log"
	"net/http"
	"os"

	"test_api/internal/database"
	"test_api/internal/handlers"

	"github.com/gorilla/mux"
)

func main() {
	if err := database.InitDB(); err != nil {
		log.Fatalf("Не удалось инициализировать базу данных: %v", err)
	}

	r := mux.NewRouter()
	chatHandler := handlers.NewChatHandler()

	// Регистрация маршрутов
	r.HandleFunc("/chats/", chatHandler.CreateChat).Methods("POST")
	r.HandleFunc("/chats/{id}", chatHandler.GetChat).Methods("GET")
	r.HandleFunc("/chats/{id}", chatHandler.DeleteChat).Methods("DELETE")
	r.HandleFunc("/chats/{id}/messages/", chatHandler.CreateMessage).Methods("POST")

	// Проверка работы сервера
	r.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("OK"))
	}).Methods("GET")

	// Получение порта из переменной окружения
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	log.Printf("--------------------------------------------------")
	log.Printf("API тестовое для чатов")
	log.Printf("Сервер запускается на порту %s (внутри контейнера)", port)
	log.Printf("Чтобы найти порт хоста, выполните: docker compose port api 8080")
	log.Printf("Endpoint для проверки работоспособности: /health")
	log.Printf("--------------------------------------------------")

	if err := http.ListenAndServe(":"+port, r); err != nil {
		log.Fatalf("Сервер не смог запуститься: %v", err)
	}
}
