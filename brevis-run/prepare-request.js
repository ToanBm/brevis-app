import { execSync } from "node:child_process";
import { fileURLToPath } from "node:url";
import path from "node:path";
import { CONFIG } from "./config.js";

const __dirname = path.dirname(fileURLToPath(import.meta.url));
const REPO_ROOT = path.resolve(__dirname, "..");
const CIRCUIT_DIR = path.join(REPO_ROOT, "circuit");

export function runPrepareRequest(userAddress) {
  console.log("📡 Calling PrepareRequest() via Go CLI...");

  const args = [
    "run",
    "cmd/get-circuit-id/main.go",
    "--circuit",
    "./reputation",
    "--rpc",
    CONFIG.RPC_URL,
    "--user",
    userAddress,
    "--refundee",
    CONFIG.REFUNDEE,
    "--app",
    CONFIG.APP_CONTRACT,
    "--receipt-tx",
    CONFIG.RECEIPT_TX,
    "--log-pos",
    String(CONFIG.RECEIPT_LOG_POS),
    "--contract",
    CONFIG.RECEIPT_CONTRACT,
    "--out",
    "/tmp/brevis-runner"
  ];

  const output = execSync(`go ${args.join(" ")}`, {
    cwd: CIRCUIT_DIR,
    encoding: "utf8",
    stdio: "pipe"
  });
  console.log(output);

  const jsonMatch = output.match(/BREVIS_RUN_RESULT=({.+})/);
  if (!jsonMatch) {
    throw new Error("Could not parse BREVIS_RUN_RESULT from PrepareRequest output");
  }

  const parsed = JSON.parse(jsonMatch[1]);

  return {
    requestId: parsed.requestId,
    nonce: String(parsed.nonce),
    calldata: parsed.calldata,
    fee: parsed.fee
  };
}

