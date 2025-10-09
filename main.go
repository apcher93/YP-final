package main

import (
	"log"
	"os"

	"github.com/apcher93/YP-final/pkg/db"
	"github.com/apcher93/YP-final/pkg/server"
)

func main() {
	// Путь к файлу базы данных из переменной окружения или используем локально
	dbFile := os.Getenv("TODO_DBFILE")
	if dbFile == "" {
		dbFile = "scheduler.db"
	}

	// DB init
	if err := db.Init(dbFile); err != nil { 
		log.Fatalf("не удалось инициализировать БД: %v", err)
	}
	defer db.DB.Close()

	// Start server
	if err := server.Run(); err != nil {
		log.Fatalf("не удалось запустить сервер: %v", err)
	}
}
