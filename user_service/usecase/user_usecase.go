package usecase

import (
	"99-be-exec/user_service/interfaces"
	"errors"
	"strings"
)

var (
	ErrUserNotFound    = errors.New("user not found")
	ErrInvalidName     = errors.New("name is required")
	ErrInvalidPageNum  = errors.New("invalid page_num")
	ErrInvalidPageSize = errors.New("invalid page_size")
)

type userUsecase struct {
	UserRepo interfaces.UserRepository `json:"user_repo,omitempty"`
}

// NewUserUsecase creates a new user usecase
func NewUserUsecase(repo interfaces.UserRepository) interfaces.UserUsecase {
	return &userUsecase{UserRepo: repo}
}

// GetAllUsers retrieves all users with pagination
func (u *userUsecase) GetAllUsers(pageNum, pageSize int) ([]interfaces.User, error) {
	if pageNum < 1 {
		return nil, ErrInvalidPageNum
	}
	if pageSize < 1 {
		return nil, ErrInvalidPageSize
	}

	return u.UserRepo.GetAll(pageNum, pageSize)
}

// GetUserByID retrieves a user by ID
func (u *userUsecase) GetUserByID(id int64) (*interfaces.User, error) {
	user, err := u.UserRepo.GetByID(id)
	if err != nil {
		return nil, err
	}
	if user == nil {
		return nil, ErrUserNotFound
	}
	return user, nil
}

// CreateUser creates a new user
func (u *userUsecase) CreateUser(name string) (*interfaces.User, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return nil, ErrInvalidName
	}

	return u.UserRepo.Create(name)
}
