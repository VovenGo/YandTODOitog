package api

import (
	"net/http"
	"time"

	"YandTODO/pkg/db"
)

func doneTaskHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "метод запроса не поддерживается")
		return
	}

	id := r.FormValue("id")
	if err := checkID(id); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	task, err := db.GetTask(id)
	if err != nil {
		writeError(w, dbErrorStatus(err), err.Error())
		return
	}

	if task.Repeat == "" {
		if err := db.DeleteTask(id); err != nil {
			writeError(w, dbErrorStatus(err), err.Error())
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{})
		return
	}

	next, err := NextDate(time.Now(), task.Date, task.Repeat)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	if err := db.UpdateDate(next, id); err != nil {
		writeError(w, dbErrorStatus(err), err.Error())
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{})
}
