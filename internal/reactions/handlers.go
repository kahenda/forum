package reactions

import (
	"net/http"
	"strconv"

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

// HandleToggleReaction toggles a like/dislike on a post or comment.
// Authentication is already enforced by auth.RequireAuth.
func (h *Handler) HandleToggleReaction(w http.ResponseWriter, r *http.Request) {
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

	targetType := r.FormValue("target_type")
	targetIDStr := r.FormValue("target_id")
	valueStr := r.FormValue("value")

	// Validate target type.
	switch targetType {
	case "post", "comment":
		// valid
	default:
		httputil.BadRequest(w, "invalid target type")
		return
	}

	targetID, err := strconv.Atoi(targetIDStr)
	if err != nil || targetID <= 0 {
		httputil.BadRequest(w, "invalid target ID")
		return
	}

	value, err := strconv.Atoi(valueStr)
	if err != nil {
		httputil.BadRequest(w, "invalid reaction value")
		return
	}

	if value != 1 && value != -1 {
		httputil.BadRequest(w, "reaction must be 1 or -1")
		return
	}

	if err := h.repo.ToggleReaction(
		int(userID),
		targetType,
		targetID,
		models.ReactionType(value),
	); err != nil {
		httputil.InternalError(w, "failed to update reaction")
		return
	}

	// Return the user to the page they came from.
	redirect := r.Referer()
	if redirect == "" {
		if targetType == "post" {
			redirect = "/post/view?id=" + strconv.Itoa(targetID)
		} else {
			redirect = "/"
		}
	}

	http.Redirect(w, r, redirect, http.StatusSeeOther)
}
