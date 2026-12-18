# Stage 1: Build Vite + Svelte + Tailwind frontend assets
FROM node:24-alpine AS assets

WORKDIR /src

COPY package.json package-lock.json ./
RUN npm ci

COPY vite.config.ts svelte.config.js tsconfig.json ./
COPY resources ./resources
COPY public ./public

RUN npm run build

# Stage 2: Compile static Go binary (embeds views from resources/)
FROM golang:1.27-alpine AS builder

WORKDIR /src

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/largo .

# Stage 3: Minimal production runtime
FROM alpine:3.21

RUN apk add --no-cache ca-certificates tzdata curl \
    && addgroup -S largo \
    && adduser -S -G largo largo

WORKDIR /app

COPY --from=builder /out/largo /app/largo
COPY --from=assets /src/public /app/public

RUN mkdir -p \
    /app/storage/app/private \
    /app/storage/app/public \
    /app/storage/framework/sessions \
    /app/storage/logs \
    && chown -R largo:largo /app

USER largo

EXPOSE 8000 8085

HEALTHCHECK --interval=30s --timeout=5s --start-period=10s --retries=3 \
    CMD curl -fsS http://127.0.0.1:8000/up || exit 1

ENTRYPOINT ["/app/largo"]
CMD ["serve", "--host", "0.0.0.0", "--port", "8000"]
