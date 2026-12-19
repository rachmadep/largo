![Largo — Calm momentum for real-time work.](public/images/largo-banner.svg)

# Largo

[![CI](https://github.com/rachmadep/largo/actions/workflows/ci.yml/badge.svg)](https://github.com/rachmadep/largo/actions/workflows/ci.yml)

> **Calm momentum for real-time work.**

**Largo** is a full-stack real-time task & workspace platform built with [**Laravel for Go**](https://laravel.com/go) (`go.laravel.com v0.4.0`), **PostgreSQL**, **Inertia.js v3**, **Svelte 5**, **TypeScript**, **Tailwind CSS v4**, **Reverb WebSockets**, and **Vite Plus**.

## Brand Identity

- **Name:** Largo
- **Tagline:** *Calm momentum for real-time work.*
- **Palette:** Deep Indigo (`#1E1B4B` → `#4338CA` → `#6366F1`) with Sky-Cyan momentum accents (`#38BDF8`)
- **Logo Assets:** `public/favicon.svg`, `public/images/largo-logo.svg`, `public/images/largo-banner.svg`, and `resources/js/components/LargoLogo.svelte`

## Features

- **Session Authentication**:
  - User registration with email normalization (`lowercase`), bcrypt password hashing, and `auth.Registered` event dispatch.
  - Login with rate limiting (`auth.AttemptThrottled`, 5 attempts/minute) and **Remember Me** support.
  - Logout with Inertia history encryption (`EncryptHistory: true` + `inertia.ClearHistory`).
  - Route protection via `auth.Authenticate` and `auth.RedirectIfAuthenticated` middleware.
- **Account Settings**:
  - Update profile name and email (unique check ignoring the signed-in user).
  - Change password with `auth.CurrentPassword` verification (`auth.UpdatePassword` also signs out other sessions).
- **Projects / Categories**:
  - Full CRUD for per-user projects with color labels (`indigo`, `emerald`, `amber`, `rose`, `sky`, `violet`, `zinc`) and unique names per user.
  - `has_many` / `belongs_to` relationships, `.With("project")` eager loading, `.WithCount("tasks")`, and `auth.Ability` policies (`UpdateProject`, `DeleteProject`).
  - Deleting a project preserves its tasks as **Uncategorized** (`NullOnDelete`).
- **Kanban Board & List View**:
  - Interactive 3-column **Kanban Board** (`To Do`, `In Progress`, `Done`) with HTML5 drag-and-drop, optimistic UI updates, and per-column quick-add.
  - Toggleable **List View** alongside live KPI cards, completion progress bar, project filter pills, search, status, and priority filters.
  - Task CRUD protected by ownership policies (`UpdateTask`, `DeleteTask`) and scoped project validation (`model.Exists`).
- **Real-Time Workspace Sync (WebSockets / Reverb)**:
  - Live syncing across browser tabs via Laravel Go's built-in **Reverb** WebSocket server (`reverb:start` on port `8085`), **Inertia v3 Live Props** (`inertia.Live`), and **`@laravel/echo-svelte`**.
  - Private per-user channel authorization (`private-workspace.{user}`) in `routes/channels.go`, excluding the originating tab via `broadcast.ToOthers(r)` + `X-Socket-ID`.
  - Live WebSocket connection status indicator (`Live` / `Connecting` / `Offline`) in the workspace header.
- **Task Detail Drawer (Subtasks, Comments & File Attachments)**:
  - Slide-over drawer for each task with checklist **subtasks** (progress bar, instant completion toggle, add/delete), **comments** (with author & timestamp), and private **file attachments**.
  - Nested sub-resource route binding (`model.Related(...).FromRoute`), private disk uploads (`*web.Upload`, max 10 MB), authorized downloads (`web.DiskDownload`), and automatic file cleanup (`storage.Delete`) on attachment/task deletion.
- **Command Palette (`⌘K`) & Keyboard Shortcuts**:
  - Native `<dialog>` Command Palette (`⌘K` / `Ctrl+K`) with debounced quick search (`/search`) across projects, tasks, and workspace actions.
  - Global hotkeys: `N` (new task), `G D` / `G P` / `G I` / `G S` (navigation chords), `⌘B` (collapse/expand sidebar), and `?` (Keyboard Shortcuts modal).
- **Queued Due-Date Reminders, Scheduler & Real-Time Notification Bell**:
  - `jobs.SendTaskDueReminders` + daily scheduler (`reminders:send` at `08:00` UTC in `commands/schedule.go`) scan overdue and due-soon tasks, deduplicate within 20 hours, send `mails.TaskDueReminder` email digests, and broadcast `WorkspaceUpdated` live to connected browsers.
  - Interactive **Notification Bell** in the workspace header backed by Inertia Live shared props (`unread_count`, mark-read, mark-all-read, dismiss, and on-demand `"Check reminders"`).
- **Shared Workspaces, Member Invites, Task Assignees & Live Presence**:
  - Invite collaborators by email (`member` / `admin`) via **Project Members** modal, manage roles, or leave shared projects (`project_members` table).
  - Assign tasks to project collaborators from the Task modal or inline inside the Task Detail Drawer (automatically creating `task_assigned` / `project_invited` notifications).
  - Role-based authorization (`owner` / `admin` / `member`) across projects, tasks, subtasks, comments, and private attachments, synced in real time across collaborators.
  - **Live Presence** indicator on filtered project boards powered by Reverb Presence Channels (`presence-project.{id}`).
- **Event-Driven Activity Log & Insights Page**:
  - Domain actions dispatch `events.ActivityRecorded`, handled by `listeners.RecordActivity` (`listeners/record_activity.go`) to persist audit events into `activity_logs`.
  - Dedicated **Insights** page (`/insights`) displaying live completion rate, 7-day workspace rhythm chart, project breakdown, assignee workload bars, overdue watchlist, and recent activity feed.
- **Forgot/Reset Password, Email Verification & Pending Invite Links**:
  - Signed **Email Verification** (`/email/verify`) and single-use **Password Reset** (`/forgot-password`, `/reset-password/{token}`) flows with per-route throttling.
  - Unregistered collaborators invited via email receive a crypto-hashed **Project Invitation** link (`/invitations/{token}`) that grants membership on acceptance or auto-joins upon sign-up.
- **Versioned REST API (`/api/v1`) & Personal Access Tokens**:
  - Verified users can mint scoped Bearer tokens (`read`, `write`, `exports`) with optional expirations in **Settings**.
  - Stateless `auth.Via(apitokens.User)` guard with token-bucket rate limiting (`120 req/min`) serving paginated CRUD endpoints for `/api/v1/projects`, `/api/v1/tasks`, `/api/v1/insights`, and `/api/v1/exports`, plus `/api/health` (DB + cache check).
- **Project Labels, Calendar View & Bulk Task Actions**:
  - Color-coded **Labels** (`labels` + `label_task` many-to-many) managed per project, selectable in Task modal/drawer, and filterable across Dashboard & API.
  - **Calendar View** (`/dashboard?view=calendar`) plotting tasks by `due_date` with one-click date task creation, plus multi-select **Bulk Actions** (`POST /tasks/bulk`) inside database transactions.
- **Durable Workflows (Workspace Exports & Sprint Rollover)**:
  - Multi-step durable `go.laravel.com/workflow` execution (`workflows/workflows.go`) powering async **CSV/JSON Workspace Exports** (saved to private disk via `storage.Put`) and idempotent **Sprint Rollover** (`workflow.StartOnce`) on overdue tasks, monitored in **Automations** (`/automations`) with scheduled recovery (`workflow:recover`, `workflow:prune`).
- **Event-Driven Caching, Observability & Security Hardening**:
  - Cached **Insights** and version-scoped **Dashboard KPI** queries (`cache.Remember`), automatically invalidated via listeners (`listeners/invalidate_cache.go`) on task/project mutations.
  - Global security headers middleware (`Referrer-Policy`, `Permissions-Policy`, `X-Permitted-Cross-Domain-Policies`, debug `Server-Timing`), slow-query warnings (`QueryListener` > 200ms), structured `slog` auth/workflow audit listeners, **OpenTelemetry** tracing (`tracing.Start`), and multi-arch GHCR Release CD (`.github/workflows/release.yml`).
- **Outgoing Webhooks & Feature Flags**:
  - HMAC-SHA256 signed project webhooks (`X-Largo-Signature-256`) queued via `jobs.DeliverWebhook` with 10s timeouts, URL redaction (`httpclient.RedactURL`), delivery logs, test pings, and `/webhooks` management UI.
  - Database-backed per-user **Feature Flags** (`calendar_view`, `bulk_actions`, `sprint_rollover`, `project_webhooks`) resolved into Inertia shared props and toggled live in Settings.
- **OpenAPI 3.1 Spec, Interactive Docs & Largo CLI**:
  - Embedded OpenAPI `3.1.0` specification at `/api/openapi.json` and interactive **Scalar API Reference** at `/api/docs`.
  - Console commands `tasks:list` (`--email`, `--status`, `--priority`, `--json`) and `tasks:create` (`--email`, `--title`, `--priority`, `--status`, `--project`).
- **Social Login (GitHub & Google) & Active Sessions Manager**:
  - OAuth sign-in and account linking powered by `go.laravel.com/auth/social` (`GET /auth/{provider}/redirect` & `/callback`), safe unlink guard requiring a password, and initial password setup for social-only accounts.
  - Database-backed **Active Browser Sessions** manager in Settings to inspect connected devices, revoke individual sessions, or log out all other sessions.
- **Markdown Rendering, `@Mentions` & PostgreSQL Full-Text Search**:
  - Safe HTML-escaping Markdown renderer (`resources/js/lib/markdown.ts`) for task descriptions and comments with `@mention` autocomplete, in-app notifications, and email alerts (`mails.CommentMention`).
  - PostgreSQL full-text search indexes across project descriptions, task descriptions, and comment bodies via `go.laravel.com/search` with strict tenant isolation.
- **Playwright End-to-End Tests**:
  - Automated Chromium E2E suite (`tests/e2e/workspace.spec.ts`, `npm run test:e2e`) covering OpenAPI docs, OAuth UI, login, Dashboard views, Markdown comments, Webhooks, Templates, Workspaces, PWA assets, and Settings, wired into `.github/workflows/ci.yml`.
- **Recurring Tasks & Reusable Templates (`v1.1.0`)**:
  - Daily/weekly/monthly recurring task schedules that automatically spawn the next occurrence on completion (idempotent) plus hourly `tasks:recurring` job and reusable Task/Project blueprint templates at `/templates`.
- **Time Tracking & Work Logs (`v1.1.0`)**:
  - Live start/stop focus timers per task (auto-stops previous timer), manual work logs inside the Task Detail Drawer, and total hours breakdown by project & member on **Insights**.
- **Multi-Workspace / Teams Switcher (`v1.1.0`)**:
  - Create and switch between team workspaces with owner/admin/member RBAC via the sidebar switcher and `/workspaces`, automatically scoping Projects and Dashboard boards.
- **PWA & Offline Polish (`v1.1.0`)**:
  - Installable web app manifest (`public/manifest.webmanifest`), service worker (`public/sw.js`) with `/offline.html` fallback, in-app offline status banner, and ready-to-use deployment templates in `deploy/` and [docs/DEPLOYMENT.md](docs/DEPLOYMENT.md).

## Tech Stack

- **Backend**: Go 1.27+, Laravel for Go (`go.laravel.com v0.4.0`)
- **Database**: PostgreSQL 16 (via Docker Compose)
- **Realtime**: Built-in Go Reverb WebSocket server (`ws://127.0.0.1:8085`), `@laravel/echo-svelte`, `pusher-js`
- **Frontend**: Svelte 5 (Runes + Snippets), `@inertiajs/svelte` v3, TypeScript, Tailwind CSS v4, Vite Plus
- **Testing**: `go.laravel.com/laraveltest` (`RefreshDatabase`, `broadcasttest`)

## Prerequisites

- [Go](https://go.dev/dl/) **1.27+**
- [Node.js](https://nodejs.org/) **LTS (v22+ / v24+ / v26+)**
- [Docker & Docker Compose](https://docs.docker.com/compose/) (for PostgreSQL)
- Optional: [Laravel CLI](https://laravel.com/go/docs/installation) (`curl -fsSL https://laravel.com/install.sh | sh`)

## Quick Start

1. **Clone the repository**

   ```bash
   git clone https://github.com/rachmadep/largo.git
   cd largo
   ```

2. **Configure environment**

   ```bash
   cp .env.example .env
   go run . key:generate
   ```

   `.env.example` is preconfigured for Largo with the Docker Compose PostgreSQL service on port `5434` (`postgres://postgres:postgres@127.0.0.1:5434/laravel_go`) and the local Reverb WebSocket server on port `8085`.

3. **Start PostgreSQL**

   ```bash
   docker compose up -d
   ```

4. **Install frontend dependencies & run migrations + seeder**

   ```bash
   npm install
   go run . migrate --seed
   ```

5. **Run the development server**

   ```bash
   npm run dev
   ```

   This starts the Go web server (`http://localhost:8000`, with Air hot-reload), the database queue worker, the local Reverb WebSocket server (`ws://127.0.0.1:8085`), and the Vite dev server concurrently.

6. **Sign in**

   Open `http://localhost:8000` in your browser. You can register a new account at `/register` or sign in at `/login` with the seeded demo account:

   - **Email:** `demo@example.com`
   - **Password:** `password`

## Project Layout

| Path | Purpose |
| --- | --- |
| `bootstrap/app.go` | Application options, middleware (`auth.Session`, `inertia.Middleware`), shared Inertia props, drivers |
| `routes/web.go` | Public, guest (`RedirectIfAuthenticated`), and authenticated (`Authenticate`) web routes |
| `routes/channels.go` | Private WebSocket channel authorization callbacks (`workspace.{user}`) |
| `events/` | Broadcastable (`WorkspaceUpdated`) and domain (`ActivityRecorded`) events |
| `listeners/` | Registered event listeners (`RecordActivity`) in `listeners.All` |
| `actions/` | Reusable domain actions (`SendDueTaskReminders`, `BroadcastWorkspaceSync`) |
| `commands/` | Console commands (`inspire`, `reminders:send`, `tasks:list`, `tasks:create`) and scheduled tasks (`commands/schedule.go`) |
| `features/` | Per-user database-backed feature flag definitions and catalog (`features.All`) |
| `jobs/` | Queued background jobs (`SendTaskDueReminders`, `DeliverWebhook`) registered in `jobs.All` |
| `mails/` | Mailables (`TaskDueReminder`, `ProjectInvitation`, `CommentMention`) rendered via `resources/views/mails/` |
| `handlers/` | Resource-oriented handlers including `activesessions`, `apidocs`, `featureflags`, `sociallogin`, `webhooks`, plus core workspace & API packages |
| `tests/e2e/` | Playwright Chromium end-to-end tests (`workspace.spec.ts`) |
| `models/` | Models (`User`, `Project`, `ProjectMember`, `ProjectInvitation`, `Label`, `Task`, `Subtask`, `Comment`, `Attachment`, `Notification`, `ActivityLog`, `APIToken`, `WorkspaceExport`) and `auth.Ability` policies |
| `workflows/` | Durable multi-step workflows (`ExportWorkspace`, `SprintRollover`) registered in `workflows.All` |
| `rules/` & `support/` | Reusable validation rules (`rules/workspace.go`) and security headers middleware (`support/security/headers.go`) |
| `.github/workflows/` | GitHub Actions CI (`ci.yml`) and GHCR Release CD (`release.yml`) |
| `database/` | Forward-only migrations, factories, and demo seeders |
| `public/favicon.svg` | Largo SVG browser icon |
| `public/images/` | Largo horizontal logo lockup (`largo-logo.svg`) and README hero banner (`largo-banner.svg`) |
| `resources/js/` | Svelte 5 entry (`app.ts`), layouts (`AppLayout.svelte`, `AuthLayout.svelte`), components (`LargoLogo.svelte`, `CommandPalette.svelte`, `KeyboardShortcutsModal.svelte`, `NotificationBell.svelte`, `ProjectMembersModal.svelte`, `ProjectPresence.svelte`, `TaskDetailDrawer.svelte`), and Inertia pages |
| `resources/views/app.html` | Root HTML template loading Vite assets and Largo favicon/metadata |
| `tests/feature/` | HTTP feature tests for auth, dashboard, tasks, projects, settings, and API |
| `compose.yaml` | Local PostgreSQL 16 Docker Compose service (host port `5434`) |
| `Dockerfile` & `compose.prod.yaml` | Multi-stage production container build and full app/worker/reverb/scheduler stack |
| `.github/workflows/ci.yml` | GitHub Actions CI pipeline for Go tests, frontend checks, and Docker build |

## Verification & Production Build

```bash
# Run all Go feature tests (uses isolated test databases with RefreshDatabase)
go test -v ./...

# Static Go analysis & formatting
go vet ./...
gofmt -w .

# Type-check Svelte & TypeScript
npm run types:check

# Lint & format check (Vite Plus)
npm run check

# Build production frontend assets & Go binary
npm run build
go build -o app .
```

## Production Deployment (Docker)

```bash
# Build the multi-stage production image (Vite assets + static Go binary)
docker build -t largo:latest .

# Or run the full production stack (PostgreSQL, HTTP server, Queue worker, Reverb, Scheduler)
cp .env.example .env
docker compose -f compose.prod.yaml up -d --build
```

## License

This project is open-sourced software licensed under the [MIT license](LICENSE.md).
