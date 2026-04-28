package handlers

import "net/http"

// ContentHandler handles post, comment, and reaction endpoints.
type ContentHandler struct {
	PostService     PostServicer
	CommentService  CommentServicer
	ReactionService ReactionServicer
}

// --- Posts ---

func (h *ContentHandler) HandleGetPosts(w http.ResponseWriter, r *http.Request) error {
	panic("Not Implemented")
}

func (h *ContentHandler) HandleCreatePost(w http.ResponseWriter, r *http.Request) error {
	panic("Not Implemented")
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
