# REPCLUB API (Gin + Go)

Production-style backend API for a fitness studio platform with:
- JWT auth (user/admin roles)
- Membership plans and subscriptions
- Session booking with double-booking prevention
- Stripe checkout + webhook payment tracking
- Admin dashboard endpoints and analytics
- DynamoDB as the only database

## Quick Start (Docker)

1. Copy environment file:
   cp .env.example .env
2. Start services:
   docker compose up --build
3. API runs at:
   http://localhost:8080
4. LocalStack DynamoDB endpoint:
   http://localhost:4566

## Main Endpoints

- GET /health
- POST /auth/mock-session
- POST /users
- GET /users
- GET /users/:id
- POST /memberships
- GET /memberships/user/:user_id
- PATCH /memberships/:id/cancel
- GET /slots
- POST /bookings
- GET /bookings/user/:user_id
- PATCH /bookings/:id/cancel
- POST /payments
- GET /payments/user/:user_id
- GET /admin/analytics

## Local Run (without Docker)

1. Ensure AWS credentials/region are configured.
2. Set .env values for DynamoDB (AWS_REGION/AWS_ENDPOINT_URL and DYNAMO_*_TABLE).
3. Run:
   go mod tidy
   go run ./cmd/server

## Mock Session (Booking Tests)

Use this endpoint to create a JWT session for frontend/booking tests without creating a real user in DynamoDB.

- Endpoint: `POST /auth/mock-session`
- Controlled by env: `ENABLE_MOCK_SESSION=true|false`

Example request:

```json
{
   "user_id": "9f813f58-4ce2-4f6f-a4f8-2708b6140d9e",
   "name": "Booking Tester",
   "email": "booking.tester@repclub.local",
   "role": "user"
}
```

If a field is omitted, safe defaults are generated automatically.
