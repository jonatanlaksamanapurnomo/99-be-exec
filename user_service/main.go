package main

import (
	http2 "99-be-exec/user_service/handler/http"
	"99-be-exec/user_service/repository/sqlite"
	"99-be-exec/user_service/usecase"
	"database/sql"
	"flag"
	"fmt"
	"log"

	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
	_ "github.com/mattn/go-sqlite3"
)

func initDB() (*sql.DB, error) {
	db, err := sql.Open("sqlite3", "users.db")
	if err != nil {
		return nil, err
	}

	// Create users table
	createTableSQL := `
	CREATE TABLE IF NOT EXISTS users (
		id INTEGER NOT NULL PRIMARY KEY AUTOINCREMENT,
		name TEXT NOT NULL,
		created_at INTEGER NOT NULL,
		updated_at INTEGER NOT NULL
	);`

	_, err = db.Exec(createTableSQL)
	if err != nil {
		return nil, err
	}

	return db, nil
}

func main() {
	port := flag.Int("port", 6001, "Port to run the user service on")
	debug := flag.Bool("debug", true, "Run in debug mode")
	flag.Parse()

	// Initialize database
	db, err := initDB()
	if err != nil {
		log.Fatalf("Failed to initialize database: %v", err)
	}
	defer db.Close()

	// Initialize layers (Dependency Injection)
	userRepo := sqlite.NewUserRepository(db)
	userUsecase := usecase.NewUserUsecase(userRepo)
	userHandler := http2.NewUserHandler(userUsecase)

	// Initialize Echo
	e := echo.New()

	// Middleware
	if *debug {
		e.Use(middleware.Logger())
	}
	e.Use(middleware.Recover())

	// Set up routes
	e.GET("/users/ping", userHandler.Ping)
	e.GET("/users", userHandler.GetUsers)
	e.GET("/users/:id", userHandler.GetUserByID)
	e.POST("/users", userHandler.CreateUser)

	log.Printf("Starting user service. PORT: %d, DEBUG: %v", *port, *debug)
	e.Logger.Fatal(e.Start(fmt.Sprintf(":%d", *port)))
}
