package usecase

import (
	"99-be-exec/public_api/interfaces"
	"errors"
	"strings"
)

var (
	ErrInvalidName = errors.New("name is required")
)

type userUsecase struct {
	userRepo interfaces.UserRepository
}

// NewUserUsecase creates a new user usecase
func NewUserUsecase(userRepo interfaces.UserRepository) interfaces.UserUsecase {
	return &userUsecase{userRepo: userRepo}
}

// CreateUser creates a new user
func (u *userUsecase) CreateUser(req interfaces.CreateUserRequest) (*interfaces.User, error) {
	name := strings.TrimSpace(req.Name)
	if name == "" {
		return nil, ErrInvalidName
	}

	return u.userRepo.Create(name)
}
