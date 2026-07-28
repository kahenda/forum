package comments

import (
	"net/http"
	"strconv"
	"strings"

	"github.com/kahenda/forum/internal/auth"
	"github.com/kahenda/forum/internal/httputil"
	"github.com/kahenda/forum/internal/models"
)

type Handler struct {
	repo *Repository
}

func NewHandler(repo *Repository) *Handler {
	return &Handler{
		repo: repo,
	}
}

// HandleCreateComment creates a new comment.
// Authentication is already enforced by auth.RequireAuth.
func (h *Handler) HandleCreateComment(w http.ResponseWriter, r *http.Request) {

	if r.Method != http.MethodPost {
		httputil.MethodNotAllowed(w, "method not allowed")
		return
	}

	userID, ok := auth.CurrentUserID(r)
	if !ok {
		httputil.Unauthorized(w, "please log in")
		return
	}

	if err := r.ParseForm(); err != nil {
		httputil.BadRequest(w, "invalid form submission")
		return
	}

	postIDStr := r.FormValue("post_id")
	content := strings.TrimSpace(r.FormValue("content"))

	postID, err := strconv.Atoi(postIDStr)
	if err != nil || postID <= 0 {
		httputil.BadRequest(w, "invalid post ID")
		return
	}

	if content == "" {
		httputil.BadRequest(w, "comment cannot be empty")
		return
	}

	if len(content) > 5000 {
		httputil.BadRequest(w, "comment is too long")
		return
	}

	comment := &models.Comment{
		PostID:  int64(postID),
		UserID:  userID,
		Content: content,
	}

	if err := h.repo.Create(comment); err != nil {
		httputil.InternalError(w, "failed to save comment")
		return
	}

	http.Redirect(
		w,
		r,
		"/post/view?id="+strconv.Itoa(postID),
		http.StatusSeeOther,
	)
}
