# Smart Resource Allocator 🚀

A resource booking system for Josh Software that manages shared office resources (meeting rooms, laptops, phones, sports turf) with admin approval workflows, time-slot booking, and automatic no-show management.

## 📋 Features

- **Role-Based Access Control**: Employee and Admin roles with different permissions
- **Time-Slot Booking**: 30-minute slots from 10 AM - 6 PM (like BookMyShow)
- **Admin Approval Workflow**: Pending → Approved/Rejected workflow
- **Conflict Prevention**: Prevents double-booking of resources
- **Stock Management**: Multi-unit resources (laptops, phones) with quantity tracking
- **Auto-Release**: Automatically releases bookings if users don't check in
- **Email Notifications**: SMTP-based notifications for all booking events
- **Background Schedulers**: Reminders, auto-release, and token cleanup
- **Audit Logging**: Track all critical actions and changes

## 🏗️ Architecture

**Tech Stack:**

- **Backend:** Go 1.21+ with Gin framework
- **Database:** PostgreSQL 14+ with GORM ORM
- **Authentication:** JWT with token blacklisting
- **Scheduler:** Gocron for background jobs
- **Email:** SMTP (Gmail/custom)

**Database Pattern:**

- Table Inheritance for resource attributes (meeting_room_details, device_details)
- 7 tables total with proper indexing and constraints

## 📁 Project Structure

```
resource-allocator/
├── cmd/
│   └── server/
│       └── main.go              # Application entry point
├── internal/
│   ├── domain/                  # Business entities (GORM models)
│   ├── repository/              # Database layer
│   ├── service/                 # Business logic
│   ├── handler/                 # HTTP handlers
│   ├── middleware/              # HTTP middleware
│   ├── scheduler/               # Background jobs
│   └── utils/                   # Helpers
├── config/                      # Configuration & database setup
├── .env.example                 # Environment template
└── README.md
```

## 🚀 Getting Started

### Prerequisites

- Go 1.21 or higher
- PostgreSQL 14 or higher
- Git

### Installation

1. **Clone the repository**

```bash
cd /home/sakshijain1011/Desktop/Resource_Allocation
```

2. **Install dependencies**

```bash
go mod download
```

3. **Setup environment variables**

```bash
cp .env.example .env
# Edit .env with your configuration
```

4. **Create database**

```bash
createdb resource_allocator
# Or using psql:
psql -U postgres -c "CREATE DATABASE resource_allocator;"
```

5. **Run the application (GORM will auto-migrate)**

```bash
# The application will automatically create tables on startup
go run cmd/server/main.go
```

### Running the Application

```bash
# Development mode
go run cmd/server/main.go

# Build and run
go build -o bin/server cmd/server/main.go
./bin/server
```

The server will start at `http://localhost:8080`

## 🗄️ Database Schema

### Tables:

1. **users** - User authentication and roles
2. **blacklisted_tokens** - JWT token blacklist
3. **resources** - Base table for all resources
4. **meeting_room_details** - Meeting room attributes (capacity)
5. **device_details** - Laptop/phone attributes (OS, RAM, storage)
6. **bookings** - All booking records
7. **audit_logs** - Audit trail for actions

### Resource Categories:

- `meeting_room` - Emerald, Topaz, Sapphire, Citrine (stock: 1)
- `laptop` - Dell, HP (stock: 5, 3)
- `phone` - iPhone, Samsung (stock: 2, 3)
- `turf` - Sports turf (stock: 1)

## 🔌 API Endpoints

### Authentication

- `POST /api/v1/auth/register` - Register new user
- `POST /api/v1/auth/login` - Login (returns JWT)
- `POST /api/v1/auth/logout` - Logout (blacklist token)

### Resources

- `GET /api/v1/resources` - List all resources
- `GET /api/v1/resources/:id` - Get resource details
- `GET /api/v1/resources/:id/availability` - Check available slots
- `POST /api/v1/resources` - Create resource (Admin)
- `PUT /api/v1/resources/:id` - Update resource (Admin)
- `DELETE /api/v1/resources/:id` - Delete resource (Admin)

### Bookings

- `GET /api/v1/bookings` - List bookings
- `GET /api/v1/bookings/:id` - Get booking details
- `POST /api/v1/bookings` - Create booking request
- `PUT /api/v1/bookings/:id` - Cancel booking
- `POST /api/v1/bookings/:id/check-in` - Check in to booking

### Admin Operations

- `PUT /api/v1/admin/bookings/:id/approve` - Approve booking
- `PUT /api/v1/admin/bookings/:id/reject` - Reject booking
- `PUT /api/v1/admin/bookings/:id/modify` - Modify booking
- `GET /api/v1/admin/dashboard` - Dashboard stats
- `GET /api/v1/admin/reports/utilization` - Utilization reports

## ⚙️ Configuration

Key environment variables (see `.env.example` for complete list):

```env
# Server
SERVER_PORT=8080
GIN_MODE=debug

# Database
DB_HOST=localhost
DB_PORT=5432
DB_USER=postgres
DB_PASSWORD=your_password
DB_NAME=resource_allocator

# JWT
JWT_SECRET=your_secret_key
JWT_EXPIRY_HOURS=24

# SMTP
SMTP_HOST=smtp.gmail.com
SMTP_PORT=587
SMTP_USERNAME=your_email@gmail.com
SMTP_PASSWORD=your_app_password
```

## 🔄 Background Schedulers

1. **Reminder Scheduler** - Runs every 1 minute
   - Sends reminders 10-15 minutes before booking starts

2. **Auto-Release Scheduler** - Runs every 5 minutes
   - Releases bookings with no check-in after 15-minute grace period

3. **Token Cleanup** - Runs daily at 2 AM
   - Removes expired JWT tokens from blacklist

## 🧪 Testing

```bash
# Run all tests
go test ./...

# Run tests with coverage
go test -cover ./...

# Run specific package tests
go test ./internal/service/...
```

## 📦 Building for Production

```bash
# Build binary
go build -o bin/server cmd/server/main.go

# Build with optimizations
CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -ldflags="-w -s" -o bin/server cmd/server/main.go
```

## 🐳 Docker Support

```bash
# Build Docker image
docker build -t resource-allocator .

# Run with Docker Compose
docker-compose up
```

## 📚 Development Guide

### Adding a New Resource Category

1. Update `resources.category` CHECK constraint in migration
2. Create detail table if needed (like `meeting_room_details`)
3. Update repository JOIN logic
4. Add validation in service layer

### Adding a New Email Notification

1. Create email template in `internal/utils/email.go`
2. Call from appropriate service method
3. Test delivery

## 🔒 Security Features

- JWT authentication with token blacklisting
- Bcrypt password hashing (cost 10)
- Role-based access control (RBAC)
- Rate limiting (60 req/min employee, 120 req/min admin)
- SQL injection prevention via parameterized queries
- Input validation on all endpoints

## 📈 Performance Optimizations

- Database indexes on frequently queried columns
- Connection pooling for PostgreSQL
- Partial indexes for booking conflicts
- Composite indexes for complex queries

## 🤝 Contributing

1. Create a feature branch
2. Make your changes
3. Run tests and ensure they pass
4. Submit a pull request

## 📄 License

Copyright © 2026 Josh Software. All rights reserved.

## 📞 Support

For issues and questions, contact the development team.

---

**Built with ❤️ by Josh Software Team**
