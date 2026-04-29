package handlers

import (
	"net/http"
	"encoding/json"
	"strconv"

	"forum/backend/internal/services"
)

// UserHandler handles user profile endpoints.
type UserHandler struct {
	UserService UserServicer
}
func (h *UserHandler) HandleGetUsers(w http.ResponseWriter, r *http.Request) error {
    users, err := h.UserService.GetAllUsers()
    if err != nil {
        return err
    }

    w.Header().Set("Content-Type", "application/json")
    w.WriteHeader(http.StatusOK)
    return json.NewEncoder(w).Encode(users)
}

func (h *UserHandler) HandleGetUser(w http.ResponseWriter, r *http.Request) error {
    userIDStr := r.URL.Query().Get("user_id")
    if userIDStr == "" {
        return services.NewValidationError("user_id is required")
    }

    userID, err := strconv.Atoi(userIDStr)
    if err != nil || userID <= 0 {
        return services.NewValidationError("invalid user_id")
    }

    user, err := h.UserService.GetUserByID(userID)
    if err != nil {
        return err
    }

    w.Header().Set("Content-Type", "application/json")
    w.WriteHeader(http.StatusOK)
    return json.NewEncoder(w).Encode(user)
}

func (h *UserHandler) HandleGetMe(w http.ResponseWriter, r *http.Request) error {
	panic("Not Implemented")
}

func (h *UserHandler) HandleUpdateMe(w http.ResponseWriter, r *http.Request) error {
	panic("Not Implemented")
}

func (h *UserHandler) HandleDeleteMe(w http.ResponseWriter, r *http.Request) error {
	panic("Not Implemented")
}

func (h *UserHandler) HandleGetMePosts(w http.ResponseWriter, r *http.Request) error {
	panic("Not Implemented")
}

func (h *UserHandler) HandleGetMeComments(w http.ResponseWriter, r *http.Request) error {
	panic("Not Implemented")
}

func (h *UserHandler) HandleGetMeLikes(w http.ResponseWriter, r *http.Request) error {
	panic("Not Implemented")
}
