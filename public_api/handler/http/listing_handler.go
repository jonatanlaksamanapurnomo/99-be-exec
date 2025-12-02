package http

import (
	"99-be-exec/public_api/interfaces"
	"99-be-exec/public_api/usecase"
	"errors"
	"net/http"
	"strconv"

	"github.com/labstack/echo/v4"
)

type ListingsResponse struct {
	Result   bool                         `json:"result"`
	Listings []interfaces.ListingWithUser `json:"listings"`
}

type ListingResponse struct {
	Listing *interfaces.Listing `json:"listing"`
}

type ListingHandler struct {
	listingUsecase interfaces.ListingUsecase
}

func NewListingHandler(uc interfaces.ListingUsecase) *ListingHandler {
	return &ListingHandler{listingUsecase: uc}
}

func (h *ListingHandler) GetListings(c echo.Context) error {
	pageNumStr := c.QueryParam("page_num")
	pageSizeStr := c.QueryParam("page_size")
	userIDStr := c.QueryParam("user_id")

	pageNum := 1
	pageSize := 10
	var userID *int64

	if pageNumStr != "" {
		var err error
		pageNum, err = strconv.Atoi(pageNumStr)
		if err != nil {
			return c.JSON(http.StatusBadRequest, ErrorResponse{Result: false, Error: "invalid page_num"})
		}
	}

	if pageSizeStr != "" {
		var err error
		pageSize, err = strconv.Atoi(pageSizeStr)
		if err != nil {
			return c.JSON(http.StatusBadRequest, ErrorResponse{Result: false, Error: "invalid page_size"})
		}
	}

	if userIDStr != "" {
		id, err := strconv.ParseInt(userIDStr, 10, 64)
		if err != nil {
			return c.JSON(http.StatusBadRequest, ErrorResponse{Result: false, Error: "invalid user_id"})
		}
		userID = &id
	}

	listings, err := h.listingUsecase.GetListingsWithUsers(pageNum, pageSize, userID)
	if err != nil {
		if errors.Is(err, usecase.ErrInvalidPageNum) || errors.Is(err, usecase.ErrInvalidPageSize) {
			return c.JSON(http.StatusBadRequest, ErrorResponse{Result: false, Error: err.Error()})
		}
		return c.JSON(http.StatusInternalServerError, ErrorResponse{Result: false, Error: "error fetching listings"})
	}

	return c.JSON(http.StatusOK, ListingsResponse{Result: true, Listings: listings})
}

func (h *ListingHandler) CreateListing(c echo.Context) error {
	var req interfaces.CreateListingRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, ErrorResponse{Result: false, Error: "invalid JSON body"})
	}

	listing, err := h.listingUsecase.CreateListing(req)
	if err != nil {
		if errors.Is(err, usecase.ErrInvalidUserID) ||
			errors.Is(err, usecase.ErrInvalidListingType) ||
			errors.Is(err, usecase.ErrInvalidPrice) {
			return c.JSON(http.StatusBadRequest, ErrorResponse{Result: false, Errors: []string{err.Error()}})
		}
		return c.JSON(http.StatusInternalServerError, ErrorResponse{Result: false, Error: "error creating listing"})
	}

	return c.JSON(http.StatusOK, ListingResponse{Listing: listing})
}
