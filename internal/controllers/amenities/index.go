package amenities

import (
	"hotel-management/internal/models"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

type createAmenityRequestInput struct {
	GuestID     uint               `json:"guest_id" binding:"required"`
	PropertyID  uint               `json:"property_id" binding:"required"`
	AmenityType models.AmenityType `json:"amenity_type" binding:"required"`
	Description string             `json:"description"`
	Quantity    int                `json:"quantity" binding:"required,gt=0"`
	CreatedBy   string             `json:"created_by"`
}

func (ctl *controller) CreateAmenityRequest(c *gin.Context) {
	reservationIDParam := c.Param("id")
	reservationID, err := strconv.ParseUint(reservationIDParam, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid reservation_id"})
		return
	}

	var input createAmenityRequestInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	req := &models.AmenityRequest{
		GuestID:     input.GuestID,
		PropertyID:  input.PropertyID,
		AmenityType: input.AmenityType,
		Description: input.Description,
		Quantity:    input.Quantity,
		CreatedBy:   input.CreatedBy,
	}

	if err := ctl.service.CreateAmenityRequest(uint(reservationID), req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, req)
}

func (ctl *controller) GetAmenityRequestsByReservation(c *gin.Context) {
	reservationIDParam := c.Param("id")
	reservationID, err := strconv.ParseUint(reservationIDParam, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid reservation_id"})
		return
	}

	requests, err := ctl.service.GetRequestsByReservationID(uint(reservationID))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, requests)
}

type updateAmenityStatusInput struct {
	Status models.AmenityRequestStatus `json:"status" binding:"required"`
}

func (ctl *controller) UpdateAmenityRequestStatus(c *gin.Context) {
	reqIDParam := c.Param("requestId")
	reqID, err := strconv.ParseUint(reqIDParam, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request_id"})
		return
	}

	var input updateAmenityStatusInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	err = ctl.service.UpdateRequestStatus(uint(reqID), input.Status)
	if err != nil {
		if err.Error() == "record not found" {
			c.JSON(http.StatusNotFound, gin.H{"error": "amenity request not found"})
			return
		}
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.Status(http.StatusNoContent)
}
