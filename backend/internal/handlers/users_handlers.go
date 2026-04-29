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
    userID, ok := r.Context().Value("userID").(int)
    if !ok || userID <= 0 {
        return services.NewValidationError("invalid user ID in context")
    }

    user, err := h.UserService.GetMe(userID)
    if err != nil {
        return err
    }

    w.Header().Set("Content-Type", "application/json")
    w.WriteHeader(http.StatusOK)
    return json.NewEncoder(w).Encode(user)
}
func (h *UserHandler) HandleUpdateMe(w http.ResponseWriter, r *http.Request) error {
    userID, ok := r.Context().Value("userID").(int)
    if !ok || userID <= 0 {
        return services.NewValidationError("invalid user ID in context")
    }

    var req struct {
        Username   *string `json:"username"`
        Email      *string `json:"email"`
        AvatarPath *string `json:"avatar_path"`
        Password   *string `json:"password"`
    }

    if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
        return services.NewValidationError("invalid request body")
    }

    user, err := h.UserService.UpdateMe(userID, req.Username, req.Email, req.AvatarPath, req.Password)
    if err != nil {
        return err
    }

    w.Header().Set("Content-Type", "application/json")
    w.WriteHeader(http.StatusOK)
    return json.NewEncoder(w).Encode(user)
}

func (h *UserHandler) HandleDeleteMe(w http.ResponseWriter, r *http.Request) error {
    userID, ok := r.Context().Value("userID").(int)
    if !ok || userID <= 0 {
        return services.NewValidationError("invalid user ID in context")
    }

    if err := h.UserService.DeleteMe(userID); err != nil {
        return err
    }

    w.WriteHeader(http.StatusNoContent)
    return nil
}

func (h *UserHandler) HandleGetMePosts(w http.ResponseWriter, r *http.Request) error {
    userID, ok := r.Context().Value("userID").(int)
    if !ok || userID <= 0 {
        return services.NewValidationError("invalid user ID in context")
    }

    posts, err := h.UserService.GetMePosts(userID)
    if err != nil {
        return err
    }

    w.Header().Set("Content-Type", "application/json")
    w.WriteHeader(http.StatusOK)
    return json.NewEncoder(w).Encode(posts)
}

func (h *UserHandler) HandleGetMeComments(w http.ResponseWriter, r *http.Request) error {
    userID, ok := r.Context().Value("userID").(int)
    if !ok || userID <= 0 {
        return services.NewValidationError("invalid user ID in context")
    }

    comments, err := h.UserService.GetMeComments(userID)
    if err != nil {
        return err
    }

    w.Header().Set("Content-Type", "application/json")
    w.WriteHeader(http.StatusOK)
    return json.NewEncoder(w).Encode(comments)
}

func (h *UserHandler) HandleGetMeLikes(w http.ResponseWriter, r *http.Request) error {
    userID, ok := r.Context().Value("userID").(int)
    if !ok || userID <= 0 {
        return services.NewValidationError("invalid user ID in context")
    }

    likes, err := h.UserService.GetMeLikes(userID)
    if err != nil {
        return err
    }

    w.Header().Set("Content-Type", "application/json")
    w.WriteHeader(http.StatusOK)
    return json.NewEncoder(w).Encode(likes)
}
