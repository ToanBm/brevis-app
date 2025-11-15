import fs from "node:fs";
import path from "node:path";
import { fileURLToPath } from "node:url";
import { ethers } from "ethers";
import { CONFIG } from "./config.js";

const __dirname = path.dirname(fileURLToPath(import.meta.url));
const REPO_ROOT = path.resolve(__dirname, "..");
const ABI_PATH = path.join(
  REPO_ROOT,
  "contracts",
  "artifacts",
  "ReputationScore.sol",
  "ReputationScore.json"
);

let cachedAbi;
function getAbi() {
  if (!cachedAbi) {
    const artifact = JSON.parse(fs.readFileSync(ABI_PATH, "utf8"));
    cachedAbi = artifact.abi;
  }
  return cachedAbi;
}

export async function submitProof({ user, proof, publicInputs, outputs }) {
  ensureConfig();

  const provider = new ethers.JsonRpcProvider(CONFIG.RPC_URL, CONFIG.CHAIN_ID);
  const wallet = new ethers.Wallet(CONFIG.PRIVATE_KEY, provider);
  const contract = new ethers.Contract(CONFIG.APP_CONTRACT, getAbi(), wallet);

  const formattedOutputs = buildReputationData(outputs);

  console.log("🚀 Submitting proof to ReputationScore...");
  const tx = await contract.submitReputationProof(proof, publicInputs, formattedOutputs);
  console.log("📡 Waiting for tx", tx.hash);
  const receipt = await tx.wait();
  console.log("✅ Proof submitted in block", receipt.blockNumber);

  const reputation = await contract.getReputation(user);
  const tier = await contract.getReputationTier(user);

  console.log("📊 Latest reputation:");
  console.log("   Score:", reputation.reputationScore.toString());
  console.log("   Tier :", tier);
}

function ensureConfig() {
  const missing = [];
  if (!CONFIG.RPC_URL || CONFIG.RPC_URL.includes("YOUR_KEY")) missing.push("RPC_URL");
  if (!CONFIG.PRIVATE_KEY || CONFIG.PRIVATE_KEY.includes("YOUR")) missing.push("PRIVATE_KEY");
  if (!CONFIG.APP_CONTRACT || CONFIG.APP_CONTRACT === "0x0000000000000000000000000000000000000000") {
    missing.push("APP_CONTRACT");
  }
  if (missing.length) {
    throw new Error(`CONFIG missing values: ${missing.join(", ")}`);
  }
}

function buildReputationData(raw) {
  const toBig = (input, field) => {
    if (input === undefined || input === null) {
      throw new Error(`Missing field ${field} in circuit output`);
    }
    if (typeof input === "string" && input.startsWith("0x")) {
      return BigInt(input);
    }
    return BigInt(input);
  };

  return {
    reputationScore: toBig(raw.reputationScore, "reputationScore"),
    txActivityScore: toBig(raw.txActivityScore, "txActivityScore"),
    protocolDiversityScore: toBig(raw.protocolDiversityScore, "protocolDiversityScore"),
    volumeScore: toBig(raw.volumeScore, "volumeScore"),
    ageScore: toBig(raw.ageScore, "ageScore"),
    consistencyScore: toBig(raw.consistencyScore, "consistencyScore"),
    txCount: toBig(raw.txCount, "txCount"),
    activeDays: toBig(raw.activeDays, "activeDays"),
    protocolCount: toBig(raw.protocolCount, "protocolCount"),
    totalVolume: toBig(raw.totalVolume, "totalVolume"),
    accountAgeDays: toBig(raw.accountAgeDays, "accountAgeDays"),
    computedAt: toBig(raw.computedAt, "computedAt"),
    blockNumber: toBig(raw.blockNumber, "blockNumber")
  };
}


