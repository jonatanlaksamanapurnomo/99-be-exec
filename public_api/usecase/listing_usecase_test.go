package usecase

import (
	"errors"
	"testing"

	"go.uber.org/mock/gomock"

	"99-be-exec/public_api/interfaces"
	"99-be-exec/public_api/interfaces/mocks"
)

func TestListingUsecase_GetListingsWithUsers(t *testing.T) {
	tests := []struct {
		name         string
		pageNum      int
		pageSize     int
		userID       *int64
		mockListings []interfaces.Listing
		mockUsers    map[int64]*interfaces.User
		listingErr   error
		wantErr      error
		wantLen      int
		setupMock    bool
	}{
		{
			name:     "success - returns listings with users",
			pageNum:  1,
			pageSize: 10,
			mockListings: []interfaces.Listing{
				{ID: 1, UserID: 1, ListingType: "rent", Price: 5000, CreatedAt: 1000, UpdatedAt: 1000},
				{ID: 2, UserID: 2, ListingType: "sale", Price: 100000, CreatedAt: 2000, UpdatedAt: 2000},
			},
			mockUsers: map[int64]*interfaces.User{
				1: {ID: 1, Name: "John", CreatedAt: 1000, UpdatedAt: 1000},
				2: {ID: 2, Name: "Jane", CreatedAt: 1000, UpdatedAt: 1000},
			},
			wantErr:   nil,
			wantLen:   2,
			setupMock: true,
		},
		{
			name:         "success - empty list",
			pageNum:      1,
			pageSize:     10,
			mockListings: []interfaces.Listing{},
			mockUsers:    map[int64]*interfaces.User{},
			wantErr:      nil,
			wantLen:      0,
			setupMock:    true,
		},
		{
			name:     "success - user not found for listing",
			pageNum:  1,
			pageSize: 10,
			mockListings: []interfaces.Listing{
				{ID: 1, UserID: 999, ListingType: "rent", Price: 5000},
			},
			mockUsers: map[int64]*interfaces.User{},
			wantErr:   nil,
			wantLen:   1,
			setupMock: true,
		},
		{
			name:     "success - caches users",
			pageNum:  1,
			pageSize: 10,
			mockListings: []interfaces.Listing{
				{ID: 1, UserID: 1, ListingType: "rent", Price: 5000},
				{ID: 2, UserID: 1, ListingType: "sale", Price: 10000},
			},
			mockUsers: map[int64]*interfaces.User{
				1: {ID: 1, Name: "John"},
			},
			wantErr:   nil,
			wantLen:   2,
			setupMock: true,
		},
		{
			name:      "error - invalid page_num",
			pageNum:   0,
			pageSize:  10,
			wantErr:   ErrInvalidPageNum,
			setupMock: false,
		},
		{
			name:      "error - invalid page_size",
			pageNum:   1,
			pageSize:  0,
			wantErr:   ErrInvalidPageSize,
			setupMock: false,
		},
		{
			name:       "error - listing repository error",
			pageNum:    1,
			pageSize:   10,
			listingErr: errors.New("service unavailable"),
			wantErr:    errors.New("service unavailable"),
			setupMock:  true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			defer ctrl.Finish()

			mockListingRepo := mocks.NewMockListingRepository(ctrl)
			mockUserRepo := mocks.NewMockUserRepository(ctrl)

			if tt.setupMock {
				mockListingRepo.EXPECT().
					GetAll(tt.pageNum, tt.pageSize, tt.userID).
					Return(tt.mockListings, tt.listingErr)

				// Setup user repo expectations only if listings were returned successfully
				if tt.listingErr == nil {
					for _, listing := range tt.mockListings {
						if _, alreadyCalled := tt.mockUsers[listing.UserID]; alreadyCalled {
							// Only expect GetByID once per unique userID
							user := tt.mockUsers[listing.UserID]
							mockUserRepo.EXPECT().
								GetByID(listing.UserID).
								Return(user, nil).
								MaxTimes(1)
						} else {
							mockUserRepo.EXPECT().
								GetByID(listing.UserID).
								Return(nil, nil).
								MaxTimes(1)
						}
					}
				}
			}

			uc := NewListingUsecase(mockListingRepo, mockUserRepo)
			listings, err := uc.GetListingsWithUsers(tt.pageNum, tt.pageSize, tt.userID)

			if tt.wantErr != nil {
				if err == nil {
					t.Errorf("expected error %v, got nil", tt.wantErr)
					return
				}
				if err.Error() != tt.wantErr.Error() {
					t.Errorf("expected error %v, got %v", tt.wantErr, err)
				}
				return
			}

			if err != nil {
				t.Errorf("unexpected error: %v", err)
				return
			}

			if len(listings) != tt.wantLen {
				t.Errorf("expected %d listings, got %d", tt.wantLen, len(listings))
			}
		})
	}
}

func TestListingUsecase_CreateListing(t *testing.T) {
	tests := []struct {
		name        string
		req         interfaces.CreateListingRequest
		mockListing *interfaces.Listing
		mockErr     error
		wantErr     error
		setupMock   bool
	}{
		{
			name: "success - create rent listing",
			req: interfaces.CreateListingRequest{
				UserID:      1,
				ListingType: "rent",
				Price:       5000,
			},
			mockListing: &interfaces.Listing{
				ID:          1,
				UserID:      1,
				ListingType: "rent",
				Price:       5000,
				CreatedAt:   1000000,
				UpdatedAt:   1000000,
			},
			wantErr:   nil,
			setupMock: true,
		},
		{
			name: "success - create sale listing",
			req: interfaces.CreateListingRequest{
				UserID:      1,
				ListingType: "sale",
				Price:       100000,
			},
			mockListing: &interfaces.Listing{
				ID:          2,
				UserID:      1,
				ListingType: "sale",
				Price:       100000,
			},
			wantErr:   nil,
			setupMock: true,
		},
		{
			name: "error - invalid user_id (zero)",
			req: interfaces.CreateListingRequest{
				UserID:      0,
				ListingType: "rent",
				Price:       5000,
			},
			wantErr:   ErrInvalidUserID,
			setupMock: false,
		},
		{
			name: "error - invalid user_id (negative)",
			req: interfaces.CreateListingRequest{
				UserID:      -1,
				ListingType: "rent",
				Price:       5000,
			},
			wantErr:   ErrInvalidUserID,
			setupMock: false,
		},
		{
			name: "error - invalid listing_type",
			req: interfaces.CreateListingRequest{
				UserID:      1,
				ListingType: "invalid",
				Price:       5000,
			},
			wantErr:   ErrInvalidListingType,
			setupMock: false,
		},
		{
			name: "error - empty listing_type",
			req: interfaces.CreateListingRequest{
				UserID:      1,
				ListingType: "",
				Price:       5000,
			},
			wantErr:   ErrInvalidListingType,
			setupMock: false,
		},
		{
			name: "error - invalid price (zero)",
			req: interfaces.CreateListingRequest{
				UserID:      1,
				ListingType: "rent",
				Price:       0,
			},
			wantErr:   ErrInvalidPrice,
			setupMock: false,
		},
		{
			name: "error - invalid price (negative)",
			req: interfaces.CreateListingRequest{
				UserID:      1,
				ListingType: "rent",
				Price:       -100,
			},
			wantErr:   ErrInvalidPrice,
			setupMock: false,
		},
		{
			name: "error - repository error",
			req: interfaces.CreateListingRequest{
				UserID:      1,
				ListingType: "rent",
				Price:       5000,
			},
			mockErr:   errors.New("service error"),
			wantErr:   errors.New("service error"),
			setupMock: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			defer ctrl.Finish()

			mockListingRepo := mocks.NewMockListingRepository(ctrl)

			if tt.setupMock {
				mockListingRepo.EXPECT().
					Create(tt.req.UserID, tt.req.ListingType, tt.req.Price).
					Return(tt.mockListing, tt.mockErr)
			}

			uc := NewListingUsecase(mockListingRepo, nil)
			listing, err := uc.CreateListing(tt.req)

			if tt.wantErr != nil {
				if err == nil {
					t.Errorf("expected error %v, got nil", tt.wantErr)
					return
				}
				if err.Error() != tt.wantErr.Error() {
					t.Errorf("expected error %v, got %v", tt.wantErr, err)
				}
				return
			}

			if err != nil {
				t.Errorf("unexpected error: %v", err)
				return
			}

			if listing.ID != tt.mockListing.ID {
				t.Errorf("expected listing ID %d, got %d", tt.mockListing.ID, listing.ID)
			}
		})
	}
}
