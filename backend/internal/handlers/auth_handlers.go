package handlers

import (
	"encoding/json"
	"net/http"

	"forum/backend/internal/dto"
)

// AuthHandler handles authentication endpoints.
type AuthHandler struct {
	UserService    UserServicer
	SessionService SessionServicer
}

func (h *AuthHandler) HandleSignUp(w http.ResponseWriter, r *http.Request) {
	// - Decode and validate JSON body
	var newUser dto.PrivateUser
	err := json.NewDecoder(r.Body).Decode(&newUser)
	if err != nil {
		writeError(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	user, err := h.UserService.SignUp(newUser.Email, newUser.Username, newUser.Password, newUser.AvatarPath)
	if err != nil {
		writeError(w, err.Error(), statusCodeFromServiceError(err))
		return
	}

	session, err := h.SessionService.CreateUserSession(user.ID)
	if err != nil {
		writeError(w, err.Error(), statusCodeFromServiceError(err))
		return
	}

	// - Set secure session cookie
	http.SetCookie(w, &http.Cookie{
		Name:     "session_id",
		Value:    session.ID,
		Path:     "/",
		HttpOnly: true,
		Secure:   true, // true in HTTPS
		SameSite: http.SameSiteLaxMode,
		Expires:  session.ExpiresAt,
	})

	// - Return success response
	writeSuccess(w, http.StatusCreated, "signup successful", map[string]any{
		"user": dto.ToPrivateUser(user),
	})
}

func (h *AuthHandler) HandleLogin(w http.ResponseWriter, r *http.Request) {
	panic("Not Implemented")
}

func (h *AuthHandler) HandleLogout(w http.ResponseWriter, r *http.Request) {
	panic("Not Implemented")
}
