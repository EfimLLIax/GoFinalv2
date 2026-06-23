package api

import (
	"GoFinalv2/pkg/api/nextdate"
	"GoFinalv2/pkg/db"
	"encoding/json"
	"net/http"
	"time"
)

type TasksResp struct {
	Tasks []db.Task `json:"tasks"`
}

func getOneTaskHandler(w http.ResponseWriter, r *http.Request) {
	id := r.FormValue("id")
	if id == "" {
		writeJson(w, map[string]string{"error": "Не указан идентификатор"}, http.StatusBadRequest)
		return
	}
	task, err := db.TaskTakeOnID(id)
	if err != nil {
		writeJson(w, map[string]string{"error": "Задача отсутствует"}, http.StatusBadRequest)
		return
	}
	writeJson(w, task, http.StatusOK)
}

func GetTasksHandler(w http.ResponseWriter, r *http.Request) {
	tasks, err := db.GetTasks(50)
	if err != nil {
		writeJson(w, map[string]string{"error": err.Error()}, http.StatusInternalServerError)
		return
	}

	writeJson(w, TasksResp{
		Tasks: tasks,
	}, http.StatusOK)
}

func UpdateTaskHandler(w http.ResponseWriter, r *http.Request) {
	var task db.Task

	if task.ID == "" {
		writeJson(w, map[string]string{"error": "Не указан идентификатор"}, http.StatusBadRequest)
		return
	}

	if task.Title == "" {
		writeJson(w, map[string]string{"error": "Не указан заголовок"}, http.StatusBadRequest)
		return
	}

	if err := json.NewDecoder(r.Body).Decode(&task); err != nil {
		writeJson(w, map[string]string{"error": "Ошибка десериализации JSON"}, http.StatusBadRequest)
		return
	}

	now := time.Now().Truncate(24 * time.Hour)
	t, err := time.Parse(nextdate.DateFormat, task.Date)
	if err != nil {
		writeJson(w, map[string]string{"error": "Дата в неверном формате"}, http.StatusBadRequest)
		return
	}

	if t.Before(now) {
		if task.Repeat == "" {
			task.Date = now.Format(nextdate.DateFormat)
		} else {
			next, err := nextdate.NextDate(now, task.Date, task.Repeat)
			if err != nil {
				writeJson(w, map[string]string{"error": err.Error()}, http.StatusBadRequest)
				return
			}
			task.Date = next
		}
	}

	if err := db.UpdateTask(task); err != nil {
		writeJson(w, map[string]string{"error": err.Error()}, http.StatusInternalServerError)
		return
	}

	writeJson(w, map[string]interface{}{}, http.StatusOK)
}

func DeleteTaskHandler(w http.ResponseWriter, r *http.Request) {
	id := r.FormValue("id")
	if id == "" {
		writeJson(w, map[string]string{"error": "Нет идентификатора"}, http.StatusBadRequest)
		return
	}
	err := db.DeleteTask(id)
	if err != nil {
		writeJson(w, map[string]string{"error": err.Error()}, http.StatusInternalServerError)
		return
	}
	writeJson(w, map[string]interface{}{}, http.StatusOK)
}
