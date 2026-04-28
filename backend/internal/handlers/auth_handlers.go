package handlers

import (
	"encoding/json"
	"net/http"

	"forum/backend/internal/dto"
	"forum/backend/internal/services"
)

// AuthHandler handles authentication endpoints.
type AuthHandler struct {
	UserService    UserServicer
	SessionService SessionServicer
}

func (h *AuthHandler) HandleSignUp(w http.ResponseWriter, r *http.Request) error {
	var newUser dto.PrivateUser
	if err := json.NewDecoder(r.Body).Decode(&newUser); err != nil {
		return services.NewValidationError("Invalid JSON")
	}

	user, err := h.UserService.SignUp(newUser.Email, newUser.Username, newUser.Password, newUser.AvatarPath)
	if err != nil {
		return err
	}

	session, err := h.SessionService.CreateUserSession(user.ID)
	if err != nil {
		return err
	}

	http.SetCookie(w, &http.Cookie{
		Name:     "session_id",
		Value:    session.ID,
		Path:     "/",
		HttpOnly: true,
		Secure:   true,
		SameSite: http.SameSiteLaxMode,
		Expires:  session.ExpiresAt,
	})

	writeSuccess(w, http.StatusCreated, "signup successful", dto.ToPrivateUser(user))
	return nil
}

func (h *AuthHandler) HandleLogin(w http.ResponseWriter, r *http.Request) error {
	panic("Not Implemented")
}

func (h *AuthHandler) HandleLogout(w http.ResponseWriter, r *http.Request) error {
	panic("Not Implemented")
}
