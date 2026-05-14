# IT04 Backend API

Backend service for IT04 Form Application using Golang, Gin, GORM, and MySQL.

## Tech Stack

- Golang
- Gin Framework
- GORM
- MySQL

---

# Project Structure

```bash
backend/
├── cmd/
│   └── main.go
│
├── config/
│   └── database.go
│
├── controllers/
│   └── profile_controller.go
│
├── models/
│   └── profile.go
│
├── routes/
│   └── routes.go
│
├── .env
├── go.mod
└── go.sum
```

---

# Installation

## Clone Project

```bash
git clone <repository_url>
```

---

# Install Dependencies

```bash
go mod tidy
```

---

# Environment Variables

Create `.env` file in root backend folder.

```env
DB_HOST=localhost
DB_PORT=3306
DB_USER=root
DB_PASSWORD=your_password
DB_NAME=it04db
```

---

# Database

Create database in MySQL.

```sql
CREATE DATABASE it04db;
```

---

# Run Application

```bash
go run cmd/main.go
```

Server running on:

```bash
http://localhost:8080
```

---

# API Endpoint

## Create Profile

### Request

```http
POST /api/profiles
```

### Request Body

```json
{
  "firstName": "John",
  "lastName": "Doe",
  "email": "john@gmail.com",
  "phone": "0812345678",
  "birthDay": "2000-01-01",
  "occupation": "Programmer",
  "gender": "Male",
  "profileBase64": "base64-data"
}
```

### Response

```json
{
  "id": 1,
  "message": "save data success"
}
```

---

# Features

- Create profile data
- Save profile image as Base64
- MySQL database connection
- REST API
- CORS support
- GORM Auto Migration

---

# Packages

```bash
github.com/gin-gonic/gin
github.com/gin-contrib/cors
gorm.io/gorm
gorm.io/driver/mysql
github.com/joho/godotenv
```

---

# Author

Tanakrit Fey