package http

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/labstack/echo/v4"
)

func TestRouter_Ping(t *testing.T) {
	// Create mock servers for listing and user services
	listingServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("pong!"))
	}))
	defer listingServer.Close()

	userServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("pong!"))
	}))
	defer userServer.Close()

	router := NewRouter(nil, nil, listingServer.URL, userServer.URL)

	e := echo.New()
	req := httptest.NewRequest(http.MethodGet, "/public-api/ping", nil)
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)

	router.Ping(c)

	if rec.Code != http.StatusOK {
		t.Errorf("expected status %d, got %d", http.StatusOK, rec.Code)
	}

	var response map[string]string
	err := json.Unmarshal(rec.Body.Bytes(), &response)
	if err != nil {
		t.Fatalf("failed to unmarshal response: %v", err)
	}

	if response["public_api"] != "up" {
		t.Errorf("expected public_api to be 'up', got '%s'", response["public_api"])
	}

	if response["listing_service"] != "up" {
		t.Errorf("expected listing_service to be 'up', got '%s'", response["listing_service"])
	}

	if response["user_service"] != "up" {
		t.Errorf("expected user_service to be 'up', got '%s'", response["user_service"])
	}
}

func TestRouter_Ping_ServicesDown(t *testing.T) {
	// Use invalid URLs to simulate services being down
	router := NewRouter(nil, nil, "http://localhost:59999", "http://localhost:59998")

	e := echo.New()
	req := httptest.NewRequest(http.MethodGet, "/public-api/ping", nil)
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)

	router.Ping(c)

	if rec.Code != http.StatusOK {
		t.Errorf("expected status %d, got %d", http.StatusOK, rec.Code)
	}

	var response map[string]string
	err := json.Unmarshal(rec.Body.Bytes(), &response)
	if err != nil {
		t.Fatalf("failed to unmarshal response: %v", err)
	}

	if response["public_api"] != "up" {
		t.Errorf("expected public_api to be 'up', got '%s'", response["public_api"])
	}

	if response["listing_service"] != "down" {
		t.Errorf("expected listing_service to be 'down', got '%s'", response["listing_service"])
	}

	if response["user_service"] != "down" {
		t.Errorf("expected user_service to be 'down', got '%s'", response["user_service"])
	}
}
