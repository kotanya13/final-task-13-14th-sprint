package api

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"time"

	"github.com/kotanya/final-task-13-14th-sprint/pkg/db"
)

func AddTaskHandler(w http.ResponseWriter, req *http.Request) {
	var task db.Task
	// десериализуем JSON в переменную var task db.Task.
	if err := json.NewDecoder(req.Body).Decode(&task); err != nil {
		writeError(w, "ошибка десериализации JSON", http.StatusBadRequest)
		return
	}
	if task.Title == "" {
		writeError(w, "не указан заголовок задачи", http.StatusBadRequest)
		return
	}
	err := checkDate(&task)
	if err != nil {
		writeError(w, err.Error(), http.StatusBadRequest)
		return
	}
	id, err := db.AddTask(&task)
	if err != nil {
		writeError(w, err.Error(), http.StatusInternalServerError)
		return
	}

	writeJSON(w, map[string]any{
		"error": "",
		"id":    id,
	})
}

func checkDate(task *db.Task) error {
	now := time.Now()
	if task.Date == "" {
		task.Date = now.Format(DateExample)
	}

	_, err := time.Parse(DateExample, task.Date)
	if err != nil {
		return fmt.Errorf("неверный формат даты: %v", err)
	}
	if task.Date < now.Format(DateExample) {
		if task.Repeat == "" {
			task.Date = now.Format(DateExample)
		} else {
			next, err := NextDate(now, task.Date, task.Repeat)
			if err != nil {
				return fmt.Errorf("ошибка вычисления следующей даты: %v", err)
			}
			task.Date = next
		}
	}
	return nil
}

func writeJSON(w http.ResponseWriter, data any) {
	w.Header().Set("Content-Type", "application/json; caharset=utf-8")
	_ = json.NewEncoder(w).Encode(data)
}

func writeError(w http.ResponseWriter, message string, statusCode int) {
	w.Header().Set("Content-Type", "application/json; caharset=utf-8")
	w.WriteHeader(statusCode)
	if err := json.NewEncoder(w).Encode(map[string]string{"error": message}); err != nil {
		log.Printf("ошибка при сериализации данных: %v\n", err)
	}
}
