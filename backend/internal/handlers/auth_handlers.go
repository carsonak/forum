package handlers

import "net/http"

// AuthHandler handles authentication endpoints.
type AuthHandler struct {
	UserService    UserServicer
	SessionService SessionServicer
}

func (h *AuthHandler) HandleSignUp(w http.ResponseWriter, r *http.Request) {
	panic("Not Implemented")
}

func (h *AuthHandler) HandleLogin(w http.ResponseWriter, r *http.Request) {
	panic("Not Implemented")
}

func (h *AuthHandler) HandleLogout(w http.ResponseWriter, r *http.Request) {
	panic("Not Implemented")
}
