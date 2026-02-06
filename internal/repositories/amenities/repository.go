package amenities

import (
	"time"

	"gorm.io/gorm"

	"hotel-management/internal/models"
)

//go:generate mockgen -source=repository.go -destination=../../mocks/repositories/amenities/repository.go -package=amenities
type Repository interface {
	Create(request *models.AmenityRequest) error
	GetByID(id uint) (*models.AmenityRequest, error)
	GetByReservationID(reservationID uint) ([]models.AmenityRequest, error)
	UpdateStatus(id uint, status models.AmenityRequestStatus, completedAt *time.Time) error
}

type repository struct {
	db *gorm.DB
}

func NewRepository(db *gorm.DB) Repository {
	return &repository{db: db}
}
