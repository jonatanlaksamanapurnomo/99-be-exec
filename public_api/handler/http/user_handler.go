package http

import (
	"99-be-exec/public_api/interfaces"
	"99-be-exec/public_api/usecase"
	"errors"
	"net/http"

	"github.com/labstack/echo/v4"
)

type UserResponse struct {
	User *interfaces.User `json:"user"`
}

type UserHandler struct {
	userUsecase interfaces.UserUsecase
}

// NewUserHandler creates a new user HTTP handler
func NewUserHandler(uc interfaces.UserUsecase) *UserHandler {
	return &UserHandler{userUsecase: uc}
}

// CreateUser handles POST /public-api/users
func (h *UserHandler) CreateUser(c echo.Context) error {
	var req interfaces.CreateUserRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, ErrorResponse{Result: false, Error: "invalid JSON body"})
	}

	user, err := h.userUsecase.CreateUser(req)
	if err != nil {
		if errors.Is(err, usecase.ErrInvalidName) {
			return c.JSON(http.StatusBadRequest, ErrorResponse{Result: false, Errors: []string{"name is required"}})
		}
		return c.JSON(http.StatusInternalServerError, ErrorResponse{Result: false, Error: "error creating user"})
	}

	return c.JSON(http.StatusOK, UserResponse{User: user})
}
