package api

import (
	"net/http"

	"YandTODO/pkg/db"
)

const taskListLimit = 50

type tasksResp struct {
	Tasks []*db.Task `json:"tasks"`
}

func tasksHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "метод запроса не поддерживается")
		return
	}

	tasks, err := db.Tasks(taskListLimit, r.FormValue("search"))
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	writeJSON(w, http.StatusOK, tasksResp{Tasks: tasks})
}
