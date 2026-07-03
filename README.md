# Go Users REST API

A high-performance RESTful Web API developed in **Go**, integrated with **PostgreSQL**, and containerized using **Docker**. This project is a Go port built with [GitHub Spec Kit](https://github.com/github/spec-kit) spec-driven development.

## Features

- RESTful CRUD operations for a `users` entity
- Layered architecture (handler → service → repository)
- PostgreSQL persistence with SQL migrations
- BCrypt password hashing (`passwordHash` in JSON responses)
- Role-based user model (`USER`, `ADMIN`)
- Automatic `createdAt` timestamp on create
- Input validation with consistent JSON error responses
- Automated unit tests (`go test ./...`)
- Docker Compose for local development

## Tech Stack

| Layer        | Technology        |
|--------------|-------------------|
| Language     | Go 1.22+          |
| HTTP         | chi router        |
| Database     | PostgreSQL 16     |
| Driver       | pgx/v5            |
| Security     | BCrypt            |
| Testing      | testify           |
| Containers   | Docker Compose    |
| Spec workflow| GitHub Spec Kit   |

## Data Model

| Column     | Type        | Notes                    |
|------------|-------------|--------------------------|
| id         | SERIAL PK   | Auto-increment           |
| name       | VARCHAR     | User display name        |
| email      | VARCHAR     | Unique email             |
| password   | VARCHAR     | BCrypt hash              |
| role       | VARCHAR     | `USER` or `ADMIN`        |
| created_at | TIMESTAMPTZ | Set at creation time     |

## Prerequisites

- **Go 1.22+**
- **Docker** and **Docker Compose** (recommended)
- **PostgreSQL 16** (if running locally without Docker)
- **Cursor** (optional — for Spec Kit slash commands)

## Getting Started

### 1. Clone the repository

```bash
git clone https://github.com/lj-soares-eng/go-api.git
cd go-api
```

### 2. Run with Docker (recommended)

```bash
docker compose up --build
```

The API runs at **http://localhost:8080**. PostgreSQL is available on port **5432**.

### 3. Configure the application (local run)

Copy the example environment file and adjust as needed:

```bash
cp .env.example .env
export DB_USERNAME=postgres
export DB_PASSWORD=postgres
export DB_HOST=localhost
export DB_PORT=5432
export DB_NAME=goapi
```

Apply migrations once:

```bash
make migrate
```

Run the API:

```bash
make run
```

## API Endpoints

| Method | Endpoint          | Description    |
|--------|-------------------|----------------|
| GET    | `/health`         | Health check   |
| GET    | `/api/users`      | List all users |
| GET    | `/api/users/{id}` | Get user by id |
| POST   | `/api/users`      | Create user    |
| PUT    | `/api/users/{id}` | Update user    |
| DELETE | `/api/users/{id}` | Delete user    |

### Example: Create user

```bash
curl -X POST http://localhost:8080/api/users \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Jane Doe",
    "email": "jane@example.com",
    "password": "your-secure-password",
    "role": "USER"
  }'
```

Passwords are hashed with BCrypt. Responses include `passwordHash` on success; plain `password` is never returned.

## Project Structure

```text
cmd/api/                  # Application entry point
internal/
  config/                 # Environment configuration
  dto/                    # Request/response DTOs
  handler/                # HTTP handlers (controllers)
  model/                  # Domain entities
  repository/             # PostgreSQL persistence
  service/                # Business logic
migrations/               # SQL migrations
specs/001-users-api/      # Spec Kit artifacts (spec, plan, tasks)
.specify/                 # Spec Kit templates and constitution
.cursor/skills/           # Spec Kit Cursor skills
```

## Testing

Run unit tests:

```bash
make test
```

Run integration tests (requires PostgreSQL):

```bash
INTEGRATION_TEST=1 go test -tags=integration ./internal/repository/...
```

## Spec-Driven Development

This project was bootstrapped with GitHub Spec Kit. Use these Cursor skills to extend features:

1. `/speckit-constitution` — project principles
2. `/speckit-specify` — define requirements
3. `/speckit-plan` — technical plan
4. `/speckit-tasks` — actionable tasks
5. `/speckit-implement` — execute implementation

Artifacts live in `specs/001-users-api/`.

## Security Notes

- Passwords are hashed with BCrypt before storage.
- GET responses may include `passwordHash` for demo/debug purposes.
- POST/PUT success responses never include plain-text passwords.
- Use HTTPS in production.

## License

MIT

## Author

Lucas Soares — [GitHub](https://github.com/lj-soares-eng)
