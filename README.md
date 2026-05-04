# FORUM

A full-stack web forum application built with **Go**, **SQLite**, **Docker**, and vanilla **HTML/CSS/JavaScript** that enables users to communicate through posts and comments, organize discussions by categories, and interact through likes and dislikes.

This project was developed as part of the Zone01 curriculum to explore the fundamentals of:

* Web architecture and HTTP request handling
* Session-based authentication with cookies
* SQLite database design and SQL query management
* Layered backend architecture in Go
* Docker containerization
* Clean code organization and maintainability

---

# Table of Contents

* [Project Overview](#project-overview)
* [Features](#features)
* [System Architecture](#system-architecture)
* [Project Structure](#project-structure)
* [Database Design](#database-design)
* [API Endpoints](#api-endpoints)
* [Authentication Flow](#authentication-flow)
* [Installation & Setup](#installation--setup)
* [Docker Setup](#docker-setup)
* [Running the Application](#running-the-application)
* [Filtering System](#filtering-system)
* [Error Handling](#error-handling)
* [Testing](#testing)
* [Technologies Used](#technologies-used)
* [Contributors](#contributors)
* [Future Improvements](#future-improvements)

---

# Project Overview

FORUM is a web-based discussion platform that allows registered users to create posts, comment on discussions, react to content, and browse conversations through category-based and user-based filters.

The platform supports two categories of users:

### Guest Users

Guests can:

* View all posts
* Read comments
* Browse by category
* See likes and dislikes counts

### Authenticated Users

Registered users can:

* Register and log in securely
* Create and manage posts
* Add comments to discussions
* Like or dislike posts and comments
* Filter content by created posts and liked posts
* Maintain a persistent authenticated session using cookies

The project follows a clean backend separation using handlers, services, middleware, transport models, and SQLite persistence.

---

# Features

## User Authentication

* User registration with username, email, and password
* Duplicate email validation
* Secure login with cookie-based sessions
* Session expiration management
* Logout functionality
* Password hashing using bcrypt

## Posts & Categories

* Create posts with title and content
* Associate one or multiple categories with each post
* Display all forum discussions publicly
* Category-based filtering (subforum behavior)

## Comments

* Registered users can comment on any post
* Public visibility of all comments

## Reactions System

* Like and dislike posts
* Like and dislike comments
* Prevent duplicate reactions from the same user
* Public counters for likes/dislikes

## Filtering Mechanism

* Filter by category
* Filter by posts created by logged-in user
* Filter by posts liked by logged-in user

## Containerization

* Fully dockerized application for consistent environment setup

---

# System Architecture

The backend follows a layered architecture to improve maintainability, testability, and separation of concerns.

```text
Client Request
     ↓
HTTP Router
     ↓
Middleware Layer
     ↓
Handlers Layer
     ↓
Services Layer
     ↓
Database Layer (SQLite)
     ↓
Response to Client
```

### Layer Responsibilities

| Layer      | Responsibility                                           |
| ---------- | -------------------------------------------------------- |
| Middleware | Authentication, session validation, request interception |
| Handlers   | HTTP request parsing and response writing                |
| Services   | Business logic and application rules                     |
| Models     | Database entities                                        |
| Transport  | Request/response DTO mapping                             |
| Database   | SQL connection and schema initialization                 |

---

# Project Structure

```text
FORUM/
│
├── backend/
│   ├── cmd/
│   │   └── server.go                # Application entry point
│   │
│   ├── internal/
│   │   ├── database/               # SQLite connection and schema setup
│   │   ├── handlers/               # HTTP endpoint controllers
│   │   ├── middleware/             # Request authentication middleware
│   │   ├── models/                 # Domain and DB models
│   │   ├── services/               # Business logic layer
│   │   ├── transport/              # DTOs and response mappers
│   │   └── utils/                  # Helper utilities
│   │
│   ├── go.mod
│   └── go.sum
│
├── docs/
│   ├── openapi.json                # API documentation
│   └── schema.dbml                 # Database schema diagram
│
├── frontend/                       # HTML/CSS/JS client
│
└── README.md
```

---

# Database Design

SQLite is used as the embedded relational database for this application.

### Core Tables

* `users`
* `sessions`
* `posts`
* `comments`
* `categories`
* `post_categories`
* `post_reactions`
* `comment_reactions`

### Database Capabilities

The database handles:

* user credential persistence
* session tracking
* post storage
* category mapping
* comment storage
* reaction counting
* filter query support

SQL operations implemented include:

* `CREATE TABLE`
* `INSERT INTO`
* `SELECT`
* `UPDATE`
* `DELETE`

---

# API Endpoints

## Authentication

| Method | Endpoint        | Description          |
| ------ | --------------- | -------------------- |
| POST   | `/api/register` | Register new user    |
| POST   | `/api/login`    | Authenticate user    |
| POST   | `/api/logout`   | Destroy user session |

## Posts

| Method | Endpoint          | Description       |
| ------ | ----------------- | ----------------- |
| GET    | `/api/posts`      | Fetch all posts   |
| POST   | `/api/posts`      | Create new post   |
| GET    | `/api/posts/{id}` | Fetch single post |

## Comments

| Method | Endpoint                   | Description |
| ------ | -------------------------- | ----------- |
| POST   | `/api/posts/{id}/comments` | Add comment |

## Reactions

| Method | Endpoint                  | Description          |
| ------ | ------------------------- | -------------------- |
| POST   | `/api/posts/{id}/like`    | Like/dislike post    |
| POST   | `/api/comments/{id}/like` | Like/dislike comment |

## Filters

| Method | Endpoint               | Description               |
| ------ | ---------------------- | ------------------------- |
| GET    | `/api/filter/category` | Filter by category        |
| GET    | `/api/filter/created`  | Filter user-created posts |
| GET    | `/api/filter/liked`    | Filter user-liked posts   |

---

# Authentication Flow

Authentication is implemented using HTTP cookies and SQLite session persistence.

### Registration

1. User submits username, email, and password
2. Email uniqueness is validated
3. Password is hashed using bcrypt
4. User record is stored in database

### Login

1. Credentials are verified
2. Password hash comparison is performed
3. Existing sessions are invalidated
4. New session token is generated
5. Cookie is sent to browser with expiration time

### Protected Requests

Protected endpoints pass through authentication middleware which:

* reads the session cookie
* validates token existence
* checks expiration
* injects authenticated user context into request

---

# Installation & Setup

## Clone Repository

```bash
git clone <repository-url>
cd FORUM
```

## Backend Dependencies

```bash
cd backend
go mod tidy
```

## Frontend

No external frontend frameworks are used.
Frontend runs with standard static files.

---

# Docker Setup

## Using Docker Compose (Recommended)

The easiest way to run the application is with Docker Compose, which handles the build and manages data persistence:

```bash
# Start the application
docker-compose up -d

# View logs
docker-compose logs -f

# Stop the application
docker-compose down

# Stop and remove all volumes (data)
docker-compose down -v
```

## Using Docker Directly

Alternatively, build and run with Docker commands:

```bash
# Build the image
docker build -t forum-app .

# Run the container
docker run -p 8080:8080 \
  -v forum-db:/app \
  -v forum-uploads:/app/uploads \
  forum-app
```

Docker ensures:

* environment consistency across different systems
* dependency isolation from the host machine
* portable and reproducible deployments

---

# Running the Application

## With Docker Compose (Recommended)

```bash
# Build and start the application
docker-compose up -d
```

## With Docker

```bash
# Build the image
docker build -t forum-app .

# Run the container
docker run -p 8080:8080 forum-app
```

## Without Docker (Local Development)

```bash
go run ./cmd/server.go
```

## Accessing the Application

Once running, access the forum at:

```
http://localhost:8080
```

### Data Persistence

When using Docker Compose:
- The SQLite database (`forum.db`) is persisted in the `forum-db` volume
- User uploads are stored in the `forum-uploads` volume
- Data persists even when containers are stopped or restarted
- Use `docker-compose down -v` to delete all data

---

# Filtering System

The forum includes three major filtering mechanisms:

## 1. Category Filter

Displays posts associated with a selected category.

## 2. Created Posts Filter

Displays posts authored by the authenticated user.

## 3. Liked Posts Filter

Displays posts previously liked by the authenticated user.

This improves user navigation and creates a more personalized browsing experience.

---

# Error Handling

The application handles both user-facing and technical errors.

### User Errors

* Invalid credentials
* Duplicate email registration
* Unauthorized access
* Empty form submission

### Server Errors

* SQLite query failures
* Session validation failures
* Malformed JSON requests
* Missing resources (404)
* Internal server failures (500)

Custom HTTP status responses are returned consistently across all endpoints.

---

# Testing

Unit tests are included for selected backend modules to ensure:

* business logic correctness
* model consistency
* database interaction reliability

Run tests using:

```bash
go test ./...
```

---

# Technologies Used

* Go (Golang)
* SQLite3
* bcrypt
* UUID
* HTML5
* CSS3
* Vanilla JavaScript
* Docker

---

# Contributors

Developed collaboratively by the FORUM project team as part of Zone01 Kisumu software engineering training.

---

# Future Improvements

Potential enhancements for future versions include:

* Profile pages for users
* Post editing and deletion
* Comment editing and deletion
* Real-time notifications
* Search functionality
* Pagination
* Improved frontend responsiveness
* Admin moderation dashboard

---
