# kk-sandbox-app

A Go REST microservice for tasks and team notes built to exercise live Keykaav governance, runtime secret delivery (`keykaav run --watch`), and zero-downtime Blast Radius rotation.

## Features
- Live-reloading `APP_API_KEY` via `KEYKAAV_ENV_FILE` + `SIGHUP` (`internal/config`)
- Constant-time Bearer / `X-API-Key` authentication (`internal/auth`)
- Atomic file-backed Task & Note repositories (`internal/store`, `internal/notes`)
- Structured JSON logging, per-IP rate limiting, CORS & security headers (`internal/middleware`)
- `/healthz`, `/readyz`, `/status`, `/metrics`, `/api/tasks`, `/api/notes`, `/api/search`, `/api/export`

## Running with Keykaav Runtime Delivery
```bash
KEYKAAV_URL=https://keykaav.example.com \
KEYKAAV_SERVICE_TOKEN_FILE=/run/secrets/sandbox-app.tok \
./deploy/run-with-keykaav.sh
```
