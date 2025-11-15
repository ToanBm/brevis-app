import fetch from "node-fetch";
import { CONFIG } from "./config.js";

const POLL_INTERVAL_MS = 4000;

export async function pollBrevisStatus(proofId, nonce) {
  console.log(`⏳ Polling Brevis status for proofId ${proofId} ...`);
  while (true) {
    const res = await fetch(`${CONFIG.BREVIS_API}/query/status`, {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({ proof_id: proofId, nonce })
    });

    if (!res.ok) {
      const text = await res.text();
      throw new Error(`Brevis status error (${res.status}): ${text}`);
    }

    const data = await res.json();
    const status = data.status || data.data?.status;
    console.log("   Status:", status);

    if (status === "PROOF_READY") {
      console.log("🎉 Proof ready!");
      return data;
    }
    if (status === "FAILED" || status === "ERROR") {
      throw new Error(`Brevis job failed: ${JSON.stringify(data)}`);
    }

    await new Promise((resolve) => setTimeout(resolve, POLL_INTERVAL_MS));
  }
}

