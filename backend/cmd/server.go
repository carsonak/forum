package main

import (
	"log"
	"net/http"
	"strings"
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
	mux.HandleFunc("/api/auth/signup", methodHandler(http.MethodPost, handlers.ErrorHandlerAdapter(authHandler.HandleSignUp)))
	mux.HandleFunc("/api/auth/login", methodHandler(http.MethodPost, handlers.ErrorHandlerAdapter(authHandler.HandleLogin)))
	mux.HandleFunc("/api/auth/logout", methodHandler(http.MethodPost, auth(handlers.ErrorHandlerAdapter(authHandler.HandleLogout))))

	// Categories
	mux.HandleFunc("/api/categories", methodHandler(http.MethodGet, handlers.ErrorHandlerAdapter(categoryHandler.HandleGetCategories)))
	mux.HandleFunc("/api/categories/", categoriesRouteHandler(categoryHandler))

	// Users – specific paths before wildcard
	mux.HandleFunc("/api/users", methodHandler(http.MethodGet, handlers.ErrorHandlerAdapter(userHandler.HandleGetUsers)))
	mux.HandleFunc("/api/users/me", usersMeRouteHandler(auth, userHandler))
	mux.HandleFunc("/api/users/me/posts", methodHandler(http.MethodGet, auth(handlers.ErrorHandlerAdapter(userHandler.HandleGetMePosts))))
	mux.HandleFunc("/api/users/me/comments", methodHandler(http.MethodGet, auth(handlers.ErrorHandlerAdapter(userHandler.HandleGetMeComments))))
	mux.HandleFunc("/api/users/me/likes", methodHandler(http.MethodGet, auth(handlers.ErrorHandlerAdapter(userHandler.HandleGetMeLikes))))
	mux.HandleFunc("/api/users/", methodHandler(http.MethodGet, handlers.ErrorHandlerAdapter(userHandler.HandleGetUser)))

	// Posts
	mux.HandleFunc("/api/posts", postsRootRouteHandler(auth, contentHandler))
	mux.HandleFunc("/api/posts/", postsDynamicRouteHandler(auth, contentHandler))

	// Comments
	mux.HandleFunc("/api/comments/", commentsDynamicRouteHandler(auth, contentHandler))

	return &Server{mux: mux, addr: ":8080"}
}

func methodHandler(method string, next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != method {
			http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
			return
		}
		next(w, r)
	}
}

func usersMeRouteHandler(auth middleware.MiddlewareDecorator, userHandler *handlers.UserHandler) http.HandlerFunc {
	get := auth(handlers.ErrorHandlerAdapter(userHandler.HandleGetMe))
	patch := auth(handlers.ErrorHandlerAdapter(userHandler.HandleUpdateMe))
	deleteHandler := auth(handlers.ErrorHandlerAdapter(userHandler.HandleDeleteMe))

	return func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			get(w, r)
		case http.MethodPatch:
			patch(w, r)
		case http.MethodDelete:
			deleteHandler(w, r)
		default:
			http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
		}
	}
}

func categoriesRouteHandler(categoryHandler *handlers.CategoryHandler) http.HandlerFunc {
	get := handlers.ErrorHandlerAdapter(categoryHandler.HandleGetCategoryPosts)

	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
			return
		}
		get(w, r)
	}
}

func postsRootRouteHandler(auth middleware.MiddlewareDecorator, contentHandler *handlers.ContentHandler) http.HandlerFunc {
	get := handlers.ErrorHandlerAdapter(contentHandler.HandleGetPosts)
	post := auth(handlers.ErrorHandlerAdapter(contentHandler.HandleCreatePost))

	return func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			get(w, r)
		case http.MethodPost:
			post(w, r)
		default:
			http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
		}
	}
}

func postsDynamicRouteHandler(auth middleware.MiddlewareDecorator, contentHandler *handlers.ContentHandler) http.HandlerFunc {
	getPost := handlers.ErrorHandlerAdapter(contentHandler.HandleGetPost)
	updatePost := auth(handlers.ErrorHandlerAdapter(contentHandler.HandleUpdatePost))
	deletePost := auth(handlers.ErrorHandlerAdapter(contentHandler.HandleDeletePost))
	getComments := handlers.ErrorHandlerAdapter(contentHandler.HandleGetPostComments)
	createComment := auth(handlers.ErrorHandlerAdapter(contentHandler.HandleCreateComment))
	reactPost := auth(handlers.ErrorHandlerAdapter(contentHandler.HandleReactToPost))
	removeReaction := auth(handlers.ErrorHandlerAdapter(contentHandler.HandleRemovePostReaction))

	return func(w http.ResponseWriter, r *http.Request) {
		path := strings.TrimPrefix(r.URL.Path, "/api/posts/")
		if strings.HasSuffix(path, "/comments") {
			switch r.Method {
			case http.MethodGet:
				getComments(w, r)
				return
			case http.MethodPost:
				createComment(w, r)
				return
			}
		} else if strings.HasSuffix(path, "/reaction") {
			switch r.Method {
			case http.MethodPut:
				reactPost(w, r)
				return
			case http.MethodDelete:
				removeReaction(w, r)
				return
			}
		} else {
			switch r.Method {
			case http.MethodGet:
				getPost(w, r)
				return
			case http.MethodPatch:
				updatePost(w, r)
				return
			case http.MethodDelete:
				deletePost(w, r)
				return
			}
		}

		http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
	}
}

func commentsDynamicRouteHandler(auth middleware.MiddlewareDecorator, contentHandler *handlers.ContentHandler) http.HandlerFunc {
	updateComment := auth(handlers.ErrorHandlerAdapter(contentHandler.HandleUpdateComment))
	deleteComment := auth(handlers.ErrorHandlerAdapter(contentHandler.HandleDeleteComment))
	reactComment := auth(handlers.ErrorHandlerAdapter(contentHandler.HandleReactToComment))
	removeReaction := auth(handlers.ErrorHandlerAdapter(contentHandler.HandleRemoveCommentReaction))

	return func(w http.ResponseWriter, r *http.Request) {
		path := strings.TrimPrefix(r.URL.Path, "/api/comments/")
		if strings.HasSuffix(path, "/reaction") {
			switch r.Method {
			case http.MethodPut:
				reactComment(w, r)
				return
			case http.MethodDelete:
				removeReaction(w, r)
				return
			}
		} else {
			switch r.Method {
			case http.MethodPatch:
				updateComment(w, r)
				return
			case http.MethodDelete:
				deleteComment(w, r)
				return
			}
		}

		http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
	}
}

func (s *Server) ListenAndServe() error {
	log.Printf("Server listening on %s", s.addr)
	return http.ListenAndServe(s.addr, middleware.RequestLoggerMiddleware(s.mux))
}

func main() {
	db, err := database.NewSQLiteStore("sqlite3", "./forum.db", "./internal/database/schema.sql")
	if err != nil {
		log.Fatalf("Failed to initialize database: %v", err)
	}

	log.Fatal(NewServer(db).ListenAndServe())
}
