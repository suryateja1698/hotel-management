package amenities

import (
	"errors"
	"hotel-management/internal/models"
	"time"

	"gorm.io/gorm"
)

func (s *service) CreateAmenityRequest(reservationID uint, request *models.AmenityRequest) error {
	// Validate reservation
	if !isReservationActive(reservationID) {
		return errors.New("reservation is not active")
	}

	if !request.AmenityType.IsValid() {
		return errors.New("invalid amenity type")
	}

	if request.Quantity <= 0 {
		return errors.New("quantity must be greater than zero")
	}

	request.ReservationID = reservationID
	request.Status = models.StatusPending
	request.RequestedAt = time.Now()

	return s.repo.Create(request)
}

func (s *service) GetRequestsByReservationID(reservationID uint) ([]models.AmenityRequest, error) {
	return s.repo.GetByReservationID(reservationID)
}

func (s *service) UpdateRequestStatus(requestID uint, status models.AmenityRequestStatus) error {
	if !status.IsValid() {
		return errors.New("invalid status")
	}

	req, err := s.repo.GetByID(requestID)
	if err != nil {
		return err
	}

	if req == nil {
		return gorm.ErrRecordNotFound
	}

	if req.Status == models.StatusCompleted || req.Status == models.StatusCancelled {
		return errors.New("cannot update a completed or cancelled request")
	}

	var completedAt *time.Time
	if status == models.StatusCompleted {
		now := time.Now()
		completedAt = &now
	}

	return s.repo.UpdateStatus(requestID, status, completedAt)
}

func isReservationActive(reservationID uint) bool {
	// POC stub
	// In real system:
	// reservation repository / service call
	// check if reservation status is valid
	return true
}
