# Portfolio & Blog

Personal portfolio and technical blog built with Go, Fiber, HTMX, Alpine.js, and Tailwind CSS v3. Articles and comments are backed by Turso (libSQL / SQLite), with integrations for the Dev.to and GitHub APIs.

## Tech Stack

- **Backend:** Go (`1.22+`), [Fiber v2](https://gofiber.io/), `sqlx`
- **Frontend:** HTML templates, [HTMX](https://htmx.org/), [Alpine.js](https://alpinejs.dev/), [Tailwind CSS v3.4](https://tailwindcss.com/) (`@tailwindcss/typography`)
- **Database:** [Turso](https://turso.tech/) (`libsql-client-go` / SQLite)
- **Integrations:** Dev.to API, GitHub API & OAuth
- **Deployment:** Docker (multi-stage Alpine build), Docker Compose, GitHub Actions, Cloudflare

## Features

- Server-rendered pages with HTMX partial updates and Alpine.js interactivity
- In-memory caching for external API responses and rendered content
- Markdown rendering with HTML sanitization
- SEO endpoints: `sitemap.xml`, RSS feed, and `robots.txt`
- HTTP security headers middleware and non-root container execution
- Portfolio projects showcase synced with GitHub
- Health check endpoint at `/healthz`

## Environment Variables

| Variable | Required | Description |
| --- | --- | --- |
| `PORT` | No | HTTP listen port (default: `3000`). |
| `APP_ENV` | No | Runtime environment (e.g. `production`). |
| `DATABASE_URL` | Yes | Turso/libSQL connection URL (or local SQLite DSN). |
| `TURSO_AUTH_TOKEN` | Yes (Turso) | Auth token for Turso database access. |
| `ADMIN_NAME` | Yes | Display name for the blog administrator. |
| `ADMIN_USERNAME` | Yes | Admin login username. |
| `ADMIN_PASSWORD` | Yes | Admin login password. |
| `DEV_TO_API_KEY` | No | API key for fetching/syncing Dev.to articles. |
| `GITHUB_CLIENT_ID` | No | GitHub OAuth app client ID (for comments/auth). |
| `GITHUB_SECRET_KEY` | No | GitHub OAuth app client secret. |
| `GITHUB_REDIRECT_URI` | No | GitHub OAuth callback URL. |
| `GITHUB_USERNAME` | No | GitHub username used for portfolio/repository integration. |

## Local Development

1. Copy or create a `.env` file in the repository root with the required environment variables.
2. Install [`air`](https://github.com/air-verse/air) for live reloading (Linux/macOS):
   ```bash
   go install github.com/air-verse/air@latest
   ```
3. Start the dev server (automatically downloads the pinned Tailwind CSS `v3.4.17` CLI for your OS and architecture):
   ```bash
   ./run.sh linux   # or: mac | windows
   ```

The server listens on `http://localhost:3000`.

### Running Tests

```bash
go vet ./...
go test ./...
go build ./...
```

## Docker & VPS Deployment

### Local Docker Compose

```bash
docker compose up --build
```

The container runs as a non-root user (`appuser`) on `alpine:3.21`, builds Tailwind CSS `v3.4.17` with `--minify`, and exposes port `3000` with a built-in `/healthz` healthcheck.

### CI/CD Pipeline

1. **`.github/workflows/deploy.yml`**
   - Runs `go vet`, `go test`, and `go build` on every pull request and push to `main`.
   - On pushes to `main` (after tests pass), builds and pushes `samluiz/blog:latest` to Docker Hub.
   - Deploys to the VPS over SSH using `appleboy/ssh-action@v1.2.0`, restarts the container with `--restart unless-stopped` (loading `/etc/blog.env` if present), and prunes unused images.
2. **`.github/workflows/purgecache.yml`**
   - Triggered automatically via `workflow_run` after `Deploy to VPS` succeeds on `main`.
   - Calls the Cloudflare API with `--fail-with-body` and verifies `"success": true` in the response.

#### Required GitHub Secrets

- Docker Hub: `DOCKERHUB_USERNAME`, `DOCKERHUB_TOKEN`
- VPS SSH: `ORACLE_SSH_IP`, `ORACLE_SSH_USERNAME`, `ORACLE_SSH_PRIVATE_KEY`
- Cloudflare: `CLOUDFLARE_ZONE_ID`, `CLOUDFLARE_API_TOKEN`
