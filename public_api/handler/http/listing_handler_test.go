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

func TestListingHandler_GetListings(t *testing.T) {
	tests := []struct {
		name           string
		queryParams    string
		mockListings   []interfaces.ListingWithUser
		mockErr        error
		expectedStatus int
		expectedResult bool
		setupMock      bool
	}{
		{
			name:        "success - returns listings",
			queryParams: "",
			mockListings: []interfaces.ListingWithUser{
				{
					ID:          1,
					ListingType: "rent",
					Price:       5000,
					User:        &interfaces.User{ID: 1, Name: "John"},
				},
			},
			expectedStatus: http.StatusOK,
			expectedResult: true,
			setupMock:      true,
		},
		{
			name:           "success - with pagination",
			queryParams:    "page_num=2&page_size=5",
			mockListings:   []interfaces.ListingWithUser{},
			expectedStatus: http.StatusOK,
			expectedResult: true,
			setupMock:      true,
		},
		{
			name:           "success - with user_id filter",
			queryParams:    "user_id=1",
			mockListings:   []interfaces.ListingWithUser{},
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
			name:           "error - invalid user_id",
			queryParams:    "user_id=invalid",
			expectedStatus: http.StatusBadRequest,
			expectedResult: false,
			setupMock:      false,
		},
		{
			name:           "error - usecase validation error",
			queryParams:    "",
			mockErr:        usecase.ErrInvalidPageNum,
			expectedStatus: http.StatusBadRequest,
			expectedResult: false,
			setupMock:      true,
		},
		{
			name:           "error - usecase internal error",
			queryParams:    "",
			mockErr:        errors.New("service unavailable"),
			expectedStatus: http.StatusInternalServerError,
			expectedResult: false,
			setupMock:      true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			defer ctrl.Finish()

			mockUsecase := mocks.NewMockListingUsecase(ctrl)

			if tt.setupMock {
				mockUsecase.EXPECT().
					GetListingsWithUsers(gomock.Any(), gomock.Any(), gomock.Any()).
					Return(tt.mockListings, tt.mockErr)
			}

			handler := NewListingHandler(mockUsecase)

			e := echo.New()
			req := httptest.NewRequest(http.MethodGet, "/public-api/listings?"+tt.queryParams, nil)
			rec := httptest.NewRecorder()
			c := e.NewContext(req, rec)

			handler.GetListings(c)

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

func TestListingHandler_CreateListing(t *testing.T) {
	tests := []struct {
		name           string
		reqBody        interfaces.CreateListingRequest
		mockListing    *interfaces.Listing
		mockErr        error
		expectedStatus int
	}{
		{
			name: "success - create listing",
			reqBody: interfaces.CreateListingRequest{
				UserID:      1,
				ListingType: "rent",
				Price:       5000,
			},
			mockListing: &interfaces.Listing{
				ID:          1,
				UserID:      1,
				ListingType: "rent",
				Price:       5000,
			},
			expectedStatus: http.StatusOK,
		},
		{
			name: "error - invalid user_id",
			reqBody: interfaces.CreateListingRequest{
				UserID:      0,
				ListingType: "rent",
				Price:       5000,
			},
			mockErr:        usecase.ErrInvalidUserID,
			expectedStatus: http.StatusBadRequest,
		},
		{
			name: "error - invalid listing_type",
			reqBody: interfaces.CreateListingRequest{
				UserID:      1,
				ListingType: "invalid",
				Price:       5000,
			},
			mockErr:        usecase.ErrInvalidListingType,
			expectedStatus: http.StatusBadRequest,
		},
		{
			name: "error - invalid price",
			reqBody: interfaces.CreateListingRequest{
				UserID:      1,
				ListingType: "rent",
				Price:       0,
			},
			mockErr:        usecase.ErrInvalidPrice,
			expectedStatus: http.StatusBadRequest,
		},
		{
			name: "error - service error",
			reqBody: interfaces.CreateListingRequest{
				UserID:      1,
				ListingType: "rent",
				Price:       5000,
			},
			mockErr:        errors.New("service error"),
			expectedStatus: http.StatusInternalServerError,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			defer ctrl.Finish()

			mockUsecase := mocks.NewMockListingUsecase(ctrl)
			mockUsecase.EXPECT().
				CreateListing(gomock.Any()).
				Return(tt.mockListing, tt.mockErr)

			handler := NewListingHandler(mockUsecase)

			e := echo.New()
			body, _ := json.Marshal(tt.reqBody)
			req := httptest.NewRequest(http.MethodPost, "/public-api/listings", bytes.NewReader(body))
			req.Header.Set("Content-Type", "application/json")
			rec := httptest.NewRecorder()
			c := e.NewContext(req, rec)

			handler.CreateListing(c)

			if rec.Code != tt.expectedStatus {
				t.Errorf("expected status %d, got %d", tt.expectedStatus, rec.Code)
			}
		})
	}
}

func TestListingHandler_CreateListing_InvalidJSON(t *testing.T) {
	handler := NewListingHandler(nil)

	e := echo.New()
	req := httptest.NewRequest(http.MethodPost, "/public-api/listings", bytes.NewReader([]byte("invalid json")))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)

	handler.CreateListing(c)

	if rec.Code != http.StatusBadRequest {
		t.Errorf("expected status %d, got %d", http.StatusBadRequest, rec.Code)
	}
}
