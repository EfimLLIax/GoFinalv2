package api

import (
	"net/http"
	"time"

	"GoFinalv2/pkg/db"
	"GoFinalv2/pkg/nextdate"
)

func TaskDoneHandler(w http.ResponseWriter, r *http.Request) {

	if r.Method != http.MethodPost {
		writeJson(w, map[string]string{"error": "Не корректный метод запроса"}, http.StatusBadRequest)
		return
	}

	id := r.FormValue("id")

	if id == "" {
		writeJson(w, map[string]string{"error": "Не указан идентификатор"}, http.StatusBadRequest)
		return
	}

	task, err := db.TaskTakeOnID(id)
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
	}

	if task.Repeat != "" {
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
