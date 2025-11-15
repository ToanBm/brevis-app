import { ethers } from "ethers";
import { CONFIG } from "./config.js";

function ensureHexCalldata(calldata) {
  if (typeof calldata !== "string" || !calldata.startsWith("0x")) {
    throw new Error("Calldata must be a 0x-prefixed hex string");
  }
  return calldata;
}

function ensureConfig() {
  const missing = [];
  if (!CONFIG.RPC_URL) missing.push("RPC_URL");
  if (!CONFIG.PRIVATE_KEY) missing.push("PRIVATE_KEY");
  if (!CONFIG.BREVIS_COPROCESSOR) missing.push("BREVIS_COPROCESSOR");
  if (missing.length) {
    throw new Error(`CONFIG missing values: ${missing.join(", ")}`);
  }
}

export async function sendBrevisRequest(calldata) {
  ensureConfig();
  const data = ensureHexCalldata(calldata);

  const provider = new ethers.JsonRpcProvider(CONFIG.RPC_URL, CONFIG.CHAIN_ID);
  const wallet = new ethers.Wallet(CONFIG.PRIVATE_KEY, provider);

  const txRequest = {
    to: CONFIG.BREVIS_COPROCESSOR,
    data,
  };

  if (CONFIG.REQUEST_GAS_LIMIT) {
    txRequest.gasLimit = BigInt(CONFIG.REQUEST_GAS_LIMIT);
  }
  if (CONFIG.REQUEST_FEE_WEI) {
    txRequest.value = BigInt(CONFIG.REQUEST_FEE_WEI);
  }

  console.log("💸 Sending Brevis sendRequest transaction...");
  const tx = await wallet.sendTransaction(txRequest);
  console.log("📡 Waiting for tx", tx.hash);
  const receipt = await tx.wait();
  console.log("✅ Brevis request sent in block", receipt.blockNumber);
  return receipt;
}

