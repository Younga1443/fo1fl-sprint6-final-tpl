package service

import (
	"errors"
	"strings"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/pkg/morse"
)

func Service(text string) (string, error) {
	if strings.Contains(text, ".-") {
		return morse.ToText(text), nil
	}
	if text == "" {
		return "", errors.New("Данные для конвертации отсутствуют")
	}
	return morse.ToMorse(text), nil
}
