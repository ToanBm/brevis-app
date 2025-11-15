#!/bin/bash
# Script để register circuit qua Brevis SDK và lấy Circuit ID

set -e

echo "🚀 Register Circuit via Brevis SDK"
echo "=================================="
echo ""

# Default values
CIRCUIT_DIR="./reputation"
RPC_URL="${RPC_URL:-https://eth.llamarpc.com}"
USER_ADDR="${USER_ADDR:-0x0000000000000000000000000000000000000000}"
OUT_DIR="${OUT_DIR:-/tmp/brevis-circuit-id}"

# Check if user provided refundee address
if [ -z "$REFUNDEE_ADDR" ]; then
    echo "⚠️  REFUNDEE_ADDR not set. Using zero address (you should update this!)"
    REFUNDEE_ADDR="0x0000000000000000000000000000000000000000"
fi

# Check if user provided app contract address
if [ -z "$APP_CONTRACT_ADDR" ]; then
    echo "⚠️  APP_CONTRACT_ADDR not set. Using zero address (temporary for testing)"
    echo "   Note: You may need to deploy contract first or use temporary address"
    APP_CONTRACT_ADDR="0x0000000000000000000000000000000000000000"
fi

echo "Configuration:"
echo "  Circuit dir: $CIRCUIT_DIR"
echo "  RPC URL: $RPC_URL"
echo "  User address: $USER_ADDR"
echo "  Refundee address: $REFUNDEE_ADDR"
echo "  App contract address: $APP_CONTRACT_ADDR"
echo "  Output dir: $OUT_DIR"
echo ""

# Check if files exist
VK_FILE="$CIRCUIT_DIR/vk"
if [ ! -f "$VK_FILE" ]; then
    echo "❌ Error: Verification key not found: $VK_FILE"
    exit 1
fi

echo "✅ Files check passed"
echo ""

# Build and run the script
echo "Building get-circuit-id script..."
cd "$(dirname "$0")"

# Build the Go script
go build -o get-circuit-id cmd/get-circuit-id/main.go

if [ $? -ne 0 ]; then
    echo "❌ Failed to build script"
    exit 1
fi

echo "✅ Build successful"
echo ""

# Run the script
echo "Running get-circuit-id..."
echo ""

./get-circuit-id \
    --circuit "$CIRCUIT_DIR" \
    --rpc "$RPC_URL" \
    --user "$USER_ADDR" \
    --out "$OUT_DIR"

EXIT_CODE=$?

if [ $EXIT_CODE -eq 0 ]; then
    echo ""
    echo "✅ Success! Circuit ID obtained."
    echo ""
    echo "📝 Next steps:"
    echo "  1. Save the Circuit ID to BREVIS_CIRCUIT_ID.md"
    echo "  2. Use this Circuit ID when deploying ReputationScore contract"
else
    echo ""
    echo "❌ Failed to get Circuit ID"
    echo ""
    echo "Possible reasons:"
    echo "  1. Need to add receipts/transactions to builder first"
    echo "  2. VK loading or witness generation issue"
    echo "  3. Network/RPC connection issue"
    echo ""
    echo "Alternative: Try registering via Brevis Dashboard:"
    echo "  https://app.brevis.network/"
fi

# Cleanup
rm -f get-circuit-id

exit $EXIT_CODE

