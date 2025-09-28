package api

import (
	"encoding/json"
	"net/http"

	"github.com/kotanya/final-task-13-14th-sprint/pkg/db"
)

func PutTaskHandler(w http.ResponseWriter, req *http.Request) {
	var task db.Task
	if err := json.NewDecoder(req.Body).Decode(&task); err != nil {
		writeError(w, "error: Задача не найдена", http.StatusBadRequest)
		return
	}
	if task.Date == "" {
		writeError(w, "не указана дата задачи", http.StatusBadRequest)
		return
	}
	if task.Title == "" {
		writeError(w, "не указан заголовок задачи", http.StatusBadRequest)
		return
	}
	err := checkDate(&task)
	if err != nil {
		writeError(w, err.Error(), http.StatusNotFound)
		return
	}
	err = db.UpdateTask(&task)
	if err != nil {
		writeError(w, err.Error(), http.StatusInternalServerError)
		return
	}
	writeJSON(w, map[string]any{})
}
