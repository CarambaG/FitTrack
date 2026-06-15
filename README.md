# FitTrack

Production-like microservice backend platform in Go for workout planning, workout tracking, progress analytics and recommendations.

## Architecture

Monorepo layout:

- `services/api-gateway` - single client entry point, JWT verification through Auth Service gRPC, CORS, logging, rate limiting and reverse proxy routing.
- `services/auth-service` - registration, login, access/refresh token generation, password hashing and sessions.
- `services/user-profile-service` - user training profile.
- `services/exercise-service` - exercise catalog with filters.
- `services/workout-plan-service` - workout plans and assignment foundation.
- `services/workout-tracking-service` - workout creation, history, lookup, completion and `workout.completed` publishing.
- `services/progress-analytics-service` - idempotent workout event processing and user stats.
- `services/recommendation-service` - load recommendations based on goal/volume input.
- `services/notification-service` - event-driven notifications.
- `services/file-service` - S3/MinIO file metadata.
- `services/audit-service` - important user/admin actions audit log.
- `pkg` - shared JSON, JWT, pgxpool, event envelope, middleware, logging and HTTP server helpers.
- `proto` - gRPC and event contracts. The current synchronous gRPC path is `api-gateway -> auth-service` for `ValidateToken`.
- `deploy` - Docker/Prometheus/Kubernetes deployment artifacts.
- `docs/openapi.yaml` - API Gateway OpenAPI contract.

Each service has `cmd`, `internal/app`, `internal/config`, `internal/handler`, `internal/service`, `internal/repository`, `internal/model`, `migrations`, `Dockerfile` and its own `go.mod`.

## Local Infrastructure

Start dependencies and services:

```powershell
docker compose up --build
```

The compose file starts PostgreSQL, Redis, RabbitMQ, MinIO, Prometheus, Grafana, all FitTrack services and the static web console.

Open the interface:

```text
http://localhost:5173
```

You can also run only the static frontend without Docker:

```powershell
cd frontend
node dev-server.mjs
```

Then open `http://localhost:5174`.

For a fresh PostgreSQL volume, Docker Compose applies `deploy/docker/init.sql` automatically. If PostgreSQL was already initialized before this file existed, recreate the local volume:

```powershell
docker compose down -v
docker compose up --build
```

Apply migrations with `golang-migrate` before starting service traffic. Example:

```powershell
migrate -path services/auth-service/migrations -database "postgres://fittrack:fittrack@localhost:5432/fittrack?sslmode=disable" up
migrate -path services/workout-tracking-service/migrations -database "postgres://fittrack:fittrack@localhost:5432/fittrack?sslmode=disable" up
```

Repeat for each service migration folder.

## Ports

- API Gateway: `8080`
- Auth: `8081`
- Auth gRPC: `9081`
- User Profile: `8082`
- Exercise: `8083`
- Workout Plan: `8084`
- Workout Tracking: `8085`
- Progress Analytics: `8086`
- Recommendation: `8087`
- Notification: `8088`
- File: `8089`
- Audit: `8090`
- Frontend: `5173`
- Prometheus: `9090`
- Grafana: `3000`
- RabbitMQ UI: `15672`
- MinIO console: `9001`

## Main Flow

Register:

```powershell
curl -X POST http://localhost:8080/api/v1/auth/register `
  -H "Content-Type: application/json" `
  -d "{\"email\":\"user@example.com\",\"password\":\"secret123\",\"name\":\"Alex\"}"
```

Create profile:

```powershell
curl -X PUT http://localhost:8080/api/v1/profiles/me `
  -H "Authorization: Bearer <access_token>" `
  -H "Content-Type: application/json" `
  -d "{\"name\":\"Alex\",\"age\":30,\"height_cm\":180,\"weight_kg\":82,\"goal\":\"strength\",\"level\":\"intermediate\",\"equipment\":[\"barbell\"],\"limitations\":[]}"
```

Create workout:

```powershell
curl -X POST http://localhost:8080/api/v1/workouts `
  -H "Authorization: Bearer <access_token>" `
  -H "Content-Type: application/json" `
  -d "{\"title\":\"Leg day\",\"exercises\":[{\"exercise_id\":1,\"exercise_name\":\"Barbell Squat\",\"sets\":[{\"weight_kg\":100,\"reps\":5,\"completed\":true}]}]}"
```

Complete workout:

```powershell
curl -X POST http://localhost:8080/api/v1/workouts/1/complete `
  -H "Authorization: Bearer <access_token>"
```

Completion publishes a `workout.completed` event envelope containing `id`, `type`, `occurred_at`, `user_id` and `payload`. In this implementation the publisher is a structured log publisher, while RabbitMQ is included in the deployment stack and the event contract is defined under `proto/events.proto`.

## Observability

Each service exposes:

- `GET /health`
- `GET /ready`
- `GET /live`
- `GET /metrics`

Logs are JSON via `slog`. The middleware propagates `X-Request-ID` and logs incoming request metadata. Prometheus scrapes `/metrics` endpoints from the services.

## Security

- JWT authorization with role claim.
- API Gateway validates JWT tokens through Auth Service over gRPC before proxying protected requests.
- RBAC helper in `pkg/middleware`.
- Password hashes use bcrypt.
- SQL uses pgx parameter binding.
- Secrets are read from environment variables and represented as Kubernetes Secrets.
- Services use isolated PostgreSQL schemas and do not query other services' tables.

## Tests

Use a workspace-local Go cache on Windows if the default cache is restricted:

```powershell
$env:GOCACHE='D:\Golang Project\fittrack\.tmp\go-build'
go test ./pkg/... ./services/api-gateway/... ./services/auth-service/... ./services/user-profile-service/... ./services/exercise-service/... ./services/workout-plan-service/... ./services/workout-tracking-service/... ./services/progress-analytics-service/... ./services/recommendation-service/... ./services/notification-service/... ./services/file-service/... ./services/audit-service/...
```
