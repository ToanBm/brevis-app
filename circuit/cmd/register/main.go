package main

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/brevis-reputation/circuit"
	"github.com/ethereum/go-ethereum/common"
)

func main() {
	if len(os.Args) < 3 {
		fmt.Println("Usage: go run cmd/register/main.go <circuit_dir> <rpc_url>")
		fmt.Println("Example: go run cmd/register/main.go ./reputation https://eth.llamarpc.com")
		os.Exit(1)
	}

	circuitDir := os.Args[1]
	rpcUrl := os.Args[2]
	vkPath := filepath.Join(circuitDir, "vk")

	// Check files exist
	if _, err := os.Stat(vkPath); os.IsNotExist(err) {
		fmt.Printf("Error: Verification key not found: %s\n", vkPath)
		os.Exit(1)
	}

	fmt.Println("Registering circuit via Brevis SDK...")
	fmt.Printf("VK file: %s\n", vkPath)
	fmt.Printf("RPC URL: %s\n", rpcUrl)
	fmt.Println()

	// Tạo BrevisApp
	chainId := uint64(1) // Ethereum mainnet
	outDir := "/tmp/brevis-register"
	
	builder, err := circuit.NewReputationRequestBuilder(chainId, rpcUrl, outDir)
	if err != nil {
		fmt.Printf("Error: Failed to create BrevisApp: %v\n", err)
		os.Exit(1)
	}

	// Tạo một test request với dummy data
	// Brevis sẽ tự động register circuit khi nhận request
	userAddr := common.HexToAddress("0x0000000000000000000000000000000000000000")
	
	// Build circuit input (này sẽ prepare request)
	_, err = builder.BuildCircuitInput(userAddr)
	if err != nil {
		fmt.Printf("Error: Failed to build circuit input: %v\n", err)
		fmt.Println()
		fmt.Println("Note: This is expected if you need to add receipts first.")
		fmt.Println("To register circuit, you need to:")
		fmt.Println("1. Add receipts/transactions to builder")
		fmt.Println("2. Call BuildCircuitInput()")
		fmt.Println("3. Use BrevisApp.PrepareRequest() to get requestId")
		os.Exit(1)
	}

	fmt.Println("✅ Circuit input built successfully!")
	fmt.Println()
	fmt.Println("Next steps:")
	fmt.Println("1. Use BrevisApp.PrepareRequest() to submit request")
	fmt.Println("2. Brevis will return a requestId (this can be used as Circuit ID)")
	fmt.Println("3. Save the requestId to BREVIS_CIRCUIT_ID.md")
}
