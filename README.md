

# Go Backend User API (DOB & Dynamic Age)

A RESTful backend service built using **Go (Golang)** and **PostgreSQL** that manages users with their name and date of birth (DOB).  
The API dynamically calculates and returns a user’s age at request time.

This project was implemented strictly using the technologies and libraries specified in the task description.

---

## 📌 Objective

- Build a REST API to manage users
- Store `name` and `dob` in PostgreSQL
- Calculate `age` dynamically using Go’s `time` package
- Follow clean backend architecture and best practices
- Use only the required stack and libraries

---

## 🧱 Tech Stack (Strictly Followed)

- **Language**: Go (Golang)
- **Web Framework**: GoFiber
- **Database**: PostgreSQL
- **SQL Layer**: SQLC (type-safe SQL generation)
- **Logging**: Uber Zap
- **Validation**: go-playground/validator
- **Architecture**: Handler → Service → Repository

No additional frameworks or stacks were used.

---

## 📂 Project Structure

```

/cmd/server/main.go        # Application entry point
/db
├── migrations/           # SQL schema
└── sqlc/                 # SQLC generated code
/internal
├── handler/              # HTTP handlers (Fiber)
├── service/              # Business logic
├── repository/           # Database access layer
├── routes/               # Route registration
├── middleware/           # Logging & request middleware
├── models/               # Request/response models
└── logger/               # Zap logger setup

````

This structure separates concerns clearly and improves maintainability.

---

## 🗄️ Database Schema

```sql
CREATE TABLE users (
    id SERIAL PRIMARY KEY,
    name TEXT NOT NULL,
    dob DATE NOT NULL
);
````

---

## 🚀 API Endpoints

### ➕ Create User

**POST** `/users`

**Request**

```json
{
  "name": "Alice",
  "dob": "1990-05-10"
}
```

**Response**

```json
{
  "id": 1,
  "name": "Alice",
  "dob": "1990-05-10"
}
```

---

### 🔍 Get User by ID

**GET** `/users/{id}`

**Response**

```json
{
  "id": 1,
  "name": "Alice",
  "dob": "1990-05-10",
  "age": 35
}
```

Age is calculated dynamically at runtime.

---

### ✏️ Update User

**PUT** `/users/{id}`

**Request**

```json
{
  "name": "Alice Updated",
  "dob": "1991-03-15"
}
```

**Response**

```json
{
  "id": 1,
  "name": "Alice Updated",
  "dob": "1991-03-15"
}
```

---

### ❌ Delete User

**DELETE** `/users/{id}`

**Response**

```
204 No Content
```

---

### 📄 List All Users

**GET** `/users`

**Response**

```json
[
  {
    "id": 1,
    "name": "Alice",
    "dob": "1990-05-10",
    "age": 34
  }
]
```

---

## ✅ Input Validation

* Name is required and must be at least 2 characters
* DOB must be in `YYYY-MM-DD` format
* Validation is handled using `go-playground/validator`

Invalid input returns `400 Bad Request`.

---

## 📝 Logging

* Implemented using **Uber Zap**
* Logs request method, path, status, and duration
* Logs are printed to stdout (production-style JSON logs)

Example:

```
{"level":"info","msg":"request","method":"POST","path":"/users","status":201,"duration":"2ms"}
```

---

## 🛠️ Setup & Run Instructions

### Prerequisites

* Go 1.21+
* PostgreSQL
* SQLC

### Steps

1. Clone repository
2. Create database:

   ```sql
   CREATE DATABASE userdb;
   ```
3. Run migrations:

   ```bash
   psql -U postgres -d userdb -f db/migrations/001_users.sql
   ```
4. Generate SQLC code:

   ```bash
   sqlc generate
   ```
5. Run server:

   ```bash
   go run cmd/server/main.go
   ```

Server runs on:

```
http://localhost:8080
```

---

## 📎 Notes

* Age is **not stored** in the database
* Age is calculated dynamically on every GET request
* Architecture allows easy extension and testing
* Only required technologies were used

---

## 📌 Submission Notes

* Code follows clean architecture
* Design decisions are explained in `reasoning.md`
* API behavior is demonstrated via Postman or curl

---


