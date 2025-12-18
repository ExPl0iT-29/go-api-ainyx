# Design Reasoning & Implementation Decisions

This document explains the reasoning behind the design and implementation of the User API.

---

## 1. Understanding the Problem

The task required building a backend service that:
- Stores user name and date of birth
- Calculates age dynamically
- Uses Go and PostgreSQL
- Follows a clean and understandable backend design

A key requirement was **dynamic age calculation**, meaning age should never be stored in the database.

---

## 2. Architecture Choice

The application follows a **layered architecture**:

````

HTTP Handler → Service → Repository → Database

```

### Why this design?

- **Handlers** manage HTTP-specific logic (request/response)
- **Services** contain business logic (age calculation)
- **Repositories** isolate database operations
- Prevents mixing DB, logic, and HTTP code
- Improves readability, testing, and maintainability

This pattern is widely used in production Go backends.

---

## 3. Why SQLC?

SQLC was chosen to:
- Keep SQL queries explicit and readable
- Avoid runtime SQL errors
- Generate type-safe Go code
- Enforce compile-time correctness

All SQL is written manually and compiled into Go code, ensuring correctness and safety.

---

## 4. Dynamic Age Calculation

Age is calculated using Go’s `time` package:

- Stored DOB is parsed as `time.Time`
- Current date is compared with DOB
- Age is adjusted if the birthday hasn’t occurred yet this year

This ensures accuracy without storing redundant data.

---

## 5. Validation Strategy

Input validation is handled at the **HTTP layer** using `go-playground/validator`:

- Ensures invalid data never reaches business logic
- Keeps service layer clean
- Provides clear client errors (`400 Bad Request`)

---

## 6. Logging

Logging is implemented using **Uber Zap**:

- Structured JSON logs
- Logs request method, path, status, and duration
- Helps in debugging and production observability

Middleware was used to ensure consistent logging for all requests.

---

## 7. Error Handling

- Clear HTTP status codes (`400`, `404`, `201`, `204`)
- Errors are handled close to their source
- Prevents leaking internal details to clients

---

## 8. Code Quality & Maintainability

- Clear folder separation
- Small, focused files
- Explicit dependency injection
- No global state
- Easy to extend with pagination, Docker, or tests

---

## 9. Learning Outcome

This project demonstrates:
- Understanding of REST API design
- Clean Go project structuring
- SQL + Go integration
- Middleware, logging, and validation
- Ability to learn and apply Go backend concepts quickly

---

## 10. Conclusion

The solution strictly follows the task requirements, uses the specified stack, and is designed to be clean, maintainable, and production-ready.  
All design decisions were made to prioritize clarity, correctness, and scalability.


---
