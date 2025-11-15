#!/bin/bash
# Script để kiểm tra xem đã sẵn sàng để register circuit chưa

set -e

CIRCUIT_DIR="./reputation"
VK_FILE="$CIRCUIT_DIR/vk"
CIRCUIT_FILE="$CIRCUIT_DIR/compiledCircuit"

echo "🔍 Checking if circuit files are ready for registration..."
echo ""

# Check VK file
if [ -f "$VK_FILE" ]; then
    VK_SIZE=$(du -h "$VK_FILE" | cut -f1)
    echo "✅ Verification Key (vk): $VK_FILE ($VK_SIZE)"
else
    echo "❌ Verification Key (vk) not found: $VK_FILE"
    exit 1
fi

# Check compiledCircuit file
if [ -f "$CIRCUIT_FILE" ]; then
    CIRCUIT_SIZE=$(du -h "$CIRCUIT_FILE" | cut -f1)
    echo "✅ Compiled Circuit: $CIRCUIT_FILE ($CIRCUIT_SIZE)"
else
    echo "❌ Compiled Circuit not found: $CIRCUIT_FILE"
    exit 1
fi

echo ""
echo "✅ All files are ready!"
echo ""
echo "📋 Next steps:"
echo ""
echo "Option 1: Register via Brevis Dashboard (Recommended - Easiest)"
echo "  1. Go to: https://app.brevis.network/"
echo "  2. Login/Sign up"
echo "  3. Find 'Register Circuit' or 'Deploy Circuit'"
echo "  4. Upload: $VK_FILE"
echo "  5. Upload: $CIRCUIT_FILE (if needed)"
echo "  6. Fill in:"
echo "     - Name: ReputationScore"
echo "     - Description: Reputation score calculation circuit"
echo "  7. Submit and get Circuit ID"
echo ""
echo "Option 2: Register via SDK (Requires deployed contract)"
echo "  1. Deploy ReputationScore contract first (or use temporary address)"
echo "  2. Run: go run cmd/get-circuit-id/main.go --circuit ./reputation"
echo ""
echo "Option 3: Try API (May not be available)"
echo "  1. Get API key from Brevis Dashboard"
echo "  2. Set: export BREVIS_API_KEY=your_key"
echo "  3. Run: ./register.sh"
echo ""
echo "📝 After getting Circuit ID, save it to BREVIS_CIRCUIT_ID.md"

