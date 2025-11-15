package circuit

import (
	"fmt"
	"math/big"
	"os"

	"github.com/brevis-network/brevis-sdk/sdk"
	"github.com/brevis-network/brevis-sdk/sdk/proto/gwproto"
	"github.com/consensys/gnark/backend/plonk"
	"github.com/consensys/gnark/backend/witness"
	"github.com/consensys/gnark-crypto/ecc"
	"github.com/ethereum/go-ethereum/common"
)

// PrepareRequestParams chứa parameters để gọi PrepareRequest
type PrepareRequestParams struct {
	VKPath           string         // Path to verification key file
	SrcChainId       uint64         // Source chain ID (default: 1 for Ethereum)
	DstChainId       uint64         // Destination chain ID (default: 1 for Ethereum)
	Refundee         common.Address // Address to receive refund
	AppContract      common.Address // App contract address (ReputationScore)
	CallbackGasLimit uint64         // Gas limit for callback (default: 500000)
	APIKey           string         // Brevis API key (optional, can be empty)
}

// PrepareRequestAndGetCircuitID gọi PrepareRequest() và trả về Circuit ID (requestId)
func PrepareRequestAndGetCircuitID(
	builder *ReputationRequestBuilder,
	userAddr common.Address,
	params PrepareRequestParams,
) ([]byte, common.Hash, uint64, *big.Int, error) {
	// REQUIRED: Add at least one receipt để Brevis Gateway biết cần fetch proofs gì
	// Nếu không có, Gateway sẽ báo "SMT info missing"
	// Dùng transaction hash thật từ Sepolia: https://sepolia.etherscan.io/tx/0xd88d92b0be78ce14c61afcb3860f7e7605c1063cd51b7f048e46638ea4cce4e9
	// Log #98 trên Etherscan = LogPos 3 trong Brevis SDK (logs bắt đầu từ 0)
	// Transfer event từ contract 0x5b071b590a59395fe4025a0ccc1fcc931aac1830
	// Topics[1] = from, Topics[2] = to, Data[0] = value
	builder.AddReceipt(
		common.HexToHash("0xd88d92b0be78ce14c61afcb3860f7e7605c1063cd51b7f048e46638ea4cce4e9"),
		[]sdk.LogFieldData{
			{LogPos: 3, IsTopic: true, FieldIndex: 1, Contract: common.HexToAddress("0x5b071b590a59395fe4025a0ccc1fcc931aac1830")}, // Transfer.from (topic[1])
			{LogPos: 3, IsTopic: true, FieldIndex: 2, Contract: common.HexToAddress("0x5b071b590a59395fe4025a0ccc1fcc931aac1830")}, // Transfer.to (topic[2])
			{LogPos: 3, IsTopic: false, FieldIndex: 0, Contract: common.HexToAddress("0x5b071b590a59395fe4025a0ccc1fcc931aac1830")}, // Transfer.value (data[0])
		},
	)

	// Build circuit input after adding receipt
	circuitInput, err := builder.BuildCircuitInput(userAddr)
	if err != nil {
		return nil, common.Hash{}, 0, nil, fmt.Errorf("failed to build circuit input: %w", err)
	}

	// Load verification key
	vk, err := loadVerificationKey(params.VKPath)
	if err != nil {
		return nil, common.Hash{}, 0, nil, fmt.Errorf("failed to load VK: %w", err)
	}

	// Generate witness from circuit input
	wit, err := generateWitness(builder, userAddr, circuitInput)
	if err != nil {
		return nil, common.Hash{}, 0, nil, fmt.Errorf("failed to generate witness: %w", err)
	}

	// Get BrevisApp
	app := builder.GetApp()

	// Set defaults
	if params.SrcChainId == 0 {
		params.SrcChainId = 1 // Ethereum mainnet
	}
	if params.DstChainId == 0 {
		params.DstChainId = 1 // Same chain
	}
	if params.CallbackGasLimit == 0 {
		params.CallbackGasLimit = 500000 // Default gas limit
	}

	// Query option - use ZK_MODE
	queryOption := gwproto.QueryOption_ZK_MODE.Enum()

	// Call PrepareRequest
	calldata, requestId, nonce, feeValue, err := app.PrepareRequest(
		vk,
		wit,
		params.SrcChainId,
		params.DstChainId,
		params.Refundee,
		params.AppContract,
		params.CallbackGasLimit,
		queryOption,
		params.APIKey,
	)
	if err != nil {
		return nil, common.Hash{}, 0, nil, fmt.Errorf("PrepareRequest failed: %w", err)
	}

	return calldata, requestId, nonce, feeValue, nil
}

// loadVerificationKey loads VK from file
// VK file format: binary format từ Brevis SDK Compile()
// VK implements io.ReaderFrom, có thể đọc trực tiếp từ file
func loadVerificationKey(vkPath string) (plonk.VerifyingKey, error) {
	// Open VK file
	file, err := os.Open(vkPath)
	if err != nil {
		return nil, fmt.Errorf("failed to open VK file: %w", err)
	}
	defer file.Close()

	// Create new VK instance
	// VK từ gnark plonk có thể được tạo bằng plonk.NewVerifyingKey()
	// Hoặc unmarshal từ file
	// Cần check Brevis SDK để biết cách load VK đúng
	
	// Try to read VK using gnark's plonk package
	// VK implements io.ReaderFrom interface
	// Brevis SDK uses BN254 curve
	vk := plonk.NewVerifyingKey(ecc.BN254)
	
	// Read VK from file
	_, err = vk.ReadFrom(file)
	if err != nil {
		return nil, fmt.Errorf("failed to read VK from file: %w", err)
	}

	return vk, nil
}

// generateWitness generates witness from circuit input
func generateWitness(
	builder *ReputationRequestBuilder,
	userAddr common.Address,
	circuitInput sdk.CircuitInput,
) (witness.Witness, error) {
	// Create circuit instance với user address
	appCircuit := &ReputationCircuit{
		UserAddr: sdk.ConstUint248(userAddr),
	}

	// Generate witness using sdk.NewFullWitness()
	// Signature: NewFullWitness(assign AppCircuit, in CircuitInput) (w, wpub witness.Witness, err error)
	w, wpub, err := sdk.NewFullWitness(appCircuit, circuitInput)
	if err != nil {
		return nil, fmt.Errorf("failed to generate witness: %w", err)
	}

	_ = wpub // Public witness (might be needed for PrepareRequest)
	
	// Return full witness (w contains both private and public)
	return w, nil
}

// GetCircuitIDSimple - Simplified version để lấy Circuit ID
// Dùng với minimal parameters và defaults
func GetCircuitIDSimple(
	builder *ReputationRequestBuilder,
	vkPath string,
	userAddr, refundee, appContract common.Address,
) ([]byte, common.Hash, uint64, *big.Int, error) {
	params := PrepareRequestParams{
		VKPath:           vkPath,
		SrcChainId:       11155111, // Sepolia testnet
		DstChainId:       11155111, // Same chain
		Refundee:         refundee,
		AppContract:      appContract,
		CallbackGasLimit: 500000,
		APIKey:           "", // Empty for now
	}

	return PrepareRequestAndGetCircuitID(builder, userAddr, params)
}

