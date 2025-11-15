package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/brevis-network/brevis-sdk/sdk"
	"github.com/brevis-network/brevis-sdk/sdk/proto/gwproto"
)

type resultJSON struct {
	Status        string `json:"status"`
	ProofID       string `json:"proofId"`
	Nonce         uint64 `json:"nonce"`
	Proof         string `json:"proof"`
	ProofWithPI   string `json:"proofWithPublicInputs"`
	ProofRaw      string `json:"proofRaw,omitempty"`
	PublicInputs  string `json:"publicInputs"`
	CircuitOutput string `json:"circuitOutput"`
	TxHash        string `json:"txHash,omitempty"`
	Error         string `json:"error,omitempty"`
}

func main() {
	proofID := flag.String("proof-id", "", "Proof ID / query hash returned from PrepareRequest (0x...)")
	nonceStr := flag.String("nonce", "", "Nonce returned from PrepareRequest")
	rpc := flag.String("rpc", "", "Brevis gRPC endpoint override (default appsdkv3.brevis.network:443)")
	targetChain := flag.Uint64("target-chain", 11155111, "Target chain ID (default Sepolia)")
	interval := flag.Duration("interval", 5*time.Second, "Polling interval (default 5s)")
	timeout := flag.Duration("timeout", 8*time.Minute, "Max time to wait before giving up")
	flag.Parse()

	if *proofID == "" || *nonceStr == "" {
		printErr("missing required --proof-id or --nonce", "")
	}

	nonce, err := strconv.ParseUint(*nonceStr, 10, 64)
	if err != nil {
		printErr("invalid nonce: "+err.Error(), "")
	}

	client, err := newGatewayClient(*rpc)
	if err != nil {
		printErr("failed to create gateway client: "+err.Error(), "")
	}

	queryKey := &gwproto.QueryKey{
		QueryHash: strings.ToLower(*proofID),
		Nonce:     nonce,
	}

	deadline := time.Now().Add(*timeout)

reqLoop:
	for {
		if time.Now().After(deadline) {
			printErr("timeout waiting for Brevis proof", "")
		}

		resp, err := client.GetQueryStatus(&gwproto.GetQueryStatusRequest{
			QueryKey:      queryKey,
			TargetChainId: *targetChain,
		})
		if err != nil {
			printErr("GetQueryStatus failed: "+err.Error(), "")
		}

		statusEnum := resp.GetStatus()
		status := statusEnum.String()
		fmt.Println("Brevis status:", status)

		switch statusEnum {
		case gwproto.QueryStatus_QS_PROOF_READY,
			gwproto.QueryStatus_QS_COMPLETE:
			proofWithPI := ensureHex(resp.GetProofWithPublicInputs())
			proof := ensureHex(resp.GetProof())
			publicInputs := derivePublicInputs(proofWithPI, proof)

			printResult(resultJSON{
				Status:        status,
				ProofID:       *proofID,
				Nonce:         nonce,
				Proof:         chooseProof(proofWithPI, proof),
				ProofWithPI:   proofWithPI,
				ProofRaw:      proof,
				PublicInputs:  publicInputs,
				CircuitOutput: resp.GetCircuitOutput(),
				TxHash:        resp.GetTxHash(),
			})
			break reqLoop
		case gwproto.QueryStatus_QS_FAILED:
			printErr("Brevis job failed", status)
		default:
			time.Sleep(*interval)
		}
	}
}

func chooseProof(proofWithPI, proof string) string {
	if proofWithPI != "" {
		return proofWithPI
	}
	return proof
}

func derivePublicInputs(proofWithPI, proof string) string {
	if proofWithPI == "" {
		return ""
	}

	pw := strings.TrimPrefix(proofWithPI, "0x")
	if proof == "" {
		if pw == "" {
			return ""
		}
		return "0x" + pw
	}

	base := strings.TrimPrefix(proof, "0x")
	if len(pw) <= len(base) {
		return ""
	}

	return "0x" + pw[len(base):]
}

func ensureHex(value string) string {
	if value == "" {
		return ""
	}
	if strings.HasPrefix(value, "0x") || strings.HasPrefix(value, "0X") {
		return "0x" + strings.TrimPrefix(strings.TrimPrefix(value, "0x"), "0X")
	}
	return "0x" + value
}

func newGatewayClient(override string) (*sdk.GatewayClient, error) {
	if override == "" {
		return sdk.NewGatewayClient()
	}
	host := override
	if strings.HasPrefix(host, "https://") || strings.HasPrefix(host, "http://") {
		host = strings.TrimPrefix(strings.TrimPrefix(host, "https://"), "http://")
	}
	return sdk.NewGatewayClient(host)
}

func printResult(res resultJSON) {
	out, _ := json.Marshal(res)
	fmt.Println(string(out))
}

func printErr(msg string, status string) {
	res := resultJSON{
		Status: status,
		Error:  msg,
	}
	printResult(res)
	os.Exit(1)
}

