package amenities

import (
	"errors"
	"reflect"
	"testing"
	"time"

	"github.com/golang/mock/gomock"
	"gorm.io/gorm"

	amenitiesmock "hotel-management/internal/mocks/repositories/amenities"
	"hotel-management/internal/models"
)

func TestService_CreateAmenityRequest(t *testing.T) {
	tests := []struct {
		name        string
		resID       uint
		request     *models.AmenityRequest
		mockSetup   func(repo *amenitiesmock.MockRepository)
		expectError bool
	}{
		{
			name:  "invalid amenity type",
			resID: 12,
			request: &models.AmenityRequest{
				AmenityType: models.AmenityType("INVALID"),
				Quantity:    2,
			},
			mockSetup:   func(repo *amenitiesmock.MockRepository) {},
			expectError: true,
		},
		{
			name:  "quantity less than or equal to zero",
			resID: 12,
			request: &models.AmenityRequest{
				AmenityType: models.AmenityTowels,
				Quantity:    0,
			},
			mockSetup:   func(repo *amenitiesmock.MockRepository) {},
			expectError: true,
		},
		{
			name:  "successful creation",
			resID: 12,
			request: &models.AmenityRequest{
				AmenityType: models.AmenityTowels,
				Quantity:    2,
			},
			mockSetup: func(repo *amenitiesmock.MockRepository) {
				repo.EXPECT().
					Create(gomock.Any()).
					Return(nil)
			},
			expectError: false,
		},
		{
			name:  "repository returns error",
			resID: 12,
			request: &models.AmenityRequest{
				AmenityType: models.AmenityTowels,
				Quantity:    2,
			},
			mockSetup: func(repo *amenitiesmock.MockRepository) {
				repo.EXPECT().
					Create(gomock.Any()).
					Return(errors.New("db error"))
			},
			expectError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			defer ctrl.Finish()

			repo := amenitiesmock.NewMockRepository(ctrl)
			service := NewService(repo)

			tt.mockSetup(repo)

			before := time.Now()
			err := service.CreateAmenityRequest(tt.resID, tt.request)
			after := time.Now()

			if tt.expectError && err == nil {
				t.Fatalf("expected error, got nil")
			}

			if !tt.expectError && err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			// Validate system-set fields on success
			if !tt.expectError {
				if tt.request.ReservationID != tt.resID {
					t.Fatalf("expected reservationID %d, got %d",
						tt.resID, tt.request.ReservationID)
				}

				if tt.request.Status != models.StatusPending {
					t.Fatalf("expected status PENDING, got %s",
						tt.request.Status)
				}

				if tt.request.RequestedAt.Before(before) ||
					tt.request.RequestedAt.After(after) {
					t.Fatalf("requestedAt not set correctly")
				}
			}
		})
	}
}

func TestService_GetRequestsByReservationID(t *testing.T) {
	tests := []struct {
		name        string
		resID       uint
		mockSetup   func(repo *amenitiesmock.MockRepository)
		expected    []models.AmenityRequest
		expectError bool
	}{
		{
			name:  "records found",
			resID: 12,
			mockSetup: func(repo *amenitiesmock.MockRepository) {
				repo.EXPECT().
					GetByReservationID(uint(12)).
					Return([]models.AmenityRequest{
						{
							ID:            1,
							ReservationID: 12,
							Quantity:      2,
							Status:        models.StatusPending,
						},
						{
							ID:            2,
							ReservationID: 12,
							Quantity:      1,
							Status:        models.StatusCompleted,
						},
					}, nil)
			},
			expected: []models.AmenityRequest{
				{ID: 1, ReservationID: 12, Quantity: 2, Status: models.StatusPending},
				{ID: 2, ReservationID: 12, Quantity: 1, Status: models.StatusCompleted},
			},
			expectError: false,
		},
		{
			name:  "no records found",
			resID: 99,
			mockSetup: func(repo *amenitiesmock.MockRepository) {
				repo.EXPECT().
					GetByReservationID(uint(99)).
					Return([]models.AmenityRequest{}, nil)
			},
			expected:    []models.AmenityRequest{},
			expectError: false,
		},
		{
			name:  "repository error",
			resID: 12,
			mockSetup: func(repo *amenitiesmock.MockRepository) {
				repo.EXPECT().
					GetByReservationID(uint(12)).
					Return(nil, errors.New("db error"))
			},
			expected:    nil,
			expectError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			defer ctrl.Finish()

			repo := amenitiesmock.NewMockRepository(ctrl)
			service := NewService(repo)

			tt.mockSetup(repo)

			result, err := service.GetRequestsByReservationID(tt.resID)

			if tt.expectError {
				if err == nil {
					t.Fatalf("expected error, got nil")
				}
				return
			}

			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			if !reflect.DeepEqual(result, tt.expected) {
				t.Fatalf(
					"expected %+v, got %+v",
					tt.expected,
					result,
				)
			}
		})
	}
}

func TestService_UpdateRequestStatus(t *testing.T) {
	now := time.Now()

	tests := []struct {
		name        string
		requestID   uint
		status      models.AmenityRequestStatus
		mockSetup   func(repo *amenitiesmock.MockRepository)
		expectError error
	}{
		{
			name:        "invalid status",
			requestID:   1,
			status:      models.AmenityRequestStatus("INVALID"),
			mockSetup:   func(repo *amenitiesmock.MockRepository) {},
			expectError: errors.New("invalid status"),
		},
		{
			name:      "repo GetByID error",
			requestID: 1,
			status:    models.StatusInProgress,
			mockSetup: func(repo *amenitiesmock.MockRepository) {
				repo.EXPECT().
					GetByID(uint(1)).
					Return(nil, errors.New("db error"))
			},
			expectError: errors.New("db error"),
		},
		{
			name:      "request not found",
			requestID: 99,
			status:    models.StatusInProgress,
			mockSetup: func(repo *amenitiesmock.MockRepository) {
				repo.EXPECT().
					GetByID(uint(99)).
					Return(nil, nil)
			},
			expectError: gorm.ErrRecordNotFound,
		},
		{
			name:      "cannot update completed request",
			requestID: 1,
			status:    models.StatusInProgress,
			mockSetup: func(repo *amenitiesmock.MockRepository) {
				repo.EXPECT().
					GetByID(uint(1)).
					Return(&models.AmenityRequest{
						ID:     1,
						Status: models.StatusCompleted,
					}, nil)
			},
			expectError: errors.New("cannot update a completed or cancelled request"),
		},
		{
			name:      "cannot update cancelled request",
			requestID: 1,
			status:    models.StatusInProgress,
			mockSetup: func(repo *amenitiesmock.MockRepository) {
				repo.EXPECT().
					GetByID(uint(1)).
					Return(&models.AmenityRequest{
						ID:     1,
						Status: models.StatusCancelled,
					}, nil)
			},
			expectError: errors.New("cannot update a completed or cancelled request"),
		},
		{
			name:      "successful update to in_progress",
			requestID: 1,
			status:    models.StatusInProgress,
			mockSetup: func(repo *amenitiesmock.MockRepository) {
				repo.EXPECT().
					GetByID(uint(1)).
					Return(&models.AmenityRequest{
						ID:     1,
						Status: models.StatusPending,
					}, nil)

				repo.EXPECT().
					UpdateStatus(uint(1), models.StatusInProgress, nil).
					Return(nil)
			},
			expectError: nil,
		},
		{
			name:      "successful update to completed",
			requestID: 1,
			status:    models.StatusCompleted,
			mockSetup: func(repo *amenitiesmock.MockRepository) {
				repo.EXPECT().
					GetByID(uint(1)).
					Return(&models.AmenityRequest{
						ID:     1,
						Status: models.StatusPending,
					}, nil)

				repo.EXPECT().
					UpdateStatus(
						uint(1),
						models.StatusCompleted,
						gomock.AssignableToTypeOf(&now),
					).
					Return(nil)
			},
			expectError: nil,
		},
		{
			name:      "repo UpdateStatus error",
			requestID: 1,
			status:    models.StatusInProgress,
			mockSetup: func(repo *amenitiesmock.MockRepository) {
				repo.EXPECT().
					GetByID(uint(1)).
					Return(&models.AmenityRequest{
						ID:     1,
						Status: models.StatusPending,
					}, nil)

				repo.EXPECT().
					UpdateStatus(uint(1), models.StatusInProgress, nil).
					Return(errors.New("update failed"))
			},
			expectError: errors.New("update failed"),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			defer ctrl.Finish()

			repo := amenitiesmock.NewMockRepository(ctrl)
			service := NewService(repo)

			tt.mockSetup(repo)

			err := service.UpdateRequestStatus(tt.requestID, tt.status)

			if tt.expectError != nil {
				if err == nil {
					t.Fatalf("expected error, got nil")
				}

				// gorm.ErrRecordNotFound should be checked with errors.Is
				if errors.Is(tt.expectError, gorm.ErrRecordNotFound) {
					if !errors.Is(err, gorm.ErrRecordNotFound) {
						t.Fatalf("expected ErrRecordNotFound, got %v", err)
					}
					return
				}

				if err.Error() != tt.expectError.Error() {
					t.Fatalf("expected error %v, got %v", tt.expectError, err)
				}
				return
			}

			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
		})
	}
}
