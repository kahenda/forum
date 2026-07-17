package filters

import (
 "context"
 "database/sql"
 "errors"
 "net/http"
 "strconv"

 "forum/internal/httputil"
 "forum/internal/models"
 "forum/internal/posts"

 "github.com/google/uuid"
)

type Handler struct {
 DB *sql.DB
 // you can inject repositories instead; keeping direct queries for simplicity
}

type FilterParams struct {
 // Exactly one of these should be active
 CategoryID *int
 Mode string // "all" | "my-posts" | "liked" | "category"
}

type PostListView struct {
 Posts []posts.PostView
 // For UI
 ActiveMode string
 ActiveCatID *int
 Categories []models.CategoryView
}

func NewHandler(db *sql.DB) *Handler {
 return &Handler{DB: db}
}

// Routes (suggested):
// GET /filters?mode=all
// GET /filters?mode=my-posts
// GET /filters?mode=liked
// GET /filters?mode=category&category_id=123
func (h *Handler) HandleFilters(w http.ResponseWriter, r *http.Request) {
 ctx := r.Context()

 userID, ok := userIDFromRequest(r)
 if !ok {
  // non-registered users can still filter ONLY by category (per spec)
  // If they ask other modes, return 403
  mode := r.URL.Query().Get("mode")
  if mode != "category" {
   httputil.JSONError(w, http.StatusForbidden, "login required for this filter")
   return
  }
  userID = uuid.Nil
 }

 mode := r.URL.Query().Get("mode")
 switch mode {
 case "", "all":
  mode = "all"
 case "my-posts", "liked", "category":
  // ok
 default:
  httputil.JSONError(w, http.StatusBadRequest, "invalid filter mode")
  return
 }

 var fp FilterParams
 fp.Mode = mode

 // Load categories for sidebar/select UI
 cats, err := h.loadCategories(ctx)
 if err != nil {
  httputil.ServerError(w, err)
  return
 }

 var postViews []posts.PostView
 switch mode {
 case "all":
  postViews, err = h.loadAllPosts(ctx)
 case "my-posts":
  if !userIDOK(userID) {
   httputil.JSONError(w, http.StatusForbidden, "login required")
   return
  }
  postViews, err = h.loadMyPosts(ctx, userID)
 case "liked":
  if !userIDOK(userID) {
   httputil.JSONError(w, http.StatusForbidden, "login required")
   return
  }
  postViews, err = h.loadLikedPosts(ctx, userID)
 case "category":
  cid, err := parseCategoryID(r)
  if err != nil {
   httputil.JSONError(w, http.StatusBadRequest, err.Error())
   return
  }
  fp.CategoryID = &cid
  postViews, err = h.loadPostsByCategory(ctx, cid)
 default:
  httputil.JSONError(w, http.StatusBadRequest, "invalid filter mode")
  return
 }

 if err != nil {
  httputil.ServerError(w, err)
  return
 }

 v := PostListView{
  Posts: postViews,
  ActiveMode: mode,
  ActiveCatID: fp.CategoryID,
  Categories: cats,
 }

 // Render using your templates/index.html (recommended)
 // Adjust the template name if your render helper differs.
 httputil.Render(w, http.StatusOK, "index.html", v)
}

// ------------------------ helpers ------------------------

func userIDFromRequest(r *http.Request) (uuid.UUID, bool) {
 // IMPORTANT: match whatever your session middleware stores.
 // Common approach: middleware sets context value "userID".
 v := r.Context().Value(models.CtxUserIDKey)
 if v == nil {
  return uuid.Nil, false
 }
 id, ok := v.(uuid.UUID)
 return id, ok && id != uuid.Nil
}

func userIDOK(id uuid.UUID) bool { return id != uuid.Nil }

func parseCategoryID(r *http.Request) (int, error) {
 q := r.URL.Query()
 raw := q.Get("category_id")
 if raw == "" {
  return 0, errors.New("category_id is required")
 }
 n, err := strconv.Atoi(raw)
 if err != nil || n <= 0 {
  return 0, errors.New("invalid category_id")
 }
 return n, nil
}

func (h *Handler) loadCategories(ctx context.Context) ([]models.CategoryView, error) {
 rows, err := h.DB.QueryContext(ctx, `
  SELECT id, name
  FROM categories
  ORDER BY name ASC
 `)
 if err != nil {
  return nil, err
 }
 defer rows.Close()

 var out []models.CategoryView
 for rows.Next() {
  var c models.CategoryView
  if err := rows.Scan(&c.ID, &c.Name); err != nil {
   return nil, err
  }
  out = append(out, c)
 }
 return out, rows.Err()
}

func (h *Handler) loadAllPosts(ctx context.Context) ([]posts.PostView, error) {
 // Basic post list (counts and author info are derived in posts repository usually).
 // If you already have posts repository functions, call them instead.
 rows, err := h.DB.QueryContext(ctx, `
  SELECT p.id, p.author_id, p.title, p.content, p.created_at
  FROM posts p
  ORDER BY p.created_at DESC
 `)
 if err != nil {
  return nil, err
 }
 defer rows.Close()

 var out []posts.PostView
 for rows.Next() {
  var pv posts.PostView
  if err := rows.Scan(&pv.ID, &pv.AuthorID, &pv.Title, &pv.Content, &pv.CreatedAt); err != nil {
   return nil, err
  }
  // TODO: if your PostView expects counts/author username/categories, fill them.
  out = append(out, pv)
 }
 return out, rows.Err()
}

func (h *Handler) loadMyPosts(ctx context.Context, userID uuid.UUID) ([]posts.PostView, error) {
 rows, err := h.DB.QueryContext(ctx, `
  SELECT p.id, p.author_id, p.title, p.content, p.created_at
  FROM posts p
  WHERE p.author_id = ?
  ORDER BY p.created_at DESC
 `, userID.String())
 if err != nil {
  return nil, err
 }
 defer rows.Close()

 var out []posts.PostView
 for rows.Next() {
  var pv posts.PostView
  if err := rows.Scan(&pv.ID, &pv.AuthorID, &pv.Title, &pv.Content, &pv.CreatedAt); err != nil {
   return nil, err
  }
  out = append(out, pv)
 }
 return out, rows.Err()
}

func (h *Handler) loadLikedPosts(ctx context.Context, userID uuid.UUID) ([]posts.PostView, error) {
 // reactions table assumed:
 // reactions(id, user_id, post_id, comment_id, reaction_type, created_at)
 // reaction_type: 'like'|'dislike'
 rows, err := h.DB.QueryContext(ctx, `
  SELECT DISTINCT p.id, p.author_id, p.title, p.content, p.created_at
  FROM reactions r
  JOIN posts p ON p.id = r.post_id
  WHERE r.user_id = ?
    AND r.comment_id IS NULL
    AND r.reaction_type = 'like'
  ORDER BY p.created_at DESC
 `, userID.String())
 if err != nil {
  return nil, err
 }
 defer rows.Close()

 var out []posts.PostView
 for rows.Next() {
  var pv posts.PostView
  if err := rows.Scan(&pv.ID, &pv.AuthorID, &pv.Title, &pv.Content, &pv.CreatedAt); err != nil {
   return nil, err
  }
  out = append(out, pv)
 }
 return out, rows.Err()
}

func (h *Handler) loadPostsByCategory(ctx context.Context, categoryID int) ([]posts.PostView, error) {
 // post_categories(post_id, category_id)
 rows, err := h.DB.QueryContext(ctx, `
  SELECT DISTINCT p.id, p.author_id, p.title, p.content, p.created_at
  FROM post_categories pc
  JOIN posts p ON p.id = pc.post_id
  WHERE pc.category_id = ?
  ORDER BY p.created_at DESC
 `, categoryID)
 if err != nil {
  return nil, err
 }
 defer rows.Close()

 var out []posts.PostView
 for rows.Next() {
  var pv posts.PostView
  if err := rows.Scan(&pv.ID, &pv.AuthorID, &pv.Title, &pv.Content, &pv.CreatedAt); err != nil {
   return nil, err
  }
  out = append(out, pv)
 }
 return out, rows.Err()
}
