package db

import (
	"database/sql"
	"errors"
	"os"

	_ "modernc.org/sqlite"
)

var DB *sql.DB

const schema = `CREATE TABLE scheduler (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    date CHAR(8) NOT NULL DEFAULT "",
	title TEXT NOT NULL DEFAULT '',
	comment VARCHAR(250) NOT NULL DEFAULT '',
    repeat VARCHAR(128) NOT NULL DEFAULT ''
);

CREATE INDEX task_date ON scheduler (data);`

func Init(dbFile string) error {
	// проверяем наличие файла в текущей директории
	_, err := os.Stat(dbFile)

	var install bool
	if err != nil {
		install = true
	}

	dbFile = "scheduler.db"
	DB, err = sql.Open("sqlite", dbFile)
	if err != nil {
		return err
	}

	if install {
		// Выполняем SQL-запрос для создания таблицы и индекса
		_, err = DB.Exec(schema)
		if err != nil {
			return errors.New("Ошибка при создании таблицы и индекса:")
		}
	}
	return nil
}
