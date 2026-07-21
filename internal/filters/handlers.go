package filters

import (
    "database/sql"
    "net/http"
    "strconv"
    "strings"

    "github.com/kahenda/forum/internal/auth"
    "github.com/kahenda/forum/internal/httputil"
    "github.com/kahenda/forum/internal/models"
    "github.com/kahenda/forum/internal/posts"
)

type Handler struct {
    repo *posts.PostRepository
    db   *sql.DB
}

func NewHandler(repo *posts.PostRepository, db *sql.DB) *Handler {
    return &Handler{
        repo: repo,
        db:   db,
    }
}

// HandleFilters handles filtering posts by:
//   - all
//   - category
//   - my-posts
//   - liked
//
// Routes:
//   GET /filters?mode=all
//   GET /filters?mode=category&category_id=1
//   GET /filters?mode=my-posts
//   GET /filters?mode=liked
func (h *Handler) HandleFilters(w http.ResponseWriter, r *http.Request) {
    if r.Method != http.MethodGet {
        httputil.MethodNotAllowed(w, "method not allowed")
        return
    }

    filterParam := r.URL.Query().Get("filter")
    mode := filterParam
    categoryFromFilter := 0
    if strings.HasPrefix(filterParam, "category:") {
        mode = "category"
        idStr := strings.TrimPrefix(filterParam, "category:")
        categoryFromFilter, _ = strconv.Atoi(idStr)
    }
    if mode == "" {
        mode = "all"
    }

    var (
        postList   []models.Post
        err        error
        categoryID int
    )

    switch mode {

    case "all":
        postList, err = h.repo.GetPosts()
    case "category":
        if categoryFromFilter <= 0 {
            httputil.BadRequest(w, "invalid category filter")
            return
        }
        categoryID = categoryFromFilter
        postList, err = h.repo.GetPostsByCategory(categoryID)

    case "my-posts":
        userID, ok := auth.CurrentUserID(r)
        if !ok {
            httputil.Forbidden(w, "login required")
            return
        }

        postList, err = h.repo.GetPostsByAuthor(int(userID))

    case "liked":
        userID, ok := auth.CurrentUserID(r)
        if !ok {
            httputil.Forbidden(w, "login required")
            return
        }

        postList, err = h.repo.GetPostsLikedByUser(int(userID))

    default:
        httputil.BadRequest(w, "invalid filter mode")
        return
    }

    if err != nil {
        httputil.InternalError(w, err.Error())
        return
    }

    categories, err := posts.GetCategories(h.db)
    if err != nil {
        categories = []models.Category{}
    }

    data := map[string]interface{}{
        "Posts":          postList,
        "Categories":     categories,
        "FilterMode":     mode,
        "CategoryID":     categoryID,
        "IsAuth":         auth.IsAuthenticated(r),
    }

    httputil.RenderTemplate(w, "index.html", data)
}