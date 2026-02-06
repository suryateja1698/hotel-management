-- Enable required extension for UUID generation
CREATE EXTENSION IF NOT EXISTS pgcrypto;

CREATE TABLE IF NOT EXISTS amenity_requests (
    id BIGSERIAL PRIMARY KEY,

    reservation_id BIGINT NOT NULL,
    guest_id BIGINT NOT NULL,
    property_id BIGINT NOT NULL,

    amenity_type VARCHAR(50) NOT NULL,
    description TEXT,
    quantity INT NOT NULL CHECK (quantity > 0),

    status VARCHAR(50) NOT NULL,
    requested_at TIMESTAMP NOT NULL,
    completed_at TIMESTAMP NULL,

    created_at TIMESTAMP NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP NOT NULL DEFAULT NOW(),
    created_by VARCHAR(100)
);

-- Indexes
CREATE INDEX idx_amenity_requests_reservation_id
    ON amenity_requests(reservation_id); -- we use this for querying

CREATE INDEX idx_amenity_requests_status
    ON amenity_requests(status); -- we can use this for dashboards in future

-- Optional composite index (useful in dashboards)
CREATE INDEX idx_amenity_requests_reservation_status
    ON amenity_requests(reservation_id, status);
