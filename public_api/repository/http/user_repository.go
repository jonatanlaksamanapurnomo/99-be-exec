package http

import (
	"99-be-exec/public_api/interfaces"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"
)

type userServiceResponse struct {
	Result bool             `json:"result"`
	User   *interfaces.User `json:"user,omitempty"`
	Errors interface{}      `json:"errors,omitempty"`
}

type userRepository struct {
	baseURL    string
	httpClient *http.Client
}

// NewUserRepository creates a new HTTP user repository
func NewUserRepository(baseURL string) interfaces.UserRepository {
	return &userRepository{
		baseURL: baseURL,
		httpClient: &http.Client{
			Timeout: 10 * time.Second,
		},
	}
}

// GetByID fetches a user by ID from the user service
func (r *userRepository) GetByID(id int64) (*interfaces.User, error) {
	resp, err := r.httpClient.Get(fmt.Sprintf("%s/users/%d", r.baseURL, id))
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusNotFound {
		return nil, nil
	}

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("user service returned status %d", resp.StatusCode)
	}

	var userResp userServiceResponse
	err = json.NewDecoder(resp.Body).Decode(&userResp)
	if err != nil {
		return nil, err
	}

	if !userResp.Result {
		return nil, nil
	}

	return userResp.User, nil
}

// Create creates a new user via the user service
func (r *userRepository) Create(name string) (*interfaces.User, error) {
	formData := url.Values{}
	formData.Set("name", name)

	resp, err := r.httpClient.Post(
		r.baseURL+"/users",
		"application/x-www-form-urlencoded",
		strings.NewReader(formData.Encode()),
	)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var userResp userServiceResponse
	err = json.NewDecoder(resp.Body).Decode(&userResp)
	if err != nil {
		return nil, err
	}

	if !userResp.Result {
		return nil, fmt.Errorf("failed to create user")
	}

	return userResp.User, nil
}
