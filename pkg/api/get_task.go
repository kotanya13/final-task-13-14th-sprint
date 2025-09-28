package api

import (
	"net/http"

	"github.com/kotanya/final-task-13-14th-sprint/pkg/db"
)

func GetTaskHandler(w http.ResponseWriter, req *http.Request) {
	id := req.URL.Query().Get("id")
	if id == "" {
		writeError(w, "error: Задача не найдена", http.StatusBadRequest)
		return
	}

	task, err := db.GetTask(id)
	if err != nil {
		writeError(w, err.Error(), http.StatusNotFound)
		return
	}
	writeJSON(w, task)
}
