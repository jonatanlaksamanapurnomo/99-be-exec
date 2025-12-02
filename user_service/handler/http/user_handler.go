package http

import (
	"99-be-exec/user_service/interfaces"
	"99-be-exec/user_service/usecase"
	"errors"
	"net/http"
	"strconv"

	"github.com/labstack/echo/v4"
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

// GetUsers handles GET /users
func (h *UserHandler) GetUsers(c echo.Context) error {
	pageNumStr := c.QueryParam("page_num")
	pageSizeStr := c.QueryParam("page_size")

	pageNum := 1
	pageSize := 10

	if pageNumStr != "" {
		var err error
		pageNum, err = strconv.Atoi(pageNumStr)
		if err != nil {
			return c.JSON(http.StatusBadRequest, ErrorResponse{Result: false, Error: "invalid page_num"})
		}
	}

	if pageSizeStr != "" {
		var err error
		pageSize, err = strconv.Atoi(pageSizeStr)
		if err != nil {
			return c.JSON(http.StatusBadRequest, ErrorResponse{Result: false, Error: "invalid page_size"})
		}
	}

	users, err := h.userUsecase.GetAllUsers(pageNum, pageSize)
	if err != nil {
		if errors.Is(err, usecase.ErrInvalidPageNum) || errors.Is(err, usecase.ErrInvalidPageSize) {
			return c.JSON(http.StatusBadRequest, ErrorResponse{Result: false, Error: err.Error()})
		}
		return c.JSON(http.StatusInternalServerError, ErrorResponse{Result: false, Error: "database error"})
	}

	return c.JSON(http.StatusOK, UsersResponse{Result: true, Users: users})
}

// GetUserByID handles GET /users/:id
func (h *UserHandler) GetUserByID(c echo.Context) error {
	idStr := c.Param("id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		return c.JSON(http.StatusBadRequest, ErrorResponse{Result: false, Error: "invalid user id"})
	}

	user, err := h.userUsecase.GetUserByID(id)
	if err != nil {
		if errors.Is(err, usecase.ErrUserNotFound) {
			return c.JSON(http.StatusNotFound, ErrorResponse{Result: false, Error: "user not found"})
		}
		return c.JSON(http.StatusInternalServerError, ErrorResponse{Result: false, Error: "database error"})
	}

	return c.JSON(http.StatusOK, UserResponse{Result: true, User: user})
}

// CreateUser handles POST /users
func (h *UserHandler) CreateUser(c echo.Context) error {
	name := c.FormValue("name")

	user, err := h.userUsecase.CreateUser(name)
	if err != nil {
		if errors.Is(err, usecase.ErrInvalidName) {
			return c.JSON(http.StatusBadRequest, ErrorResponse{Result: false, Errors: []string{"name is required"}})
		}
		return c.JSON(http.StatusInternalServerError, ErrorResponse{Result: false, Error: "error creating user"})
	}

	return c.JSON(http.StatusOK, UserResponse{Result: true, User: user})
}

// Ping handles GET /users/ping
func (h *UserHandler) Ping(c echo.Context) error {
	return c.String(http.StatusOK, "pong!")
}
