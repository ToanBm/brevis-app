#!/bin/bash
# Script để register circuit lên Brevis network và lấy Circuit ID
# 
# IMPORTANT: Theo Brevis docs, bạn KHÔNG cần API key riêng để register circuit.
# Brevis sẽ tự động register khi bạn gửi request qua SDK.
# 
# Cách đúng: Dùng Brevis SDK Go với PrepareRequest() để lấy requestId (Circuit ID)
# Xem: circuit/REGISTER_VIA_SDK.md
#
# Script này chỉ để thử nếu Brevis có REST API (có thể không có)

set -e

# Config
VK_FILE="./reputation/vk"
CIRCUIT_FILE="./reputation/compiledCircuit"
API_KEY="${BREVIS_API_KEY:-YOUR_API_KEY}"

# API endpoints (có thể cần điều chỉnh)
API_URL="${BREVIS_API_URL:-https://api.brevis.network/v1/circuits/register}"
# Hoặc thử endpoint khác:
# API_URL="https://api.brevis.network/api/v1/circuits"
# API_URL="https://gateway.brevis.network/v1/circuits/register"

# Check files exist
if [ ! -f "$VK_FILE" ]; then
    echo "Error: Verification key file not found: $VK_FILE"
    exit 1
fi

if [ ! -f "$CIRCUIT_FILE" ]; then
    echo "Error: Compiled circuit file not found: $CIRCUIT_FILE"
    exit 1
fi

# Check API key
if [ "$API_KEY" == "YOUR_API_KEY" ]; then
    echo "Error: Please set BREVIS_API_KEY environment variable"
    echo "Example: export BREVIS_API_KEY=your_api_key_here"
    exit 1
fi

echo "Registering circuit to Brevis network..."
echo "VK file: $VK_FILE"
echo "Circuit file: $CIRCUIT_FILE"
echo ""

# Register circuit via API
# Note: API format có thể khác, check Brevis docs
echo "Attempting to register via API..."
echo "Endpoint: $API_URL"
echo ""

# Try with full circuit file first
response=$(curl -s -w "\nHTTP_CODE:%{http_code}" -X POST "$API_URL" \
  -H "Authorization: Bearer $API_KEY" \
  -F "vk=@$VK_FILE" \
  -F "circuit=@$CIRCUIT_FILE" \
  -F "name=ReputationScore" \
  -F "description=Reputation score calculation circuit" 2>&1)

# Extract HTTP code
http_code=$(echo "$response" | grep "HTTP_CODE" | cut -d: -f2)
response_body=$(echo "$response" | sed '/HTTP_CODE/d')

echo "HTTP Status: $http_code"
echo ""

# Check response
if [ "$http_code" == "200" ] || [ "$http_code" == "201" ]; then
    echo "✅ Registration successful!"
    echo ""
    echo "Response:"
    if command -v jq &> /dev/null; then
        echo "$response_body" | jq '.'
        echo ""
        
        # Extract Circuit ID (có thể là circuitId, id, hoặc requestId)
        circuit_id=$(echo "$response_body" | jq -r '.circuitId // .id // .requestId // empty')
        if [ -n "$circuit_id" ] && [ "$circuit_id" != "null" ]; then
            echo "🎉 Circuit ID: $circuit_id"
            echo ""
            echo "Save this Circuit ID to use in your smart contract!"
            echo "You can also save it to BREVIS_CIRCUIT_ID.md"
        else
            echo "⚠️  Could not extract Circuit ID from response"
            echo "Please check the response above and extract Circuit ID manually"
        fi
    else
        echo "$response_body"
        echo ""
        echo "⚠️  Install 'jq' to parse JSON response automatically"
        echo "Or extract Circuit ID manually from response above"
    fi
else
    echo "❌ Registration failed (HTTP $http_code)"
    echo ""
    echo "Response:"
    echo "$response_body"
    echo ""
    echo "Troubleshooting:"
    echo "1. Check if API_KEY is correct"
    echo "2. Check if API endpoint is correct (may need to update API_URL)"
    echo "3. Check Brevis docs: https://coprocessor-docs.brevis.network/"
    echo "4. Try using Brevis SDK Go instead (see register_api.md)"
    echo "5. Contact Brevis support: support@brevis.network"
    exit 1
fi

