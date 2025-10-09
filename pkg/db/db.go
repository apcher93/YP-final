package db

import (
	"database/sql"
	"fmt"
	"log"
	"os"

	_ "modernc.org/sqlite"
)

var DB *sql.DB

const schema = `
CREATE TABLE IF NOT EXISTS scheduler (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	date CHAR(8) NOT NULL DEFAULT "",
	title VARCHAR(128) NOT NULL DEFAULT "",
	comment TEXT NOT NULL DEFAULT "",
	repeat VARCHAR(128) NOT NULL DEFAULT ""
);

CREATE INDEX IF NOT EXISTS idx_scheduler_date ON scheduler(date);
`

// DB init
func Init(dbFile string) error {
	log.Println("Инициализация базы данных:", dbFile)

	// Проверяем существование файла базы данных, если нету, то install = True
	_, err := os.Stat(dbFile)
	install := os.IsNotExist(err)

	// Соединение к базе данных
	DB, err = sql.Open("sqlite", dbFile)
	if err != nil {
		return fmt.Errorf("ошибка открытия БД: %w", err)
	}

	// Создаём схему, если БД нету
	if install {
		_, err = DB.Exec(schema)
		if err != nil {
			return fmt.Errorf("ошибка создания схемы: %w", err)
		}
		log.Println("схема базы данных успешно создана")
	}

	log.Println("база данных успешно инициализирована")
	return nil
}
