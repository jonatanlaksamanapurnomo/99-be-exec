package usecase

import (
	"99-be-exec/user_service/interfaces"
	"99-be-exec/user_service/mocks"
	"errors"
	"testing"

	"go.uber.org/mock/gomock"
)

func TestUserUsecase_GetAllUsers(t *testing.T) {
	tests := []struct {
		name      string
		pageNum   int
		pageSize  int
		mockUsers []interfaces.User
		mockErr   error
		wantErr   error
		wantLen   int
		setupMock bool
	}{
		{
			name:     "success - returns users",
			pageNum:  1,
			pageSize: 10,
			mockUsers: []interfaces.User{
				{ID: 1, Name: "John", CreatedAt: 1000, UpdatedAt: 1000},
				{ID: 2, Name: "Jane", CreatedAt: 2000, UpdatedAt: 2000},
			},
			mockErr:   nil,
			wantErr:   nil,
			wantLen:   2,
			setupMock: true,
		},
		{
			name:      "success - empty list",
			pageNum:   1,
			pageSize:  10,
			mockUsers: []interfaces.User{},
			mockErr:   nil,
			wantErr:   nil,
			wantLen:   0,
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
			name:      "error - negative page_num",
			pageNum:   -1,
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
			name:      "error - negative page_size",
			pageNum:   1,
			pageSize:  -1,
			wantErr:   ErrInvalidPageSize,
			setupMock: false,
		},
		{
			name:      "error - repository error",
			pageNum:   1,
			pageSize:  10,
			mockErr:   errors.New("database error"),
			wantErr:   errors.New("database error"),
			setupMock: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			defer ctrl.Finish()

			mockRepo := mocks.NewMockUserRepository(ctrl)

			if tt.setupMock {
				mockRepo.EXPECT().
					GetAll(tt.pageNum, tt.pageSize).
					Return(tt.mockUsers, tt.mockErr)
			}

			uc := NewUserUsecase(mockRepo)
			users, err := uc.GetAllUsers(tt.pageNum, tt.pageSize)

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

			if len(users) != tt.wantLen {
				t.Errorf("expected %d users, got %d", tt.wantLen, len(users))
			}
		})
	}
}

func TestUserUsecase_GetUserByID(t *testing.T) {
	tests := []struct {
		name     string
		id       int64
		mockUser *interfaces.User
		mockErr  error
		wantErr  error
	}{
		{
			name: "success - user found",
			id:   1,
			mockUser: &interfaces.User{
				ID:        1,
				Name:      "John Doe",
				CreatedAt: 1000000,
				UpdatedAt: 1000000,
			},
			mockErr: nil,
			wantErr: nil,
		},
		{
			name:     "error - user not found",
			id:       999,
			mockUser: nil,
			mockErr:  nil,
			wantErr:  ErrUserNotFound,
		},
		{
			name:     "error - repository error",
			id:       1,
			mockUser: nil,
			mockErr:  errors.New("database error"),
			wantErr:  errors.New("database error"),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			defer ctrl.Finish()

			mockRepo := mocks.NewMockUserRepository(ctrl)
			mockRepo.EXPECT().
				GetByID(tt.id).
				Return(tt.mockUser, tt.mockErr)

			uc := NewUserUsecase(mockRepo)
			user, err := uc.GetUserByID(tt.id)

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
			if user.Name != tt.mockUser.Name {
				t.Errorf("expected user name %s, got %s", tt.mockUser.Name, user.Name)
			}
		})
	}
}

func TestUserUsecase_CreateUser(t *testing.T) {
	tests := []struct {
		name      string
		inputName string
		mockUser  *interfaces.User
		mockErr   error
		wantErr   error
		setupMock bool
	}{
		{
			name:      "success - user created",
			inputName: "John Doe",
			mockUser: &interfaces.User{
				ID:        1,
				Name:      "John Doe",
				CreatedAt: 1000000,
				UpdatedAt: 1000000,
			},
			mockErr:   nil,
			wantErr:   nil,
			setupMock: true,
		},
		{
			name:      "success - trims whitespace",
			inputName: "  John Doe  ",
			mockUser: &interfaces.User{
				ID:        1,
				Name:      "John Doe",
				CreatedAt: 1000000,
				UpdatedAt: 1000000,
			},
			mockErr:   nil,
			wantErr:   nil,
			setupMock: true,
		},
		{
			name:      "error - empty name",
			inputName: "",
			wantErr:   ErrInvalidName,
			setupMock: false,
		},
		{
			name:      "error - whitespace only name",
			inputName: "   ",
			wantErr:   ErrInvalidName,
			setupMock: false,
		},
		{
			name:      "error - repository error",
			inputName: "John Doe",
			mockErr:   errors.New("database error"),
			wantErr:   errors.New("database error"),
			setupMock: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			defer ctrl.Finish()

			mockRepo := mocks.NewMockUserRepository(ctrl)

			if tt.setupMock {
				mockRepo.EXPECT().
					Create(gomock.Any()).
					Return(tt.mockUser, tt.mockErr)
			}

			uc := NewUserUsecase(mockRepo)
			user, err := uc.CreateUser(tt.inputName)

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
