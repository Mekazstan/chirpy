# Chirpy - A Twitter-like API Service

A full-featured RESTful API service built with Go that mimics core Twitter functionality. This project was developed as part of my Go learning journey with [Boot.dev](https://boot.dev), focusing on building robust HTTP servers with modern web development practices.

## 🚀 Features

- **User Management**: Registration, authentication, and profile updates
- **Chirp System**: Create, read, update, and delete short messages (chirps)
- **JWT Authentication**: Secure token-based authentication system
- **Refresh Tokens**: Automatic token refresh with 60-day expiration
- **Membership Tiers**: Chirpy Red premium membership with webhook integration
- **Advanced Filtering**: Sort and filter chirps by author and date
- **Admin Dashboard**: Real-time metrics and monitoring
- **File Server**: Static file serving with hit tracking

## 🛠️ Tech Stack

- **Backend**: Go (Golang)
- **Database**: PostgreSQL with migrations
- **Authentication**: JWT + Argon2 password hashing
- **ORM**: SQLC for type-safe database operations
- **Containerization**: Docker & Docker Compose
- **Testing**: Built-in Go testing framework

## 📋 API Endpoints

### Authentication
- `POST /api/users` - Register new user
- `POST /api/login` - User login (returns access & refresh tokens)
- `POST /api/refresh` - Refresh access token
- `POST /api/revoke` - Revoke refresh token

### Chirps
- `GET /api/chirps` - Get all chirps (with sorting & filtering)
- `GET /api/chirps/{chirpID}` - Get specific chirp
- `POST /api/chirps` - Create new chirp (authenticated)
- `DELETE /api/chirps/{chirpID}` - Delete chirp (author only)

### Users
- `PUT /api/users` - Update user profile (authenticated)

### Admin
- `GET /admin/metrics` - View server statistics
- `POST /admin/reset` - Reset metrics (development only)

### Webhooks
- `POST /api/polka/webhooks` - Handle Chirpy Red membership upgrades

## 🚀 Quick Start

### Prerequisites
- Go 1.21+
- PostgreSQL
- Docker (optional)

### Installation

1. **Clone the repository**
   ```bash
   git clone https://github.com/Mekazstan/chirpy.git
   cd chirpy
   ```

2. **Set up environment variables**
   ```bash
   cp .env.example .env
   # Edit .env with your configuration
   ```

3. **Run with Docker (Recommended)**
   ```bash
   docker-compose up -d
   ```

4. **Or run locally**
   ```bash
   # Start PostgreSQL
   docker-compose up postgres -d
   
   # Run migrations
   goose -dir sql/schema postgres "$DB_URL" up
   
   # Start server
   go run main.go
   ```

### Environment Variables
```env
DB_URL=postgres://user:password@localhost:5432/chirpy
JWT_SECRET=your-jwt-secret-key
POLKA_KEY=your-polka-webhook-key
PLATFORM=dev
```

## 🗄️ Database Schema

### Users Table
- `id` (UUID) - Primary key
- `email` (TEXT) - Unique, case-insensitive
- `hashed_password` (TEXT) - Argon2 hashed
- `is_chirpy_red` (BOOLEAN) - Premium membership status
- `created_at`, `updated_at` (TIMESTAMP)

### Chirps Table
- `id` (UUID) - Primary key
- `body` (TEXT) - Chirp content (max 140 chars)
- `user_id` (UUID) - Foreign key to users
- `created_at`, `updated_at` (TIMESTAMP)

### Refresh Tokens Table
- `token` (TEXT) - Primary key
- `user_id` (UUID) - Foreign key to users
- `expires_at`, `revoked_at` (TIMESTAMP)

## 🔐 Security Features

- **Password Hashing**: Argon2id for secure password storage
- **JWT Tokens**: 1-hour expiration for access tokens
- **Refresh Tokens**: 60-day expiration with secure revocation
- **Input Validation**: Chirp length limits and profanity filtering
- **API Key Validation**: Webhook endpoint protection
- **CORS Ready**: Prepared for cross-origin requests

## 🧪 Testing

Run the test suite:
```bash
# Run all tests
go test ./...

# Run with coverage
go test -cover ./...

# Test specific package
go test -v ./internal/auth
```

## 📊 Project Structure

```
chirpy/
├── internal/
│   ├── auth/          # Authentication utilities
│   └── database/      # SQLC generated code
├── sql/
│   ├── schema/        # Database migrations
│   └── queries/       # SQLC query files
├── main.go            # Application entry point
├── docker-compose.yml # Container configuration
└── go.mod            # Go dependencies
```

## 🎯 Learning Outcomes

This project demonstrates:
- RESTful API design in Go
- Database migrations and management
- Authentication and authorization flows
- Middleware implementation
- Containerized development
- Webhook handling
- Production-ready error handling

## 🤝 Contributing

While this is primarily a learning project, suggestions and improvements are welcome! Please feel free to open issues or submit pull requests.

## 📄 License

This project is open source and available under the [MIT License](LICENSE).

---

Built with ❤️ as part of the Go curriculum on [Boot.dev](https://boot.dev)