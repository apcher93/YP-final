package server

import (
	"net/http"
	"os"

	"github.com/apcher93/YP-final/pkg/api"
)

// Запуска сервера
func Run() error {
	// Получаем переменную окружения порта, если нету, то берем 7540
	port := os.Getenv("TODO_PORT")
	if port == "" {
		port = "7540"
	}

	// Регистрируем обработчики
	api.Init() 

	// Все запросы на '/' будут обслуживаться файловым сервером
	http.Handle("/", http.FileServer(http.Dir("web")))

	// Запуск сервера
	return http.ListenAndServe(":" + port, nil)
}
