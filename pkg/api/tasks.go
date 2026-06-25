package api

import (
	"encoding/json"
	"log"
	"net/http"
	"strconv"
	"time"

	"GoFinalv2/pkg/db"
	"GoFinalv2/pkg/nextdate"
)

type TasksResp struct {
	Tasks []*db.Task `json:"tasks"`
}

func writeJson(w http.ResponseWriter, data any, status int) {
	w.Header().Set("Content-Type", "application/json; charset=UTF-8")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(data); err != nil {
		log.Printf("Ошибка кодировки в JSON: %v", err)
		http.Error(w, "Ошибка кодировки в JSON:", http.StatusInternalServerError)
	}
}

func NextDayHandler(w http.ResponseWriter, req *http.Request) {

	if req.Method != http.MethodGet {
		http.Error(w, "Некорректный метод запроса", http.StatusBadRequest)
		return
	}

	var now time.Time
	var err error

	reqNow := req.FormValue("now")
	reqDate := req.FormValue("date")
	reqRepeat := req.FormValue("repeat")

	if reqNow == "" {
		now = time.Now()
	} else {
		now, err = time.Parse(nextdate.DateFormat, reqNow)
		if err != nil {
			http.Error(w, "Некорректные данные now", http.StatusBadRequest)
			return
		}
	}

	res, err := nextdate.NextDate(now, reqDate, reqRepeat)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	w.Write([]byte(res))
}

func AddTaskHandler(w http.ResponseWriter, r *http.Request) {
	var task db.Task

	if err := json.NewDecoder(r.Body).Decode(&task); err != nil {
		writeJson(w, map[string]string{"error": "Ошибка десериализации JSON"}, http.StatusBadRequest)
		return
	}

	if task.Title == "" {
		writeJson(w, map[string]string{"error": "Не указан заголовок"}, http.StatusBadRequest)
		return
	}

	now := time.Now().Truncate(24 * time.Hour)
	if task.Date == "" {
		task.Date = now.Format(nextdate.DateFormat)
	}

	t, err := time.Parse(nextdate.DateFormat, task.Date)
	if err != nil {
		writeJson(w, map[string]string{"error": "Неверный формат даты"}, http.StatusBadRequest)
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

	id, err := db.AddTask(&task)
	if err != nil {
		writeJson(w, map[string]string{"error": "Ошибка БД"}, http.StatusInternalServerError)
		return
	}

	writeJson(w, map[string]string{"id": strconv.FormatInt(id, 10)}, http.StatusOK)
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

	if r.Method != http.MethodGet {
		writeJson(w, map[string]string{"error": "Не корректный метод запроса"}, http.StatusBadRequest)
		return
	}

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

	if err := json.NewDecoder(r.Body).Decode(&task); err != nil {
		writeJson(w, map[string]string{"error": "Ошибка десериализации JSON"}, http.StatusBadRequest)
		return
	}

	if task.ID == "" {
		writeJson(w, map[string]string{"error": "Не указан идентификатор"}, http.StatusBadRequest)
		return
	}

	if task.Title == "" {
		writeJson(w, map[string]string{"error": "Не указан заголовок"}, http.StatusBadRequest)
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

	if err := db.UpdateTask(&task); err != nil {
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
