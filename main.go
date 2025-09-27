package main

import (
	//"fmt"
	"log"

	"github.com/kotanya/final-task-13-14th-sprint/pkg/db"
	"github.com/kotanya/final-task-13-14th-sprint/pkg/server"
)

func main() {
	err := db.Init("scheduler.db")
	if err != nil {
		log.Fatal(err)
	}
	defer db.DB.Close()
	server.Run()

}
