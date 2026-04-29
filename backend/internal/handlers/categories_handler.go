package handlers

import (
	"net/http"
	"strconv"

	"forum/backend/internal/dto"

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
	writeSuccess(w, http.StatusOK, "categories retrieved successfully", dto.ToCategories(categories))
	return nil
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

	posts, err := h.PostService.GetPostsByCategory(categoryID)
	if err != nil {
		return err
	}

	writeSuccess(w, http.StatusOK, "posts by category retrieved successfully", dto.ToPosts(posts))
	return nil
}
