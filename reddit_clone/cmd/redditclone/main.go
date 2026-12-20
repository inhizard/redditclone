package main

import (
	"log/slog"
	"net/http"
	"os"
	"redditclone/internal/handler"
	"redditclone/internal/middleware"
	"redditclone/internal/post"
	"redditclone/internal/user"
)

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))

	secret := os.Getenv("JWT_SECRET")
	if secret == "" {
		logger.Error("set JWT_SECRET before starting the server")
	}

	mux := http.NewServeMux()

	staticHandler := http.FileServer(http.Dir("./static"))
	mux.Handle("GET /static/", http.StripPrefix("/static/", staticHandler))

	mux.HandleFunc("GET /favicon.ico", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, "./static/html/favicon.ico")
	})
	mux.HandleFunc("GET /manifest.json", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, "./static/html/manifest.json")
	})
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, "./static/html/index.html")
	})

	users := user.NewRepository()
	posts := post.NewRepository()
	postHandler := handler.NewPostHandler(posts, users)
	mux.HandleFunc("GET /api/posts/", postHandler.List)
	mux.HandleFunc("GET /api/posts", postHandler.List)
	mux.HandleFunc("GET /api/post/{postId}", postHandler.GetByID)
	mux.HandleFunc("GET /api/posts/{category}", postHandler.GetByCategory)
	mux.Handle(
		"POST /api/posts",
		middleware.Auth([]byte(secret))(http.HandlerFunc(postHandler.Add)),
	)
	mux.Handle(
		"POST /api/posts/",
		middleware.Auth([]byte(secret))(http.HandlerFunc(postHandler.Add)),
	)
	mux.HandleFunc("GET /api/user/{username}", postHandler.GetByUsername)
	mux.Handle(
		"POST /api/post/{postId}",
		middleware.Auth([]byte(secret))(http.HandlerFunc(postHandler.AddComment)),
	)
	mux.Handle(
		"DELETE /api/post/{postId}/{commentId}",
		middleware.Auth([]byte(secret))(http.HandlerFunc(postHandler.DeleteComment)),
	)
	mux.Handle(
		"DELETE /api/post/{postId}",
		middleware.Auth([]byte(secret))(http.HandlerFunc(postHandler.Delete)),
	)
	mux.Handle(
		"GET /api/post/{postId}/upvote",
		middleware.Auth([]byte(secret))(http.HandlerFunc(postHandler.Upvote)),
	)
	mux.Handle(
		"GET /api/post/{postId}/downvote",
		middleware.Auth([]byte(secret))(http.HandlerFunc(postHandler.Downvote)),
	)
	mux.Handle(
		"GET /api/post/{postId}/unvote",
		middleware.Auth([]byte(secret))(http.HandlerFunc(postHandler.Unvote)),
	)

	userHandler := handler.NewUserHandler(users, secret)
	mux.HandleFunc("POST /api/register", userHandler.Register)
	mux.HandleFunc("POST /api/login", userHandler.Login)

	loggingMiddleware := middleware.LoggingMiddleware(logger)

	logger.Info("Starting server at port 8080")
	if err := http.ListenAndServe(":8080", loggingMiddleware(mux)); err != nil {
		logger.Error(err.Error())
	}
}
