# Fiber + MySQL Auth CRUD Boilerplate

Simple Go boilerplate using Fiber and MySQL with:

- Signup
- Login
- Logout
- Protected Dashboard
- Basic protected CRUD (`tasks`)

## Tech Stack

- Go
- Fiber (`github.com/gofiber/fiber/v2`)
- JWT auth
- GORM + MySQL

## Project Structure

```
.
├── config
│   └── config.go
├── database
│   └── mysql.go
├── handlers
│   ├── auth_handler.go
│   ├── dashboard_handler.go
│   └── task_handler.go
├── middleware
│   └── jwt_middleware.go
├── models
│   ├── task.go
│   └── user.go
├── routes
│   └── routes.go
├── .env.example
├── go.mod
└── main.go
```

## Setup

1. Install Go (1.22+)
2. Create MySQL database:

```sql
CREATE DATABASE fiber_auth_boilerplate;
```

3. Copy env file:

```bash
cp .env.example .env
```

4. Install dependencies:

```bash
go mod tidy
```

5. Run app:

```bash
go run .
```

Server starts at `http://localhost:3000`.

## API Endpoints

### Public

- `GET /health`
- `POST /api/v1/auth/signup`
- `POST /api/v1/auth/login`

### Protected (JWT cookie or `Authorization: Bearer <token>`)

- `POST /api/v1/auth/logout`
- `GET /api/v1/dashboard`

#### Tasks CRUD (protected)

- `POST /api/v1/tasks`
- `GET /api/v1/tasks`
- `GET /api/v1/tasks/:id`
- `PUT /api/v1/tasks/:id`
- `DELETE /api/v1/tasks/:id`

## Example Request Bodies

Signup:

```json
{
  "name": "Sol",
  "email": "sol@example.com",
  "password": "12345678"
}
```

Login:

```json
{
  "email": "sol@example.com",
  "password": "12345678"
}
```

Create task:

```json
{
  "title": "Learn Fiber",
  "description": "Build auth and CRUD APIs",
  "done": false
}
```
