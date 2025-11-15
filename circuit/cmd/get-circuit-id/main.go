package main

import (
	"encoding/hex"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"path/filepath"

	"github.com/brevis-network/brevis-sdk/sdk"
	"github.com/brevis-reputation/circuit"
	"github.com/ethereum/go-ethereum/common"
)

func main() {
	var (
		circuitDir = flag.String("circuit", "./reputation", "Circuit directory containing vk and compiledCircuit")
		rpcUrl     = flag.String("rpc", "https://sepolia.infura.io/v3/b7c4439cc31f49c39afb8c6c123dbb78", "RPC URL")
		userAddr   = flag.String("user", "0x0000000000000000000000000000000000000000", "User address to compute reputation for")
		outDir     = flag.String("out", "/tmp/brevis-circuit-id", "Output directory")
		refundee   = flag.String("refundee", "", "Refundee address (who receives Brevis refund)")
		appAddr    = flag.String("app", "", "ReputationScore contract address (Brevis app contract)")
		receiptTx  = flag.String("receipt-tx", "", "Transaction hash containing the log to query")
		logPos     = flag.Int("log-pos", -1, "Log index (0-based) inside the transaction receipt")
		contract   = flag.String("contract", "", "Contract address that emitted the log (e.g. token contract)")
		help       = flag.Bool("help", false, "Show help")
	)
	flag.Parse()

	if *help {
		fmt.Println("Get Circuit ID from Brevis Network")
		fmt.Println("\nUsage:")
		fmt.Println("  go run cmd/get-circuit-id/main.go [options]")
		fmt.Println("\nOptions:")
		flag.PrintDefaults()
		fmt.Println("\nNote: This script prepares a request to Brevis.")
		fmt.Println("      The requestId from PrepareRequest() can be used as Circuit ID.")
		os.Exit(0)
	}

	// Validate required addresses
	if !common.IsHexAddress(*userAddr) {
		fmt.Println("Error: --user must be a valid hex address")
		os.Exit(1)
	}
	if !common.IsHexAddress(*refundee) {
		fmt.Println("Error: --refundee must be a valid hex address")
		os.Exit(1)
	}
	if !common.IsHexAddress(*appAddr) {
		fmt.Println("Error: --app must be a valid hex address")
		os.Exit(1)
	}
	if *receiptTx == "" {
		fmt.Println("Error: --receipt-tx is required (Brevis Gateway needs at least one receipt)")
		os.Exit(1)
	}
	if *logPos < 0 {
		fmt.Println("Error: --log-pos must be >= 0")
		os.Exit(1)
	}
	if !common.IsHexAddress(*contract) {
		fmt.Println("Error: --contract must be a valid hex address")
		os.Exit(1)
	}

	// Check files exist
	vkPath := filepath.Join(*circuitDir, "vk")
	if _, err := os.Stat(vkPath); os.IsNotExist(err) {
		fmt.Printf("Error: Verification key not found: %s\n", vkPath)
		os.Exit(1)
	}

	// Parse addresses & receipt
	user := common.HexToAddress(*userAddr)
	refundeeAddr := common.HexToAddress(*refundee)
	appContract := common.HexToAddress(*appAddr)
	logContract := common.HexToAddress(*contract)
	receiptHash := common.HexToHash(*receiptTx)
	if receiptHash == (common.Hash{}) {
		fmt.Println("Error: --receipt-tx must be a valid transaction hash (0x...)")
		os.Exit(1)
	}

	fmt.Println("Preparing request to Brevis Network...")
	fmt.Printf("Circuit dir: %s\n", *circuitDir)
	fmt.Printf("RPC URL: %s\n", *rpcUrl)
	fmt.Printf("User address: %s\n", user.Hex())
	fmt.Printf("Refundee: %s\n", refundeeAddr.Hex())
	fmt.Printf("App Contract: %s\n", appContract.Hex())
	fmt.Printf("Receipt tx: %s (log #%d, contract %s)\n", receiptHash.Hex(), *logPos, logContract.Hex())
	fmt.Println()

	// Tạo BrevisApp
	// Sepolia chainId = 11155111
	chainId := uint64(11155111) // Sepolia testnet
	builder, err := circuit.NewReputationRequestBuilder(chainId, *rpcUrl, *outDir)
	if err != nil {
		fmt.Printf("Error: Failed to create BrevisApp: %v\n", err)
		os.Exit(1)
	}

	// Add receipt so Brevis Gateway knows what to fetch
	builder.AddReceipt(
		receiptHash,
		[]sdk.LogFieldData{
			{LogPos: uint(*logPos), IsTopic: true, FieldIndex: 1, Contract: logContract},  // Transfer.from
			{LogPos: uint(*logPos), IsTopic: true, FieldIndex: 2, Contract: logContract},  // Transfer.to
			{LogPos: uint(*logPos), IsTopic: false, FieldIndex: 0, Contract: logContract}, // Transfer.value
		},
	)
	fmt.Println("Added receipt & log fields to Brevis request\n")

	// Load verification key
	fmt.Println("Loading verification key...")
	vkBytes, err := os.ReadFile(vkPath)
	if err != nil {
		fmt.Printf("Error: Failed to read VK file: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("VK loaded: %d bytes\n", len(vkBytes))
	fmt.Printf("VK hex (first 64 chars): %s...\n", hex.EncodeToString(vkBytes[:min(32, len(vkBytes))]))

	// Note: GetCircuitIDSimple() will build circuit input internally

	// Calculate VK hash (simplified - just show first bytes)
	fmt.Printf("\nVK Info:")
	fmt.Printf("   Size: %d bytes\n", len(vkBytes))
	fmt.Printf("   First 32 bytes (hex): %s\n", hex.EncodeToString(vkBytes[:min(32, len(vkBytes))]))

	// Prepare request parameters
	fmt.Println("\nPreparing request to Brevis...")

	// Try to call PrepareRequest
	fmt.Println("Calling PrepareRequest()...")
	
	calldata, circuitId, nonce, feeValue, err := circuit.GetCircuitIDSimple(
		builder,
		vkPath,
		user,
		refundeeAddr,
		appContract,
	)
	
	if err != nil {
		fmt.Printf("❌ Error: %v\n", err)
		fmt.Println("\nThis is expected if VK loading or witness generation is not yet implemented.")
		fmt.Println("\nTo complete implementation, you need to:")
		fmt.Println("1. Implement loadVerificationKey() - parse VK file format")
		fmt.Println("2. Implement generateWitness() - generate witness from circuit input")
		fmt.Println("3. Then PrepareRequest() will return Circuit ID (requestId)")
		fmt.Println("\nSee circuit/prepare_request.go for implementation details")
		os.Exit(1)
	}
	
	// Success!
	fmt.Println("✅ Success!")
	fmt.Printf("\n🎉 Circuit ID (Request ID): %s\n", circuitId.Hex())
	fmt.Printf("   Nonce: %d\n", nonce)
	fmt.Printf("   Fee Value: %s wei\n", feeValue.String())
	fmt.Printf("   Calldata (first 16 bytes): %s...\n", hex.EncodeToString(calldata[:min(len(calldata), 8)]))
	fmt.Println("\nSave this Circuit ID to use in your smart contract!")
	fmt.Println("You can save it to BREVIS_CIRCUIT_ID.md")

	result := map[string]interface{}{
		"requestId": circuitId.Hex(),
		"nonce":     nonce,
		"fee":       feeValue.String(),
		"calldata":  "0x" + hex.EncodeToString(calldata),
	}
	bytes, _ := json.Marshal(result)
	fmt.Printf("BREVIS_RUN_RESULT=%s\n", string(bytes))
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
