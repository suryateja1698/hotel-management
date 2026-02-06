package amenities

import (
	"github.com/gin-gonic/gin"

	amenityService "hotel-management/internal/services/amenities"
)

type Controller interface {
	CreateAmenityRequest(c *gin.Context)
	GetAmenityRequestsByReservation(c *gin.Context)
	UpdateAmenityRequestStatus(c *gin.Context)
}

type controller struct {
	service amenityService.Service
}

func NewController(service amenityService.Service) Controller {
	return &controller{service: service}
}
