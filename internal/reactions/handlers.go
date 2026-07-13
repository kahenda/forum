package reactions

import (
	"net/http"
	"strconv"

	"github.com/kahenda/forum/internal/models"
)

type Handler struct {
	repo *Repository
}

func NewHandler(repo *Repository) *Handler {
	return &Handler{repo: repo}
}

// HandleToggleReaction handles processing vote button clicks for posts and comments.
func (h *Handler) HandleToggleReaction(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
		return
	}

	// 1. Ensure user is authenticated
	userID, ok := r.Context().Value("userID").(int)
	if !ok || userID <= 0 {
		http.Error(w, "Unauthorized: You must be logged in to react.", http.StatusUnauthorized)
		return
	}

	// 2. Parse form values
	if err := r.ParseForm(); err != nil {
		http.Error(w, "Bad Request", http.StatusBadRequest)
		return
	}

	targetType := r.FormValue("target_type") // Expects "post" or "comment"
	targetIDStr := r.FormValue("target_id")
	reactionTypeStr := r.FormValue("type") // Expects "1" (Like) or "-1" (Dislike)

	// 3. Validation
	if targetType != "post" && targetType != "comment" {
		http.Error(w, "Bad Request: Invalid target type.", http.StatusBadRequest)
		return
	}

	targetID, err := strconv.Atoi(targetIDStr)
	if err != nil || targetID <= 0 {
		http.Error(w, "Bad Request: Invalid target ID.", http.StatusBadRequest)
		return
	}

	reactionValue, err := strconv.Atoi(reactionTypeStr)
	if err != nil || (reactionValue != 1 && reactionValue != -1) {
		http.Error(w, "Bad Request: Invalid reaction type.", http.StatusBadRequest)
		return
	}

	// 4. Fire the upsert transaction logic
	err = h.repo.ToggleReaction(userID, targetType, targetID, models.ReactionType(reactionValue))
	if err != nil {
		http.Error(w, "Internal Server Error: Failed to register reaction.", http.StatusInternalServerError)
		return
	}

	// 5. Send user right back to the page they came from (index, profile, or single post view)
	referer := r.Referer()
	if referer == "" {
		referer = "/" // Safe fallback to homepage if referer header is stripped
	}
	http.Redirect(w, r, referer, http.StatusSeeOther)
}