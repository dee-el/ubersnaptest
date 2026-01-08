# Flash Sale Coupon System

A high-concurrency REST API for managing flash sale coupons built with Golang, Gin, and PostgreSQL.

## Prerequisites

- Docker Desktop (includes Docker Compose)
- Go 1.24.4+ (for local development without Docker)
- `jq` (optional, for formatted JSON output in tests)

## How to Run

### Using Docker Compose (Recommended)

```bash
docker-compose up --build
```

The application will start on `http://localhost:8080` and PostgreSQL on `localhost:5432`.

### Local Development

```bash
# Install dependencies
go mod download

# Set database URL
export DATABASE_URL="postgres://user:password@localhost:5432/coupondb"

# Run the application
go run main.go
```

## How to Test

### Create a Coupon

```bash
curl -X POST http://localhost:8080/api/coupons \
  -H "Content-Type: application/json" \
  -d '{"name": "PROMO_SUPER", "amount": 5}'
```

### Claim a Coupon

```bash
curl -X POST http://localhost:8080/api/coupons/claim \
  -H "Content-Type: application/json" \
  -d '{"user_id": "user_12345", "coupon_name": "PROMO_SUPER"}'
```

### Get Coupon Details

```bash
curl http://localhost:8080/api/coupons/PROMO_SUPER
```

### Stress Test (Flash Sale Attack)

```bash
# 50 concurrent requests for 5 items
for i in {1..50}; do
  curl -X POST http://localhost:8080/api/coupons/claim \
    -H "Content-Type: application/json" \
    -d "{\"user_id\": \"user_$i\", \"coupon_name\": \"PROMO_SUPER\"}" &
done
wait

# Check remaining stock
curl http://localhost:8080/api/coupons/PROMO_SUPER
```

### Double Dip Attack Test

```bash
# 10 concurrent requests from same user
for i in {1..10}; do
  curl -X POST http://localhost:8080/api/coupons/claim \
    -H "Content-Type: application/json" \
    -d '{"user_id": "user_same", "coupon_name": "PROMO_SUPER"}' &
done
wait
```

### Automated E2E Stress Tests

Run the comprehensive stress test suite:

```bash
./e2e/stress-test.sh
```

This script runs both test scenarios:
- **Flash Sale Attack:** 50 concurrent requests for coupon with 5 items (expects exactly 5 successes)
- **Double Dip Attack:** 10 concurrent requests from same user (expects exactly 1 success, 9 failures)

Both tests must pass with correct remaining inventory.

## Architecture Notes

### Database Design

- **coupons table:** Stores coupon information with unique names
- **claims table:** Separate table for claim history to maintain separation of concerns
- **Uniqueness Constraint:** `UNIQUE(user_id, coupon_name)` ensures one claim per user per coupon
- **Foreign Key:** `coupon_name` references `coupons(name)` for referential integrity

### Locking Strategy

The system uses **database-level atomicity** with PostgreSQL transactions:

1. **Duplicate Claim Prevention:** The unique constraint on `(user_id, coupon_name)` prevents race conditions at the database level
2. **Stock Atomicity:** The entire claim process (check eligibility, verify stock, insert claim) is wrapped in a single transaction
3. **Consistency:** PostgreSQL's ACID guarantees ensure all concurrent operations maintain data consistency

### Request Flow

1. Handler receives request
2. Service layer validates request
3. Repository performs atomic transaction:
   - Check if user already claimed (within tx)
   - Verify stock availability (within tx)
   - Insert claim record (within tx)
   - Commit or rollback on error
4. Return appropriate response code

### Error Handling

- **409 Conflict:** User already claimed this coupon
- **400 Bad Request:** No stock available or invalid input
- **201 Created:** Successful coupon creation
- **200 OK:** Successful claim or details retrieval

## Project Structure

```
.
├── cmd/
│   └── server.go           # Application entry point
├── internal/
│   ├── handlers/
│   │   └── coupon.go       # HTTP request handlers
│   ├── models/
│   │   └── coupon.go       # Data models
│   └── services/
│       └── coupon/
│           ├── service.go   # Business logic
│           └── repository.go # Database operations
├── migrations/
│   └── init.sql            # Database schema
├── e2e/
│   └── stress-test.sh      # Automated stress test suite
├── main.go                 # Main function
├── Dockerfile              # Container image definition
├── docker-compose.yml      # Docker Compose configuration
├── go.mod                  # Go module definition
└── README.md              # This file
```

## Technology Stack

- **Language:** Go 1.24.4
- **Web Framework:** Gin
- **Database:** PostgreSQL 15
- **Database Driver:** pgx v5
- **Deployment:** Docker / Docker Compose
