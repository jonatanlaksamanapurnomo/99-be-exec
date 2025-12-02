package http

import (
	"99-be-exec/public_api/interfaces"
	"99-be-exec/public_api/interfaces/mocks"
	"99-be-exec/public_api/usecase"
	"bytes"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/labstack/echo/v4"
	"go.uber.org/mock/gomock"
)

func TestUserHandler_CreateUser(t *testing.T) {
	tests := []struct {
		name           string
		reqBody        interfaces.CreateUserRequest
		mockUser       *interfaces.User
		mockErr        error
		expectedStatus int
	}{
		{
			name:    "success - create user",
			reqBody: interfaces.CreateUserRequest{Name: "John Doe"},
			mockUser: &interfaces.User{
				ID:        1,
				Name:      "John Doe",
				CreatedAt: 1000000,
				UpdatedAt: 1000000,
			},
			expectedStatus: http.StatusOK,
		},
		{
			name:           "error - empty name",
			reqBody:        interfaces.CreateUserRequest{Name: ""},
			mockErr:        usecase.ErrInvalidName,
			expectedStatus: http.StatusBadRequest,
		},
		{
			name:           "error - service error",
			reqBody:        interfaces.CreateUserRequest{Name: "John Doe"},
			mockErr:        errors.New("service error"),
			expectedStatus: http.StatusInternalServerError,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			defer ctrl.Finish()

			mockUsecase := mocks.NewMockUserUsecase(ctrl)
			mockUsecase.EXPECT().
				CreateUser(gomock.Any()).
				Return(tt.mockUser, tt.mockErr)

			handler := NewUserHandler(mockUsecase)

			e := echo.New()
			body, _ := json.Marshal(tt.reqBody)
			req := httptest.NewRequest(http.MethodPost, "/public-api/users", bytes.NewReader(body))
			req.Header.Set("Content-Type", "application/json")
			rec := httptest.NewRecorder()
			c := e.NewContext(req, rec)

			handler.CreateUser(c)

			if rec.Code != tt.expectedStatus {
				t.Errorf("expected status %d, got %d", tt.expectedStatus, rec.Code)
			}

			if tt.expectedStatus == http.StatusOK {
				var response UserResponse
				json.Unmarshal(rec.Body.Bytes(), &response)

				if response.User == nil {
					t.Error("expected user in response")
					return
				}

				if response.User.ID != tt.mockUser.ID {
					t.Errorf("expected user ID %d, got %d", tt.mockUser.ID, response.User.ID)
				}
			}
		})
	}
}

func TestUserHandler_CreateUser_InvalidJSON(t *testing.T) {
	handler := NewUserHandler(nil)

	e := echo.New()
	req := httptest.NewRequest(http.MethodPost, "/public-api/users", bytes.NewReader([]byte("invalid json")))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)

	handler.CreateUser(c)

	if rec.Code != http.StatusBadRequest {
		t.Errorf("expected status %d, got %d", http.StatusBadRequest, rec.Code)
	}

	var response ErrorResponse
	json.Unmarshal(rec.Body.Bytes(), &response)

	if response.Error != "invalid JSON body" {
		t.Errorf("expected error 'invalid JSON body', got '%s'", response.Error)
	}
}
