package api

import (
	"net/http"
	"time"
)

func NextDayHandler(w http.ResponseWriter, req *http.Request) {
	if req.Method != http.MethodGet {
		http.Error(w, "Метод не поддерживается", http.StatusMethodNotAllowed)
		return
	}

	var now time.Time
	if req.FormValue("now") == "" {
		now = time.Now().UTC()
	} else {
		var err error
		now, err = time.Parse(DateExample, req.FormValue("now"))
		if err != nil {
			http.Error(w, "Неверный формат даты", http.StatusBadRequest)
			return
		}
	}
	now = time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC)
	date, err := NextDate(now, req.FormValue("date"), req.FormValue("repeat"))
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	w.Header().Set("Content-Type", "text/plain")
	w.Write([]byte(date))
}
