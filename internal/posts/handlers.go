package posts

import (
	"database/sql"
	"net/http"
	"strconv"
	"strings"

	"github.com/kahenda/forum/internal/auth"
	"github.com/kahenda/forum/internal/httputil"
	"github.com/kahenda/forum/internal/models"
)

type Handler struct {
	repo *PostRepository
	db   *sql.DB
}

func NewHandler(repo *PostRepository, db *sql.DB) *Handler {
	return &Handler{repo: repo, db: db}
}

// ListPostsHandler displays all posts
func (h *Handler) ListPostsHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		httputil.MethodNotAllowed(w, "method not allowed")
		return
	}

	posts, err := h.repo.GetPosts()
	if err != nil {
		httputil.InternalError(w, "Failed to fetch posts: "+err.Error())
		return
	}

	categories, err := GetCategories(h.db)
	if err != nil {
		categories = []models.Category{}
	}

	data := map[string]interface{}{
		"Posts":      posts,
		"Categories": categories,
		"IsAuth":     auth.IsAuthenticated(r),
	}
	httputil.RenderTemplate(w, "index.html", data)
}

// ViewPostHandler displays a single post
func (h *Handler) ViewPostHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		httputil.MethodNotAllowed(w, "method not allowed")
		return
	}

	idStr := r.URL.Query().Get("id")
	postID, err := strconv.Atoi(idStr)
	if err != nil || postID <= 0 {
		httputil.BadRequest(w, "invalid post ID")
		return
	}

	post, err := h.repo.GetPostByID(postID)
	if err != nil {
		httputil.NotFound(w, "post not found")
		return
	}

	data := map[string]interface{}{
		"Post":     post,
		"Comments": nil, // TODO: comments
		"IsAuth":   auth.IsAuthenticated(r),
	}
	httputil.RenderTemplate(w, "post.html", data)
}

// CreatePostHandler shows the create-post form (GET) and handles submission (POST)
func (h *Handler) CreatePostHandler(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		categories, err := GetCategories(h.db)
		if err != nil {
			httputil.InternalError(w, "Failed to fetch categories: "+err.Error())
			return
		}
		data := map[string]interface{}{
			"Categories": categories,
			"IsAuth":     auth.IsAuthenticated(r),
		}
		httputil.RenderTemplate(w, "create_post.html", data)

	case http.MethodPost:
		userID, ok := auth.CurrentUserID(r)
		if !ok {
			httputil.Unauthorized(w, "you must be logged in to create a post")
			return
		}

		if err := r.ParseForm(); err != nil {
			httputil.BadRequest(w, "Failed to parse form: "+err.Error())
			return
		}

		title := strings.TrimSpace(r.FormValue("title"))
		content := strings.TrimSpace(r.FormValue("content"))
		if title == "" || content == "" {
			httputil.BadRequest(w, "title and content are required")
			return
		}

		var catIDs []int
		for _, idStr := range r.Form["categories"] {
			id, err := strconv.Atoi(idStr)
			if err != nil {
				continue
			}
			catIDs = append(catIDs, id)
		}
		if len(catIDs) == 0 {
			httputil.BadRequest(w, "select at least one category")
			return
		}

		post := &models.Post{
			Title:    title,
			Content:  content,
			AuthorID: int(userID),
		}

		postID, err := h.repo.CreatePost(post, catIDs)
		if err != nil {
			httputil.InternalError(w, "Failed to create post: "+err.Error())
			return
		}

		http.Redirect(w, r, "/post/view?id="+strconv.Itoa(postID), http.StatusSeeOther)

	default:
		httputil.MethodNotAllowed(w, "method not allowed")
	}
}