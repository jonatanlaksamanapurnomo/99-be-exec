package http

import (
	"net/http"
	"time"

	"github.com/labstack/echo/v4"
)

type Router struct {
	listingHandler *ListingHandler
	userHandler    *UserHandler
	listingPingURL string
	userPingURL    string
}

func NewRouter(listingHandler *ListingHandler, userHandler *UserHandler, listingServiceURL, userServiceURL string) *Router {
	return &Router{
		listingHandler: listingHandler,
		userHandler:    userHandler,
		listingPingURL: listingServiceURL + "/listings/ping",
		userPingURL:    userServiceURL + "/users/ping",
	}
}

func (rt *Router) Ping(c echo.Context) error {
	client := &http.Client{Timeout: 5 * time.Second}
	status := map[string]string{}

	// Check listing service
	listingResp, err := client.Get(rt.listingPingURL)
	if err != nil {
		status["listing_service"] = "down"
	} else {
		listingResp.Body.Close()
		status["listing_service"] = "up"
	}

	// Check user service
	userResp, err := client.Get(rt.userPingURL)
	if err != nil {
		status["user_service"] = "down"
	} else {
		userResp.Body.Close()
		status["user_service"] = "up"
	}

	status["public_api"] = "up"

	return c.JSON(http.StatusOK, status)
}
