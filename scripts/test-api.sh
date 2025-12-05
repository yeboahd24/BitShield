#!/bin/bash

# Test script for fraud-engine API

BASE_URL="http://localhost:8080"

echo "=== Fraud Engine API Test ==="
echo ""

# Health check
echo "1. Health Check"
curl -s $BASE_URL/health
echo -e "\n"

# Create a rule
echo "2. Creating rule: High Amount + New Device"
curl -s -X POST $BASE_URL/rules \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Test High Amount New Device",
    "mask": 3,
    "severity": "high",
    "description": "Test rule for high amount from new device",
    "enabled": true
  }' | jq .
echo ""

# Compile bits
echo "3. Compile bit names to mask"
curl -s -X POST $BASE_URL/compile-bits \
  -H "Content-Type: application/json" \
  -d '{
    "bit_names": ["NEW_DEVICE", "HIGH_AMOUNT", "FOREIGN_IP"]
  }' | jq .
echo ""

# Evaluate clean event
echo "4. Evaluate clean event (no fraud)"
curl -s -X POST $BASE_URL/evaluate \
  -H "Content-Type: application/json" \
  -d '{
    "trace_id": "test-001",
    "event": {
      "amount": 50,
      "device_type": "known",
      "country": "US"
    }
  }' | jq .
echo ""

# Evaluate fraudulent event
echo "5. Evaluate fraudulent event"
curl -s -X POST $BASE_URL/evaluate \
  -H "Content-Type: application/json" \
  -d '{
    "trace_id": "test-002",
    "event": {
      "amount": 1500,
      "device_type": "new",
      "country": "RU",
      "failed_attempts": 5,
      "email": "fraud@example.com"
    }
  }' | jq .
echo ""

# List rules
echo "6. List all rules"
curl -s "$BASE_URL/rules?limit=5" | jq .
echo ""

echo "=== Test Complete ==="
