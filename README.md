# URL Shortener API

A REST API built in Go for shortening URLs, with JWT authentication, Redis caching, rate limiting, click tracking, and optional URL expiry.

## Features

- Shorten long URLs into short codes (random or custom alias)
- Redirect from short code to original URL
- User registration and login with JWT authentication
- Authenticated users can view, manage, and delete their own URLs
- Anonymous shortening supported, with rate limiting per IP
- Click tracking for analytics (total clicks per URL)
- Optional expiry for shortened URLs
- Redis cache-aside pattern for fast redirects

## Tech stack

- **Language:** Go
- **Web framework:** Gin
- **Database:** MySQL
- **Cache:** Redis
- **Auth:** JWT (golang-jwt)
- **Password hashing:** bcrypt

## Project structure

```
url-shortener/
├── cmd/
│   └── main.go
├── internal/
│   ├── handler/
│   ├── service/
│   ├── repository/
│   ├── cache/
│   ├── model/
│   └── middleware/
├── pkg/
│   └── utils/
├── config/
├── migrations/
├── .env
└── go.mod
```

## Setup and run locally

### Prerequisites

- Go 1.21+
- MySQL
- Redis

### 1. Clone the repository

```bash
git clone https://github.com/KD4-80165/url-shortener.git
cd url-shortener
```

### 2. Install dependencies

```bash
go mod tidy
```

### 3. Create the database

```bash
mysql -u root -p -e "CREATE DATABASE url_shortener;"
```

### 4. Run migrations

```bash
mysql -u root -p url_shortener < migrations/001_init.sql
```

### 5. Configure environment variables

Create a `.env` file in the project root:

```env
APP_PORT=8080

DB_HOST=localhost
DB_PORT=3306
DB_USER=root
DB_PASSWORD=yourpassword
DB_NAME=url_shortener

REDIS_HOST=localhost
REDIS_PORT=6379

JWT_SECRET=your_super_secret_key
BASE_URL=http://localhost:8080
```

### 6. Run the server

```bash
go run cmd/main.go
```

Server starts on `http://localhost:8080`.

## API endpoints

### Auth

#### Register

```
POST /api/register
```

Request body:
```json
{
  "email": "test@gmail.com",
  "password": "123456"
}
```

Response:
```json
{
  "success": true,
  "message": "registered successfully"
}
```

#### Login

```
POST /api/login
```

Request body:
```json
{
  "email": "test@gmail.com",
  "password": "123456"
}
```

Response:
```json
{
  "success": true,
  "message": "login successful",
  "data": {
    "token": "eyJhbGc...",
    "user": {
      "id": 1,
      "email": "test@gmail.com"
    }
  }
}
```

### URLs

#### Shorten a URL

```
POST /api/shorten
```

Works with or without authentication. If an `Authorization: Bearer <token>` header is sent, the URL is linked to the user's account. Anonymous requests are rate limited to 10 per hour per IP.

Request body:
```json
{
  "long_url": "https://www.google.com",
  "custom_code": "mygoogle",
  "expires_at": "2026-12-31T23:59:59Z"
}
```

`custom_code` and `expires_at` are optional.

Response:
```json
{
  "success": true,
  "message": "url shortened successfully",
  "data": {
    "short_url": "localhost:8080/mygoogle",
    "short_code": "mygoogle",
    "long_url": "https://www.google.com",
    "expires_at": "2026-12-31T23:59:59Z"
  }
}
```

#### Redirect to original URL

```
GET /:code
```

Visiting `http://localhost:8080/mygoogle` in a browser redirects to the original long URL and logs the click.

#### Get my URLs

```
GET /api/urls
```

Requires `Authorization: Bearer <token>` header. Returns all URLs created by the logged-in user.

Response:
```json
{
  "success": true,
  "message": "urls fetched successfully",
  "data": [
    {
      "id": 1,
      "user_id": 1,
      "long_url": "https://www.google.com",
      "short_code": "mygoogle",
      "expires_at": null,
      "created_at": "2026-06-07T17:43:09Z"
    }
  ]
}
```

#### Delete a URL

```
DELETE /api/urls/:code
```

Requires `Authorization: Bearer <token>` header. Only the owner can delete their URL.

Response:
```json
{
  "success": true,
  "message": "url deleted successfully"
}
```

#### Get click stats for a URL

```
GET /api/urls/:code/stats
```

Requires `Authorization: Bearer <token>` header.

Response:
```json
{
  "success": true,
  "message": "stats fetched successfully",
  "data": {
    "short_code": "mygoogle",
    "total_clicks": 42
  }
}
```

## Architecture

The project follows a layered architecture:

```
Handler  →  Service  →  Repository  →  MySQL
                     →  Cache       →  Redis
```

- **Handler** — parses HTTP requests and returns responses (Gin)
- **Service** — business logic, validation, orchestration
- **Repository** — MySQL queries
- **Cache** — Redis operations

### Caching strategy

Redirects use a cache-aside pattern:

1. Check Redis for the short code
2. On cache hit, return immediately
3. On cache miss, fetch from MySQL, store in Redis with a TTL, then return

If a URL has an expiry date, the Redis TTL matches it so the cache and database stay in sync.

### Authentication

JWT-based, stateless authentication. Tokens are signed with HS256 and expire after 24 hours. Passwords are hashed with bcrypt before being stored.

### Rate limiting

Anonymous requests to `/api/shorten` are limited to 10 per hour per IP address, implemented using Redis `INCR` and `EXPIRE`.
