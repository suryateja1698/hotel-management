## Amenity Request Service (POC)
This project is a Proof of Concept (POC) for an Amenity Request feature in a hotel management system.
It allows guests to request amenities (towels, pillows, toiletries, room service, etc.) for an existing reservation.

The goal of this POC is to demonstrate:

* Clean backend architecture in Go
* Proper layering (controller, service, repository)
* Validation and error handling
* Database interactions with GORM
* Unit testing with sqlmock and gomock

### Tech stack
* Language: Go (1.22+)
* Web Framework: Gin
* ORM: GORM
* Database: PostgreSQL

Testing:
* Repository → sqlmock
* Service → gomock
* Containerization: Docker + Docker Compose

### Setup & Run

1. Start docker

2. Start Postgresql
```
make start
```
3. Run database migrations
```
make migrate
```
This creates the amenity_requests table.

4. Run the application
```
make build
./app
```

Server starts on `http://localhost:8080`

### API Endpoints
**Create Amenity Request**

POST
```
postman request POST 'localhost:8080/api/v1/reservations/11/amenity-requests' \
  --header 'Content-Type: application/json' \
  --body '{
    "guest_id": 111,
    "property_id": 1,
    "amenity_type": "TOILETRIES",
    "description": "urgent",
    "quantity": 1,
    "created_by":"self"
}'
```


**Get Amenity Requests by Reservation**

GET
```
postman request 'localhost:8080/api/v1/reservations/11/amenity-requests'
```

**Update Amenity Request Status**

PATCH
```
postman request PATCH 'localhost:8080/api/v1/amenity-requests/3/status' \
  --header 'Content-Type: application/json' \
  --body '{
    "status": "COMPLETED"
}'
```
### Supported Values

**Amenity Types**
* **TOWELS**
* **PILLOWS**
* **TOILETRIES**
* **ROOM_SERVICE**
* **OTHER**

**Status Values**
* **PENDING**
* **IN_PROGRESS**
* **COMPLETED**
* **CANCELLED**
