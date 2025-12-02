package main

import (
	http3 "99-be-exec/public_api/handler/http"
	http2 "99-be-exec/public_api/repository/http"
	"99-be-exec/public_api/usecase"
	"flag"
	"fmt"
	"log"

	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
)

func main() {
	port := flag.Int("port", 8080, "Port to run the public API on")
	listingServiceURL := flag.String("listing-service-url", "http://localhost:6000", "URL of the listing service")
	userServiceURL := flag.String("user-service-url", "http://localhost:6001", "URL of the user service")
	debug := flag.Bool("debug", true, "Run in debug mode")
	flag.Parse()

	// Initialize repositories (HTTP clients to other services)
	userRepo := http2.NewUserRepository(*userServiceURL)
	listingRepo := http2.NewListingRepository(*listingServiceURL)

	// Initialize usecases
	listingUsecase := usecase.NewListingUsecase(listingRepo, userRepo)
	userUsecase := usecase.NewUserUsecase(userRepo)

	// Initialize handlers
	listingHandler := http3.NewListingHandler(listingUsecase)
	userHandler := http3.NewUserHandler(userUsecase)

	// Initialize router
	router := http3.NewRouter(listingHandler, userHandler, *listingServiceURL, *userServiceURL)

	// Initialize Echo
	e := echo.New()

	// Middleware
	if *debug {
		e.Use(middleware.Logger())
	}
	e.Use(middleware.Recover())
	e.Use(middleware.CORS())

	// Set up routes
	api := e.Group("/public-api")
	api.GET("/ping", router.Ping)
	api.GET("/listings", listingHandler.GetListings)
	api.POST("/listings", listingHandler.CreateListing)
	api.POST("/users", userHandler.CreateUser)

	log.Printf("Starting public API service. PORT: %d, DEBUG: %v", *port, *debug)
	log.Printf("Listing service URL: %s", *listingServiceURL)
	log.Printf("User service URL: %s", *userServiceURL)
	e.Logger.Fatal(e.Start(fmt.Sprintf(":%d", *port)))
}
