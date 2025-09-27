package db

import (
	"fmt"
)

type Task struct {
	ID      string `json:"id"`
	Date    string `json:"date"`
	Title   string `json:"title"`
	Comment string `json:"comment"`
	Repeat  string `json:"repeat"`
}

func AddTask(task *Task) (int64, error) {
	var id int64
	// определяем запрос
	query := `INSERT INTO scheduler (date, title, comment, repeat) VALUES (?, ?, ?, ?)`
	res, err := DB.Exec(query, task.Date, task.Title, task.Comment, task.Repeat)
	if err == nil {
		id, err = res.LastInsertId()
	}
	return id, err
}

func Tasks(limit int) ([]*Task, error) {
	var tasks []*Task
	rows, err := DB.Query("SELECT id, date, title, comment, repeat FROM scheduler ORDER BY date ASC LIMIT ?", limit)
	if err != nil {
		return nil, fmt.Errorf("ошибка при выполнении запроса: %v", err)
	}
	defer rows.Close()

	for rows.Next() {

		task := &Task{}
		err := rows.Scan(&task.ID, &task.Date, &task.Title, &task.Comment, &task.Repeat)
		if err != nil {
			return nil, fmt.Errorf("ошибка: %v", err)
		}
		tasks = append(tasks, task)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf(" ошибки при получении данных: %v", err)
	}
	if len(tasks) == 0 {
		// Если задач нет, возвращаем пустой срез
		return []*Task{}, nil
	}
	return tasks, nil
}

func GetTask(id string) (*Task, error) {
	if id == "" {
		return nil, fmt.Errorf("не указан Id задачи")
	}
	var task Task
	err := DB.QueryRow("SELECT id, date, title, comment, repeat FROM scheduler WHERE id = ?", id).Scan(&task.ID, &task.Date, &task.Title, &task.Comment, &task.Repeat)
	if err != nil {
		return nil, fmt.Errorf("Задача не найдена: %v", err)
	}
	return &task, nil
}

func UpdateTask(task *Task) error {
	if task.ID == "" {
		return fmt.Errorf("не указан Id задачи")
	}
	query := `UPDATE scheduler SET date = ?, title = ?, comment = ?, repeat = ? WHERE id = ?`
	res, err := DB.Exec(query, task.Date, task.Title, task.Comment, task.Repeat, task.ID)
	if err != nil {
		return fmt.Errorf("ошибка при обновлении: %v", err)
	}
	// метод RowsAffected() возвращает количество записей к которым
	// был применена SQL команда
	count, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("ошибка при подсчете количества затронутых строк: %v", err)
	}
	if count == 0 {
		return fmt.Errorf("неверный id для задачи обновления")
	}
	return nil
}

func DeleteTask(id string) error {
	if id == "" {
		return fmt.Errorf("не указан Id задачи")
	}
	res, err := DB.Exec("DELETE FROM scheduler WHERE id = ?", id)
	if err != nil {
		return fmt.Errorf("Ошибка при удалении из базы данных: %v", err)
	}
	// метод RowsAffected() возвращает количество записей к которым
	// был применена SQL команда
	count, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("ошибка при подсчете количества затронутых строк: %v", err)
	}
	if count == 0 {
		return fmt.Errorf("неверный id для задачи удаления")
	}
	return nil
}

func UpdateDate(next string, id string) error {
	if id == "" {
		return fmt.Errorf("не указан Id задачи")
	}
	query := `UPDATE scheduler SET date = ? WHERE id = ?`
	res, err := DB.Exec(query, next, id)
	if err != nil {
		return fmt.Errorf("ошибка при обновлении: %v", err)
	}
	// метод RowsAffected() возвращает количество записей к которым
	// был применена SQL команда
	count, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("ошибка при подсчете количества затронутых строк: %v", err)
	}
	if count == 0 {
		return fmt.Errorf("неверный id для задачи обновления")
	}
	return nil
}
