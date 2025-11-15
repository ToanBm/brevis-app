const hre = require("hardhat");

async function main() {
  console.log("🔍 Checking setup...\n");

  // Check environment variables
  console.log("📋 Environment Variables:");
  console.log("  SEPOLIA_RPC_URL:", process.env.SEPOLIA_RPC_URL ? "✅ Set" : "❌ Not set");
  console.log("  PRIVATE_KEY:", process.env.PRIVATE_KEY ? "✅ Set" : "❌ Not set");
  console.log("  BREVIS_COPROCESSOR_ADDRESS:", process.env.BREVIS_COPROCESSOR_ADDRESS || "Not set");
  console.log("  CIRCUIT_ID:", process.env.CIRCUIT_ID || "Not set");
  console.log("");

  // Check network
  const network = await hre.ethers.provider.getNetwork();
  console.log("🌐 Network:", network.name, "(Chain ID:", network.chainId.toString() + ")");
  console.log("");

  // Try to compile
  console.log("🔨 Compiling contracts...");
  try {
    await hre.run("compile");
    console.log("✅ Compilation successful!\n");
  } catch (error) {
    console.log("❌ Compilation failed:", error.message);
    process.exit(1);
  }

  // Check if contracts are compiled
  const fs = require("fs");
  const artifactsPath = "./artifacts/contracts/ReputationScore.sol/ReputationScore.json";
  if (fs.existsSync(artifactsPath)) {
    console.log("✅ Contract artifacts found");
  } else {
    console.log("❌ Contract artifacts not found");
  }

  console.log("\n✨ Setup check completed!");
}

main()
  .then(() => process.exit(0))
  .catch((error) => {
    console.error(error);
    process.exit(1);
  });

