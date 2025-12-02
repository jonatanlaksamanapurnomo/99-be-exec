package usecase

import (
	"99-be-exec/public_api/interfaces"
	"errors"
	"log"
)

var (
	ErrInvalidPageNum     = errors.New("invalid page_num")
	ErrInvalidPageSize    = errors.New("invalid page_size")
	ErrInvalidUserID      = errors.New("user_id is required")
	ErrInvalidListingType = errors.New("listing_type must be 'rent' or 'sale'")
	ErrInvalidPrice       = errors.New("price must be greater than 0")
)

type listingUsecase struct {
	listingRepo interfaces.ListingRepository
	userRepo    interfaces.UserRepository
}

// NewListingUsecase creates a new listing usecase
func NewListingUsecase(listingRepo interfaces.ListingRepository, userRepo interfaces.UserRepository) interfaces.ListingUsecase {
	return &listingUsecase{
		listingRepo: listingRepo,
		userRepo:    userRepo,
	}
}

// GetListingsWithUsers retrieves listings with embedded user data
func (u *listingUsecase) GetListingsWithUsers(pageNum, pageSize int, userID *int64) ([]interfaces.ListingWithUser, error) {
	if pageNum < 1 {
		return nil, ErrInvalidPageNum
	}
	if pageSize < 1 {
		return nil, ErrInvalidPageSize
	}

	listings, err := u.listingRepo.GetAll(pageNum, pageSize, userID)
	if err != nil {
		return nil, err
	}

	// Cache users to avoid duplicate requests
	userCache := make(map[int64]*interfaces.User)
	result := make([]interfaces.ListingWithUser, 0, len(listings))

	for _, listing := range listings {
		listingWithUser := interfaces.ListingWithUser{
			ID:          listing.ID,
			ListingType: listing.ListingType,
			Price:       listing.Price,
			CreatedAt:   listing.CreatedAt,
			UpdatedAt:   listing.UpdatedAt,
		}

		// Check cache first
		if user, ok := userCache[listing.UserID]; ok {
			listingWithUser.User = user
		} else {
			// Fetch user from user service
			user, err := u.userRepo.GetByID(listing.UserID)
			if err != nil {
				log.Printf("Error fetching user %d: %v", listing.UserID, err)
			} else if user != nil {
				userCache[listing.UserID] = user
				listingWithUser.User = user
			}
		}

		result = append(result, listingWithUser)
	}

	return result, nil
}

// CreateListing creates a new listing
func (u *listingUsecase) CreateListing(req interfaces.CreateListingRequest) (*interfaces.Listing, error) {
	// Validate request
	if req.UserID <= 0 {
		return nil, ErrInvalidUserID
	}
	if req.ListingType != "rent" && req.ListingType != "sale" {
		return nil, ErrInvalidListingType
	}
	if req.Price <= 0 {
		return nil, ErrInvalidPrice
	}

	return u.listingRepo.Create(req.UserID, req.ListingType, req.Price)
}
