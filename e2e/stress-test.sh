#!/bin/bash

# E2E Stress Tests for Coupon System
# Test 1: Flash Sale Attack - 50 concurrent requests for 5 items
# Test 2: Double Dip Attack - 10 concurrent requests from same user

BASE_URL="http://localhost:8080/api"
GREEN='\033[0;32m'
RED='\033[0;31m'
YELLOW='\033[1;33m'
NC='\033[0m' # No Color

echo -e "${YELLOW}=== Coupon System E2E Stress Tests ===${NC}\n"

# Test 1: Flash Sale Attack
echo -e "${YELLOW}Test 1: Flash Sale Attack${NC}"
echo "Creating coupon with 5 items..."
curl -s -X POST $BASE_URL/coupons \
  -H "Content-Type: application/json" \
  -d '{"name": "FLASH_SALE_'$(date +%s%N)'", "amount": 5}' > /tmp/coupon1.json

COUPON_NAME=$(jq -r '.name' /tmp/coupon1.json)

echo "Sending 50 concurrent claim requests for $COUPON_NAME..."
TEMP_DIR=$(mktemp -d)
for i in {1..50}; do
  curl -s -w "%{http_code}" -X POST $BASE_URL/coupons/claim \
    -H "Content-Type: application/json" \
    -d "{\"user_id\": \"user_$i\", \"coupon_name\": \"$COUPON_NAME\"}" > "$TEMP_DIR/response_$i.txt" 2>/dev/null &
done
wait

SUCCESSES=0
for i in {1..50}; do
  HTTP_CODE=$(tail -c 3 "$TEMP_DIR/response_$i.txt")
  if [ "$HTTP_CODE" = "200" ] || [ "$HTTP_CODE" = "201" ]; then
    ((SUCCESSES++))
  fi
done
FAILURES=$((50 - SUCCESSES))

echo -e "Successes: ${GREEN}$SUCCESSES${NC} | Failures: ${RED}$FAILURES${NC}"

# Check final state
echo "Checking coupon state..."
RESULT=$(curl -s -X GET $BASE_URL/coupons/$COUPON_NAME)
REMAINING=$(echo "$RESULT" | jq '.remaining_amount')

echo "Result:"
echo "$RESULT" | jq '.'

if [ "$SUCCESSES" = "5" ] && [ "$REMAINING" = "0" ]; then
  echo -e "${GREEN}✓ Test 1 PASSED${NC}\n"
else
  echo -e "${RED}✗ Test 1 FAILED${NC} (Expected 5 successes and 0 remaining, got $SUCCESSES successes and $REMAINING remaining)\n"
fi

# Test 2: Double Dip Attack
echo -e "${YELLOW}Test 2: Double Dip Attack${NC}"
echo "Creating new coupon with 100 items..."
curl -s -X POST $BASE_URL/coupons \
  -H "Content-Type: application/json" \
  -d '{"name": "DOUBLE_DIP_'$(date +%s%N)'", "amount": 100}' > /tmp/coupon2.json

COUPON_NAME=$(jq -r '.name' /tmp/coupon2.json)

echo "Sending 10 concurrent claim requests from same user for $COUPON_NAME..."
TEMP_DIR2=$(mktemp -d)
for i in {1..10}; do
  curl -s -w "%{http_code}" -X POST $BASE_URL/coupons/claim \
    -H "Content-Type: application/json" \
    -d "{\"user_id\": \"user_same\", \"coupon_name\": \"$COUPON_NAME\"}" > "$TEMP_DIR2/response_$i.txt" 2>/dev/null &
done
wait

SUCCESSES=0
for i in {1..10}; do
  HTTP_CODE=$(tail -c 3 "$TEMP_DIR2/response_$i.txt")
  if [ "$HTTP_CODE" = "200" ] || [ "$HTTP_CODE" = "201" ]; then
    ((SUCCESSES++))
  fi
done
FAILURES=$((10 - SUCCESSES))

echo -e "Successes: ${GREEN}$SUCCESSES${NC} | Failures: ${RED}$FAILURES${NC}"

# Check final state
echo "Checking coupon state..."
RESULT=$(curl -s -X GET $BASE_URL/coupons/$COUPON_NAME)
REMAINING=$(echo "$RESULT" | jq '.remaining_amount')

echo "Result:"
echo "$RESULT" | jq '.'

if [ "$SUCCESSES" = "1" ] && [ "$FAILURES" = "9" ]; then
  echo -e "${GREEN}✓ Test 2 PASSED${NC}\n"
else
  echo -e "${RED}✗ Test 2 FAILED${NC} (Expected 1 success and 9 failures, got $SUCCESSES successes)\n"
fi

echo -e "${YELLOW}=== All Tests Complete ===${NC}"

# Cleanup
rm -rf "$TEMP_DIR" "$TEMP_DIR2" /tmp/coupon1.json /tmp/coupon2.json
