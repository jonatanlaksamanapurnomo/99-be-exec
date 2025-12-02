package interfaces

//go:generate mockgen -destination=../mocks/mock_user_repository.go -package=mocks 99-be-exec/user_service/interfaces UserRepository
//go:generate mockgen -destination=../mocks/mock_user_usecase.go -package=mocks 99-be-exec/user_service/interfaces UserUsecase
type User struct {
	ID        int64  `json:"id"`
	Name      string `json:"name"`
	CreatedAt int64  `json:"created_at"`
	UpdatedAt int64  `json:"updated_at"`
}

type UserRepository interface {
	GetAll(pageNum, pageSize int) ([]User, error)
	GetByID(id int64) (*User, error)
	Create(name string) (*User, error)
}

type UserUsecase interface {
	GetAllUsers(pageNum, pageSize int) ([]User, error)
	GetUserByID(id int64) (*User, error)
	CreateUser(name string) (*User, error)
}
