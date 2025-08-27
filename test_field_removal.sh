#!/bin/bash

# Field Removal Testing Script
# ============================
# Tests what happens when fields are removed from responses

echo "🔬 Field Removal Testing"
echo "======================="
echo ""

echo "This test simulates your scenario:"
echo "1. Get user with fields: id, name, email, age, phone, department, salary"
echo "2. Server changes to return: id, name, email, age, department (missing phone, salary)"
echo "3. System should detect field removals as violations"
echo ""

# Setup
echo "Checking existing schema..."
if [ -f "schema/api.yml" ]; then
    echo "✓ Existing schema found - will be preserved"
else
    echo "ℹ No existing schema found - will create new one"
fi
go build -o test_client cmd/client/main.go

echo "Step 1: Make sure server is running normally"
echo "Terminal 1: go run cmd/server/main.go"
echo ""
read -p "Press Enter when server is ready..."

# Generate user schema first
echo ""
echo "Step 2: Creating baseline user schema..."
./test_client -mode=users -url=http://localhost:8081

echo ""
echo "Step 3: Current user schema includes these fields:"
cat schema/api.yml | grep -A 20 '"#/.*User"' | grep -E "id:|name:|email:|age:|phone:"

echo ""
echo "🎯 To test field removal:"
echo "1. Edit cmd/server/main.go"
echo "2. In User struct, comment out some fields like:"
echo "   // Phone string \`json:\"phone,omitempty\"\`"
echo "3. Restart server: go run cmd/server/main.go"
echo "4. Test again: ./test_client -mode=users"
echo "5. Should see: SCHEMA VIOLATION: Field 'phone' removed"
echo ""

rm -f test_client
echo "Test setup complete!"

