# DynamoDB Design for REPCLUB

This design keeps each bounded context in its own table while using targeted GSIs for high-traffic queries.

## 1. Users
- PK: user_id (S)
- Attributes: name, email, phone, disabled, password_hash, created_at
- Optional GSI: gsi_email (PK: email) for unique email lookups during auth.

## 2. MembershipPlans
- PK: plan_id (S)
- Attributes: name, price, duration_days, description
- Access pattern: list all plans (Scan) and get by plan_id (GetItem).

## 3. Memberships
- PK: membership_id (S)
- Attributes: user_id, plan_id, start_date, end_date, status
- GSI: gsi_user_id_start_date
  - PK: user_id
  - SK: start_date
- Access patterns:
  - Get active membership by user_id (Query + status filter)
  - Membership history by user_id (Query sorted by start_date)

## 4. Slots
- PK: slot_id (S)
- Attributes: date, time, date_time, trainer, status
- GSI: gsi_status_date_time
  - PK: status
  - SK: date_time
- Access patterns:
  - List available slots globally or for a date prefix (Query)

## 5. Bookings
- PK: booking_id (S)
- Attributes: user_id, slot_id, status, created_at
- GSI: gsi_user_id_created_at
  - PK: user_id
  - SK: created_at
- Access patterns:
  - List user bookings (Query)
  - Update booking status (UpdateItem)

## 6. Payments
- PK: payment_id (S)
- Attributes: user_id, plan_id, checkout_session_id, stripe_payment_id, currency, amount, status, created_at
- GSI: gsi_user_id_created_at
  - PK: user_id
  - SK: created_at
- Access patterns:
  - List payment history for user (Query)
  - Revenue analytics from succeeded payments (Scan + filter)

## Capacity and Production Notes
- Start with on-demand billing for unpredictable load.
- Move heavy admin analytics to pre-aggregated metrics table if usage grows.
- Use conditional writes to avoid accidental overwrite on create operations.
- Store all date/time values as RFC3339 UTC strings.
- Current table names are configurable via env:
  - DYNAMO_USERS_TABLE
  - DYNAMO_PLANS_TABLE
  - DYNAMO_MEMBERSHIPS_TABLE
  - DYNAMO_SLOTS_TABLE
  - DYNAMO_BOOKINGS_TABLE
  - DYNAMO_PAYMENTS_TABLE
