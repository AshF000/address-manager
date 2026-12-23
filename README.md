
# Address Storage Platform

A full-stack web application for securely managing personal addresses.

Users can register, log in, and manage their own saved addresses through a web interface.

## Features

- User registration and login
- Password hashing using bcrypt
- JWT-based authentication
- Create, read, update, and delete addresses
- User-specific address access
- Protected API endpoints
- PostgreSQL database
- Database migrations
- Docker-based application setup
- Nginx reverse proxy for API requests

## Technology Stack

### Frontend
- React
- Vite
- JavaScript
- React Router

### Backend
- Go
- Gin Web Framework
- pgx PostgreSQL Driver
- JWT Authentication
- bcrypt

### Database
- PostgreSQL 17

### Deployment / Infrastructure
- Docker
- Docker Compose
- Nginx

## Project Structure

```text
address-manager/
├── backend/
│   ├── config/
│   ├── handlers/
│   ├── middleware/
│   ├── migrations/
│   ├── Dockerfile
│   ├── .dockerignore
│   ├── main.go
│   ├── go.mod
│   └── go.sum
│
├── frontend/
│   ├── src/
│   │   ├── components/
│   │   ├── pages/
│   │   ├── services/
│   │   ├── App.jsx
│   │   └── main.jsx
│   ├── .dockerignore
│   ├── Dockerfile
│   └── nginx.conf
│
├── docker-compose.yml
├── .gitignore
└── README.md
```

## Requirements

Install the following software before running the project:

- Docker Desktop
- Git

Make sure Docker Desktop is running.

## Run the Project

Clone the repository:

```bash
git clone https://github.com/AshF000/address-manager.git
cd address-manager
```

Build and start the application:

```bash
docker compose up --build -d
```

Check running containers:

```bash
docker compose ps
```

View application logs:

```bash
docker compose logs -f
```

## Access the Application

| Service | URL |
|---|---|
| Frontend | http://localhost:3000 |
| Backend API | http://localhost:8080 |
| PostgreSQL | localhost:5432 |

The frontend communicates with the backend through the Nginx reverse proxy.

## API Endpoints

### Authentication

| Method | Endpoint | Description |
|---|---|---|
| POST | `/api/auth/register` | Register a new user |
| POST | `/api/auth/login` | Log in |
| GET | `/api/auth/me` | Get authenticated user |

### Address Management

All address endpoints require authentication.

| Method | Endpoint | Description |
|---|---|---|
| POST | `/api/addresses` | Create an address |
| GET | `/api/addresses` | Get all addresses |
| GET | `/api/addresses/:id` | Get a specific address |
| PUT | `/api/addresses/:id` | Update an address |
| DELETE | `/api/addresses/:id` | Delete an address |

Authentication uses a JWT Bearer token.

## Database Persistence

PostgreSQL data is stored in a Docker named volume:

```text
postgres_data
```

Data remains available after restarting or recreating containers, as long as the volume is preserved.

To stop the containers:

```bash
docker compose down
```

**Warning:** The following command deletes the database volume and its stored data:

```bash
docker compose down -v
```

## Development Notes

- Database migrations run automatically when the backend starts.
- The backend connects to PostgreSQL using environment configuration.
- Nginx serves the production frontend build and forwards `/api/` requests to the backend.
- Current Docker configuration is intended for local development and demonstration, not production deployment.

## Architecture Overview

The application follows a modular monolithic architecture.

Request flow:

Browser
  → Nginx (Frontend and API Reverse Proxy)
  → Go/Gin Backend
  → PostgreSQL Database

- React handles the user interface.
- Nginx serves the frontend and forwards API requests.
- Gin handles HTTP routing and request processing.
- JWT middleware protects authenticated endpoints.
- PostgreSQL stores user and address data.
- Database migrations manage schema changes.

## Author

Address Storage Platform
