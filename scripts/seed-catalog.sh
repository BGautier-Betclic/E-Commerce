#!/bin/bash
# Seed the catalog with sample products
# Usage: ./scripts/seed-catalog.sh [count] [base_url]
# Example: ./scripts/seed-catalog.sh 100 http://localhost:9002

COUNT=${1:-100}
BASE_URL=${2:-http://localhost:9002}

echo "🌱 Seeding catalog with $COUNT products..."
echo "   Target: $BASE_URL"
echo ""

# Product data arrays
ADJECTIVES=("Premium" "Deluxe" "Classic" "Modern" "Vintage" "Smart" "Eco" "Ultra" "Pro" "Elite" "Basic" "Advanced" "Compact" "Portable" "Wireless")
ITEMS=("Laptop" "Phone" "Headphones" "Camera" "Watch" "Tablet" "Speaker" "Keyboard" "Mouse" "Monitor" "TV" "Drone" "Console" "Charger" "Cable" "Router" "Printer" "Scanner" "Microphone" "Webcam")
CATEGORIES=("Electronics" "Gaming" "Audio" "Computing" "Mobile" "Photography" "Wearables" "Accessories" "Home Office" "Entertainment")

# Check if service is running
if ! curl -s "$BASE_URL/health" > /dev/null 2>&1; then
    echo "❌ Error: Cataloging service not reachable at $BASE_URL"
    echo "   Make sure the service is running: docker compose up -d cataloging"
    exit 1
fi

# Get current count
BEFORE=$(curl -s "$BASE_URL/products" | grep -o '"id"' | wc -l)
echo "📦 Current products: $BEFORE"
echo ""

# Create products
SUCCESS=0
FAILED=0

for i in $(seq 1 $COUNT); do
    # Random selections
    ADJ=${ADJECTIVES[$((RANDOM % ${#ADJECTIVES[@]}))]}
    ITEM=${ITEMS[$((RANDOM % ${#ITEMS[@]}))]}
    CAT=${CATEGORIES[$((RANDOM % ${#CATEGORIES[@]}))]}
    
    # Random price between 9.99 and 999.99
    PRICE=$(printf "%.2f" $(echo "scale=2; 9.99 + ($RANDOM % 99000) / 100" | bc))
    
    # Create product
    RESPONSE=$(curl -s -w "\n%{http_code}" -X POST "$BASE_URL/products" \
        -H "Content-Type: application/json" \
        -d "{\"name\":\"$ADJ $ITEM\",\"description\":\"$CAT - High quality $ADJ $ITEM for everyday use.\",\"price\":$PRICE}")
    
    HTTP_CODE=$(echo "$RESPONSE" | tail -n1)
    
    if [ "$HTTP_CODE" = "201" ]; then
        ((SUCCESS++))
    else
        ((FAILED++))
    fi
    
    # Progress indicator
    if [ $((i % 25)) -eq 0 ] || [ $i -eq $COUNT ]; then
        echo "   Progress: $i/$COUNT (✅ $SUCCESS | ❌ $FAILED)"
    fi
done

echo ""
AFTER=$(curl -s "$BASE_URL/products" | grep -o '"id"' | wc -l)
echo "📦 Total products now: $AFTER"
echo ""
echo "✅ Done! Created $SUCCESS products ($FAILED failed)"

