package api

import (
	"net/http"

	"github.com/kotanya/final-task-13-14th-sprint/pkg/db"
)

func DeleteTaskHandler(w http.ResponseWriter, req *http.Request) {
	id := req.FormValue("id")
	if id == "" {
		writeError(w, "error: Задача не найдена", http.StatusBadRequest)
		return
	}

	err := db.DeleteTask(id)
	if err != nil {
		writeError(w, err.Error(), http.StatusNotFound)
		return
	}
	writeJSON(w, map[string]any{})
}
