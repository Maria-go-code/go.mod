package handlers

import (
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/internal/service"
)

// HandleMain возвращает главную страницу с формой загрузки файла.
func HandleMain(w http.ResponseWriter, r *http.Request) {
	http.ServeFile(w, r, "index.html")
}

// HandleUpload принимает файл из формы, конвертирует его содержимое,
// сохраняет результат в локальный файл и возвращает его в ответе.
func HandleUpload(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Метод не поддерживается", http.StatusMethodNotAllowed)
		return
	}

	// 1. Парсим multipart-форму (лимит 10 МБ в памяти)
	if err := r.ParseMultipartForm(10 << 20); err != nil {
		http.Error(w, "Ошибка при парсинге формы: "+err.Error(), http.StatusInternalServerError)
		return
	}

	// 2. Получаем файл из формы
	file, handler, err := r.FormFile("myFile")
	if err != nil {
		http.Error(w, "Ошибка при получении файла: "+err.Error(), http.StatusInternalServerError)
		return
	}
	defer file.Close()

	// 3. Читаем содержимое файла
	data, err := io.ReadAll(file)
	if err != nil {
		http.Error(w, "Ошибка при чтении файла: "+err.Error(), http.StatusInternalServerError)
		return
	}

	// 4. Конвертируем данные
	converted, err := service.Convert(string(data))
	if err != nil {
		http.Error(w, "Ошибка при конвертации: "+err.Error(), http.StatusInternalServerError)
		return
	}

	// 5. Генерируем имя файла (заменяем запрещённые на Windows символы ':' и ' ')
	timestamp := strings.ReplaceAll(time.Now().UTC().String(), ":", "-")
	timestamp = strings.ReplaceAll(timestamp, " ", "_")
	ext := filepath.Ext(handler.Filename)
	outFileName := timestamp + ext

	// 6. Создаём локальный файл и записываем результат
	outFile, err := os.Create(outFileName)
	if err != nil {
		http.Error(w, "Ошибка при создании файла: "+err.Error(), http.StatusInternalServerError)
		return
	}
	defer outFile.Close()

	if _, err := outFile.WriteString(converted); err != nil {
		http.Error(w, "Ошибка при записи в файл: "+err.Error(), http.StatusInternalServerError)
		return
	}

	// 7. Возвращаем результат конвертации клиенту
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte(converted))
}
