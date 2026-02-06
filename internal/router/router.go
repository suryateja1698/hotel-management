package router

import (
	"github.com/gin-gonic/gin"

	"hotel-management/internal/controllers/amenities"
	"hotel-management/internal/db"
	amenityRepo "hotel-management/internal/repositories/amenities"
	amenityService "hotel-management/internal/services/amenities"
)

func RegisterRoutes(r *gin.Engine) {
	repo := amenityRepo.NewRepository(db.DB)
	service := amenityService.NewService(repo)
	controller := amenities.NewController(service)

	v1 := r.Group("/api/v1")
	{
		// Reservation-scoped amenity requests
		v1.POST(
			"/reservations/:id/amenity-requests",
			controller.CreateAmenityRequest,
		)

		v1.GET(
			"/reservations/:id/amenity-requests",
			controller.GetAmenityRequestsByReservation,
		)

		// Amenity request status update
		v1.PATCH(
			"/amenity-requests/:requestId/status",
			controller.UpdateAmenityRequestStatus,
		)
	}
}
