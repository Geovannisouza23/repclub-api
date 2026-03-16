#!/bin/sh
set -eu

create_table_if_missing() {
  table_name="$1"
  create_cmd="$2"

  if awslocal dynamodb describe-table --table-name "$table_name" >/dev/null 2>&1; then
    echo "[localstack-init] table exists: $table_name"
  else
    echo "[localstack-init] creating table: $table_name"
    sh -c "$create_cmd"
  fi
}

create_table_if_missing "Users" '
awslocal dynamodb create-table \
  --table-name Users \
  --attribute-definitions AttributeName=user_id,AttributeType=S \
  --key-schema AttributeName=user_id,KeyType=HASH \
  --billing-mode PAY_PER_REQUEST
'

create_table_if_missing "MembershipPlans" '
awslocal dynamodb create-table \
  --table-name MembershipPlans \
  --attribute-definitions AttributeName=plan_id,AttributeType=S \
  --key-schema AttributeName=plan_id,KeyType=HASH \
  --billing-mode PAY_PER_REQUEST
'

create_table_if_missing "Memberships" '
awslocal dynamodb create-table \
  --table-name Memberships \
  --attribute-definitions \
    AttributeName=membership_id,AttributeType=S \
    AttributeName=user_id,AttributeType=S \
    AttributeName=start_date,AttributeType=S \
  --key-schema AttributeName=membership_id,KeyType=HASH \
  --global-secondary-indexes "[{\"IndexName\":\"gsi_user_id_start_date\",\"KeySchema\":[{\"AttributeName\":\"user_id\",\"KeyType\":\"HASH\"},{\"AttributeName\":\"start_date\",\"KeyType\":\"RANGE\"}],\"Projection\":{\"ProjectionType\":\"ALL\"}}]" \
  --billing-mode PAY_PER_REQUEST
'

create_table_if_missing "Slots" '
awslocal dynamodb create-table \
  --table-name Slots \
  --attribute-definitions \
    AttributeName=slot_id,AttributeType=S \
    AttributeName=status,AttributeType=S \
    AttributeName=date_time,AttributeType=S \
  --key-schema AttributeName=slot_id,KeyType=HASH \
  --global-secondary-indexes "[{\"IndexName\":\"gsi_status_date_time\",\"KeySchema\":[{\"AttributeName\":\"status\",\"KeyType\":\"HASH\"},{\"AttributeName\":\"date_time\",\"KeyType\":\"RANGE\"}],\"Projection\":{\"ProjectionType\":\"ALL\"}}]" \
  --billing-mode PAY_PER_REQUEST
'

create_table_if_missing "Bookings" '
awslocal dynamodb create-table \
  --table-name Bookings \
  --attribute-definitions \
    AttributeName=booking_id,AttributeType=S \
    AttributeName=user_id,AttributeType=S \
    AttributeName=created_at,AttributeType=S \
  --key-schema AttributeName=booking_id,KeyType=HASH \
  --global-secondary-indexes "[{\"IndexName\":\"gsi_user_id_created_at\",\"KeySchema\":[{\"AttributeName\":\"user_id\",\"KeyType\":\"HASH\"},{\"AttributeName\":\"created_at\",\"KeyType\":\"RANGE\"}],\"Projection\":{\"ProjectionType\":\"ALL\"}}]" \
  --billing-mode PAY_PER_REQUEST
'

create_table_if_missing "Payments" '
awslocal dynamodb create-table \
  --table-name Payments \
  --attribute-definitions \
    AttributeName=payment_id,AttributeType=S \
    AttributeName=user_id,AttributeType=S \
    AttributeName=created_at,AttributeType=S \
  --key-schema AttributeName=payment_id,KeyType=HASH \
  --global-secondary-indexes "[{\"IndexName\":\"gsi_user_id_created_at\",\"KeySchema\":[{\"AttributeName\":\"user_id\",\"KeyType\":\"HASH\"},{\"AttributeName\":\"created_at\",\"KeyType\":\"RANGE\"}],\"Projection\":{\"ProjectionType\":\"ALL\"}}]" \
  --billing-mode PAY_PER_REQUEST
'

echo "[localstack-init] DynamoDB tables ready"
