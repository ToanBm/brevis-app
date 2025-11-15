package circuit

import (
	"fmt"

	"github.com/brevis-network/brevis-sdk/sdk"
	"github.com/ethereum/go-ethereum/common"
)

// ReputationRequestBuilder xây dựng BrevisRequest cho reputation circuit
type ReputationRequestBuilder struct {
	app *sdk.BrevisApp
}

// NewReputationRequestBuilder tạo builder mới
func NewReputationRequestBuilder(chainId uint64, rpcUrl, outDir string) (*ReputationRequestBuilder, error) {
	config := &sdk.BrevisAppConfig{
		SrcChainId: chainId,
		RpcUrl:     rpcUrl,
		OutDir:     outDir,
	}
	app, err := sdk.NewBrevisAppWithConfig(config)
	if err != nil {
		return nil, fmt.Errorf("failed to create BrevisApp: %w", err)
	}

	return &ReputationRequestBuilder{app: app}, nil
}

// AddTransferEvents thêm Transfer events từ các token contracts
// contractAddrs: danh sách token contract addresses (USDC, WETH, etc.)
// userAddr: user address cần query
// fromBlock, toBlock: block range
func (b *ReputationRequestBuilder) AddTransferEvents(
	contractAddrs []common.Address,
	userAddr common.Address,
	fromBlock, toBlock uint64,
) error {
	// Transfer event signature: Transfer(address indexed from, address indexed to, uint256 value)
	// Topics:
	//   topic[0] = keccak256("Transfer(address,address,uint256)")
	//   topic[1] = from (indexed)
	//   topic[2] = to (indexed)
	//   data[0] = value

	// Transfer event signature: 0xddf252ad1be2c89b69c2b068fc378daa952ba7f163c4a11628f55a4df523b3ef
	// Query logs với filter:
	// - Address: token contract
	// - Topic[0]: Transfer event signature
	// - Topic[1] hoặc Topic[2]: user address (from hoặc to)

	// TODO: Thực tế cần query logs từ RPC để lấy transaction hashes
	// Hiện tại chỉ là placeholder - cần implement query logs

	return nil
}

// AddUniswapSwapEvents thêm Swap events từ Uniswap pools
func (b *ReputationRequestBuilder) AddUniswapSwapEvents(
	poolAddrs []common.Address,
	userAddr common.Address,
	fromBlock, toBlock uint64,
) error {
	// Swap event signature: Swap(address indexed sender, uint256 amount0In, uint256 amount1In, ...)
	// TODO: Implement query Swap events

	return nil
}

// AddReceipt thêm một receipt cụ thể vào query
// txHash: transaction hash
// fields: các fields cần extract từ logs
func (b *ReputationRequestBuilder) AddReceipt(txHash common.Hash, fields []sdk.LogFieldData) {
	b.app.AddReceipt(sdk.ReceiptData{
		TxHash: txHash,
		Fields: fields,
	})
}


// BuildCircuitInput build circuit input từ các queries đã add
func (b *ReputationRequestBuilder) BuildCircuitInput(userAddr common.Address) (sdk.CircuitInput, error) {
	appCircuit := &ReputationCircuit{
		UserAddr: sdk.ConstUint248(userAddr),
	}

	in, err := b.app.BuildCircuitInput(appCircuit)
	if err != nil {
		return sdk.CircuitInput{}, fmt.Errorf("failed to build circuit input: %w", err)
	}

	return in, nil
}

// GetApp returns the underlying BrevisApp (for advanced usage)
func (b *ReputationRequestBuilder) GetApp() *sdk.BrevisApp {
	return b.app
}

// Example: Build request cho user với Transfer events từ USDC và WETH
func ExampleBuildReputationRequest() {
	// Config
	chainId := uint64(1) // Ethereum mainnet
	rpcUrl := "https://mainnet.infura.io/v3/YOUR_KEY"
	outDir := "/tmp/brevis-reputation-request"
	userAddr := common.HexToAddress("0xc62cc8d9cf9186f5f1e6458641b45c70c1899537")

	// Tạo builder
	builder, err := NewReputationRequestBuilder(chainId, rpcUrl, outDir)
	if err != nil {
		panic(err)
	}

	// Add token contracts
	tokenContracts := []common.Address{
		common.HexToAddress("0xA0b86991c6218b36c1d19D4a2e9Eb0cE3606eB48"), // USDC
		common.HexToAddress("0xC02aaA39b223FE8D0A0e5C4F27eAD9083C756Cc2"), // WETH
	}

	// Add Transfer events (cần implement query logs thực tế)
	// builder.AddTransferEvents(tokenContracts, userAddr, startBlock, endBlock)

	// Hoặc add receipt cụ thể nếu biết txHash
	// Example: USDC Transfer event
	// LogPos: index của log trong receipt (cần check receipt để biết)
	// FieldIndex: 1 = topic[1] (from), 2 = topic[2] (to), 0 = data[0] (value)
	builder.AddReceipt(
		common.HexToHash("0x541433ea2891b5075d8419c088a6bda683509276ee15cedcdcaaf8d46a19347c"),
		[]sdk.LogFieldData{
			{LogPos: 0, IsTopic: true, FieldIndex: 1, Contract: tokenContracts[0]}, // Transfer.from
			{LogPos: 0, IsTopic: true, FieldIndex: 2, Contract: tokenContracts[0]}, // Transfer.to
			{LogPos: 0, IsTopic: false, FieldIndex: 0, Contract: tokenContracts[0]}, // Transfer.value
		},
	)

	// Build circuit input
	_, err = builder.BuildCircuitInput(userAddr)
	if err != nil {
		panic(err)
	}

	fmt.Printf("Circuit input built successfully\n")
}

