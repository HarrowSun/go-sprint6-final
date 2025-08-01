// file: internal/handlers/handlers.go
package handlers

import (
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/internal/service"
)

func IndexHandler(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}

	possiblePaths := []string{
		"index.html",       // относительный путь от текущего рабочего каталога
		"./index.html",     // то же самое, но с явным указанием текущего каталога
		"../index.html",    // один уровень вверх
		"../../index.html", // два уровня вверх
		filepath.Join("cmd", "morse-converter", "index.html"), // в папке cmd/morse-converter
	}

	var file *os.File
	var err error
	var foundPath string

	for _, path := range possiblePaths {
		file, err = os.Open(path)
		if err == nil {
			foundPath = path
			break
		}
	}

	// Если файл не найден ни по одному из путей, возвращаем ошибку
	if err != nil {
		http.Error(w, fmt.Sprintf("Не удалось открыть файл index.html: %v. Текущий рабочий каталог: %s",
			err, getCurrentDir()), http.StatusInternalServerError)
		return
	}
	defer file.Close()

	// Успешно нашли файл, логируем для отладки
	fmt.Printf("Успешно открыт файл: %s\n", foundPath)

	// Читаем содержимое файла и отправляем его в ответ
	w.Header().Set("Content-Type", "text/html")
	_, err = io.Copy(w, file)
	if err != nil {
		http.Error(w, "Ошибка при чтении файла: "+err.Error(), http.StatusInternalServerError)
		return
	}
}

// getCurrentDir возвращает текущий рабочий каталог
func getCurrentDir() string {
	dir, err := os.Getwd()
	if err != nil {
		return "неизвестно"
	}
	return dir
}

// UploadHandler обрабатывает загрузку файла и конвертацию его содержимого
func UploadHandler(w http.ResponseWriter, r *http.Request) {
	// Парсим форму с максимальным размером файла 10 МБ
	err := r.ParseMultipartForm(10 << 20)
	if err != nil {
		http.Error(w, "Ошибка при парсинге формы: "+err.Error(), http.StatusInternalServerError)
		return
	}

	// Получаем файл из формы
	file, header, err := r.FormFile("file")
	if err != nil {
		http.Error(w, "Ошибка при получении файла: "+err.Error(), http.StatusInternalServerError)
		return
	}
	defer file.Close()

	// Читаем данные из файла
	data, err := io.ReadAll(file)
	if err != nil {
		http.Error(w, "Ошибка при чтении файла: "+err.Error(), http.StatusInternalServerError)
		return
	}

	// Конвертируем данные с помощью автоопределения
	result, err := service.AutoDetectAndConvert(string(data))
	if err != nil {
		http.Error(w, "Ошибка при конвертации: "+err.Error(), http.StatusInternalServerError)
		return
	}

	// Генерируем имя для нового файла
	originalExt := filepath.Ext(header.Filename)
	timestamp := time.Now().UTC().String()
	newFilename := fmt.Sprintf("converted_%s%s", timestamp, originalExt)

	// Создаем локальный файл для сохранения результата
	outputFile, err := os.Create(newFilename)
	if err != nil {
		http.Error(w, "Ошибка при создании файла результата: "+err.Error(), http.StatusInternalServerError)
		return
	}
	defer outputFile.Close()

	// Записываем результат конвертации в файл
	_, err = outputFile.WriteString(result)
	if err != nil {
		http.Error(w, "Ошибка при записи в файл результата: "+err.Error(), http.StatusInternalServerError)
		return
	}

	// Возвращаем результат конвертации
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	w.Write([]byte(result))
}
