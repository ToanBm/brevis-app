const hre = require("hardhat");

async function main() {
  const [deployer] = await hre.ethers.getSigners();

  console.log("Deploying contracts with the account:", deployer.address);
  console.log("Account balance:", (await hre.ethers.provider.getBalance(deployer.address)).toString());

  // Deploy parameters
  const brevisCoprocessorAddress = process.env.BREVIS_COPROCESSOR_ADDRESS || "0x0000000000000000000000000000000000000000";
  // Circuit ID: Số định danh từ Brevis network sau khi register circuit
  // Để test: có thể dùng số bất kỳ (ví dụ: 1) nếu dùng MockBrevisCoprocessor
  const circuitId = process.env.CIRCUIT_ID || "1";

  console.log("\nDeploying ReputationScore...");
  console.log("Brevis Coprocessor:", brevisCoprocessorAddress);
  console.log("Circuit ID:", circuitId);

  const ReputationScore = await hre.ethers.getContractFactory("ReputationScore");
  const reputationScore = await ReputationScore.deploy(
    brevisCoprocessorAddress,
    circuitId
  );

  await reputationScore.waitForDeployment();
  const reputationScoreAddress = await reputationScore.getAddress();

  console.log("\nReputationScore deployed to:", reputationScoreAddress);
  console.log("\nDeployment completed!");
  
  // Save deployment info
  const deploymentInfo = {
    network: hre.network.name,
    contractAddress: reputationScoreAddress,
    brevisCoprocessor: brevisCoprocessorAddress,
    circuitId: circuitId,
    deployer: deployer.address,
    timestamp: new Date().toISOString(),
  };

  console.log("\nDeployment Info:");
  console.log(JSON.stringify(deploymentInfo, null, 2));
}

main()
  .then(() => process.exit(0))
  .catch((error) => {
    console.error(error);
    process.exit(1);
  });

