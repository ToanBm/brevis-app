const hre = require("hardhat");

/**
 * Deploy với Mock Brevis Coprocessor để test ngay
 * Không cần Brevis network thật
 */
async function main() {
  const [deployer] = await hre.ethers.getSigners();

  console.log("Deploying with Mock Brevis Coprocessor for testing...");
  console.log("Deployer:", deployer.address);
  console.log("Account balance:", (await hre.ethers.provider.getBalance(deployer.address)).toString());

  // Deploy Mock Brevis Coprocessor trước
  console.log("\n1. Deploying MockBrevisCoprocessor...");
  const MockBrevis = await hre.ethers.getContractFactory("MockBrevisCoprocessor");
  const mockBrevis = await MockBrevis.deploy();
  await mockBrevis.waitForDeployment();
  const mockBrevisAddress = await mockBrevis.getAddress();
  console.log("✅ MockBrevisCoprocessor deployed to:", mockBrevisAddress);

  // Set Circuit ID 1 as verified (để test)
  console.log("\n2. Setting Circuit ID 1 as verified...");
  await mockBrevis.setVerifiedProof(1, true);
  await mockBrevis.setActiveCircuit(1, true);
  console.log("✅ Circuit ID 1 is now verified");

  // Deploy ReputationScore với Mock Brevis
  console.log("\n3. Deploying ReputationScore...");
  const ReputationScore = await hre.ethers.getContractFactory("ReputationScore");
  const reputationScore = await ReputationScore.deploy(
    mockBrevisAddress,
    1 // Circuit ID = 1
  );
  await reputationScore.waitForDeployment();
  const reputationScoreAddress = await reputationScore.getAddress();
  console.log("✅ ReputationScore deployed to:", reputationScoreAddress);

  // Deployment info
  const deploymentInfo = {
    network: hre.network.name,
    mockBrevisCoprocessor: mockBrevisAddress,
    reputationScore: reputationScoreAddress,
    circuitId: 1,
    deployer: deployer.address,
    timestamp: new Date().toISOString(),
    note: "This is a test deployment with Mock Brevis Coprocessor",
  };

  console.log("\n📋 Deployment Info:");
  console.log(JSON.stringify(deploymentInfo, null, 2));

  console.log("\n✨ Deployment completed!");
  console.log("\n💡 Note: This uses Mock Brevis Coprocessor for testing.");
  console.log("   For production, deploy with real Brevis Coprocessor address and Circuit ID.");
}

main()
  .then(() => process.exit(0))
  .catch((error) => {
    console.error(error);
    process.exit(1);
  });

