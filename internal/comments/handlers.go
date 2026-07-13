package comments

import (
	"net/http"
	"strconv"
	"strings"

	"github.com/kahenda/forum/internal/models"
)

type Handler struct {
	repo *Repository
}

func NewHandler(repo *Repository) *Handler {
	return &Handler{repo: repo}
}

// HandleCreateComment processes form submissions for new comments.
func (h *Handler) HandleCreateComment(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
		return
	}

	// 1. Get the authenticated User ID from context (Set by your team's auth middleware)
	// Change "userID" to match whatever key your team uses in auth/middleware.go
	userID, ok := r.Context().Value("userID").(int)
	if !ok || userID <= 0 {
		http.Error(w, "Unauthorized: You must be logged in to comment.", http.StatusUnauthorized)
		return
	}

	// 2. Parse the form fields
	if err := r.ParseForm(); err != nil {
		http.Error(w, "Bad Request: Failed to parse form.", http.StatusBadRequest)
		return
	}

	postIDStr := r.FormValue("post_id")
	content := strings.TrimSpace(r.FormValue("content"))

	// 3. Validate user input
	postID, err := strconv.Atoi(postIDStr)
	if err != nil || postID <= 0 {
		http.Error(w, "Bad Request: Invalid post ID.", http.StatusBadRequest)
		return
	}

	if content == "" {
		http.Error(w, "Bad Request: Comment content cannot be empty.", http.StatusBadRequest)
		return
	}

	// 4. Build the model and save it to the database
	comment := &models.Comment{
		PostID:  int64(postID),
		UserID:  int64(userID),
		Content: content,
	}

	if err := h.repo.Create(comment); err != nil {
		http.Error(w, "Internal Server Error: Failed to save comment.", http.StatusInternalServerError)
		return
	}

	// 5. Redirect back to the single post page to view the new comment
	http.Redirect(w, r, "/post?id="+postIDStr, http.StatusSeeOther)
}