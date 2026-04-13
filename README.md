# TaskFlow API

A robust, containerized task management backend built with Go, Fiber, and GORM.

## 🛠 Tech Stack

- **Runtime**: [Go 1.22+](https://go.dev/)
- **Web Framework**: [Fiber v2](https://gofiber.io/)
- **ORM**: [GORM](https://gorm.io/) with PostgreSQL
- **Database**: [PostgreSQL](https://www.postgresql.org/)
- **Migrations**: [golang-migrate](https://github.com/golang-migrate/migrate)
- **Containerization**: [Docker](https://www.docker.com/) & [Docker Compose](https://docs.docker.com/compose/)
- **Logging**: [slog](https://pkg.go.dev/log/slog) (Structured Logging)

## Getting Started (Docker)

The fastest way to get started is using Docker Compose. It handles database initialization and migrations automatically.

```bash
# 1. Clone the repository
git clone <repo-url>
cd taskflow

# 2. Setup environment variables
cp .env.example .env

# 3. Spin up the stack
docker compose up --build
```

The API will be available at `http://localhost:8080`.

## Default Credentials

The API seeds a default user on startup for testing:
- **Email**: `test@example.com`
- **Password**: `password123`

## API Reference

### Auth
| Method | Endpoint | Description |
|--------|----------|-------------|
| POST | `/api/v1/auth/register` | Register new user |
| POST | `/api/v1/auth/login` | Login and get JWT token |

### Projects
| Method | Endpoint | Description |
|--------|----------|-------------|
| GET | `/api/v1/projects` | List projects (Owned OR Assigned) |
| POST | `/api/v1/projects` | Create a new project |
| GET | `/api/v1/projects/:id` | Get project details + tasks |
| PATCH | `/api/v1/projects/:id` | Update project (Name/Description) |
| DELETE | `/api/v1/projects/:id` | Delete project |
| GET | `/api/v1/projects/:id/stats` | **Project Stats** (by status/assignee) |

### Tasks
| Method | Endpoint | Description |
|--------|----------|-------------|
| POST | `/api/v1/projects/:id/tasks` | Create task |
| GET | `/api/v1/projects/:id/tasks` | List tasks in project |
| PATCH | `/api/v1/tasks/:id` | Update task (Full PATCH) |
| DELETE | `/api/v1/tasks/:id` | Delete task |

## Postman Collection

Import the [postman_collection.json](./postman_collection.json) into Postman to test the API endpoints.

## Permissions Logic

- **Projects**: Only the owner can Update/Delete. Anyone can View if they are the owner or have an assigned task.
- **Tasks (Update)**: Can be updated by the **Project Owner** OR the **Task Assignee**.
- **Tasks (Delete)**: Can be deleted by the **Project Owner** OR the **Task Creator**.

## Bonus Features

- **Pagination**: All list endpoints (`GET /projects`, `GET /projects/:id/tasks`) support query parameters:
    - `?page=n` (default: 1)
    - `?limit=n` (default: 10)
- **Filtering**: Task listing supports `?status=` and `?assignee=` filters.
- **Project Statistics**: `GET /projects/:id/stats` returns task counts grouped by:
    - **Status**: (todo, in_progress, done)
    - **Assignee**: Task distribution across team members.
- **Zero-Step Deployment**: Automated migrations and database-ready checks integrated into the Docker entrypoint.
