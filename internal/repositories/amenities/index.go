package amenities

import (
	"errors"
	"hotel-management/internal/models"
	"time"

	"gorm.io/gorm"
)

func (r *repository) Create(request *models.AmenityRequest) error {
	return r.db.Create(request).Error
}

func (r *repository) GetByID(id uint) (*models.AmenityRequest, error) {
	var req models.AmenityRequest

	err := r.db.First(&req, "id = ?", id).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}

	return &req, nil
}

func (r *repository) GetByReservationID(reservationID uint) ([]models.AmenityRequest, error) {
	var requests []models.AmenityRequest
	err := r.db.Where("reservation_id = ?", reservationID).Order("created_at DESC").
		Find(&requests).Error
	if err != nil {
		return nil, err
	}

	return requests, nil
}

func (r *repository) UpdateStatus(id uint, status models.AmenityRequestStatus,
	completedAt *time.Time) error {
	updates := map[string]interface{}{
		"status":     status,
	}

	if completedAt != nil {
		updates["completed_at"] = completedAt
	}

	result := r.db.
		Model(&models.AmenityRequest{}).
		Where("id = ?", id).
		Updates(updates)

	if result.Error != nil {
		return result.Error
	}

	if result.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}

	return nil
}
