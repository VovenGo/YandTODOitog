package api

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"strings"

	"YandTODO/pkg/db"
)

func getTaskHandler(w http.ResponseWriter, r *http.Request) {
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

	writeJSON(w, http.StatusOK, task)
}

func updateTaskHandler(w http.ResponseWriter, r *http.Request) {
	var task db.Task
	if err := json.NewDecoder(r.Body).Decode(&task); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	if err := checkID(task.ID); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	if strings.TrimSpace(task.Title) == "" {
		writeError(w, http.StatusBadRequest, "не указан заголовок задачи")
		return
	}

	if err := checkDate(&task); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	if err := db.UpdateTask(&task); err != nil {
		writeError(w, dbErrorStatus(err), err.Error())
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{})
}

func checkID(id string) error {
	if id == "" {
		return errors.New("не указан идентификатор задачи")
	}

	parsed, err := strconv.ParseInt(id, 10, 64)
	if err != nil || parsed <= 0 {
		return errors.New("идентификатор задачи указан неправильно")
	}

	return nil
}
