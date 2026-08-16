package server

import (
	"log"
	"net/http"
	"time"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/internal/handlers"
)

// создаем свою структуру с полями для логгера и сервера
type Serv struct {
	Log    *log.Logger
	Server *http.Server
}

// функция для возврата структуры моего сервера
func Servers(Log *log.Logger) *Serv {
	mux := http.NewServeMux() // создаем свой маршрутизатор для подвязки к хендлерам

	mux.HandleFunc("/", handlers.RootHandler)  // хендлер для всех запросов
	mux.HandleFunc("/upload", handlers.Upload) //хендлер для эндпоинта /upload
	// копия структуры со значениями
	servStruct := &http.Server{
		Addr:         ":8080",          // порт
		Handler:      mux,              // мой маршрутизатор
		ErrorLog:     Log,              // логгер
		ReadTimeout:  5 * time.Second,  // время для чтения
		WriteTimeout: 10 * time.Second, // время для записи
		IdleTimeout:  15 * time.Second, // время ожидания следующего запроса
	}
	// возврат ссылки на мою структур-сервер с переданными значениями полей
	return &Serv{
		Log:    Log,
		Server: servStruct,
	}
}
