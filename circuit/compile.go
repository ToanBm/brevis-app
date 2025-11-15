package circuit

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/brevis-network/brevis-sdk/sdk"
	"github.com/ethereum/go-ethereum/common"
)

// CompileCircuit compile circuit và generate proving/verifying keys
// outDir: thư mục lưu compiled circuit và keys
// srsDir: thư mục lưu SRS (Structured Reference String) - có thể dùng chung
// rpcUrl: RPC URL để fetch data (có thể dùng empty nếu chỉ compile)
func CompileCircuit(outDir, srsDir, rpcUrl string) error {
	// Tạo thư mục output nếu chưa có
	if err := os.MkdirAll(outDir, 0755); err != nil {
		return fmt.Errorf("failed to create outDir: %w", err)
	}
	if err := os.MkdirAll(srsDir, 0755); err != nil {
		return fmt.Errorf("failed to create srsDir: %w", err)
	}

	// Tạo BrevisApp
	// BrevisApp cần RPC hợp lệ để check ChainID, không thể dùng dummy
	// Nếu rpcUrl empty, dùng public RPC (có thể bị rate limit)
	if rpcUrl == "" {
		// Dùng public RPC endpoint (không cần API key)
		rpcUrl = "https://eth.llamarpc.com" // Public Ethereum RPC
		fmt.Printf("Using public RPC (no API key required): %s\n", rpcUrl)
	}

	config := &sdk.BrevisAppConfig{
		SrcChainId: 1, // Ethereum mainnet
		RpcUrl:     rpcUrl,
		OutDir:     outDir,
	}
	app, err := sdk.NewBrevisAppWithConfig(config)
	if err != nil {
		return fmt.Errorf("failed to create BrevisApp (need valid RPC URL): %w", err)
	}

	// Circuit assignment - dùng dummy address để compile
	appCircuit := &ReputationCircuit{
		UserAddr: sdk.ConstUint248(common.HexToAddress("0x0000000000000000000000000000000000000000")),
	}

	// Compile circuit
	fmt.Printf("Compiling circuit...\n")
	fmt.Printf("Output directory: %s\n", outDir)
	fmt.Printf("SRS directory: %s\n", srsDir)

	compiledCircuit, _, _, _, err := sdk.Compile(appCircuit, outDir, srsDir, app)
	if err != nil {
		return fmt.Errorf("failed to compile circuit: %w", err)
	}

	fmt.Printf("✅ Circuit compiled successfully!\n")
	fmt.Printf("   Compiled circuit: %s\n", compiledCircuit)
	fmt.Printf("   Proving key: %s\n", filepath.Join(outDir, "pk"))
	fmt.Printf("   Verifying key: %s\n", filepath.Join(outDir, "vk"))

	// Lưu thông tin compile
	infoFile := filepath.Join(outDir, "compile_info.txt")
	info := fmt.Sprintf("Circuit: %s\nProving Key: %s/pk\nVerifying Key: %s/vk\n",
		compiledCircuit, outDir, outDir)
	if err := os.WriteFile(infoFile, []byte(info), 0644); err != nil {
		fmt.Printf("Warning: failed to write compile info: %v\n", err)
	}

	return nil
}

