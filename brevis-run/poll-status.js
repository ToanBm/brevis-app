import { execSync } from "node:child_process";
import { fileURLToPath } from "node:url";
import path from "node:path";
import { CONFIG } from "./config.js";

const __dirname = path.dirname(fileURLToPath(import.meta.url));
const CIRCUIT_DIR = path.join(__dirname, "..", "circuit");
const DEFAULT_GATEWAY = "appsdkv3.brevis.network:443";

const REQUIRED_FIELDS = [
  "reputationScore",
  "txActivityScore",
  "protocolDiversityScore",
  "volumeScore",
  "ageScore",
  "consistencyScore",
  "txCount",
  "activeDays",
  "protocolCount",
  "totalVolume",
  "accountAgeDays",
  "computedAt",
  "blockNumber"
];

const hexRegex = /^0x[0-9a-fA-F]+$/;

export function pollBrevisResult(proofId, nonce) {
  if (!proofId || !nonce) {
    throw new Error("pollBrevisResult requires proofId and nonce");
  }

  console.log("⏳ Polling Brevis via Go helper...");
  const args = [
    "run",
    "cmd/poll-status/main.go",
    "--proof-id",
    proofId,
    "--nonce",
    String(nonce),
    "--target-chain",
    String(CONFIG.CHAIN_ID || 11155111)
  ];

  const gateway = CONFIG.BREVIS_GRPC || DEFAULT_GATEWAY;
  if (gateway) {
  if (gateway && gateway !== DEFAULT_GATEWAY) {
    args.push("--rpc", gateway);
  }
  }

  const result = execSync(`go ${args.join(" ")}`, {
    cwd: CIRCUIT_DIR,
    encoding: "utf8",
    stdio: "pipe"
  });

  const lines = result.trim().split("\n").filter(Boolean);
  const lastLine = lines[lines.length - 1] || "{}";

  let json;
  try {
    json = JSON.parse(lastLine);
  } catch (err) {
    throw new Error(`poll-status returned invalid JSON: ${err.message}. Output: ${lastLine}`);
  }

  if (json.error) {
    throw new Error(`Brevis poll error: ${json.error}`);
  }

  const proofHex = normalizeHex(json.proofWithPublicInputs || json.proof, "proof");
  const publicInputs = normalizePublicInputs(json.publicInputs);
  const outputs = parseOutputs(json.circuitOutput);

  console.log(`🎉 Brevis proof ready (status: ${json.status || "unknown"})`);

  return {
    proof: proofHex,
    publicInputs,
    outputs
  };
}

function parseOutputs(raw) {
  if (!raw) {
    throw new Error("Circuit output missing in poll-status response");
  }

  let parsed = raw;
  if (typeof raw === "string") {
    try {
      parsed = JSON.parse(raw);
    } catch (err) {
      throw new Error(`Circuit output JSON parse error: ${err.message}`);
    }
  }

  if (typeof parsed !== "object" || parsed === null) {
    throw new Error("Circuit output must be an object");
  }

  const normalized = {};
  for (const field of REQUIRED_FIELDS) {
    const camel = field;
    const snake = field.replace(/[A-Z]/g, (m) => `_${m.toLowerCase()}`).replace(/^_/, "");
    const value = parsed[camel] ?? parsed[snake];
    if (value === undefined || value === null) {
      throw new Error(`Circuit output missing field "${field}"`);
    }
    normalized[field] = value;
  }

  return normalized;
}

function normalizePublicInputs(value) {
  if (!value || (Array.isArray(value) && value.length === 0)) {
    throw new Error("Public inputs not found in poll-status response");
  }

  if (typeof value === "string") {
    return ensureHex(value);
  }

  if (Array.isArray(value)) {
    const concatenated = value
      .map((entry) => strip0x(entry).padStart(64, "0"))
      .join("");
    return `0x${concatenated}`;
  }

  throw new Error(`Unsupported public inputs format: ${JSON.stringify(value)}`);
}

function normalizeHex(value, label) {
  if (!value || typeof value !== "string") {
    throw new Error(`Expected ${label} to be hex string`);
  }
  if (hexRegex.test(value)) {
    return value;
  }
  if (hexRegex.test(`0x${value}`)) {
    return `0x${value}`;
  }
  throw new Error(`Value for ${label} is not hex: ${value}`);
}

function ensureHex(value) {
  if (typeof value !== "string") {
    throw new Error("Expected hex string");
  }
  return value.startsWith("0x") ? value : `0x${value}`;
}

function strip0x(value) {
  return typeof value === "string" && value.startsWith("0x") ? value.slice(2) : value;
}

