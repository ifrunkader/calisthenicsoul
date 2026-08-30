# 🚀 Development Guide

## Quick Start

### Prerequisites
- Docker and Docker Compose installed
- Git

### Running the Application

1. **Clone and navigate to the project:**
   ```bash
   git clone <repository-url>
   cd calisthenicsoul
   ```

2. **Start all services:**
   ```bash
   docker compose up -d --build
   ```

3. **Access the applications:**
   - Frontend: http://localhost:3000
   - Backend API: http://localhost:8080
   - API Health Check: http://localhost:8080/health

### Services

The application consists of 4 services:

1. **Frontend** (Next.js) - Port 3000
2. **Backend** (Go/Gin) - Port 8080
3. **PostgreSQL Database** - Port 5432
4. **Redis** - Port 6379

## Development Workflow

### Making Changes

**Backend Changes:**
1. Edit code in `backend/` directory
2. Rebuild and restart: `docker compose up -d --build backend`

**Frontend Changes:**
1. Edit code in `frontend/` directory
2. Rebuild and restart: `docker compose up -d --build frontend`

**Database Changes:**
1. Edit `backend/database/schema.sql`
2. Restart backend: `docker compose restart backend`

### Viewing Logs

```bash
# View all logs
docker compose logs

# View specific service logs
docker compose logs backend
docker compose logs frontend
docker compose logs postgres
```

### Stopping Services

```bash
# Stop all services
docker compose down

# Stop and remove volumes (complete reset)
docker compose down -v
```

## API Endpoints

### Authentication
- `POST /api/v1/auth/register` - Register new user
- `POST /api/v1/auth/login` - Login user
- `POST /api/v1/auth/refresh` - Refresh JWT token

### Protected Routes (require JWT)
- `GET /api/v1/profile` - Get user profile
- `PUT /api/v1/profile` - Update user profile
- `GET /api/v1/workouts` - Get available workouts
- `POST /api/v1/workouts/log` - Log workout
- `GET /api/v1/stats` - Get user statistics
- `GET /api/v1/achievements` - Get user achievements
- `GET /api/v1/skills` - Get available skills

## Database

### Connection Details
- Host: localhost:5432
- Database: calisthenicsoul_db
- Username: calisthenicsoul
- Password: calisthenicsoul_password

### Schema
The database schema is automatically created and can be found in `backend/database/schema.sql`.

## Testing the API

### Register a new user:
```bash
curl -X POST http://localhost:8080/api/v1/auth/register \
  -H "Content-Type: application/json" \
  -d '{"email":"test@example.com","password":"password123"}'
```

### Login:
```bash
curl -X POST http://localhost:8080/api/v1/auth/login \
  -H "Content-Type: application/json" \
  -d '{"email":"test@example.com","password":"password123"}'
```

## Architecture

### Backend (Go)
- **Framework**: Gin
- **Database**: PostgreSQL with lib/pq
- **Authentication**: JWT tokens
- **Structure**:
  - `config/` - Database configuration
  - `handlers/` - HTTP handlers
  - `middleware/` - Authentication middleware
  - `models/` - Data models
  - `services/` - Business logic

### Frontend (Next.js)
- **Framework**: Next.js 16 with App Router
- **Styling**: Tailwind CSS
- **State Management**: React Context
- **Structure**:
  - `src/app/` - App Router pages
  - `src/components/` - Reusable components
  - `src/contexts/` - React contexts
  - `src/lib/` - Utilities and API calls

## Environment Variables

### Backend (.env)
```
DB_HOST=postgres
DB_PORT=5432
DB_USER=calisthenicsoul
DB_PASSWORD=calisthenicsoul_password
DB_NAME=calisthenicsoul_db
JWT_SECRET=your_super_secret_jwt_key_change_this_in_production
PORT=8080
GIN_MODE=release
```

### Frontend (.env.local)
```
NEXT_PUBLIC_API_URL=http://localhost:8080
```

## Troubleshooting

### Common Issues

1. **Port conflicts**: Make sure ports 3000, 8080, 5432, and 6379 are available
2. **Database connection errors**: Check PostgreSQL container logs
3. **Build failures**: Clear Docker cache with `docker system prune -a`

### Reset Everything
```bash
docker compose down -v
docker system prune -a
docker compose up -d --build
```

## Production Deployment

For production deployment:
1. Update JWT_SECRET to a secure random value
2. Change database passwords
3. Set GIN_MODE=release
4. Configure proper CORS origins
5. Set up SSL certificates
6. Consider using environment-specific docker-compose files
