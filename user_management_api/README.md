# User Management API

Go REST API for user management with MongoDB, JWT authentication, unit tests, Docker Compose, and optional gRPC support.

## 1. Setup And Execution Instructions

Prerequisites:

- Go 1.25+
- Docker and Docker Compose
- MongoDB, only if running locally without Docker Compose

Docker Compose is the recommended way to run this project because it starts both the API and MongoDB with the expected service names and environment variables.

```bash
cp .env.example .env
docker-compose up --build
```

Services:

- HTTP API: `http://localhost:8080`
- gRPC: `localhost:50051`
- MongoDB: `localhost:27017`

Health check:

```bash
curl http://localhost:8080/health
```

For local development without Docker Compose, start MongoDB manually with the same default credentials, then run:

```bash
go run ./cmd/api
```

Use environment variables only when your local settings differ from the defaults.

Run tests:

```bash
go test ./...
```

Main environment variables:

- `PORT`
- `GRPC_PORT`
- `MONGO_URI`
- `MONGO_DATABASE`
- `JWT_SECRET`
- `JWT_ACCESS_TOKEN_EXPIRES_HOURS`
- `LOG_FORMAT`

See `.env.example` for the full list.

## 2. JWT Guide

Register a user or login with email and password. The login endpoint returns an access token:

```json
{
  "success": true,
  "message": "login successful",
  "data": {
    "access_token": "<access_token>"
  }
}
```

Use the token with protected endpoints:

```http
Authorization: Bearer <access_token>
```

Protected endpoints:

- `GET /api/v1/users`
- `GET /api/v1/users/{id}`
- `PATCH /api/v1/users/{id}`
- `DELETE /api/v1/users/{id}`

Tokens are signed with `HS256` using `JWT_SECRET`.

## 3. Sample API Requests And Responses

Sample requests are available in `test_api.http`.

The file includes:

- register
- login
- list users
- get user by ID
- update user
- delete user

Successful responses follow this shape:

```json
{
  "success": true,
  "message": "user retrieved successfully",
  "data": {}
}
```

Error responses follow this shape:

```json
{
  "success": false,
  "message": "Bad Request",
  "error": {
    "message": "email format is invalid"
  }
}
```

## 4. Assumptions And Design Decisions

### Application Boundaries

The code is organized around the user use cases instead of around frameworks. HTTP and gRPC handlers only translate transport-level input/output, while `UserService` owns the business flow such as registering, logging in, updating, and deleting users. Persistence is accessed through `UserRepository`, so the service layer does not depend on MongoDB-specific APIs.

### Request And Error Handling

Handlers validate request data before calling the service layer, then map application errors to HTTP responses in one place. This keeps endpoint behavior consistent and makes it clear which errors are client mistakes, authentication failures, not-found cases, or internal failures.

### Authentication And Security

Passwords are never stored as plain text. Registration hashes the password before persistence, and login compares the submitted password against the stored hash. Protected endpoints are kept behind JWT middleware, so authorization is applied at the routing boundary before the request reaches user operations.

### Data Consistency

Email uniqueness is enforced at the database level with a unique index instead of only checking in application code. This avoids race conditions where two concurrent requests try to create the same email at the same time.

### Test Strategy

Unit tests focus on the service/use-case layer because that is where the main business behavior lives. MongoDB is replaced by a mock repository, which keeps tests fast, deterministic, and runnable with `go test ./...` without external services. Handler-level gRPC tests check request mapping and status-code conversion without opening a real network port.

### Operational Decisions

The application reads runtime settings from environment variables and supports graceful shutdown so HTTP, gRPC, MongoDB, and the background worker can stop cleanly. Docker Compose is kept simple for coding-test setup, using MongoDB's root user with `authSource=admin` rather than adding a separate database initialization flow.
