package posts

import (
    "database/sql"
    "net/http"
    "strconv"
    "strings"

    "github.com/kahenda/forum/internal/auth"
    "github.com/kahenda/forum/internal/comments"
    "github.com/kahenda/forum/internal/httputil"
    "github.com/kahenda/forum/internal/models"
)

type Handler struct {
    repo *PostRepository
    db   *sql.DB
}

func NewHandler(repo *PostRepository, db *sql.DB) *Handler {
    return &Handler{
        repo: repo,
        db:   db,
    }
}

// renderCreatePost renders the create post page with any existing form data.
func (h *Handler) renderCreatePost(
    w http.ResponseWriter,
    errorMsg string,
    title string,
    content string,
    selectedCategories []int,
) {
    categories, err := GetCategories(h.db)
    if err != nil {
        httputil.InternalError(w, "Failed to load categories.")
        return
    }

    data := map[string]interface{}{
        "Error":              errorMsg,
        "Title":              title,
        "Content":            content,
        "Categories":         categories,
        "SelectedCategories": selectedCategories,
        "IsAuth":             true,
    }

    httputil.RenderTemplate(w, "create_post.html", data)
}

// ListPostsHandler displays the forum home page.
func (h *Handler) ListPostsHandler(w http.ResponseWriter, r *http.Request) {
    if r.URL.Path != "/" {
        httputil.NotFound(w, "page not found")
        return
    }
    if r.Method != http.MethodGet {
        httputil.MethodNotAllowed(w, "method not allowed")
        return
    }

    postList, err := h.repo.GetPosts()
    if err != nil {
        httputil.InternalError(w, "Failed to fetch posts.")
        return
    }

    categories, err := GetCategories(h.db)
    if err != nil {
        categories = []models.Category{}
    }

    data := map[string]interface{}{
        "Posts":      postList,
        "Categories": categories,
        "IsAuth":     auth.IsAuthenticated(r),
    }

    httputil.RenderTemplate(w, "index.html", data)
}

// ViewPostHandler displays a single post.
func (h *Handler) ViewPostHandler(w http.ResponseWriter, r *http.Request) {
    if r.Method != http.MethodGet {
        httputil.MethodNotAllowed(w, "method not allowed")
        return
    }

    idStr := r.URL.Query().Get("id")
    postID, err := strconv.Atoi(idStr)
    if err != nil || postID <= 0 {
        httputil.BadRequest(w, "Invalid post ID.")
        return
    }

    post, err := h.repo.GetPostByID(postID)
    if err != nil {
        httputil.NotFound(w, "Post not found.")
        return
    }

    data := map[string]interface{}{
        "Post":     post,
        "Comments": func() []models.Comment {
            commentRepo := comments.NewRepository(h.db)
            list, err := commentRepo.GetByPostID(postID)
            if err != nil {
                return []models.Comment{}
            }
            return list
        }(),
        "IsAuth":   auth.IsAuthenticated(r),
    }

    httputil.RenderTemplate(w, "post.html", data)
}

// CreatePostHandler handles displaying and creating posts.
func (h *Handler) CreatePostHandler(w http.ResponseWriter, r *http.Request) {

    switch r.Method {

    case http.MethodGet:
        h.renderCreatePost(w, "", "", "", nil)

    case http.MethodPost:
        userID, ok := auth.CurrentUserID(r)
        if !ok {
            http.Redirect(w, r, "/login", http.StatusSeeOther)
            return
        }

        if err := r.ParseForm(); err != nil {
            h.renderCreatePost(
                w,
                "Invalid form submission.",
                "",
                "",
                nil,
            )
            return
        }

        title := strings.TrimSpace(r.FormValue("title"))
        content := strings.TrimSpace(r.FormValue("content"))

        selected := r.Form["categories"]

        var selectedIDs []int
        seen := make(map[int]struct{})

        for _, value := range selected {

            id, err := strconv.Atoi(value)
            if err != nil || id <= 0 {
                continue
            }

            if _, exists := seen[id]; exists {
                continue
            }

            seen[id] = struct{}{}
            selectedIDs = append(selectedIDs, id)
        }

        switch {

        case len(title) < 3:
            h.renderCreatePost(
                w,
                "Title must be at least 3 characters.",
                title,
                content,
                selectedIDs,
            )
            return

        case len(title) > 120:
            h.renderCreatePost(
                w,
                "Title cannot exceed 120 characters.",
                title,
                content,
                selectedIDs,
            )
            return

        case len(content) < 10:
            h.renderCreatePost(
                w,
                "Content must be at least 10 characters.",
                title,
                content,
                selectedIDs,
            )
            return

        case len(content) > 10000:
            h.renderCreatePost(
                w,
                "Content cannot exceed 10,000 characters.",
                title,
                content,
                selectedIDs,
            )
            return
        }

        if len(selectedIDs) == 0 {
            h.renderCreatePost(
                w,
                "Please select at least one category.",
                title,
                content,
                selectedIDs,
            )
            return
        }

        var categoryIDs []int

        for _, id := range selectedIDs {

            if _, err := GetCategoryByID(h.db, id); err == nil {
                categoryIDs = append(categoryIDs, id)
            }
        }

        if len(categoryIDs) == 0 {
            h.renderCreatePost(
                w,
                "Please select valid categories.",
                title,
                content,
                selectedIDs,
            )
            return
        }

        post := &models.Post{
            Title:    title,
            Content:  content,
            AuthorID: int(userID),
        }

        postID, err := h.repo.CreatePost(post, categoryIDs)
        if err != nil {
            httputil.InternalError(w, "Failed to create post.")
            return
        }

        http.Redirect(
            w,
            r,
            "/post/view?id="+strconv.Itoa(postID),
            http.StatusSeeOther,
        )

    default:
        httputil.MethodNotAllowed(w, "Method not allowed.")
    }
}