package main

import (
	"fmt"
	"net/http"

	"GoFinalv2/pkg/api"
	"GoFinalv2/pkg/db"
)

func main() {

	err := db.Init()
	if err != nil {
		defer db.DataBase.Close()
		panic(fmt.Sprintf("Ошибка Init() БД: %v", err))
	}

	defer db.DataBase.Close()

	http.Handle("/", http.FileServer(http.Dir("./web")))

	http.HandleFunc("/api/nextdate", api.NextDayHandler)

	http.HandleFunc("/api/task", api.TaskHandler)

	http.HandleFunc("/api/tasks", api.GetTasksHandler)

	http.HandleFunc("/api/task/done", api.TaskDoneHandler)

	err = http.ListenAndServe(":7540", nil)
	if err != nil {
		panic(fmt.Sprintf("Ошибка сервера: %v", err))
	}
}
