package api

import (
	"net/http"

	"github.com/kotanya/final-task-13-14th-sprint/pkg/db"
)

const tasksLimit = 50

type TasksResp struct {
	Tasks []*db.Task `json:"tasks"`
}

func TasksHandler(w http.ResponseWriter, r *http.Request) {
	tasks, err := db.Tasks(tasksLimit) // в параметре максимальное количество записей
	if err != nil {
		writeError(w, err.Error(), http.StatusInternalServerError)
		return
	}
	writeJSON(w, TasksResp{
		Tasks: tasks,
	})
}
