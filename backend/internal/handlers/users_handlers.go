package handlers

import "net/http"

// UserHandler handles user profile endpoints.
type UserHandler struct {
	UserService UserServicer
}

func (h *UserHandler) HandleGetUsers(w http.ResponseWriter, r *http.Request) error {
	panic("Not Implemented")
}

func (h *UserHandler) HandleGetUser(w http.ResponseWriter, r *http.Request) error {
	panic("Not Implemented")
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
