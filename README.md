# 🗣️ Forum Application

A full-featured web forum built with Go, SQLite, and Docker. Registered users can create posts, attach categories, comment, and like/dislike content. Non-registered visitors can browse posts and comments, and filter by category.

## ✨ Features

- **User Authentication**
  - Register with email / username / password
  - Duplicate email detection on registration
  - Login / Logout with cookie-based sessions (with expiration)
  - Password hashing via bcrypt

- **Posts & Categories**
  - Registered users create posts with one or more categories attached
  - Homepage lists all posts, visible to everyone
  - Individual post view with author, categories, and reaction counts

- **Comments**
  - Registered users can comment on posts
  - Comments visible to everyone

- **Reactions**
  - Registered users can like or dislike posts and comments
  - Like/dislike counts visible to everyone

- **Filtering**
  - Filter posts by category (open to everyone)
  - Filter by posts you created (registered users only)
  - Filter by posts you've liked (registered users only)

- **Database**
  - SQLite for persistent storage
  - Foreign keys enforce relationships between users, posts, categories, comments, and reactions

- **Containerization**
  - Multi-stage Dockerfile for a small runtime image
  - Docker Compose config included for one-command startup

## 🛠️ Tech Stack

| Technology | Purpose |
|------------|---------|
| **Go 1.25+** | Backend language |
| **SQLite** (`mattn/go-sqlite3`) | Database |
| **HTML templates** (`html/template`) | Server-rendered frontend, no JS framework |
| **Docker** | Containerization |
| **bcrypt** | Password hashing |

## 📁 Project Structure

```
forum/
├── cmd/
│   └── server/
│       ├── main.go               # Application entry point, route registration
│       └── main_test.go
│
├── internal/
│   ├── auth/                     # Authentication
│   │   ├── handlers.go           # Register / Login / Logout
│   │   ├── middleware.go         # RequireAuth (strict) and OptionalAuth (public pages)
│   │   ├── session.go            # Session creation / lookup / expiry
│   │   ├── password.go           # bcrypt hashing
│   │   └── auth_test.go
│   │
│   ├── posts/                    # Posts
│   │   ├── handlers.go           # List / view / create post handlers
│   │   ├── repository.go         # Post database queries
│   │   ├── categories.go         # Category queries
│   │   └── posts_test.go
│   │
│   ├── comments/                 # Comments
│   │   ├── handlers.go
│   │   ├── repository.go
│   │   └── comments_test.go
│   │
│   ├── reactions/                # Likes / dislikes
│   │   ├── handlers.go
│   │   ├── repository.go
│   │   └── reactions_test.go
│   │
│   ├── filters/                  # Category / my-posts / liked-posts filtering
│   │   ├── handlers.go
│   │   └── filters_test.go
│   │
│   ├── models/                   # Shared data structs
│   │   ├── user.go
│   │   ├── post.go
│   │   ├── comment.go
│   │   ├── reaction.go
│   │   ├── session.go
│   │   └── models_test.go
│   │
│   ├── database/
│   │   ├── db.go                 # Connection + migration runner
│   │   ├── migrations.sql        # Schema + category seed data
│   │   └── db_test.go
│   │
│   ├── config/
│   │   ├── config.go             # Reads PORT / DB_PATH
│   │   └── config_test.go
│   │
│   └── httputil/
│       ├── errors.go             # BadRequest / Unauthorized / NotFound / etc.
│       ├── render.go             # RenderTemplate (base.html + page template)
│       ├── errors_test.go
│       └── render_test.go
│
├── web/
│   ├── templates/
│   │   ├── base.html             # Shared layout (nav, head)
│   │   ├── index.html            # Homepage / filtered post list
│   │   ├── post.html             # Single post view
│   │   ├── create_post.html      # Create-post form
│   │   ├── filters.html          # Filter selector (category / my-posts / liked)
│   │   ├── login.html
│   │   └── register.html
│   └── static/
│       ├── css/style.css
│       └── js/main.js
│
├── data/
│   └── forum.db                  # SQLite database (gitignored; created at runtime)
│
├── Dockerfile
├── docker-compose.yml
├── .dockerignore
├── .gitignore
├── go.mod
├── go.sum
└── README.md
```

## 🚀 Installation & Running

### Prerequisites

- **Go 1.25+** (for local development without Docker)
- **Docker** (for containerized run — this is how the project is meant to be graded/deployed)

### Method 1: Local development (no Docker)

```bash
git clone https://learn.zone01kisumu.ke/git/kahenda/forum.git
cd forum
go mod download
go run ./cmd/server
```

Open: `http://localhost:8080`

The SQLite database and schema are created automatically on first run — no manual setup needed.

### Method 2: Docker (build + run separately)

```bash
docker build -t forum .
docker run -p 8080:8080 -v $(pwd)/data:/app/data forum
```

### Method 3: Docker Compose (one command)

Depending on your Docker installation, this is either:

```bash
docker compose up --build
```

or, on systems where only the legacy standalone tool is installed:

```bash
docker-compose up --build
```

Open: `http://localhost:8080`

Stop with `Ctrl+C`, or in detached mode:
```bash
docker compose down    # or: docker-compose down
```

## 🔧 Configuration

Optional environment variables (defaults shown):

```env
PORT=8080
DB_PATH=data/forum.db
```

## 📊 Database Schema

| Table | Purpose |
|---|---|
| `users` | Registered accounts |
| `sessions` | Active login sessions, each with an `expires_at` |
| `posts` | Forum posts |
| `categories` | Fixed set of categories (seeded on migration: General, Tech, Off-Topic) |
| `post_categories` | Many-to-many link between posts and categories |
| `comments` | Comments on posts |
| `reactions` | Likes/dislikes on posts and comments (`target_type` + `target_id` + `value`) |

See `internal/database/migrations.sql` for full column definitions and an entity-relationship overview.

### Example queries

```sql
-- All users
SELECT id, username, email FROM users;

-- Posts with author names
SELECT p.id, p.title, u.username, p.created_at
FROM posts p
JOIN users u ON p.user_id = u.id;

-- Posts with their categories
SELECT p.id, p.title, GROUP_CONCAT(c.name) AS categories
FROM posts p
JOIN post_categories pc ON p.id = pc.post_id
JOIN categories c ON pc.category_id = c.id
GROUP BY p.id;
```

## 🧪 Testing

```bash
go test ./...                    # run all tests
go test ./... -cover             # with coverage
go test ./internal/posts -v      # a single package, verbose
```

## 🗺️ Routes

| Route | Method | Auth required | Description |
|---|---|---|---|
| `/` | GET | No | Homepage — all posts |
| `/post/view?id={id}` | GET | No | View a single post |
| `/post/create` | GET, POST | **Yes** | Show / submit the create-post form |
| `/comment/create` | POST | **Yes** | Add a comment |
| `/react` | POST | **Yes** | Like or dislike a post/comment |
| `/filters?mode=...` | GET | Partial — `category` mode is open; `my-posts` and `liked` require login | Filter the post list |
| `/login` | GET, POST | No | Show / submit login form |
| `/register` | GET, POST | No | Show / submit registration form |
| `/logout` | POST | **Yes** | End the current session |
| `/static/*` | GET | No | CSS / JS assets |

## 👥 Team Members

| Member | Role | Module |
|---|---|---|
| Kahenda | Project Lead | Database, Config, Main |
| Paul | Auth Module | Authentication, Sessions |
| Muyonga | Posts Module | Posts, Categories, Docker |
| Ian | Reactions Module | Likes, Dislikes |
| Emmah | Comments & Filters | Comments, Filtering, Web Templates |

## 🚨 Troubleshooting

**"Address already in use" on port 8080**
```bash
lsof -ti :8080 | xargs kill -9
```
Or check for a leftover Docker container:
```bash
docker ps
docker stop <container_id>
```

**"no such table" errors when running tests**

SQLite's `:memory:` databases are per-connection. Test setup uses a shared-cache DSN (`file::memory:?cache=shared`) with `SetMaxIdleConns(1)` specifically to avoid this — see `internal/posts/posts_test.go`.

**Docker build fails pulling base images**

Usually a transient registry/DNS issue. Retry, or build with `--network=host`:
```bash
docker build --no-cache --network=host -t forum .
```

**`docker compose` not recognized**

Some systems only have the legacy standalone tool installed. Use the hyphenated form instead:
```bash
docker-compose up --build
```

**Inspecting the database directly**
```bash
sqlite3 data/forum.db "SELECT * FROM users;"
# or, inside a running container:
docker exec -it <container_id> sh -c "apk add --no-cache sqlite && sqlite3 /app/data/forum.db 'SELECT * FROM users;'"
```

## 📝 License

Created as part of the Zone01 Kisumu curriculum.

## 🙏 Acknowledgments

- Zone01 Kisumu
- [mattn/go-sqlite3](https://github.com/mattn/go-sqlite3)
- [golang.org/x/crypto/bcrypt](https://pkg.go.dev/golang.org/x/crypto/bcrypt)