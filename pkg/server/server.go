package server

import (
	"log"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/kotanya/final-task-13-14th-sprint/pkg/api"
)

func Run() {

	router := chi.NewRouter()
	router.Get("/api/nextdate", api.NextDayHandler)
	router.Post("/api/task", api.AddTaskHandler)
	router.Get("/api/tasks", api.TasksHandler)
	router.Get("/api/task", api.GetTaskHandler)
	router.Put("/api/task", api.PutTaskHandler)
	router.Delete("/api/task", api.DeleteTaskHandler)
	router.Post("/api/task/done", api.DoneTaskHandler)

	router.Handle("/*", http.FileServer(http.Dir("web")))

	if err := http.ListenAndServe(":7540", router); err != nil {
		log.Fatalf("http.ListenAndServe: %v", err)
	}
}
