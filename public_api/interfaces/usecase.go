package interfaces

//go:generate mockgen -destination=mocks/mock_listing_usecase.go -package=mocks 99-be-exec/public_api/interfaces ListingUsecase
//go:generate mockgen -destination=mocks/mock_user_usecase.go -package=mocks 99-be-exec/public_api/interfaces UserUsecase

// ListingUsecase defines the interface for listing business logic
type ListingUsecase interface {
	GetListingsWithUsers(pageNum, pageSize int, userID *int64) ([]ListingWithUser, error)
	CreateListing(req CreateListingRequest) (*Listing, error)
}

// UserUsecase defines the interface for user business logic
type UserUsecase interface {
	CreateUser(req CreateUserRequest) (*User, error)
}
