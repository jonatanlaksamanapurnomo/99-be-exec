package usecase

import (
	"errors"
	"testing"

	"go.uber.org/mock/gomock"

	"99-be-exec/public_api/interfaces"
	"99-be-exec/public_api/interfaces/mocks"
)

func TestUserUsecase_CreateUser(t *testing.T) {
	tests := []struct {
		name      string
		req       interfaces.CreateUserRequest
		mockUser  *interfaces.User
		mockErr   error
		wantErr   error
		setupMock bool
	}{
		{
			name: "success - create user",
			req:  interfaces.CreateUserRequest{Name: "John Doe"},
			mockUser: &interfaces.User{
				ID:        1,
				Name:      "John Doe",
				CreatedAt: 1000000,
				UpdatedAt: 1000000,
			},
			wantErr:   nil,
			setupMock: true,
		},
		{
			name: "success - trims whitespace",
			req:  interfaces.CreateUserRequest{Name: "  John Doe  "},
			mockUser: &interfaces.User{
				ID:        1,
				Name:      "John Doe",
				CreatedAt: 1000000,
				UpdatedAt: 1000000,
			},
			wantErr:   nil,
			setupMock: true,
		},
		{
			name:      "error - empty name",
			req:       interfaces.CreateUserRequest{Name: ""},
			wantErr:   ErrInvalidName,
			setupMock: false,
		},
		{
			name:      "error - whitespace only name",
			req:       interfaces.CreateUserRequest{Name: "   "},
			wantErr:   ErrInvalidName,
			setupMock: false,
		},
		{
			name:      "error - repository error",
			req:       interfaces.CreateUserRequest{Name: "John Doe"},
			mockErr:   errors.New("service error"),
			wantErr:   errors.New("service error"),
			setupMock: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			defer ctrl.Finish()

			mockUserRepo := mocks.NewMockUserRepository(ctrl)

			if tt.setupMock {
				mockUserRepo.EXPECT().
					Create(gomock.Any()).
					Return(tt.mockUser, tt.mockErr)
			}

			uc := NewUserUsecase(mockUserRepo)
			user, err := uc.CreateUser(tt.req)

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

			if user.ID != tt.mockUser.ID {
				t.Errorf("expected user ID %d, got %d", tt.mockUser.ID, user.ID)
			}
		})
	}
}
