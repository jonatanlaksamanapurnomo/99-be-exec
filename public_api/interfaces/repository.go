package interfaces

//go:generate mockgen -destination=mocks/mock_user_repository.go -package=mocks 99-be-exec/public_api/interfaces UserRepository
//go:generate mockgen -destination=mocks/mock_listing_repository.go -package=mocks 99-be-exec/public_api/interfaces ListingRepository

// UserRepository defines the interface for user data access
type UserRepository interface {
	GetByID(id int64) (*User, error)
	Create(name string) (*User, error)
}

// ListingRepository defines the interface for listing data access
type ListingRepository interface {
	GetAll(pageNum, pageSize int, userID *int64) ([]Listing, error)
	Create(userID int64, listingType string, price int64) (*Listing, error)
}
