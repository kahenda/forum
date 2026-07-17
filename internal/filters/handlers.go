package filters

import (
	"net/http"
	"strconv"
  "database/sql"

	"github.com/kahenda/forum/internal/auth"
	"github.com/kahenda/forum/internal/httputil"
	"github.com/kahenda/forum/internal/models"
	"github.com/kahenda/forum/internal/posts"
)

type Handler struct {
	postRepo *posts.PostRepository
	db       *sql.DB
}

func NewHandler(postRepo *posts.PostRepository, db *sql.DB) *Handler {
	return &Handler{postRepo: postRepo, db: db}
}

// HandleFilters supports:
// GET /filters?mode=all
// GET /filters?mode=my-posts   (registered users only)
// GET /filters?mode=liked      (registered users only)
// GET /filters?mode=category&category_id=123
func (h *Handler) HandleFilters(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		httputil.MethodNotAllowed(w, "method not allowed")
		return
	}

	mode := r.URL.Query().Get("mode")
	if mode == "" {
		mode = "all"
	}

	userID, isAuth := auth.CurrentUserID(r)

	var postList []models.Post
	var err error

	switch mode {
	case "all":
		postList, err = h.postRepo.GetPosts()

	case "my-posts":
		if !isAuth {
			httputil.Unauthorized(w, "login required to view your posts")
			return
		}
		postList, err = h.postRepo.GetPostsByAuthor(int(userID))

	case "liked":
		if !isAuth {
			httputil.Unauthorized(w, "login required to view liked posts")
			return
		}
		postList, err = h.postRepo.GetPostsLikedByUser(int(userID))

	case "category":
		catIDStr := r.URL.Query().Get("category_id")
		catID, convErr := strconv.Atoi(catIDStr)
		if convErr != nil || catID <= 0 {
			httputil.BadRequest(w, "invalid or missing category_id")
			return
		}
		postList, err = h.postRepo.GetPostsByCategory(catID)

	default:
		httputil.BadRequest(w, "invalid filter mode")
		return
	}

	if err != nil {
		httputil.InternalError(w, "failed to load posts: "+err.Error())
		return
	}

	categories, err := posts.GetCategories(h.db)
	if err != nil {
		categories = []models.Category{}
	}

	data := map[string]interface{}{
		"Posts":      postList,
		"Categories": categories,
		"ActiveMode": mode,
		"IsAuth":     isAuth,
	}

	httputil.RenderTemplate(w, "index.html", data)
}