package http

import (
	"99-be-exec/user_service/interfaces"
	"99-be-exec/user_service/mocks"
	"99-be-exec/user_service/usecase"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/labstack/echo/v4"
	"go.uber.org/mock/gomock"
)

func TestUserHandler_GetUsers(t *testing.T) {
	tests := []struct {
		name           string
		queryParams    string
		mockUsers      []interfaces.User
		mockErr        error
		expectedStatus int
		expectedResult bool
		setupMock      bool
	}{
		{
			name:        "success - returns users",
			queryParams: "",
			mockUsers: []interfaces.User{
				{ID: 1, Name: "John", CreatedAt: 1000, UpdatedAt: 1000},
				{ID: 2, Name: "Jane", CreatedAt: 2000, UpdatedAt: 2000},
			},
			mockErr:        nil,
			expectedStatus: http.StatusOK,
			expectedResult: true,
			setupMock:      true,
		},
		{
			name:           "success - with pagination",
			queryParams:    "page_num=2&page_size=5",
			mockUsers:      []interfaces.User{},
			mockErr:        nil,
			expectedStatus: http.StatusOK,
			expectedResult: true,
			setupMock:      true,
		},
		{
			name:           "error - invalid page_num",
			queryParams:    "page_num=invalid",
			expectedStatus: http.StatusBadRequest,
			expectedResult: false,
			setupMock:      false,
		},
		{
			name:           "error - invalid page_size",
			queryParams:    "page_size=invalid",
			expectedStatus: http.StatusBadRequest,
			expectedResult: false,
			setupMock:      false,
		},
		{
			name:           "error - usecase error",
			queryParams:    "",
			mockErr:        usecase.ErrInvalidPageNum,
			expectedStatus: http.StatusBadRequest,
			expectedResult: false,
			setupMock:      true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			defer ctrl.Finish()

			mockUsecase := mocks.NewMockUserUsecase(ctrl)

			if tt.setupMock {
				mockUsecase.EXPECT().
					GetAllUsers(gomock.Any(), gomock.Any()).
					Return(tt.mockUsers, tt.mockErr)
			}

			handler := NewUserHandler(mockUsecase)

			e := echo.New()
			req := httptest.NewRequest(http.MethodGet, "/users?"+tt.queryParams, nil)
			rec := httptest.NewRecorder()
			c := e.NewContext(req, rec)

			handler.GetUsers(c)

			if rec.Code != tt.expectedStatus {
				t.Errorf("expected status %d, got %d", tt.expectedStatus, rec.Code)
			}

			var response map[string]interface{}
			json.Unmarshal(rec.Body.Bytes(), &response)

			if result, ok := response["result"].(bool); ok {
				if result != tt.expectedResult {
					t.Errorf("expected result %v, got %v", tt.expectedResult, result)
				}
			}
		})
	}
}

func TestUserHandler_GetUserByID(t *testing.T) {
	tests := []struct {
		name           string
		userID         string
		mockUser       *interfaces.User
		mockErr        error
		expectedStatus int
		expectedResult bool
		setupMock      bool
	}{
		{
			name:   "success - user found",
			userID: "1",
			mockUser: &interfaces.User{
				ID:        1,
				Name:      "John Doe",
				CreatedAt: 1000000,
				UpdatedAt: 1000000,
			},
			mockErr:        nil,
			expectedStatus: http.StatusOK,
			expectedResult: true,
			setupMock:      true,
		},
		{
			name:           "error - invalid id",
			userID:         "invalid",
			expectedStatus: http.StatusBadRequest,
			expectedResult: false,
			setupMock:      false,
		},
		{
			name:           "error - user not found",
			userID:         "999",
			mockErr:        usecase.ErrUserNotFound,
			expectedStatus: http.StatusNotFound,
			expectedResult: false,
			setupMock:      true,
		},
		{
			name:           "error - database error",
			userID:         "1",
			mockErr:        errors.New("database error"),
			expectedStatus: http.StatusInternalServerError,
			expectedResult: false,
			setupMock:      true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			defer ctrl.Finish()

			mockUsecase := mocks.NewMockUserUsecase(ctrl)

			if tt.setupMock {
				mockUsecase.EXPECT().
					GetUserByID(gomock.Any()).
					Return(tt.mockUser, tt.mockErr)
			}

			handler := NewUserHandler(mockUsecase)

			e := echo.New()
			req := httptest.NewRequest(http.MethodGet, "/users/"+tt.userID, nil)
			rec := httptest.NewRecorder()
			c := e.NewContext(req, rec)
			c.SetParamNames("id")
			c.SetParamValues(tt.userID)

			handler.GetUserByID(c)

			if rec.Code != tt.expectedStatus {
				t.Errorf("expected status %d, got %d", tt.expectedStatus, rec.Code)
			}

			var response map[string]interface{}
			json.Unmarshal(rec.Body.Bytes(), &response)

			if result, ok := response["result"].(bool); ok {
				if result != tt.expectedResult {
					t.Errorf("expected result %v, got %v", tt.expectedResult, result)
				}
			}
		})
	}
}

func TestUserHandler_CreateUser(t *testing.T) {
	tests := []struct {
		name           string
		formData       url.Values
		mockUser       *interfaces.User
		mockErr        error
		expectedStatus int
		expectedResult bool
	}{
		{
			name:     "success - user created",
			formData: url.Values{"name": {"John Doe"}},
			mockUser: &interfaces.User{
				ID:        1,
				Name:      "John Doe",
				CreatedAt: 1000000,
				UpdatedAt: 1000000,
			},
			mockErr:        nil,
			expectedStatus: http.StatusOK,
			expectedResult: true,
		},
		{
			name:           "error - empty name",
			formData:       url.Values{"name": {""}},
			mockErr:        usecase.ErrInvalidName,
			expectedStatus: http.StatusBadRequest,
			expectedResult: false,
		},
		{
			name:           "error - missing name",
			formData:       url.Values{},
			mockErr:        usecase.ErrInvalidName,
			expectedStatus: http.StatusBadRequest,
			expectedResult: false,
		},
		{
			name:           "error - database error",
			formData:       url.Values{"name": {"John Doe"}},
			mockErr:        errors.New("database error"),
			expectedStatus: http.StatusInternalServerError,
			expectedResult: false,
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
			req := httptest.NewRequest(http.MethodPost, "/users", strings.NewReader(tt.formData.Encode()))
			req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
			rec := httptest.NewRecorder()
			c := e.NewContext(req, rec)

			handler.CreateUser(c)

			if rec.Code != tt.expectedStatus {
				t.Errorf("expected status %d, got %d", tt.expectedStatus, rec.Code)
			}

			var response map[string]interface{}
			json.Unmarshal(rec.Body.Bytes(), &response)

			if result, ok := response["result"].(bool); ok {
				if result != tt.expectedResult {
					t.Errorf("expected result %v, got %v", tt.expectedResult, result)
				}
			}
		})
	}
}

func TestUserHandler_Ping(t *testing.T) {
	handler := NewUserHandler(nil)

	e := echo.New()
	req := httptest.NewRequest(http.MethodGet, "/users/ping", nil)
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)

	handler.Ping(c)

	if rec.Code != http.StatusOK {
		t.Errorf("expected status %d, got %d", http.StatusOK, rec.Code)
	}

	if rec.Body.String() != "pong!" {
		t.Errorf("expected body 'pong!', got '%s'", rec.Body.String())
	}
}

func TestUserHandler_Router(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockUsecase := mocks.NewMockUserUsecase(ctrl)

	// Setup expectations for router tests
	mockUsecase.EXPECT().
		GetAllUsers(gomock.Any(), gomock.Any()).
		Return([]interfaces.User{}, nil).
		AnyTimes()

	mockUsecase.EXPECT().
		GetUserByID(gomock.Any()).
		Return(&interfaces.User{ID: 1, Name: "Test"}, nil).
		AnyTimes()

	mockUsecase.EXPECT().
		CreateUser(gomock.Any()).
		Return(&interfaces.User{ID: 1, Name: "Test"}, nil).
		AnyTimes()

	handler := NewUserHandler(mockUsecase)

	tests := []struct {
		name           string
		method         string
		path           string
		expectedStatus int
		setupParam     bool
	}{
		{
			name:           "GET /users/ping",
			method:         http.MethodGet,
			path:           "/users/ping",
			expectedStatus: http.StatusOK,
		},
		{
			name:           "GET /users",
			method:         http.MethodGet,
			path:           "/users",
			expectedStatus: http.StatusOK,
		},
		{
			name:           "GET /users/1",
			method:         http.MethodGet,
			path:           "/users/1",
			expectedStatus: http.StatusOK,
			setupParam:     true,
		},
		{
			name:           "POST /users",
			method:         http.MethodPost,
			path:           "/users",
			expectedStatus: http.StatusOK,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			e := echo.New()
			var req *http.Request
			if tt.method == http.MethodPost {
				req = httptest.NewRequest(tt.method, tt.path, strings.NewReader("name=Test"))
				req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
			} else {
				req = httptest.NewRequest(tt.method, tt.path, nil)
			}
			rec := httptest.NewRecorder()
			c := e.NewContext(req, rec)

			if tt.setupParam {
				c.SetParamNames("id")
				c.SetParamValues("1")
			}

			switch tt.path {
			case "/users/ping":
				handler.Ping(c)
			case "/users":
				if tt.method == http.MethodGet {
					handler.GetUsers(c)
				} else {
					handler.CreateUser(c)
				}
			case "/users/1":
				handler.GetUserByID(c)
			}

			if rec.Code != tt.expectedStatus {
				t.Errorf("expected status %d, got %d", tt.expectedStatus, rec.Code)
			}
		})
	}
}
