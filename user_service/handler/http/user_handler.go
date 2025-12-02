package http

import (
	"99-be-exec/user_service/interfaces"
	"99-be-exec/user_service/usecase"
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"strings"
)

type UsersResponse struct {
	Result bool              `json:"result"`
	Users  []interfaces.User `json:"users"`
}

type UserResponse struct {
	Result bool             `json:"result"`
	User   *interfaces.User `json:"user,omitempty"`
}

type ErrorResponse struct {
	Result bool     `json:"result"`
	Errors []string `json:"errors,omitempty"`
	Error  string   `json:"error,omitempty"`
}

type UserHandler struct {
	userUsecase interfaces.UserUsecase
}

// NewUserHandler creates a new user HTTP handler
func NewUserHandler(uc interfaces.UserUsecase) *UserHandler {
	return &UserHandler{userUsecase: uc}
}

func (h *UserHandler) writeJSON(w http.ResponseWriter, statusCode int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	json.NewEncoder(w).Encode(data)
}

// GetUsers handles GET /users
func (h *UserHandler) GetUsers(w http.ResponseWriter, r *http.Request) {
	pageNumStr := r.URL.Query().Get("page_num")
	pageSizeStr := r.URL.Query().Get("page_size")

	pageNum := 1
	pageSize := 10

	if pageNumStr != "" {
		var err error
		pageNum, err = strconv.Atoi(pageNumStr)
		if err != nil {
			h.writeJSON(w, http.StatusBadRequest, ErrorResponse{Result: false, Error: "invalid page_num"})
			return
		}
	}

	if pageSizeStr != "" {
		var err error
		pageSize, err = strconv.Atoi(pageSizeStr)
		if err != nil {
			h.writeJSON(w, http.StatusBadRequest, ErrorResponse{Result: false, Error: "invalid page_size"})
			return
		}
	}

	users, err := h.userUsecase.GetAllUsers(pageNum, pageSize)
	if err != nil {
		if errors.Is(err, usecase.ErrInvalidPageNum) || errors.Is(err, usecase.ErrInvalidPageSize) {
			h.writeJSON(w, http.StatusBadRequest, ErrorResponse{Result: false, Error: err.Error()})
			return
		}
		h.writeJSON(w, http.StatusInternalServerError, ErrorResponse{Result: false, Error: "database error"})
		return
	}

	h.writeJSON(w, http.StatusOK, UsersResponse{Result: true, Users: users})
}

// GetUserByID handles GET /users/{id}
func (h *UserHandler) GetUserByID(w http.ResponseWriter, r *http.Request, idStr string) {
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		h.writeJSON(w, http.StatusBadRequest, ErrorResponse{Result: false, Error: "invalid user id"})
		return
	}

	user, err := h.userUsecase.GetUserByID(id)
	if err != nil {
		if errors.Is(err, usecase.ErrUserNotFound) {
			h.writeJSON(w, http.StatusNotFound, ErrorResponse{Result: false, Error: "user not found"})
			return
		}
		h.writeJSON(w, http.StatusInternalServerError, ErrorResponse{Result: false, Error: "database error"})
		return
	}

	h.writeJSON(w, http.StatusOK, UserResponse{Result: true, User: user})
}

// CreateUser handles POST /users
func (h *UserHandler) CreateUser(w http.ResponseWriter, r *http.Request) {
	err := r.ParseForm()
	if err != nil {
		h.writeJSON(w, http.StatusBadRequest, ErrorResponse{Result: false, Error: "invalid form data"})
		return
	}

	name := r.FormValue("name")

	user, err := h.userUsecase.CreateUser(name)
	if err != nil {
		if errors.Is(err, usecase.ErrInvalidName) {
			h.writeJSON(w, http.StatusBadRequest, ErrorResponse{Result: false, Errors: []string{"name is required"}})
			return
		}
		h.writeJSON(w, http.StatusInternalServerError, ErrorResponse{Result: false, Error: "error creating user"})
		return
	}

	h.writeJSON(w, http.StatusOK, UserResponse{Result: true, User: user})
}

// Ping handles GET /users/ping
func (h *UserHandler) Ping(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte("pong!"))
}

// Router handles routing for /users endpoints
func (h *UserHandler) Router(w http.ResponseWriter, r *http.Request) {
	path := r.URL.Path

	// Handle /users/ping
	if path == "/users/ping" {
		h.Ping(w, r)
		return
	}

	// Handle /users (list or create)
	if path == "/users" {
		switch r.Method {
		case http.MethodGet:
			h.GetUsers(w, r)
		case http.MethodPost:
			h.CreateUser(w, r)
		default:
			h.writeJSON(w, http.StatusMethodNotAllowed, ErrorResponse{Result: false, Error: "method not allowed"})
		}
		return
	}

	// Handle /users/{id}
	if strings.HasPrefix(path, "/users/") {
		idStr := strings.TrimPrefix(path, "/users/")
		if idStr != "" && !strings.Contains(idStr, "/") {
			if r.Method != http.MethodGet {
				h.writeJSON(w, http.StatusMethodNotAllowed, ErrorResponse{Result: false, Error: "method not allowed"})
				return
			}
			h.GetUserByID(w, r, idStr)
			return
		}
	}

	h.writeJSON(w, http.StatusNotFound, ErrorResponse{Result: false, Error: "not found"})
}
