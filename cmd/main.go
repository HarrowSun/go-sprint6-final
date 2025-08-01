// file: cmd/morse-converter/main.go
package main

import (
	"log"
	"os"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/internal/server"
)

func main() {
	// Создаем логгер
	logger := log.New(os.Stdout, "morse-converter: ", log.LstdFlags|log.Lshortfile)

	// Создаем сервер
	srv := server.NewServer(logger)

	// Выводим информацию о запуске сервера
	logger.Printf("Starting server on http://localhost%s", srv.Server.Addr)

	// Запускаем сервер
	err := srv.Server.ListenAndServe()
	if err != nil {
		logger.Fatalf("Server failed to start: %v", err)
	}
}
