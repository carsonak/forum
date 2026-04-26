package handlers

import "net/http"

// CategoryHandler handles category endpoints.
type CategoryHandler struct {
	PostService PostServicer
}

func (h *CategoryHandler) HandleGetCategories(w http.ResponseWriter, r *http.Request) {
	panic("Not Implemented")
}

func (h *CategoryHandler) HandleGetCategoryPosts(w http.ResponseWriter, r *http.Request) {
	panic("Not Implemented")
}
