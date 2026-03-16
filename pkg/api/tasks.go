package api

import (
	"net/http"

	"go_final_project/pkg/db"
)

const defaultTasksLimit = 50

type TasksResponse struct {
	Tasks []*db.Task `json:"tasks"`
}

func tasksHandler(w http.ResponseWriter, r *http.Request) {
	tasks, err := db.Tasks(defaultTasksLimit)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}

	writeJSON(w, TasksResponse{
		Tasks: tasks,
	})
}