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
		writeJSON(w, map[string]string{"error": "метод запроса не поддерживается"})
		return
	}

	tasks, err := db.Tasks(taskListLimit, r.FormValue("search"))
	if err != nil {
		writeJSON(w, map[string]string{"error": err.Error()})
		return
	}

	writeJSON(w, tasksResp{Tasks: tasks})
}
