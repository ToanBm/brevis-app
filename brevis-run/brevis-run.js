import { CONFIG } from "./config.js";
import { runPrepareRequest } from "./prepare-request.js";
import { sendBrevisRequest } from "./send-request.js";
import { pollBrevisResult } from "./poll-status.js";
import { submitProof } from "./submit-proof.js";

async function main() {
  const user = process.argv[2];
  if (!user) {
    console.error("❌ Usage: node brevis-run.js <USER_ADDRESS>");
    process.exit(1);
  }

  if (user.length !== 42 || !user.startsWith("0x")) {
    console.error("❌ USER_ADDRESS must be a 0x-prefixed address");
    process.exit(1);
  }

  console.log("🔍 Target user:", user);

  // Step 1: Prepare request via Go CLI (only once per run)
  const prepared = runPrepareRequest(user);
  const requestId = prepared.requestId;
  const nonce = prepared.nonce;
  const calldata = prepared.calldata;
  console.log("🆔 Request ID:", requestId);
  console.log("🔢 Nonce:", nonce);
  console.log("🧾 Calldata length:", calldata.length / 2 - 1, "bytes");

  // Step 2: Send Brevis request on-chain so gateway marks as paid
  console.log("⚙️  Using nonce", nonce, "for sendRequest");
  await sendBrevisRequest(calldata);

  // Step 3: Poll via Go helper + parse results
  const { proof, publicInputs, outputs } = pollBrevisResult(requestId, nonce);
  console.log("📦 Proof/public inputs/output retrieved.");

  // Step 4: Submit to on-chain contract
  await submitProof({ user, proof, publicInputs, outputs });

  console.log(`✨ Pipeline completed for ${user}`);
}

main().catch((err) => {
  console.error("❌ Pipeline failed:", err);
  process.exit(1);
});


