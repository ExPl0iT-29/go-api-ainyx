package main

import (
	"database/sql"
	"log"

	"github.com/gofiber/fiber/v2"
	_ "github.com/lib/pq"

	db "go-api-ainyx/db/sqlc"
	"go-api-ainyx/internal/handler"
	"go-api-ainyx/internal/logger"
	"go-api-ainyx/internal/middleware"
	"go-api-ainyx/internal/repository"
	"go-api-ainyx/internal/routes"
	"go-api-ainyx/internal/service"
)

func main() {
	// 1. Connect to database
	conn, err := sql.Open(
		"postgres",
		"postgres://postgres:posgres@localhost:5432/userdb?sslmode=disable",
	)
	if err != nil {
		log.Fatal(err)
	}

	if err := conn.Ping(); err != nil {
		log.Fatal("DB connection failed:", err)
	}

	// 2. Setup layers
	queries := db.New(conn)
	repo := repository.NewUserRepository(queries)
	svc := service.NewUserService(repo)
	h := handler.NewUserHandler(svc)

	// 3. Fiber app
	logg, _ := logger.New()

	app := fiber.New()

	app.Use(middleware.RequestID())
	app.Use(middleware.ZapLogger(logg))

	// 4. Routes
	routes.RegisterUserRoutes(app, h)

	// 5. Start server
	log.Println("Server running on http://localhost:8080")
	log.Fatal(app.Listen(":8081"))
}
