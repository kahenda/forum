package main

import (
	"log"
	"net/http"

	"github.com/kahenda/forum/internal/auth"
	"github.com/kahenda/forum/internal/comments"
	"github.com/kahenda/forum/internal/config"
	"github.com/kahenda/forum/internal/database"
	"github.com/kahenda/forum/internal/filters"
	"github.com/kahenda/forum/internal/posts"
	"github.com/kahenda/forum/internal/reactions"
)

func main() {
	cfg := config.Load()

	db, err := database.Connect(cfg.DBPath)
	if err != nil {
		log.Fatalf("failed to connect to database: %v", err)
	}
	defer db.Close()

	if err := database.Migrate(db); err != nil {
		log.Fatalf("failed to run migrations: %v", err)
	}

	mux := http.NewServeMux()

	// Static files (CSS/JS)
	fs := http.FileServer(http.Dir("./web/static"))
	mux.Handle("/static/", http.StripPrefix("/static/", fs))

	// --- Auth routes (Person 2) ---
	mux.HandleFunc("/register", auth.Register(db))
	mux.HandleFunc("/login", auth.Login(db))
	mux.HandleFunc("/logout", auth.Logout(db))

	// --- Posts routes (Person 3) ---
	postRepo := posts.NewPostRepository(db)
	postsHandler := posts.NewHandler(postRepo, db)
	// Wrapped in OptionalAuth so IsAuth is correctly set for logged-in users
	// on pages anyone (registered or not) can view.
	mux.Handle("/", auth.OptionalAuth(db, http.HandlerFunc(postsHandler.ListPostsHandler)))
	mux.Handle("/post/view", auth.OptionalAuth(db, http.HandlerFunc(postsHandler.ViewPostHandler)))
	mux.Handle("/post/create", auth.RequireAuth(db, http.HandlerFunc(postsHandler.CreatePostHandler)))

	// --- Comments routes (Person 4) ---
	commentRepo := comments.NewRepository(db)
	commentsHandler := comments.NewHandler(commentRepo)
	mux.Handle("/comment/create", auth.RequireAuth(db, http.HandlerFunc(commentsHandler.HandleCreateComment)))

	// --- Reactions routes (Person 4) ---
	reactionRepo := reactions.NewRepository(db)
	reactionsHandler := reactions.NewHandler(reactionRepo)
	mux.Handle("/react", auth.RequireAuth(db, http.HandlerFunc(reactionsHandler.HandleToggleReaction)))

	// --- Filters routes (Person 5) ---
	filtersHandler := filters.NewHandler(postRepo, db)
	mux.Handle("/filters", auth.OptionalAuth(db, http.HandlerFunc(filtersHandler.HandleFilters)))

	log.Printf("forum server starting on :%s", cfg.Port)
	if err := http.ListenAndServe(":"+cfg.Port, mux); err != nil {
		log.Fatalf("server failed: %v", err)
	}
}
