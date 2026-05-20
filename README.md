# Socio

A Go-based social media backend built with Fiber, GORM, and PostgreSQL.

## Overview

`Socio` is a lightweight social media API server that supports:
- user creation and retrieval
- nested post creation and retrieval per user
- friendship creation and retrieval
- delete operations for users, posts, and friendships

The application uses `gorm` for database access, `fiber` for HTTP routing, and supports automatic migration during startup.

## Features

- RESTful API under `/socio`
- User management
- User posts management
- Friendship relationships
- Postgres database connection
- Cache + notification bootstrapping via internal packages

## Architecture

- `cmd/main.go` - application entrypoint
- `cmd/app/app.go` - service setup and startup logic
- `internals/server` - Fiber app initialization, error handling, route registration
- `routes/` - HTTP route definitions for users, posts, friendships
- `controllers/` - request handling and response logic
- `services/` - core business workflows and domain orchestration
- `models/` - database model operations using GORM
- `internals/database` - PostgreSQL connection setup
- `internals/config` - database migration and configuration utilities
- `internals/cache` - Redis cache connection
- `internals/notifications` - notification system skeleton

## API Endpoints

All endpoints are served under the `/socio` base path.

### Users

- `POST /socio/users/` - create a new user
- `GET /socio/users/` - get all users
- `GET /socio/users/:id` - get user by ID
- `DELETE /socio/users/:id` - delete a user by ID

### Posts

- `POST /socio/users/:id/posts/` - create a post for a user
- `GET /socio/users/:id/posts/` - list posts for a user
- `DELETE /socio/users/:id/posts/:post_id` - delete a post

### Friendships

- `POST /socio/friends/` - create a friendship
- `GET /socio/friends/:id` - get friendship details by ID
- `DELETE /socio/friends/:id` - delete a friendship by ID

## Running Locally

1. Install Go 1.24 or newer.
2. Ensure PostgreSQL is running and accessible.
3. Start the server:

```bash
go run ./cmd/main.go
```

The server will start on `http://localhost:3015` unless `PORT` is set.

## Dependencies

- `github.com/gofiber/fiber/v2`
- `gorm.io/gorm`
- `gorm.io/driver/postgres`
- `github.com/redis/go-redis/v9`
- `github.com/go-playground/validator/v10`

## Notes

- The app currently uses environment configuration for the database connection.
- `internals/config.Automigration()` performs database migrations on startup.
- `internals/cache` and `internals/notifications` are initialized during startup and can be extended for cache-backed features.
