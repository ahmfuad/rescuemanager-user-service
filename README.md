# User & Identity Service

**Service 1** - RescueMesh Platform

## Overview

The User & Identity Service manages all user profiles, authentication, and location tracking for the RescueMesh platform. It serves as the central identity provider for volunteers, victims, authorities, and NGOs.

## Features

- User profile management (CRUD operations)
- Real-time location tracking
- Role-based user classification
- Trust score system
- Batch user queries
- Redis caching for performance

## Tech Stack

- **Language**: Go 1.21
- **Framework**: Gin Web Framework
- **Database**: PostgreSQL
- **Cache**: Redis
- **Message Queue**: RabbitMQ (for future event publishing)

## API Endpoints

### Health Check
```
GET /health
```

### User Management
```
GET    /api/users/:userId              - Get user by ID
GET    /api/users/:userId/location     - Get user location
POST   /api/users/batch                - Get multiple users
PUT    /api/users/:userId/location     - Update user location
POST   /api/users                      - Create new user
PUT    /api/users/:userId              - Update user profile
```

## User Roles

- `volunteer` - People offering skills/resources
- `victim` - People requesting help
- `authority` - Government/emergency officials
- `ngo` - NGO coordinators
- `dummy` - new dummy
## Database Schema

```sql
users (
  user_id VARCHAR(255) PRIMARY KEY,
  role VARCHAR(50),
  name VARCHAR(255),
  phone VARCHAR(20),
  email VARCHAR(255),
  latitude DECIMAL(10, 8),
  longitude DECIMAL(11, 8),
  location_updated_at TIMESTAMP,
  status VARCHAR(20),
  trust_score DECIMAL(3, 2),
  created_at TIMESTAMP,
  updated_at TIMESTAMP
)
```

## Environment Variables

```env
PORT=3001
DB_HOST=localhost
DB_PORT=5432
DB_NAME=rescuemesh_users
DB_USER=postgres
DB_PASSWORD=postgres
REDIS_HOST=localhost
REDIS_PORT=6379
RABBITMQ_URL=amqp://admin:admin@localhost:5672
```

## Running Locally

```bash
# Install dependencies
go mod download

# Run the service
go run main.go

# Or build and run
go build -o user-service
./user-service
```

## Running with Docker

```bash
# Build image
docker build -t rescuemesh-user-service .

# Run container
docker run -p 3001:3001 \
  -e DB_HOST=postgres \
  -e REDIS_HOST=redis \
  rescuemesh-user-service
```

## Sample API Usage

### Get User
```bash
curl http://localhost:3001/api/users/user-001
```

### Update Location
```bash
curl -X PUT http://localhost:3001/api/users/user-001/location \
  -H "Content-Type: application/json" \
  -d '{"latitude": 28.6139, "longitude": 77.2090}'
```

### Batch Query
```bash
curl -X POST http://localhost:3001/api/users/batch \
  -H "Content-Type: application/json" \
  -d '{"userIds": ["user-001", "user-002"]}'
```

## Integration Points

This service is consumed by:
- SOS Service (get victim details)
- Matching Service (get volunteer locations)
- Notification Service (get contact info)

## Performance Features

- Redis caching (5-minute TTL)
- Connection pooling
- Indexed queries on location and status
- Batch query support

## License

Part of the RescueMesh platform - Hackathon Project
