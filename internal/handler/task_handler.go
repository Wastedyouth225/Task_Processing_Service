package handler

import (
	"encoding/json"
	"net/http"

	"github.com/Wastedyouth225/Task_Processing_Service/internal/service"
)

type TaskHandler struct {
	service *service.TaskService
}

func NewTaskHandler(s *service.TaskService) *TaskHandler {
	return &TaskHandler{service: s}
}

type createTaskRequest struct {
	Type    string `json:"type"`
	Payload string `json:"payload"`
}

func (h *TaskHandler) CreateTask(w http.ResponseWriter, r *http.Request) {
	var req createTaskRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid request", http.StatusBadRequest)
		return
	}

	task := h.service.CreateTask(req.Type, req.Payload)

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(task)
}

// Для GET /tasks/{id} можно добавить позже
func (h *TaskHandler) GetTask(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusNotImplemented)
	w.Write([]byte(`{"error": "not implemented yet"}`))
}
