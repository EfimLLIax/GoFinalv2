package api

import (
	"GoFinalv2/pkg/api/nextdate"
	"GoFinalv2/pkg/db"
	"net/http"
	"time"
)

func TaskDoneHandler(w http.ResponseWriter, r *http.Request) {

	id := r.FormValue("id")

	if id == "" {
		writeJson(w, map[string]string{"error": "Не указан идентификатор"}, http.StatusBadRequest)
		return
	}

	task, err := db.TaskByID(id)
	if err != nil {
		writeJson(w, map[string]string{"error": "Задача не найдена"}, http.StatusBadRequest)
		return
	}

	if task.Repeat == "" {
		err = db.DeleteTask(id)
		if err != nil {
			writeJson(w, map[string]string{"error": err.Error()}, http.StatusInternalServerError)
			return
		}
	} else {
		now := time.Now()
		next, err := nextdate.NextDate(now, task.Date, task.Repeat)
		if err != nil {
			writeJson(w, map[string]string{"error": "Ошибка расчета даты: " + err.Error()}, http.StatusBadRequest)
			return
		}

		err = db.UpdateTaskDate(id, next)
		if err != nil {
			writeJson(w, map[string]string{"error": err.Error()}, http.StatusInternalServerError)
			return
		}
	}

	writeJson(w, map[string]interface{}{}, http.StatusOK)
}
