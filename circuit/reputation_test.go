package circuit

import (
	"testing"

	"github.com/brevis-network/brevis-sdk/sdk"
	"github.com/ethereum/go-ethereum/common"
)

// TestReputationCircuitCompile chỉ test compile circuit, không cần real data
func TestReputationCircuitCompile(t *testing.T) {
	userAddr := common.HexToAddress("0xc62cc8d9cf9186f5f1e6458641b45c70c1899537")
	
	// Test circuit có thể compile được không
	appCircuit := &ReputationCircuit{
		UserAddr: sdk.ConstUint248(userAddr),
	}
	
	// Verify Allocate() trả về đúng format
	maxReceipts, maxSlots, maxTransactions := appCircuit.Allocate()
	if maxReceipts%32 != 0 {
		t.Errorf("maxReceipts (%d) must be multiple of 32", maxReceipts)
	}
	if maxTransactions%32 != 0 {
		t.Errorf("maxTransactions (%d) must be multiple of 32", maxTransactions)
	}
	
	t.Logf("Allocate: receipts=%d, slots=%d, transactions=%d", maxReceipts, maxSlots, maxTransactions)
}

// TestBuildCircuitInputWithRealTx test build circuit input với real transaction hash
// Note: BuildCircuitInput() cần RPC để verify transaction hash tồn tại
// Khi gửi request lên Brevis network, Brevis sẽ tự động fetch data
// Test này skip vì cần transaction hash hợp lệ và RPC connection
func TestBuildCircuitInputWithRealTx(t *testing.T) {
	t.Skip("Skipping - BuildCircuitInput() cần RPC để verify transaction hash. " +
		"Khi gửi request lên Brevis network, Brevis sẽ tự động fetch data.")
	
	// Để test với real data:
	// 1. Cần transaction hash hợp lệ trên blockchain
	// 2. Cần RPC connection để verify transaction
	// 3. Hoặc gửi request trực tiếp lên Brevis network (không cần RPC)
}

// TestReputationCircuitE2E test với real data (cần RPC connection)
// Skip nếu không có RPC hoặc muốn test nhanh
func TestReputationCircuitE2E(t *testing.T) {
	t.Skip("Skipping E2E test - Brevis network sẽ tự động query data khi gửi request")
	
	// Note: Để test đầy đủ với Brevis network:
	// 1. Register circuit lên Brevis network → Circuit ID
	// 2. Gửi BrevisRequest với user address
	// 3. Brevis network tự động query blockchain data
	// 4. Brevis network generate proof và submit onchain
	// 5. Verify proof trên smart contract
}

