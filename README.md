# Secure Web App (Leg Day)

A small full-stack example web application that demonstrates practical web security practices (authentication, rate limiting, structured logging) using a Go backend and a static HTML/JavaScript frontend.

## Stack
- Languages: Go (backend), HTML + JavaScript (frontend)
- Runtime: Go HTTP server
- Notable patterns: middleware for auth/rate limiting/logging, services → repositories → models layering

## Key features
- Authentication middleware to protect endpoints
- Rate limiting middleware to mitigate abuse
- Structured request logging
- Clear separation of concerns: controllers → services → repositories → models
- Dockerfile for containerized backend

## Repo layout

```
Leg Day - Application Design Specification.docx            (design specification)
LegDay - Application Description and Use Cases.docx       (description & use cases)
LegDay - Application Requirements Specification.docx     (requirements)
LegDay - Build and Setup Guide.docx                       (build & setup instructions)
LegDay - User Guide.docx                                  (end-user guide)

backend/               Go backend
  Dockerfile           container image build for backend
  go.mod, go.sum       Go module files
  main.go              application entrypoint
  controllers/         HTTP handlers / routing (controllers.go)
  middleware/          auth.go, logging.go, rate_limit.go
  models/              data models (models.go)
  repositories/        DB access layer (repositories.go)
  services/            business logic (services.go)
  tests/               backend tests

frontend/              static frontend
  index.html
  login.html
  register.html
  sessions.html
  workouts.html
  exercises.html
  js/
    sessions.js
    workouts.js
    exercises.js
```

How it fits together:
- The frontend is a static UI that talks to the Go backend API. Controllers handle HTTP requests, call services for business logic, and services use repositories for data access. Middleware enforces authentication, rate limiting, and logging.

## How to run

Prerequisites: Go (1.20+), Docker (optional), and a database if configured.

Run backend locally:

```bash
cd backend
go run .
```

Build and run with Docker:

```bash
docker build -t secure-web-app-backend -f backend/Dockerfile backend

docker run -p 8080:8080 \
  -e PORT=8080 \
  -e DATABASE_URL="postgres://user:pass@host:5432/db" \
  -e JWT_SECRET="your_jwt_secret" \
  secure-web-app-backend
```

Serve frontend (static):

```bash
cd frontend
python3 -m http.server 8000
# open http://localhost:8000/index.html
```

Run backend tests:

```bash
cd backend
go test ./...
```

## Environment variables (examples)
- PORT — HTTP listen port (e.g. 8080)
- DATABASE_URL — database connection string
- JWT_SECRET — secret key used by authentication middleware
- RATE_LIMIT — requests per minute (if configured)
- LOG_LEVEL — debug/info/warn

## Documentation (one-line summaries)
- Leg Day - Application Design Specification.docx — Detailed architecture and design decisions for the application.
- LegDay - Application Description and Use Cases.docx — Describes the application's purpose and user-facing use cases.
- LegDay - Application Requirements Specification.docx — Functional and non-functional requirements for the project.
- LegDay - Build and Setup Guide.docx — Step-by-step build and deployment/setup instructions.
- LegDay - User Guide.docx — Instructions for end users on how to use the application.

