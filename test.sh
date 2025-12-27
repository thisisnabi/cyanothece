#!/bin/bash

# WebP Conversion Service Test Script

BASE_URL="http://localhost:8080"

echo "🧪 Testing WebP Conversion Service"
echo "=================================="

# Check if service is running
echo "📡 Checking service health..."
curl -s "$BASE_URL/health" | jq '.' || echo "❌ Service not responding"

echo ""
echo "📋 Getting service info..."
curl -s "$BASE_URL/" | jq '.' || echo "❌ Info endpoint not responding"

echo ""
echo "🔧 Testing conversion endpoints..."

# Test with a sample image (you'll need to provide test images)
if [ -f "test.jpg" ]; then
    echo "📸 Converting test.jpg with default settings..."
    curl -X POST -F "image=@test.jpg" "$BASE_URL/convert" -o "output_default.webp" -v
    
    echo ""
    echo "📸 Converting test.jpg with quality 90..."
    curl -X POST -F "image=@test.jpg" -F "quality=90" "$BASE_URL/convert" -o "output_quality90.webp" -v
    
    echo ""
    echo "📸 Converting test.jpg with lossless compression..."
    curl -X POST -F "image=@test.jpg" -F "lossless=true" "$BASE_URL/convert" -o "output_lossless.webp" -v
    
    echo ""
    echo "📸 Converting and resizing test.jpg to 800x600..."
    curl -X POST -F "image=@test.jpg" -F "resize_width=800" -F "resize_height=600" "$BASE_URL/convert" -o "output_resized.webp" -v
else
    echo "⚠️  No test.jpg found. Please add a test image to run conversion tests."
fi

echo ""
echo "✅ Test completed! Check the generated .webp files."