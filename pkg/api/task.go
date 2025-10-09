package api

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/apcher93/YP-final/pkg/db"
)

func taskHandler(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodPost:
		addTaskHandler(w, r)

	case http.MethodGet:
		id := r.URL.Query().Get("id")
		if id == "" {
			writeJson(w, map[string]string{"error": "не указан идентификатор"}, http.StatusBadRequest)
			return
		}
		task, err := db.GetTask(id)
		if err != nil {
			writeJson(w, map[string]string{"error": err.Error()}, http.StatusNotFound)
			return
		}
		writeJson(w, task, http.StatusOK)

	case http.MethodPut:
		var task db.Task
		if err := json.NewDecoder(r.Body).Decode(&task); err != nil {
			writeJson(w, map[string]string{"error": err.Error()}, http.StatusBadRequest)
			return
		}

		if task.Title == "" {
			writeJson(w, map[string]string{"error": "не указан заголовок задачи"}, http.StatusBadRequest)
			return
		}

		now := time.Now()
		if err := checkDate(&task, now); err != nil {
			writeJson(w, map[string]string{"error": err.Error()}, http.StatusBadRequest)
			return
		}

		err := db.UpdateTask(&task)
		if err != nil {
			writeJson(w, map[string]string{"error": err.Error()}, http.StatusInternalServerError)
			return
		}

		writeJson(w, map[string]string{}, http.StatusOK)

	case http.MethodDelete:
		id := r.URL.Query().Get("id")
		if id == "" {
			writeJson(w, map[string]string{"error": "не указан идентификатор"}, http.StatusBadRequest)
			return
		}
		if err := db.DeleteTask(id); err != nil {
			writeJson(w, map[string]string{"error": err.Error()}, http.StatusNotFound)
			return
		}
		writeJson(w, map[string]string{}, http.StatusOK)

	default:
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
	}
}
