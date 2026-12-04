package handlers

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"

	"github.com/gorilla/mux"

	"go-microservice/models"
	"go-microservice/services"
	"go-microservice/utils"
)

type UserHandler struct {
	svc            *services.UserService
	integrationSvc *services.IntegrationService
}

func NewUserHandler(svc *services.UserService, integrationSvc *services.IntegrationService) *UserHandler {
	return &UserHandler{svc: svc, integrationSvc: integrationSvc}
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}

func parseID(r *http.Request) (int, error) {
	vars := mux.Vars(r)
	return strconv.Atoi(vars["id"])
}
func mapServiceError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, services.ErrUserNotFound):
		writeError(w, http.StatusNotFound, "user not found")
	case errors.Is(err, services.ErrInvalidUser):
		writeError(w, http.StatusBadRequest, "invalid user data")
	default:
		writeError(w, http.StatusInternalServerError, "internal error")
	}
}

// ---- CRUD-хендлеры ----

// CreateUser — POST /api/users
func (h *UserHandler) CreateUser(w http.ResponseWriter, r *http.Request) {
	var user models.User
	if err := json.NewDecoder(r.Body).Decode(&user); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON: "+err.Error())
		return
	}

	saved, err := h.svc.Create(user)
	if err != nil {
		mapServiceError(w, err)
		return
	}

	utils.LogUserAction("CREATE", saved.ID)
	utils.SendNotification("user.created", saved.ID)

	writeAuditAsync(h.integrationSvc, "CREATE", saved.ID, saved.Name, saved.Email)

	writeJSON(w, http.StatusCreated, saved)
}

// GetUser — GET /api/users/{id}
func (h *UserHandler) GetUser(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid id")
		return
	}

	user, err := h.svc.GetByID(id)
	if err != nil {
		mapServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, user)
}

// GetAllUsers — GET /api/users
func (h *UserHandler) GetAllUsers(w http.ResponseWriter, r *http.Request) {
	users := h.svc.GetAll()
	writeJSON(w, http.StatusOK, users)
}

// UpdateUser — PUT /api/users/{id}
func (h *UserHandler) UpdateUser(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid id")
		return
	}

	var user models.User
	if err := json.NewDecoder(r.Body).Decode(&user); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON: "+err.Error())
		return
	}

	updated, err := h.svc.Update(id, user)
	if err != nil {
		mapServiceError(w, err)
		return
	}

	utils.LogUserAction("UPDATE", updated.ID)
	utils.SendNotification("user.updated", updated.ID)

	writeAuditAsync(h.integrationSvc, "UPDATE", updated.ID, updated.Name, updated.Email)

	writeJSON(w, http.StatusOK, updated)
}

// DeleteUser — DELETE /api/users/{id}
func (h *UserHandler) DeleteUser(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid id")
		return
	}

	if err := h.svc.Delete(id); err != nil {
		mapServiceError(w, err)
		return
	}

	utils.LogUserAction("DELETE", id)
	utils.SendNotification("user.deleted", id)

	writeAuditAsync(h.integrationSvc, "DELETE", id, "", "")

	w.WriteHeader(http.StatusNoContent)
}