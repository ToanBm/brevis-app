package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"

	"github.com/brevis-reputation/circuit"
)

func main() {
	var (
		outDir  = flag.String("out", "$HOME/circuitOut/reputation", "Output directory for compiled circuit")
		srsDir  = flag.String("srs", "$HOME/kzgsrs", "SRS directory")
		rpcUrl  = flag.String("rpc", "", "RPC URL (optional, public RPC used if empty)")
		help    = flag.Bool("help", false, "Show help")
	)
	flag.Parse()

	if *help {
		fmt.Println("Compile Brevis Reputation Circuit")
		fmt.Println("\nUsage:")
		fmt.Println("  ./compile --out <outDir> --srs <srsDir> [--rpc <rpcUrl>]")
		fmt.Println("\nOptions:")
		flag.PrintDefaults()
		os.Exit(0)
	}

	// Expand $HOME
	*outDir = os.ExpandEnv(*outDir)
	*srsDir = os.ExpandEnv(*srsDir)

	// Tạo absolute paths
	outDirAbs, err := filepath.Abs(*outDir)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: invalid outDir: %v\n", err)
		os.Exit(1)
	}

	srsDirAbs, err := filepath.Abs(*srsDir)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: invalid srsDir: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("Compiling Brevis Reputation Circuit...\n")
	fmt.Printf("Output: %s\n", outDirAbs)
	fmt.Printf("SRS: %s\n", srsDirAbs)
	fmt.Println()

	if err := circuit.CompileCircuit(outDirAbs, srsDirAbs, *rpcUrl); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}

	fmt.Println("\n✅ Compilation completed!")
}

