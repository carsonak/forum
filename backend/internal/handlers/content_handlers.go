package handlers

import (
	"encoding/json"
	"net/http"
	"strconv"

	"forum/backend/internal/models"
 	"forum/backend/internal/middleware"
	"forum/backend/internal/services"
)

type ContentHandler struct {
	PostService     PostServicer
	CommentService  CommentServicer
	ReactionService ReactionServicer
}

// --- Posts ---

func (h *ContentHandler) HandleGetPosts(w http.ResponseWriter, r *http.Request) error {
	posts, err := h.PostService.GetAllPosts()
	if err != nil {
		return err
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	return json.NewEncoder(w).Encode(posts)
}

func (h *ContentHandler) HandleCreatePost(w http.ResponseWriter, r *http.Request) error {
	userID, ok := middleware.GetUserID(r.Context())
	if !ok || userID <= 0 {
		return services.NewValidationError("invalid user ID in context")
	}

	var req struct {
		Title       string `json:"title"`
		Content     string `json:"content"`
		ImagePath   string `json:"image_path"`
		CategoryIDs []int  `json:"category_ids"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		return services.NewValidationError("invalid request body")
	}

	post, err := h.PostService.CreatePost(&models.Post{
		UserID:      userID,
		Title:       req.Title,
		Content:     req.Content,
		ImagePath:   req.ImagePath,
		CategoryIDs: req.CategoryIDs,
	})
	if err != nil {
		return err
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	return json.NewEncoder(w).Encode(post)
}

func (h *ContentHandler) HandleGetPost(w http.ResponseWriter, r *http.Request) error {
	postIDStr := r.URL.Query().Get("post_id")
	if postIDStr == "" {
		return services.NewValidationError("post_id is required")
	}

	postID, err := strconv.Atoi(postIDStr)
	if err != nil || postID <= 0 {
		return services.NewValidationError("invalid post_id")
	}

	post, err := h.PostService.GetPostByID(postID)
	if err != nil {
		return err
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	return json.NewEncoder(w).Encode(post)
}

func (h *ContentHandler) HandleUpdatePost(w http.ResponseWriter, r *http.Request) error {
	userID, ok := middleware.GetUserID(r.Context())
	if !ok || userID <= 0 {
		return services.NewValidationError("invalid user ID in context")
	}

	postIDStr := r.URL.Query().Get("post_id")
	if postIDStr == "" {
		return services.NewValidationError("post_id is required")
	}

	postID, err := strconv.Atoi(postIDStr)
	if err != nil || postID <= 0 {
		return services.NewValidationError("invalid post_id")
	}

	var req struct {
		Title       string `json:"title"`
		Content     string `json:"content"`
		ImagePath   string `json:"image_path"`
		CategoryIDs []int  `json:"category_ids"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		return services.NewValidationError("invalid request body")
	}

	post, err := h.PostService.UpdatePost(&models.Post{
		ID:          postID,
		UserID:      userID,
		Title:       req.Title,
		Content:     req.Content,
		ImagePath:   req.ImagePath,
		CategoryIDs: req.CategoryIDs,
	})
	if err != nil {
		return err
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	return json.NewEncoder(w).Encode(post)
}

func (h *ContentHandler) HandleDeletePost(w http.ResponseWriter, r *http.Request) error {
	userID, ok := middleware.GetUserID(r.Context())
	if !ok || userID <= 0 {
		return services.NewValidationError("invalid user ID in context")
	}

	postIDStr := r.URL.Query().Get("post_id")
	if postIDStr == "" {
		return services.NewValidationError("post_id is required")
	}

	postID, err := strconv.Atoi(postIDStr)
	if err != nil || postID <= 0 {
		return services.NewValidationError("invalid post_id")
	}

	if err := h.PostService.DeletePost(postID, userID); err != nil {
		return err
	}

	w.WriteHeader(http.StatusNoContent)
	return nil
}

// --- Comments ---

func (h *ContentHandler) HandleGetPostComments(w http.ResponseWriter, r *http.Request) error {
	postIDStr := r.URL.Query().Get("post_id")
	if postIDStr == "" {
		return services.NewValidationError("post_id is required")
	}

	postID, err := strconv.Atoi(postIDStr)
	if err != nil || postID <= 0 {
		return services.NewValidationError("invalid post_id")
	}

	comments, err := h.CommentService.GetCommentsByPostID(postID)
	if err != nil {
		return err
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	return json.NewEncoder(w).Encode(comments)
}

func (h *ContentHandler) HandleCreateComment(w http.ResponseWriter, r *http.Request) error {
	userID, ok := middleware.GetUserID(r.Context())
	if !ok || userID <= 0 {
		return services.NewValidationError("invalid user ID in context")
	}

	postIDStr := r.URL.Query().Get("post_id")
	if postIDStr == "" {
		return services.NewValidationError("post_id is required")
	}

	postID, err := strconv.Atoi(postIDStr)
	if err != nil || postID <= 0 {
		return services.NewValidationError("invalid post_id")
	}

	var req struct {
		Content string `json:"content"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		return services.NewValidationError("invalid request body")
	}

	comment, err := h.CommentService.CreateComment(&models.Comment{
		PostID:  postID,
		UserID:  userID,
		Content: req.Content,
	})
	if err != nil {
		return err
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	return json.NewEncoder(w).Encode(comment)
}

func (h *ContentHandler) HandleUpdateComment(w http.ResponseWriter, r *http.Request) error {
	userID, ok := middleware.GetUserID(r.Context())
	if !ok || userID <= 0 {
		return services.NewValidationError("invalid user ID in context")
	}

	commentIDStr := r.URL.Query().Get("comment_id")
	if commentIDStr == "" {
		return services.NewValidationError("comment_id is required")
	}

	commentID, err := strconv.Atoi(commentIDStr)
	if err != nil || commentID <= 0 {
		return services.NewValidationError("invalid comment_id")
	}

	var req struct {
		Content string `json:"content"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		return services.NewValidationError("invalid request body")
	}

	comment, err := h.CommentService.UpdateComment(&models.Comment{
		ID:      commentID,
		UserID:  userID,
		Content: req.Content,
	})
	if err != nil {
		return err
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	return json.NewEncoder(w).Encode(comment)
}

func (h *ContentHandler) HandleDeleteComment(w http.ResponseWriter, r *http.Request) error {
	userID, ok := middleware.GetUserID(r.Context())
	if !ok || userID <= 0 {
		return services.NewValidationError("invalid user ID in context")
	}

	commentIDStr := r.URL.Query().Get("comment_id")
	if commentIDStr == "" {
		return services.NewValidationError("comment_id is required")
	}

	commentID, err := strconv.Atoi(commentIDStr)
	if err != nil || commentID <= 0 {
		return services.NewValidationError("invalid comment_id")
	}

	if err := h.CommentService.DeleteComment(commentID, userID); err != nil {
		return err
	}

	w.WriteHeader(http.StatusNoContent)
	return nil
}

// --- Reactions ---

func (h *ContentHandler) HandleReactToPost(w http.ResponseWriter, r *http.Request) error {
	userID, ok := middleware.GetUserID(r.Context())
	if !ok || userID <= 0 {
		return services.NewValidationError("invalid user ID in context")
	}

	postIDStr := r.URL.Query().Get("post_id")
	if postIDStr == "" {
		return services.NewValidationError("post_id is required")
	}

	postID, err := strconv.Atoi(postIDStr)
	if err != nil || postID <= 0 {
		return services.NewValidationError("invalid post_id")
	}

	var req struct {
		ReactionType string `json:"reaction_type"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		return services.NewValidationError("invalid request body")
	}

	post, err := h.ReactionService.ReactToPost(userID, postID, req.ReactionType)
	if err != nil {
		return err
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	return json.NewEncoder(w).Encode(post)
}

func (h *ContentHandler) HandleRemovePostReaction(w http.ResponseWriter, r *http.Request) error {
	userID, ok := middleware.GetUserID(r.Context())
	if !ok || userID <= 0 {
		return services.NewValidationError("invalid user ID in context")
	}

	postIDStr := r.URL.Query().Get("post_id")
	if postIDStr == "" {
		return services.NewValidationError("post_id is required")
	}

	postID, err := strconv.Atoi(postIDStr)
	if err != nil || postID <= 0 {
		return services.NewValidationError("invalid post_id")
	}

	post, err := h.ReactionService.RemovePostReaction(userID, postID)
	if err != nil {
		return err
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	return json.NewEncoder(w).Encode(post)
}

func (h *ContentHandler) HandleReactToComment(w http.ResponseWriter, r *http.Request) error {
	userID, ok := middleware.GetUserID(r.Context())
	if !ok || userID <= 0 {
		return services.NewValidationError("invalid user ID in context")
	}

	postIDStr := r.URL.Query().Get("post_id")
	if postIDStr == "" {
		return services.NewValidationError("post_id is required")
	}

	postID, err := strconv.Atoi(postIDStr)
	if err != nil || postID <= 0 {
		return services.NewValidationError("invalid post_id")
	}

	commentIDStr := r.URL.Query().Get("comment_id")
	if commentIDStr == "" {
		return services.NewValidationError("comment_id is required")
	}

	commentID, err := strconv.Atoi(commentIDStr)
	if err != nil || commentID <= 0 {
		return services.NewValidationError("invalid comment_id")
	}

	var req struct {
		ReactionType string `json:"reaction_type"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		return services.NewValidationError("invalid request body")
	}

	comment, err := h.ReactionService.ReactToComment(userID, postID, commentID, req.ReactionType)
	if err != nil {
		return err
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	return json.NewEncoder(w).Encode(comment)
}

func (h *ContentHandler) HandleRemoveCommentReaction(w http.ResponseWriter, r *http.Request) error {
	userID, ok := middleware.GetUserID(r.Context())
	if !ok || userID <= 0 {
		return services.NewValidationError("invalid user ID in context")
	}

	commentIDStr := r.URL.Query().Get("comment_id")
	if commentIDStr == "" {
		return services.NewValidationError("comment_id is required")
	}

	commentID, err := strconv.Atoi(commentIDStr)
	if err != nil || commentID <= 0 {
		return services.NewValidationError("invalid comment_id")
	}

	comment, err := h.ReactionService.RemoveCommentReaction(userID, commentID)
	if err != nil {
		return err
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	return json.NewEncoder(w).Encode(comment)
}
