const hre = require("hardhat");

async function main() {
  const contractAddress = process.env.REPUTATION_SCORE_ADDRESS;
  const brevisCoprocessor = process.env.BREVIS_COPROCESSOR_ADDRESS;
  const circuitId = process.env.CIRCUIT_ID || "1";

  if (!contractAddress) {
    console.error("Please set REPUTATION_SCORE_ADDRESS in .env");
    process.exit(1);
  }

  console.log("Verifying contract at:", contractAddress);
  console.log("Constructor args:", {
    brevisCoprocessor,
    circuitId,
  });

  await hre.run("verify:verify", {
    address: contractAddress,
    constructorArguments: [brevisCoprocessor, circuitId],
  });
}

main()
  .then(() => process.exit(0))
  .catch((error) => {
    console.error(error);
    process.exit(1);
  });

