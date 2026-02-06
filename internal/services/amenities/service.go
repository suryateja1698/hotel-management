package amenities

import (
	"hotel-management/internal/models"
	amenityRepo "hotel-management/internal/repositories/amenities"
)

type Service interface {
	CreateAmenityRequest(reservationID uint, request *models.AmenityRequest) error
	GetRequestsByReservationID(reservationID uint) ([]models.AmenityRequest, error)
	UpdateRequestStatus(requestID uint, status models.AmenityRequestStatus) error
}

type service struct {
	repo amenityRepo.Repository
}

func NewService(repo amenityRepo.Repository) Service {
	return &service{repo: repo}
}
