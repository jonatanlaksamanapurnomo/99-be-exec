package main

import (
	http2 "99-be-exec/user_service/handler/http"
	"99-be-exec/user_service/repository/sqlite"
	"99-be-exec/user_service/usecase"
	"database/sql"
	"flag"
	"fmt"
	"log"
	"net/http"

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

	// Set up routes
	http.HandleFunc("/users/", userHandler.Router)
	http.HandleFunc("/users", userHandler.Router)

	log.Printf("Starting user service. PORT: %d, DEBUG: %v", *port, *debug)
	log.Fatal(http.ListenAndServe(fmt.Sprintf(":%d", *port), nil))
}
