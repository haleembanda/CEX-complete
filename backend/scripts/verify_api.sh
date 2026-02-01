#!/bin/bash
set -e

echo "Placing Buy Limit Order (1 BTC @ 50000)..."
curl -s -X POST http://127.0.0.1:8080/orders \
  -H "Content-Type: application/json" \
  -d '{"side": "buy", "type": "limit", "price": 50000, "amount": 1}'
echo ""

echo -e "\n\nPlacing Sell Limit Order to Match (0.5 BTC @ 49000)..."
curl -s -X POST http://127.0.0.1:8080/orders \
  -H "Content-Type: application/json" \
  -d '{"side": "sell", "type": "limit", "price": 49000, "amount": 0.5}'
echo ""

echo -e "\n\nChecking Order Book..."
curl -s http://127.0.0.1:8080/orderbook
echo ""
