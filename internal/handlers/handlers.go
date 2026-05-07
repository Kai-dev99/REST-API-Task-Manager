package handlers

import (
	"encoding/json"
	"net/http"
	"path"
	"restapi-tasks/internal/database"
	"restapi-tasks/internal/models"
	"strconv"
	"strings"
)

type Handlers struct {
	store *database.TasksStore
}

func NewHandlers(store *database.TasksStore) *Handlers {
	return &Handlers{
		store: store,
	}
}

func responseWithJSON(w http.ResponseWriter, statusCode int, payload interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	json.NewEncoder(w).Encode(payload)
}

func responseWithError(w http.ResponseWriter, statusCode int, payload interface{}) {
	responseWithJSON(w, statusCode, map[string]interface{}{"error": payload})
}

func (h *Handlers) GetAllTasks(w http.ResponseWriter, r *http.Request) {
	tasks, err := h.store.GetAll()

	if err != nil {
		responseWithError(w, http.StatusInternalServerError, "Ошибка получения задач")
		return
	}
	responseWithJSON(w, http.StatusOK, tasks)
}

func (h *Handlers) GetTask(w http.ResponseWriter, r *http.Request) {
	pathParts := strings.Split(strings.TrimPrefix(r.URL.Path, "/tasks/"), "/")
	idStr := pathParts[0]

	id, err := strconv.Atoi(idStr)

	if err != nil {
		responseWithError(w, http.StatusBadRequest, "Некоректный ID задачи")
		return
	}
	task, err := h.store.GetByID(id)

	if err != nil {
		responseWithError(w, http.StatusBadRequest, err.Error())
		return
	}
	responseWithJSON(w, http.StatusOK, task)
}

func (h *Handlers) CreateTasks(w http.ResponseWriter, r *http.Request) {
	var input models.CreatedTasksInput

	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		responseWithError(w, http.StatusBadRequest, "Некоректно отправлены данные")
		return
	}
	if strings.TrimSpace(input.Title) == "" {
		responseWithError(w, http.StatusBadRequest, "Заголов задачи должен присутствовать")
		return
	}
	tasks, err := h.store.Create(input)

	if err != nil {
		responseWithError(w, http.StatusInternalServerError, err.Error())
		return
	}
	responseWithJSON(w, http.StatusCreated, tasks)
}

func (h *Handlers) UpdateTask(w http.ResponseWriter, r *http.Request) {
	pathParts := strings.Split(strings.TrimPrefix(r.URL.Path, "/tasks/"), "/")
	idStr := pathParts[0]

	id, err := strconv.Atoi(idStr)

	if err != nil {
		responseWithError(w, http.StatusBadRequest, "Некоректный ID задачи")
		return
	}
	var input models.UpdateTasksInput

	err = json.NewDecoder(r.Body).Decode(&input)
	if err != nil {
		responseWithError(w, http.StatusBadRequest, "Некоректные данные")
		return
	}
	if input.Title != nil && strings.TrimSpace(*input.Title) == "" {
		responseWithError(w, http.StatusBadRequest, "Заголовок обезателен")
		return
	}
	task, err := h.store.Update(id, input)
	if err != nil {
		if strings.Contains(err.Error(), "record not found") {
			responseWithError(w, http.StatusNotFound, err.Error())
		} else {
			responseWithError(w, http.StatusInternalServerError, err.Error())
		}
		return
	}
	responseWithJSON(w, http.StatusOK, task)
}

func (h *Handlers) DeleteTask(w http.ResponseWriter, r *http.Request) {
	idStr := path.Base(r.URL.Path)

	id, err := strconv.Atoi(idStr)
	if err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": "id must be a number"})
		return
	}
	err = h.store.Delete(id)
	if err != nil {
		if strings.Contains(err.Error(), "not found") {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusNotFound)
			json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
			return
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(map[string]string{"error": "internal server error"})
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
