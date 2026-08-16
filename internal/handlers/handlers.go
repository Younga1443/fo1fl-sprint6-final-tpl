package handlers

import (
	"io"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/internal/service"
)

// хендлер для любого пути
func RootHandler(w http.ResponseWriter, r *http.Request) {
	data, err := os.ReadFile("index.html") // читаем файл
	if err != nil {
		http.Error(w, "Ошибка чтения файла index.html", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "text/html") // заголовок с типом данных
	w.WriteHeader(http.StatusOK)                // результат выолпнения
	w.Write(data)                               // возврат слайса-байт
}

// хендлер для эндпоинта /upload
func Upload(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseMultipartForm(10 << 20); err != nil { // парсим html-форму из index.html
		http.Error(w, "Ошибка разбора тела запроса", http.StatusInternalServerError)
		return
	}
	file, fileHeader, err := r.FormFile("myFile") // получаем файл из формы файла index.html
	if err != nil {
		http.Error(w, "Ошибка создания файла", http.StatusInternalServerError)
		return
	}
	defer file.Close() // закрываем файл при выполнении хендлера

	data, err := io.ReadAll(file) // читаем данные из файла
	if err != nil {
		http.Error(w, "Ошибка чтения файла", http.StatusInternalServerError)
		return
	}

	textData, err := service.Service(string(data)) // конвертируем байты в string
	if err != nil {
		http.Error(w, "Ошибка конвертации файла", http.StatusInternalServerError)
		return
	}
	// записываем в переменную время и расширение
	newFile := time.Now().UTC().Format("2006.01.02 15-04-05") + filepath.Ext(fileHeader.Filename)
	// создаем файл с флагами из предыдущей переменной с данными
	locFile, err := os.OpenFile(newFile, os.O_CREATE|os.O_RDWR, 0755)
	if err != nil {
		http.Error(w, "Ошибка создания локального файла", http.StatusInternalServerError)
		return
	}
	defer locFile.Close() // закрываем файл при выполнении хендлера
	// добавляем в файл строку данных, которые конвертировали выше
	_, err = locFile.WriteString(textData)
	if err != nil {
		http.Error(w, "Ошибка записи результата конвертации строки в файл", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "text/plain") // ставим заголовок с типом данных
	w.WriteHeader(http.StatusOK)                 // результат выполнения
	w.Write([]byte(textData))                    // передаем ответ от сервера
}
