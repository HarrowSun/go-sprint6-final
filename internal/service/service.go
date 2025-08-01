// file: internal/service/service.go
package service

import (
	"errors"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/pkg/morse"
)

// AutoDetectAndConvert автоматически определяет, является ли входная строка
// обычным текстом или кодом Морзе, и конвертирует ее соответственно
func AutoDetectAndConvert(input string) (string, error) {
	if input == "" {
		return "", errors.New("пустой ввод")
	}

	// Проверяем, является ли ввод кодом Морзе
	// Код Морзе содержит только символы ".", "-", пробелы и символы новой строки
	isMorse := true
	for _, char := range input {
		if char != '.' && char != '-' && char != ' ' && char != '\n' && char != '\r' {
			isMorse = false
			break
		}
	}

	// Конвертируем в зависимости от типа ввода
	if isMorse {
		// Если ввод - код Морзе, конвертируем в текст
		return morse.ToText(input), nil
	} else {
		// Если ввод - обычный текст, конвертируем в код Морзе
		return morse.ToMorse(input), nil
	}
}
