# Changelog

## v1.1.0
- Added `POST /api/tasks/batch` and `PUT /api/notes/{id}`
- Added `BenchmarkSearch`

## v1.0.0
- Full REST API (`/api/tasks`, `/api/notes`, `/api/search`, `/api/export`)
- Live `SIGHUP` secret reload via `keykaav run --watch`
- Structured JSON logging, rate limiting, security headers, CI, Dockerfile, OpenAPI 3.1

## v0.2.0
- Reverted public cache headers and enforced `Cache-Control: no-store`

## v0.1.0
- Core config, persistent task store, Bearer auth, notes store, middleware stack, `/readyz`, `/metrics`
