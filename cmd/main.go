package main

import (
	"log"
	"os"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/internal/server"
)

// функция для запуски сервера
func main() {
	// создал логгер для записи событий в терминал
	logger := log.New(os.Stdout, "", log.LstdFlags|log.Lshortfile)
	serv := server.Servers(logger) // вызов функции из server.go
	// запуск сервера c готовой структурой
	if err := serv.Server.ListenAndServe(); err != nil {
		logger.Fatal("Ошибка при запуске сервера: ", err)
	}
}
