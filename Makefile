DB_HOST=localhost
DB_PORT=5432
DB_USER=user
DB_PASSWORD=password
DB_NAME=hotel_management

build:
	go build -o app ./cmd/server

start:
	docker compose up -d

stop:
	docker compose stop

migrate:
	PGPASSWORD=$(DB_PASSWORD) psql \
		-h $(DB_HOST) \
		-p $(DB_PORT) \
		-U $(DB_USER) \
		-d $(DB_NAME) \
		-f internal/db/migrations/001_create_amenity_requests.sql
