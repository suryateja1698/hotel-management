package models

import "time"

type AmenityRequest struct {
	ID uint `gorm:"primaryKey;autoIncrement"`

	ReservationID uint `gorm:"not null;index"`
	GuestID       uint `gorm:"not null"`
	PropertyID    uint `gorm:"not null"`

	AmenityType AmenityType `gorm:"type:varchar(50);not null"`
	Description string      `gorm:"type:text"`
	Quantity    int         `gorm:"not null"`

	Status      AmenityRequestStatus `gorm:"type:varchar(50);not null;index"`
	RequestedAt time.Time            `gorm:"not null"`
	CompletedAt *time.Time

	CreatedAt time.Time
	UpdatedAt time.Time
	CreatedBy string `gorm:"type:varchar(100)"`
}

type AmenityType string
const (
	AmenityTowels      AmenityType = "TOWELS"
	AmenityPillows     AmenityType = "PILLOWS"
	AmenityToiletries  AmenityType = "TOILETRIES"
	AmenityRoomService AmenityType = "ROOM_SERVICE"
	AmenityOther       AmenityType = "OTHER"
)

func (a AmenityType) IsValid() bool {
	switch a {
	case AmenityTowels,
		AmenityPillows,
		AmenityToiletries,
		AmenityRoomService,
		AmenityOther:
		return true
	default:
		return false
	}
}

type AmenityRequestStatus string

const (
	StatusPending    AmenityRequestStatus = "PENDING"
	StatusInProgress AmenityRequestStatus = "IN_PROGRESS"
	StatusCompleted  AmenityRequestStatus = "COMPLETED"
	StatusCancelled  AmenityRequestStatus = "CANCELLED"
)

func (s AmenityRequestStatus) IsValid() bool {
	switch s {
	case StatusPending,
		StatusInProgress,
		StatusCompleted,
		StatusCancelled:
		return true
	default:
		return false
	}
}
