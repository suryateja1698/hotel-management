package amenities

import (
	"errors"
	"hotel-management/internal/models"
	"regexp"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

func setupMockDB(t *testing.T) (*gorm.DB, sqlmock.Sqlmock, func()) {
	t.Helper()

	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("failed to create sqlmock: %v", err)
	}

	gormDB, err := gorm.Open(
		postgres.New(postgres.Config{
			Conn: db,
		}),
		&gorm.Config{
			Logger: logger.Default.LogMode(logger.Silent),
		},
	)
	if err != nil {
		t.Fatalf("failed to open gorm db: %v", err)
	}

	cleanup := func() {
		db.Close()
	}

	return gormDB, mock, cleanup
}

func TestRepository_Create(t *testing.T) {
	now := time.Now()
	sqlStmt := `INSERT INTO "amenity_requests"`

	tests := []struct {
		name        string
		request     *models.AmenityRequest
		mockSetup   func(sqlmock.Sqlmock)
		expectError bool
	}{
		{
			name: "successfully creates amenity request",
			request: &models.AmenityRequest{
				ReservationID: 12,
				GuestID:       12,
				PropertyID:    1,
				AmenityType:   models.AmenityTowels,
				Description:   "urgent",
				Quantity:      2,
				Status:        models.StatusPending,
				RequestedAt:   now,
				CreatedAt:     now,
				UpdatedAt:     now,
				CreatedBy:     "self",
			},
			mockSetup: func(mock sqlmock.Sqlmock) {
				mock.ExpectBegin()
				mock.ExpectQuery(
					regexp.QuoteMeta(sqlStmt),
				).WithArgs(
					sqlmock.AnyArg(), // reservation_id
					sqlmock.AnyArg(), // guest_id
					sqlmock.AnyArg(), // property_id
					sqlmock.AnyArg(), // amenity_type
					sqlmock.AnyArg(), // description
					sqlmock.AnyArg(), // quantity
					sqlmock.AnyArg(), // status
					sqlmock.AnyArg(), // requested_at
					sqlmock.AnyArg(), // completed_at
					sqlmock.AnyArg(), // created_at
					sqlmock.AnyArg(), // updated_at
					sqlmock.AnyArg(), // created_by
				).WillReturnRows(
					sqlmock.NewRows([]string{"id"}).AddRow(1),
				)
				mock.ExpectCommit()
			},
			expectError: false,
		},
		{
			name: "db error while creating amenity request",
			request: &models.AmenityRequest{
				ReservationID: 12,
				GuestID:       12,
				PropertyID:    1,
				AmenityType:   models.AmenityTowels,
				Quantity:      2,
				Status:        models.StatusPending,
				RequestedAt:   now,
			},
			mockSetup: func(mock sqlmock.Sqlmock) {
				mock.ExpectBegin()
				mock.ExpectQuery(regexp.QuoteMeta(sqlStmt)).WillReturnError(gorm.ErrInvalidTransaction)
				mock.ExpectRollback()
			},
			expectError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			db, mock, cleanup := setupMockDB(t)
			defer cleanup()

			repo := NewRepository(db)
			tt.mockSetup(mock)

			err := repo.Create(tt.request)
			if tt.expectError && err == nil {
				t.Fatalf("expected error, got nil")
			}
			if !tt.expectError && err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if err := mock.ExpectationsWereMet(); err != nil {
				t.Fatalf("unmet sqlmock expectations: %v", err)
			}
		})
	}
}

func TestRepository_GetByID(t *testing.T) {
	now := time.Now()
	sqlStmt := `SELECT * FROM "amenity_requests" WHERE id = $1 ORDER BY "amenity_requests"."id" LIMIT $2`
	rows := []string{
		"id", "reservation_id", "guest_id", "property_id", "amenity_type", "description",
		"quantity", "status", "requested_at", "completed_at", "created_at", "updated_at", "created_by",
	}
	tests := []struct {
		name        string
		id          uint
		mockSetup   func(sqlmock.Sqlmock)
		expectNil   bool
		expectError bool
	}{
		{
			name: "record found",
			id:   1,
			mockSetup: func(mock sqlmock.Sqlmock) {
				rows := sqlmock.NewRows(rows).AddRow(
					1, 12,
					12,
					1,
					"TOWELS",
					"urgent",
					2,
					"PENDING",
					now,
					nil,
					now,
					now,
					"self",
				)

				mock.ExpectQuery(
					regexp.QuoteMeta(sqlStmt),
				).WithArgs(1, 1).WillReturnRows(rows)
			},
			expectNil:   false,
			expectError: false,
		},
		{
			name: "record not found",
			id:   99,
			mockSetup: func(mock sqlmock.Sqlmock) {
				mock.ExpectQuery(
					regexp.QuoteMeta(sqlStmt),
				).WithArgs(99, 1).WillReturnError(gorm.ErrRecordNotFound)
			},
			expectNil:   true,
			expectError: false,
		},
		{
			name: "database error",
			id:   1,
			mockSetup: func(mock sqlmock.Sqlmock) {
				mock.ExpectQuery(
					regexp.QuoteMeta(sqlStmt),
				).WithArgs(1, 1).WillReturnError(errors.New("db failure"))
			},
			expectNil:   true,
			expectError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			db, mock, cleanup := setupMockDB(t)
			defer cleanup()

			repo := NewRepository(db)
			tt.mockSetup(mock)

			result, err := repo.GetByID(tt.id)
			if tt.expectError && err == nil {
				t.Fatalf("expected error, got nil")
			}

			if !tt.expectError && err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			if tt.expectNil && result != nil {
				t.Fatalf("expected nil result, got %+v", result)
			}

			if !tt.expectNil && result == nil {
				t.Fatalf("expected result, got nil")
			}

			if err := mock.ExpectationsWereMet(); err != nil {
				t.Fatalf("unmet sqlmock expectations: %v", err)
			}
		})
	}
}

func TestRepository_GetByReservationID(t *testing.T) {
	now := time.Now()
	sqlStmt := `SELECT * FROM "amenity_requests" WHERE reservation_id = $1 ORDER BY created_at DESC`
	rows := []string{
		"id", "reservation_id", "guest_id", "property_id",
		"amenity_type", "description",
		"quantity", "status", "requested_at",
		"completed_at", "created_at", "updated_at",
		"created_by",
	}
	tests := []struct {
		name        string
		resID       uint
		mockSetup   func(sqlmock.Sqlmock)
		expectLen   int
		expectError bool
	}{
		{
			name:  "records found",
			resID: 12,
			mockSetup: func(mock sqlmock.Sqlmock) {
				rows := sqlmock.NewRows(rows).
					AddRow(
						1, 12, 10, 1,
						"TOWELS", "urgent", 2, "PENDING",
						now, nil, now, now, "self",
					).
					AddRow(
						2, 12, 11, 1,
						"PILLOWS", "", 1, "COMPLETED",
						now, now, now, now, "self",
					)

				mock.ExpectQuery(regexp.QuoteMeta(sqlStmt)).
					WithArgs(12).WillReturnRows(rows)
			},
			expectLen:   2,
			expectError: false,
		},
		{
			name:  "no records found",
			resID: 99,
			mockSetup: func(mock sqlmock.Sqlmock) {
				mock.ExpectQuery(regexp.QuoteMeta(sqlStmt)).
					WithArgs(99).WillReturnRows(sqlmock.NewRows(rows))
			},
			expectLen:   0,
			expectError: false,
		},
		{
			name:  "database error",
			resID: 12,
			mockSetup: func(mock sqlmock.Sqlmock) {
				mock.ExpectQuery(regexp.QuoteMeta(sqlStmt)).
					WithArgs(12).
					WillReturnError(errors.New("db failure"))
			},
			expectLen:   0,
			expectError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			db, mock, cleanup := setupMockDB(t)
			defer cleanup()

			repo := NewRepository(db)
			tt.mockSetup(mock)

			result, err := repo.GetByReservationID(tt.resID)
			if tt.expectError && err == nil {
				t.Fatalf("expected error, got nil")
			}

			if !tt.expectError && err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			if len(result) != tt.expectLen {
				t.Fatalf(
					"expected %d results, got %d",
					tt.expectLen,
					len(result),
				)
			}

			if err := mock.ExpectationsWereMet(); err != nil {
				t.Fatalf("unmet sqlmock expectations: %v", err)
			}
		})
	}
}

func TestRepository_UpdateStatus(t *testing.T) {
	now := time.Now()
	sqlStmt := `UPDATE "amenity_requests"`
	dbErr := errors.New("db error")
	tests := []struct {
		name        string
		id          uint
		status      models.AmenityRequestStatus
		completedAt *time.Time
		mockSetup   func(sqlmock.Sqlmock)
		expectError error
	}{
		{
			name:   "success without completed_at",
			id:     1,
			status: models.StatusInProgress,
			mockSetup: func(mock sqlmock.Sqlmock) {
				mock.ExpectBegin()

				mock.ExpectExec(
					regexp.QuoteMeta(sqlStmt),
				).
					WithArgs(
						sqlmock.AnyArg(), // status
						sqlmock.AnyArg(), // updated_at
						1,                // id
					).
					WillReturnResult(
						sqlmock.NewResult(0, 1),
					)

				mock.ExpectCommit()
			},
			expectError: nil,
		},
		{
			name:        "success with completed_at",
			id:          1,
			status:      models.StatusCompleted,
			completedAt: &now,
			mockSetup: func(mock sqlmock.Sqlmock) {
				mock.ExpectBegin()

				mock.ExpectExec(
					regexp.QuoteMeta(sqlStmt),
				).
					WithArgs(
						sqlmock.AnyArg(), // completed_at
						sqlmock.AnyArg(), // status
						sqlmock.AnyArg(), // updated_at
						1,                // id
					).
					WillReturnResult(
						sqlmock.NewResult(0, 1),
					)

				mock.ExpectCommit()
			},
			expectError: nil,
		},
		{
			name:   "no rows affected",
			id:     99,
			status: models.StatusCompleted,
			mockSetup: func(mock sqlmock.Sqlmock) {
				mock.ExpectBegin()

				mock.ExpectExec(
					regexp.QuoteMeta(sqlStmt),
				).
					WillReturnResult(
						sqlmock.NewResult(0, 0),
					)

				mock.ExpectCommit()
			},
			expectError: gorm.ErrRecordNotFound,
		},
		{
			name:   "database error",
			id:     1,
			status: models.StatusCompleted,
			mockSetup: func(mock sqlmock.Sqlmock) {
				mock.ExpectBegin()
				mock.ExpectExec(
					regexp.QuoteMeta(sqlStmt),
				).
					WillReturnError(dbErr)

				mock.ExpectRollback()
			},
			expectError: dbErr,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			db, mock, cleanup := setupMockDB(t)
			defer cleanup()

			repo := NewRepository(db)
			tt.mockSetup(mock)

			err := repo.UpdateStatus(tt.id, tt.status, tt.completedAt)
			if tt.expectError != nil {
				if err == nil {
					t.Fatalf("expected error %v, got nil", tt.expectError)
				}

				// special handling for gorm.ErrRecordNotFound
				if !errors.Is(err, tt.expectError) {
					t.Fatalf("expected error %v, got %v", tt.expectError, err)
				}
			} else if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			if err := mock.ExpectationsWereMet(); err != nil {
				t.Fatalf("unmet sqlmock expectations: %v", err)
			}
		})
	}
}
