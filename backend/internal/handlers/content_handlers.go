package handlers

import (
	"encoding/json"
	"net/http"

	"forum/backend/internal/services"

)

// ContentHandler handles post, comment, and reaction endpoints.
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
    userID, ok := r.Context().Value("userID").(int)
    if !ok || userID <= 0 {
        return services.NewValidationError("invalid user ID in context")
    }

    var req struct {
        Title   string `json:"title"`
        Content string `json:"content"`
    }

    if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
        return services.NewValidationError("invalid request body")
    }

    post, err := h.PostService.CreatePost(userID, req.Title, req.Content)
    if err != nil {
        return err
    }

    w.Header().Set("Content-Type", "application/json")
    w.WriteHeader(http.StatusCreated)
    return json.NewEncoder(w).Encode(post)
}

func (h *ContentHandler) HandleGetPost(w http.ResponseWriter, r *http.Request) error {
	panic("Not Implemented")
}

func (h *ContentHandler) HandleUpdatePost(w http.ResponseWriter, r *http.Request) error {
	panic("Not Implemented")
}

func (h *ContentHandler) HandleDeletePost(w http.ResponseWriter, r *http.Request) error {
	panic("Not Implemented")
}

// --- Comments ---

func (h *ContentHandler) HandleGetPostComments(w http.ResponseWriter, r *http.Request) error {
	panic("Not Implemented")
}

func (h *ContentHandler) HandleCreateComment(w http.ResponseWriter, r *http.Request) error {
	panic("Not Implemented")
}

func (h *ContentHandler) HandleUpdateComment(w http.ResponseWriter, r *http.Request) error {
	panic("Not Implemented")
}

func (h *ContentHandler) HandleDeleteComment(w http.ResponseWriter, r *http.Request) error {
	panic("Not Implemented")
}

// --- Reactions ---

func (h *ContentHandler) HandleReactToPost(w http.ResponseWriter, r *http.Request) error {
	panic("Not Implemented")
}

func (h *ContentHandler) HandleRemovePostReaction(w http.ResponseWriter, r *http.Request) error {
	panic("Not Implemented")
}

func (h *ContentHandler) HandleReactToComment(w http.ResponseWriter, r *http.Request) error {
	panic("Not Implemented")
}

func (h *ContentHandler) HandleRemoveCommentReaction(w http.ResponseWriter, r *http.Request) error {
	panic("Not Implemented")
}
