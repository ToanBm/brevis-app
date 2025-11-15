import fetch from "node-fetch";
import { CONFIG } from "./config.js";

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

export async function downloadBrevisResult(proofId, nonce) {
  console.log("📥 Downloading Brevis proof / outputs...");

  const res = await fetch(`${CONFIG.BREVIS_API}/query/result`, {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify({ proof_id: proofId, nonce })
  });

  if (!res.ok) {
    const text = await res.text();
    throw new Error(`Brevis result error (${res.status}): ${text}`);
  }

  const data = await res.json();
  const payload = data?.data ?? data;

  const proof =
    payload?.proof_with_public_inputs ??
    payload?.proof ??
    payload?.proofData?.proof ??
    payload?.proof_data?.proof;
  const publicInputs =
    payload?.public_inputs ??
    payload?.publicInputs ??
    payload?.proof_data?.public_inputs ??
    payload?.proofData?.publicInputs;
  const outputs =
    payload?.outputs ??
    payload?.circuit_output ??
    payload?.circuitOutput ??
    payload?.data;

  if (!proof) {
    throw new Error(`Brevis result missing proof field: ${JSON.stringify(payload)}`);
  }
  if (!publicInputs) {
    throw new Error(`Brevis result missing public inputs field: ${JSON.stringify(payload)}`);
  }
  if (!outputs) {
    throw new Error(`Brevis result missing outputs field: ${JSON.stringify(payload)}`);
  }

  const outputsParsed = parseOutputs(outputs);
  const publicInputsBytes = normalizePublicInputs(publicInputs);
  const proofBytes = normalizeHex(proof, "proof");

  return {
    proof: proofBytes,
    publicInputs: publicInputsBytes,
    outputs: outputsParsed
  };
}

function parseOutputs(raw) {
  let parsed = raw;
  if (typeof raw === "string") {
    try {
      parsed = JSON.parse(raw);
    } catch (err) {
      throw new Error(
        `Circuit output is a string but not valid JSON. Received: ${raw.slice(0, 120)}...`
      );
    }
  }

  if (typeof parsed !== "object" || parsed === null) {
    throw new Error(`Circuit output must be an object. Received: ${JSON.stringify(parsed)}`);
  }

  const normalized = {};
  for (const field of REQUIRED_FIELDS) {
    const camel = field;
    const snake = field
      .replace(/[A-Z]/g, (m) => `_${m.toLowerCase()}`)
      .replace(/^_/, "");
    const value = parsed[camel] ?? parsed[snake];
    if (value === undefined || value === null) {
      throw new Error(`Circuit output missing field "${field}"`);
    }
    normalized[field] = value;
  }

  return normalized;
}

function normalizePublicInputs(value) {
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
  if (typeof value !== "string") {
    throw new Error(`Expected ${label} to be string, received ${typeof value}`);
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
  return value.startsWith("0x") ? value : `0x${value}`;
}

function strip0x(value) {
  return value.startsWith("0x") ? value.slice(2) : value;
}


