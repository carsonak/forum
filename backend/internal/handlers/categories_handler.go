package handlers

import (
	"encoding/json"
	"net/http"
	"strconv"

	"forum/backend/internal/services"
)

// CategoryHandler handles category endpoints.
type CategoryHandler struct {
	PostService PostServicer
}

func (h *CategoryHandler) HandleGetCategories(w http.ResponseWriter, r *http.Request) error {
	categories, err := h.PostService.GetAllCategories()
	if err != nil {
		return err
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	return json.NewEncoder(w).Encode(categories)
}

func (h *CategoryHandler) HandleGetCategoryPosts(w http.ResponseWriter, r *http.Request) error {
	categoryIDStr := r.URL.Query().Get("category_id")
	if categoryIDStr == "" {
		return services.NewValidationError("category_id is required")
	}

	categoryID, err := strconv.Atoi(categoryIDStr)
	if err != nil || categoryID <= 0 {
		return services.NewValidationError("invalid category_id")
	}

	posts, err := h.PostService.GetPostsByCategoryID(categoryID)
	if err != nil {
		return err
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	return json.NewEncoder(w).Encode(posts)
}
