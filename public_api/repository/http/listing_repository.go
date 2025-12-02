package http

import (
	"99-be-exec/public_api/interfaces"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

type listingServiceResponse struct {
	Result   bool                 `json:"result"`
	Listings []interfaces.Listing `json:"listings,omitempty"`
	Listing  *interfaces.Listing  `json:"listing,omitempty"`
	Errors   interface{}          `json:"errors,omitempty"`
}

type listingRepository struct {
	baseURL    string
	httpClient *http.Client
}

// NewListingRepository creates a new HTTP listing repository
func NewListingRepository(baseURL string) interfaces.ListingRepository {
	return &listingRepository{
		baseURL: baseURL,
		httpClient: &http.Client{
			Timeout: 10 * time.Second,
		},
	}
}

// GetAll fetches all listings from the listing service
func (r *listingRepository) GetAll(pageNum, pageSize int, userID *int64) ([]interfaces.Listing, error) {
	reqURL := fmt.Sprintf("%s/listings?page_num=%d&page_size=%d", r.baseURL, pageNum, pageSize)
	if userID != nil {
		reqURL += fmt.Sprintf("&user_id=%d", *userID)
	}

	resp, err := r.httpClient.Get(reqURL)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("listing service returned status %d", resp.StatusCode)
	}

	var listingsResp listingServiceResponse
	err = json.NewDecoder(resp.Body).Decode(&listingsResp)
	if err != nil {
		return nil, err
	}

	if !listingsResp.Result {
		return nil, fmt.Errorf("failed to fetch listings")
	}

	return listingsResp.Listings, nil
}

// Create creates a new listing via the listing service
func (r *listingRepository) Create(userID int64, listingType string, price int64) (*interfaces.Listing, error) {
	formData := url.Values{}
	formData.Set("user_id", strconv.FormatInt(userID, 10))
	formData.Set("listing_type", listingType)
	formData.Set("price", strconv.FormatInt(price, 10))

	resp, err := r.httpClient.Post(
		r.baseURL+"/listings",
		"application/x-www-form-urlencoded",
		strings.NewReader(formData.Encode()),
	)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var listingResp listingServiceResponse
	err = json.NewDecoder(resp.Body).Decode(&listingResp)
	if err != nil {
		return nil, err
	}

	if !listingResp.Result {
		return nil, fmt.Errorf("failed to create listing")
	}

	return listingResp.Listing, nil
}
