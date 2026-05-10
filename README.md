# Adaptive Zero Trust IAM Engine

A production-style Identity and Access Management IAM backend built with Golang, Gin, PostgreSQL, JWT authentication, RBAC, adaptive risk evaluation, audit logging, and Docker.

---

## Features

### Authentication and Authorization
- User signup and login
- Admin signup and login
- JWT-based authentication
- Password hashing with bcrypt
- Role-Based Access Control RBAC
- Protected APIs using middleware

### Adaptive Zero Trust Security
- Risk-based access decision engine
- Dynamic ALLOW, REQUIRE_MFA, and DENY responses
- Device trust evaluation
- Failed login attempt detection
- Sensitive resource protection

### Audit and Monitoring
- Persistent audit logging
- PostgreSQL-backed audit trails
- Timestamped security events
- Admin-only audit log access

### Infrastructure
- PostgreSQL integration
- Dockerized backend
- Docker Compose setup
- Environment variable support

---

## Tech Stack

- Golang
- Gin Framework
- PostgreSQL
- Docker
- Docker Compose
- JWT
- bcrypt

---

## Project Structure

```bash
adaptive-zero-trust-iam-engine/
│
├── cmd/
│   └── api/
│       └── main.go
│
├── internal/
│   ├── audit/
│   │   ├── handler.go
│   │   ├── logger.go
│   │   └── model.go
│   │
│   ├── auth/
│   │   ├── jwt.go
│   │   ├── middleware.go
│   │   └── password.go
│   │
│   ├── db/
│   │   ├── migrations.go
│   │   └── postgres.go
│   │
│   ├── risk/
│   │   ├── engine.go
│   │   ├── handler.go
│   │   └── model.go
│   │
│   └── users/
│       ├── handler.go
│       └── model.go
│
├── Dockerfile
├── docker-compose.yml
├── go.mod
├── go.sum
├── .gitignore
└── README.md
```

---

## Architecture Flow

```text
Client / Postman
      |
      v
Gin API Server
      |
      v
Authentication Middleware
      |
      v
JWT Validation
      |
      v
RBAC Authorization
      |
      v
Risk Engine
      |
      v
Audit Logger
      |
      v
PostgreSQL
```

---

## API Endpoints

### Health Check

```http
GET /health
```

Purpose: Verifies that the API server is running.

---

### User Signup

```http
POST /signup
```

Request body:

```json
{
  "email": "user@example.com",
  "password": "123456"
}
```

Purpose: Creates a normal USER account and stores the hashed password in PostgreSQL.

---

### Admin Signup

```http
POST /admin/signup
```

Request body:

```json
{
  "email": "admin@example.com",
  "password": "admin123"
}
```

Purpose: Creates an ADMIN account and stores the hashed password in PostgreSQL.

---

### Login

```http
POST /login
```

Request body:

```json
{
  "email": "user@example.com",
  "password": "123456"
}
```

Response:

```json
{
  "message": "Login successful",
  "token": "JWT_TOKEN_HERE"
}
```

Purpose: Authenticates the user and returns a JWT token.

---

### User Profile

```http
GET /profile
```

Headers:

```http
Authorization: Bearer JWT_TOKEN_HERE
```

Purpose: Protected route. Requires a valid JWT token.

---

### Admin Dashboard

```http
GET /admin/dashboard
```

Headers:

```http
Authorization: Bearer ADMIN_JWT_TOKEN_HERE
```

Purpose: Admin-only route. Requires valid JWT and ADMIN role.

---

### Access Decision

```http
POST /access/decision
```

Headers:

```http
Authorization: Bearer JWT_TOKEN_HERE
```

Request body:

```json
{
  "user_id": "1",
  "location": "Michigan",
  "device_trusted": false,
  "failed_attempts": 3,
  "resource": "admin-dashboard"
}
```

Example response:

```json
{
  "decision": "DENY",
  "risk_score": 90,
  "reasons": [
    "Untrusted device",
    "Multiple failed login attempts",
    "Sensitive admin resource requested"
  ]
}
```

Purpose: Evaluates risk signals and returns ALLOW, REQUIRE_MFA, or DENY.

---

### Audit Logs

```http
GET /audit/logs
```

Headers:

```http
Authorization: Bearer ADMIN_JWT_TOKEN_HERE
```

Example response:

```json
{
  "logs": [
    {
      "user_id": "1",
      "resource": "admin-dashboard",
      "decision": "DENY",
      "risk_score": 90,
      "reasons": [
        "Untrusted device",
        "Multiple failed login attempts",
        "Sensitive admin resource requested"
      ],
      "timestamp": "2026-05-10T03:10:24Z"
    }
  ]
}
```

Purpose: Fetches persisted audit logs from PostgreSQL. Admin access required.

---

## Running Locally

### Clone Repository

```bash
git clone https://github.com/vivekreddy433/adaptive-zero-trust-iam-engine.git
cd adaptive-zero-trust-iam-engine
```

### Start App and PostgreSQL with Docker

```bash
docker compose up --build
```

The API will run on:

```text
http://localhost:8080
```

---

## Environment Variables

Create a `.env` file locally:

```env
DB_HOST=localhost
DB_PORT=5432
DB_USER=iam_user
DB_PASSWORD=iam_password
DB_NAME=iam_db
JWT_SECRET=super-secret-key-change-later
```

Note: `.env` is ignored by Git and should not be committed.

---

## Database

PostgreSQL runs through Docker Compose.

Tables are created automatically on app startup:

- users
- audit_logs

---

## Security Concepts Demonstrated

- Password hashing using bcrypt
- JWT token generation
- JWT middleware validation
- Role-based access control
- Admin-only authorization
- Adaptive risk scoring
- Audit trail persistence
- Dockerized PostgreSQL backend
- Environment-based configuration

---

## Risk Scoring Logic

```text
Untrusted device: +30
Failed login attempts >= 3: +40
Sensitive admin resource: +20
```

Decision thresholds:

```text
0 - 39: ALLOW
40 - 69: REQUIRE_MFA
70+: DENY
```

---

## Example Use Case

A user attempts to access the admin dashboard from an untrusted device after multiple failed login attempts.

The system evaluates:

```text
Untrusted device = +30
Failed attempts = +40
Admin dashboard = +20
Total risk score = 90
Decision = DENY
```

The event is then stored in PostgreSQL audit logs.

---

## Future Enhancements

- OAuth2 and OpenID Connect
- MFA verification flow
- Redis-based rate limiting
- Device fingerprinting
- Swagger/OpenAPI documentation
- Kubernetes deployment
- CI/CD pipeline
- Prometheus metrics
- Centralized logging
- Cloud deployment on AWS or GCP

---

## Author

Vivekananda Reddy