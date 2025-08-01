// file: internal/server/server.go
package server

import (
	"log"
	"net/http"
	"time"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/internal/handlers"
)

// Server структура для HTTP-сервера
type Server struct {
	Logger *log.Logger
	Server *http.Server
}

// NewServer создает новый HTTP-сервер с заданными параметрами
func NewServer(logger *log.Logger) *Server {
	// Создаем роутер
	router := http.NewServeMux()

	// Регистрируем хендлеры
	router.HandleFunc("/", handlers.IndexHandler)
	router.HandleFunc("/upload", handlers.UploadHandler)

	// Создаем HTTP-сервер с настройками
	httpServer := &http.Server{
		Addr:         ":8080",
		Handler:      router,
		ErrorLog:     logger,
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  15 * time.Second,
	}

	// Возвращаем структуру Server
	return &Server{
		Logger: logger,
		Server: httpServer,
	}
}
