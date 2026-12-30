package service

import (
	"errors"
	"strings"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/pkg/morse"
)

// Convert автоматически определяет формат строки (код Морзе или текст)
// и конвертирует её в противоположный формат.
func Convert(input string) (string, error) {
	trimmed := strings.TrimSpace(input)
	if trimmed == "" {
		return "", errors.New("входная строка пуста")
	}

	if isMorse(trimmed) {
		return morse.ToText(trimmed), nil
	}

	return morse.ToMorse(trimmed), nil
}

// isMorse проверяет, состоит ли строка только из символов азбуки Морзе ('.', '-', пробел).
func isMorse(s string) bool {
	for _, r := range s {
		if r != '.' && r != '-' && r != ' ' {
			return false
		}
	}
	return true
}
