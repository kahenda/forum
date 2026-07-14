package main

import (
	"log"
	"net/http"

	"github.com/kahenda/forum/internal/comments"
	"github.com/kahenda/forum/internal/config"
	"github.com/kahenda/forum/internal/database"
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

	// Static files (CSS/JS) - Person 5 will populate web/static
	fs := http.FileServer(http.Dir("./web/static"))
	mux.Handle("/static/", http.StripPrefix("/static/", fs))

	// --- Posts routes (Person 3) ---
	postRepo := posts.NewPostRepository(db)
	postsHandler := posts.NewHandler(postRepo, db)
	mux.HandleFunc("/", postsHandler.ListPostsHandler)
	mux.HandleFunc("/post/view", postsHandler.ViewPostHandler)
	// TODO: wrap with auth.RequireAuth(db, ...) once Person 2's middleware lands
	mux.HandleFunc("/post/create", postsHandler.CreatePostHandler)

	// --- Comments routes (Person 4) ---
	commentRepo := comments.NewRepository(db)
	commentsHandler := comments.NewHandler(commentRepo)
	// TODO: wrap with auth.RequireAuth(db, ...) once Person 2's middleware lands
	mux.HandleFunc("/comment/create", commentsHandler.HandleCreateComment)

	// --- Reactions routes (Person 4) ---
	reactionRepo := reactions.NewRepository(db)
	reactionsHandler := reactions.NewHandler(reactionRepo)
	// TODO: wrap with auth.RequireAuth(db, ...) once Person 2's middleware lands
	mux.HandleFunc("/react", reactionsHandler.HandleToggleReaction)

	// --- Auth routes (Person 2) --- not yet available, add once pushed
	// --- Filters routes (Person 5) --- not yet available, add once pushed

	log.Printf("forum server starting on :%s", cfg.Port)
	if err := http.ListenAndServe(":"+cfg.Port, mux); err != nil {
		log.Fatalf("server failed: %v", err)
	}
}
