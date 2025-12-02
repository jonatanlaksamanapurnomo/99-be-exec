package interfaces

// User represents a user entity
type User struct {
	ID        int64  `json:"id"`
	Name      string `json:"name"`
	CreatedAt int64  `json:"created_at"`
	UpdatedAt int64  `json:"updated_at"`
}

// Listing represents a listing entity
type Listing struct {
	ID          int64  `json:"id"`
	UserID      int64  `json:"user_id,omitempty"`
	ListingType string `json:"listing_type"`
	Price       int64  `json:"price"`
	CreatedAt   int64  `json:"created_at"`
	UpdatedAt   int64  `json:"updated_at"`
}

// ListingWithUser represents a listing with embedded user data
type ListingWithUser struct {
	ID          int64  `json:"id"`
	ListingType string `json:"listing_type"`
	Price       int64  `json:"price"`
	CreatedAt   int64  `json:"created_at"`
	UpdatedAt   int64  `json:"updated_at"`
	User        *User  `json:"user"`
}

// CreateUserRequest represents input for creating a user
type CreateUserRequest struct {
	Name string `json:"name"`
}

// CreateListingRequest represents input for creating a listing
type CreateListingRequest struct {
	UserID      int64  `json:"user_id"`
	ListingType string `json:"listing_type"`
	Price       int64  `json:"price"`
}
