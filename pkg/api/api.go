package api

import (
	"GoFinalv2/pkg/api/nextdate"
	"net/http"
	"time"
)

const DateFormat = "20060102"

func NextDayHandler(w http.ResponseWriter, req *http.Request) {
	var now time.Time
	var err error

	reqNow := req.FormValue("now")
	reqDate := req.FormValue("date")
	reqRepeat := req.FormValue("repeat")

	if reqNow == "" {
		now = time.Now()
	} else {
		now, err = time.Parse(DateFormat, reqNow)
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

func TaskHandler(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodPost:
		AddTaskHandler(w, r)
	case http.MethodGet:
		getOneTaskHandler(w, r)
	case http.MethodPut:
		UpdateTaskHandler(w, r)
	case http.MethodDelete:
		DeleteTaskHandler(w, r)
	default:
		http.Error(w, "Метод не поддерживается", http.StatusMethodNotAllowed)
	}
}
