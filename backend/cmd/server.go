package main

import (
	"log"
	"net/http"
	"time"

	"forum/backend/internal/database"
	"forum/backend/internal/handlers"
	"forum/backend/internal/middleware"
	"forum/backend/internal/services"
)

type Server struct {
	mux  *http.ServeMux
	addr string
}

func NewServer(db *database.SQLiteStore) *Server {
	// Services
	userService := &services.UserService{Db: db}
	sessionService := &services.SessionService{Db: db, SessionDuration: 24 * time.Hour}
	postService := &services.PostService{Db: db}
	commentService := &services.CommentService{Db: db}
	reactionService := &services.ReactionService{Db: db}

	// Auth middleware
	auth := middleware.AuthMiddlewareFactory(sessionService)

	// Handlers
	authHandler := &handlers.AuthHandler{
		UserService:    userService,
		SessionService: sessionService,
	}
	userHandler := &handlers.UserHandler{
		UserService: userService,
	}
	contentHandler := &handlers.ContentHandler{
		PostService:     postService,
		CommentService:  commentService,
		ReactionService: reactionService,
	}
	categoryHandler := &handlers.CategoryHandler{
		PostService: postService,
	}

	mux := http.NewServeMux()

	// Static file serving for user-uploaded images (outside /api)
	mux.Handle("/uploads/", http.StripPrefix("/uploads/", http.FileServer(http.Dir("./uploads"))))

	// Auth
	mux.HandleFunc("POST /api/auth/signup", authHandler.HandleSignUp)
	mux.HandleFunc("POST /api/auth/login", authHandler.HandleLogin)
	mux.HandleFunc("POST /api/auth/logout", auth(authHandler.HandleLogout))

	// Categories
	mux.HandleFunc("GET /api/categories", categoryHandler.HandleGetCategories)
	mux.HandleFunc("GET /api/categories/{id}", categoryHandler.HandleGetCategoryPosts)

	// Users – specific paths before wildcard
	mux.HandleFunc("GET /api/users", userHandler.HandleGetUsers)
	mux.HandleFunc("GET /api/users/me", auth(userHandler.HandleGetMe))
	mux.HandleFunc("PATCH /api/users/me", auth(userHandler.HandleUpdateMe))
	mux.HandleFunc("DELETE /api/users/me", auth(userHandler.HandleDeleteMe))
	mux.HandleFunc("GET /api/users/me/posts", auth(userHandler.HandleGetMePosts))
	mux.HandleFunc("GET /api/users/me/comments", auth(userHandler.HandleGetMeComments))
	mux.HandleFunc("GET /api/users/me/likes", auth(userHandler.HandleGetMeLikes))
	mux.HandleFunc("GET /api/users/{id}", userHandler.HandleGetUser)

	// Posts
	mux.HandleFunc("GET /api/posts", contentHandler.HandleGetPosts)
	mux.HandleFunc("POST /api/posts", auth(contentHandler.HandleCreatePost))
	mux.HandleFunc("GET /api/posts/{id}", contentHandler.HandleGetPost)
	mux.HandleFunc("PATCH /api/posts/{id}", auth(contentHandler.HandleUpdatePost))
	mux.HandleFunc("DELETE /api/posts/{id}", auth(contentHandler.HandleDeletePost))

	// Post reactions
	mux.HandleFunc("PUT /api/posts/{id}/reaction", auth(contentHandler.HandleReactToPost))
	mux.HandleFunc("DELETE /api/posts/{id}/reaction", auth(contentHandler.HandleRemovePostReaction))

	// Comments
	mux.HandleFunc("GET /api/posts/{id}/comments", contentHandler.HandleGetPostComments)
	mux.HandleFunc("POST /api/posts/{id}/comments", auth(contentHandler.HandleCreateComment))
	mux.HandleFunc("PATCH /api/comments/{comment_id}", auth(contentHandler.HandleUpdateComment))
	mux.HandleFunc("DELETE /api/comments/{comment_id}", auth(contentHandler.HandleDeleteComment))

	// Comment reactions
	mux.HandleFunc("PUT /api/comments/{comment_id}/reaction", auth(contentHandler.HandleReactToComment))
	mux.HandleFunc("DELETE /api/comments/{comment_id}/reaction", auth(contentHandler.HandleRemoveCommentReaction))

	return &Server{mux: mux, addr: ":8080"}
}

func (s *Server) ListenAndServe() error {
	log.Printf("Server listening on %s", s.addr)
	return http.ListenAndServe(s.addr, s.mux)
}

func main() {
	db, err := database.NewSQLiteStore("sqlite3", "./forum.db", "./internal/database/schema.sql")
	if err != nil {
		log.Fatalf("Failed to initialize database: %v", err)
	}

	log.Fatal(NewServer(db).ListenAndServe())
}
