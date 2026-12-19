# Changelog

All notable changes to **Largo** are documented in this file.

## [1.1.0] - 2026-12-19

### Added — Phase III
- **Recurring Tasks & Templates**: Daily/weekly/monthly recurring task rules with automatic idempotent occurrence spawning on completion and hourly `tasks:recurring` scheduler (`commands/recurring_run.go`, `jobs/process_recurring_tasks.go`). Reusable Task Checklist & Project Blueprint templates (`/templates`) with one-click instantiation.
- **Time Tracking & Work Logs**: Live start/stop focus timer per task (auto-stops previous running timer), manual work log entries inside the Task Detail Drawer, and project/member time analytics in **Insights**.
- **Multi-Workspace / Teams Switcher**: Organizations/workspaces (`workspaces`, `workspace_members`) with owner/admin/member RBAC, sidebar workspace switcher, scoped Dashboard/Projects queries, and `/workspaces` management UI.
- **PWA, Offline Support & Production Deployment**: Installable `manifest.webmanifest`, service worker (`sw.js`) with `/offline.html` fallback and in-app offline banner, Caddy TLS config (`deploy/Caddyfile`), Fly.io config (`deploy/fly.toml`), and [docs/DEPLOYMENT.md](docs/DEPLOYMENT.md).

## [1.0.0] - 2026-12-19

First stable release of **Largo** (*Calm momentum for real-time work*), built on `go.laravel.com v0.4.0`, PostgreSQL 16, Inertia.js v3, Svelte 5, TypeScript, Tailwind CSS v4, and Reverb WebSockets.

### Added — Phase II
- **Outgoing Project Webhooks (`httpclient`)**: HMAC-SHA256 signed JSON webhook deliveries (`X-Largo-Signature-256`), queued delivery job with 10s timeouts and URL redaction, delivery attempt logs, test ping endpoint, and `/webhooks` management UI.
- **Feature Flags (`features/`)**: Database-backed per-user feature flags (`calendar_view`, `bulk_actions`, `sprint_rollover`, `project_webhooks`) resolved in shared Inertia props and toggled live in Settings.
- **OpenAPI 3.1 Spec & Interactive API Docs**: Embedded `/api/openapi.json` specification and Scalar interactive API reference served at `/api/docs`.
- **Largo CLI Commands**: Added `tasks:list` (`--email`, `--status`, `--priority`, `--json`) and `tasks:create` (`--email`, `--title`, `--priority`, `--status`, `--project`) console commands.
- **Social Login (OAuth GitHub & Google)**: Integrated `go.laravel.com/auth/social` with nullable passwords, verified-email account linking, provider connect/disconnect guard in Settings, and OAuth buttons on Login & Register.
- **Active Browser Sessions Manager**: View database-backed sessions with device/browser summary, revoke individual sessions, or log out all other sessions from Settings.
- **Markdown Rendering & `@Mentions`**: Safe HTML-escaping Markdown renderer for task descriptions and comments, `@mention` autocomplete in the comment editor, in-app notifications, and email alerts (`mails.CommentMention`).
- **PostgreSQL Full-Text Search**: Full-text indexes on project descriptions, task descriptions, and comment bodies powered by `go.laravel.com/search` with strict tenant isolation.
- **OpenTelemetry Tracing**: Added `tracing.Start` spans across insights computation, workspace search, mention notifications, and webhook deliveries, with documented `OTEL_*` and OAuth env vars.
- **Playwright E2E Suite & CI Job**: Added `tests/e2e/workspace.spec.ts` and an automated `e2e` job in `.github/workflows/ci.yml`.

### Added — Phase I
- **Authentication & Collaboration Security**: Signed Email Verification, Forgot/Reset Password flows, crypto-hashed pending Project Invitation links, and comment deletion policies.
- **Versioned REST API (`/api/v1`) & Personal Access Tokens**: Scoped Bearer tokens (`read`, `write`, `exports`), rate-limited CRUD endpoints for projects/tasks/insights/exports, and `/api/health`.
- **Project Labels, Calendar View & Bulk Actions**: Many-to-many color-coded project labels, monthly calendar view (`/dashboard?view=calendar`), and transactional bulk task mutations (`POST /tasks/bulk`).
- **Durable Workflows**: Async CSV/JSON workspace exports and idempotent sprint rollovers monitored in `/automations`.
- **Caching, Observability & Release CD**: Event-driven cache invalidation for Insights and Dashboard KPIs, security headers middleware, slow-query warnings, structured `slog` audit listeners, and GHCR multi-arch release workflow.
