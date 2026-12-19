# Deploying Largo in Production

This guide covers deploying **Largo** (`v1.1.0`) using the prebuilt multi-arch GHCR image (`ghcr.io/rachmadep/largo:v1.1.0`), Docker Compose + Caddy TLS, or Fly.io.

## 1. Required Environment Variables

Start from `.env.example` and generate a strong application key:

```bash
cp .env.example .env
go run . key:generate
```

Key production values:

| Variable | Example / Notes |
| --- | --- |
| `APP_ENV` | `production` |
| `APP_DEBUG` | `false` |
| `APP_URL` | `https://largo.yourdomain.com` |
| `APP_KEY` | Generated 32-byte base64 key |
| `DATABASE_URL` | `postgres://user:pass@host:5432/largo?sslmode=require` |
| `BROADCAST_CONNECTION` | `reverb` (with `REVERB_*` keys set) |
| `MAIL_MAILER` | `resend` (with `RESEND_API_KEY`) or SMTP |
| `OTEL_EXPORTER_OTLP_ENDPOINT` | Optional OpenTelemetry OTLP collector URL |
| `GITHUB_CLIENT_ID` / `GITHUB_CLIENT_SECRET` | Optional GitHub OAuth sign-in |
| `GOOGLE_CLIENT_ID` / `GOOGLE_CLIENT_SECRET` | Optional Google OAuth sign-in |

## 2. Docker Compose + Caddy (HTTPS)

1. Point your domain DNS `A`/`AAAA` record to the server.
2. Start PostgreSQL, migrations, app, queue worker, Reverb, and scheduler:

   ```bash
   docker compose -f compose.prod.yaml up -d --build
   ```

3. Run Caddy in front using [deploy/Caddyfile](../deploy/Caddyfile) with `LARGO_DOMAIN=largo.yourdomain.com`. Caddy automatically provisions Let's Encrypt TLS and routes `/app/*` to Reverb (`:8085`) and everything else to Largo (`:8000`).

## 3. Fly.io Deployment

1. Attach a Fly Postgres database and set secrets:

   ```bash
   fly secrets set APP_KEY="base64:..." APP_URL="https://largo-app.fly.dev"
   ```

2. Deploy using [deploy/fly.toml](../deploy/fly.toml):

   ```bash
   fly deploy -c deploy/fly.toml
   ```

   Migrations run automatically via `release_command = "/app/largo migrate --force"`, and health checks poll `GET /api/health`.

## 4. Database Backups & Operations

- **Health check:** `GET /api/health` verifies PostgreSQL and cache connectivity.
- **OpenAPI docs:** `GET /api/docs` (Scalar) & `GET /api/openapi.json`.
- **PostgreSQL backup:**
  ```bash
  pg_dump "$DATABASE_URL" | gzip > largo-backup-$(date +%F).sql.gz
  ```
- **Recurring tasks CLI:** `largo tasks:recurring --sync`
- **Task management CLI:** `largo tasks:list --email you@example.com --json`
