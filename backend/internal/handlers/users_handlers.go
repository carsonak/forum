package handlers

import (
	"encoding/json"
	"net/http"

	"forum/backend/internal/dto"
	"forum/backend/internal/middleware"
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

	publicUsers := make([]dto.PublicUser, len(users))
	for i := range users {
		publicUsers[i] = dto.ToPublicUser(&users[i])
	}

	writeSuccess(w, http.StatusOK, "users retrieved", publicUsers)
	return nil
}

func (h *UserHandler) HandleGetUser(w http.ResponseWriter, r *http.Request) error {
	userID, err := parseIDFromPath(r, "/api/users/")
	if err != nil {
		return services.NewValidationError("invalid user id")
	}

	user, err := h.UserService.GetUserByID(userID)
	if err != nil {
		return err
	}

	writeSuccess(w, http.StatusOK, "user retrieved", dto.ToPublicUser(user))
	return nil
}

func (h *UserHandler) getAuthenticatedUserID(r *http.Request) (int, error) {
	userID, ok := r.Context().Value(middleware.UserIDKey).(int)
	if !ok || userID <= 0 {
		return 0, services.NewValidationError("unauthorized")
	}
	return userID, nil
}

func (h *UserHandler) HandleGetMe(w http.ResponseWriter, r *http.Request) error {
	userID, err := h.getAuthenticatedUserID(r)
	if err != nil {
		return err
	}

	user, err := h.UserService.GetMe(userID)
	if err != nil {
		return err
	}

	writeSuccess(w, http.StatusOK, "current user retrieved", dto.ToPrivateUser(user))
	return nil
}

func (h *UserHandler) HandleUpdateMe(w http.ResponseWriter, r *http.Request) error {
	userID, err := h.getAuthenticatedUserID(r)
	if err != nil {
		return err
	}

	var payload struct {
		Username   *string `json:"username"`
		Email      *string `json:"email"`
		AvatarPath *string `json:"avatar_path"`
		Password   *string `json:"password"`
	}
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		return services.NewValidationError("invalid JSON")
	}

	updatedUser, err := h.UserService.UpdateMe(userID, payload.Username, payload.Email, payload.AvatarPath, payload.Password)
	if err != nil {
		return err
	}

	writeSuccess(w, http.StatusOK, "user updated", dto.ToPrivateUser(updatedUser))
	return nil
}

func (h *UserHandler) HandleDeleteMe(w http.ResponseWriter, r *http.Request) error {
	userID, err := h.getAuthenticatedUserID(r)
	if err != nil {
		return err
	}

	if err := h.UserService.DeleteMe(userID); err != nil {
		return err
	}

	writeSuccess(w, http.StatusOK, "user deleted", nil)
	return nil
}

func (h *UserHandler) HandleGetMePosts(w http.ResponseWriter, r *http.Request) error {
	userID, err := h.getAuthenticatedUserID(r)
	if err != nil {
		return err
	}

	posts, err := h.UserService.GetMePosts(userID)
	if err != nil {
		return err
	}

	writeSuccess(w, http.StatusOK, "user posts retrieved", dto.ToPosts(posts))
	return nil
}

func (h *UserHandler) HandleGetMeComments(w http.ResponseWriter, r *http.Request) error {
	userID, err := h.getAuthenticatedUserID(r)
	if err != nil {
		return err
	}

	comments, err := h.UserService.GetMeComments(userID)
	if err != nil {
		return err
	}

	writeSuccess(w, http.StatusOK, "user comments retrieved", dto.ToComments(comments))
	return nil
}

func (h *UserHandler) HandleGetMeLikes(w http.ResponseWriter, r *http.Request) error {
	userID, err := h.getAuthenticatedUserID(r)
	if err != nil {
		return err
	}

	posts, err := h.UserService.GetMeLikes(userID)
	if err != nil {
		return err
	}

	writeSuccess(w, http.StatusOK, "liked posts retrieved", dto.ToPosts(posts))
	return nil
}
