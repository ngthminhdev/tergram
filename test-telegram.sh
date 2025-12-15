#!/bin/bash

# Script để test Telegram client

echo "🔧 Building test client..."
go build -o tmp/test-telegram ./cmd/test-telegram

if [ $? -ne 0 ]; then
    echo "❌ Build failed!"
    exit 1
fi

echo "✅ Build successful!"
echo ""
echo "⚠️  IMPORTANT: Before running, edit cmd/test-telegram/main.go and set:"
echo "   - apiID (get from https://my.telegram.org/apps)"
echo "   - apiHash"
echo "   - phone (your phone number with country code, e.g., +84...)"
echo ""
read -p "Press Enter when ready to run..."

./tmp/test-telegram
