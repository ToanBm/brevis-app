const hre = require("hardhat");

/**
 * Test script để test ReputationScore với MockBrevisCoprocessor
 * Chạy: npx hardhat run scripts/test-mock.js --network hardhat
 */
async function main() {
  const [deployer, user1] = await hre.ethers.getSigners();

  console.log("🧪 Testing ReputationScore with MockBrevisCoprocessor\n");
  console.log("Deployer:", deployer.address);
  console.log("User1:", user1.address);
  console.log("");

  // 1. Deploy Mock Brevis Coprocessor
  console.log("1️⃣  Deploying MockBrevisCoprocessor...");
  const MockBrevis = await hre.ethers.getContractFactory("MockBrevisCoprocessor");
  const mockBrevis = await MockBrevis.deploy();
  await mockBrevis.waitForDeployment();
  const mockBrevisAddress = await mockBrevis.getAddress();
  console.log("✅ MockBrevisCoprocessor:", mockBrevisAddress);

  // 2. Set Circuit ID 1 as verified
  console.log("\n2️⃣  Setting Circuit ID 1 as verified...");
  await mockBrevis.setVerifiedProof(1, true);
  await mockBrevis.setActiveCircuit(1, true);
  console.log("✅ Circuit ID 1 is verified");

  // 3. Deploy ReputationScore
  console.log("\n3️⃣  Deploying ReputationScore...");
  const ReputationScore = await hre.ethers.getContractFactory("ReputationScore");
  const reputationScore = await ReputationScore.deploy(
    mockBrevisAddress,
    1 // Circuit ID = 1
  );
  await reputationScore.waitForDeployment();
  const reputationScoreAddress = await reputationScore.getAddress();
  console.log("✅ ReputationScore:", reputationScoreAddress);

  // 4. Test basic functions
  console.log("\n4️⃣  Testing basic functions...");
  
  // Check owner
  const owner = await reputationScore.owner();
  console.log("   Owner:", owner);
  expect(owner).to.equal(deployer.address);

  // Check brevis coprocessor
  const brevisAddr = await reputationScore.brevisCoprocessor();
  console.log("   Brevis Coprocessor:", brevisAddr);
  expect(brevisAddr).to.equal(mockBrevisAddress);

  // Check circuit ID
  const circuitId = await reputationScore.circuitId();
  console.log("   Circuit ID:", circuitId.toString());
  expect(circuitId.toString()).to.equal("1");

  // Check if user has reputation (should be false)
  const hasRep = await reputationScore.hasReputation(user1.address);
  console.log("   User1 has reputation:", hasRep);
  expect(hasRep).to.be.false;

  // 5. Test submit proof với mock data
  console.log("\n5️⃣  Testing submitReputationProof()...");
  
  // Mock proof data (empty bytes - MockBrevis sẽ accept)
  const mockProof = "0x";
  
  // Public inputs format: [userAddress (32 bytes padded), startBlock, endBlock]
  // Brevis expects 32-byte aligned public inputs
  // Pad address to 32 bytes (left-padded with zeros)
  const userAddressPadded = hre.ethers.zeroPadValue(user1.address, 32);
  const mockPublicInputs = userAddressPadded; // 32 bytes (64 hex chars + 0x)
  
  // Mock reputation data
  const mockReputationData = {
    reputationScore: 750,
    txActivityScore: 80,
    protocolDiversityScore: 75,
    volumeScore: 70,
    ageScore: 85,
    consistencyScore: 80,
    txCount: 500,
    activeDays: 25,
    protocolCount: 12,
    totalVolume: hre.ethers.parseEther("100"), // 100 ETH
    accountAgeDays: 365,
    computedAt: Math.floor(Date.now() / 1000),
    blockNumber: await hre.ethers.provider.getBlockNumber(),
  };

  console.log("   Submitting proof for user1...");
  console.log("   User1 address:", user1.address);
  console.log("   Public inputs (hex):", mockPublicInputs);
  console.log("   Public inputs length:", mockPublicInputs.length, "chars");
  
  const tx = await reputationScore.submitReputationProof(
    mockProof,
    mockPublicInputs,
    mockReputationData
  );
  await tx.wait();
  console.log("✅ Proof submitted successfully!");
  
  // Debug: Check what address was extracted (we can't directly call extractUserAddress, but we can check events)
  const receipt = await tx.wait();
  const events = receipt.logs;
  if (events && events.length > 0) {
    // Try to decode ReputationUpdated event
    const iface = reputationScore.interface;
    for (const log of events) {
      try {
        const parsed = iface.parseLog(log);
        if (parsed && parsed.name === "ReputationUpdated") {
          console.log("   Event - User address:", parsed.args.user);
        }
      } catch (e) {
        // Ignore parsing errors
      }
    }
  }

  // 6. Verify reputation was stored
  console.log("\n6️⃣  Verifying reputation data...");
  
  const hasRepAfter = await reputationScore.hasReputation(user1.address);
  console.log("   User1 has reputation:", hasRepAfter);
  expect(hasRepAfter).to.be.true;

  const reputation = await reputationScore.getReputation(user1.address);
  console.log("   Reputation Score:", reputation.reputationScore.toString());
  expect(reputation.reputationScore.toString()).to.equal("750");

  const score = await reputationScore.getReputationScore(user1.address);
  console.log("   Score:", score.toString());
  expect(score.toString()).to.equal("750");

  const tier = await reputationScore.getReputationTier(user1.address);
  console.log("   Tier:", tier);
  expect(tier).to.equal("Expert"); // 750 is in Expert range (600-800)

  // 7. Test update reputation
  console.log("\n7️⃣  Testing reputation update...");
  
  const newReputationData = {
    ...mockReputationData,
    reputationScore: 850, // Updated score
    txCount: 600,
  };

  const tx2 = await reputationScore.submitReputationProof(
    mockProof,
    mockPublicInputs,
    newReputationData
  );
  await tx2.wait();
  console.log("✅ Reputation updated!");

  const updatedScore = await reputationScore.getReputationScore(user1.address);
  console.log("   Updated Score:", updatedScore.toString());
  expect(updatedScore.toString()).to.equal("850");
  
  const updatedTier = await reputationScore.getReputationTier(user1.address);
  console.log("   Updated Tier:", updatedTier);
  expect(updatedTier).to.equal("Elite"); // 850 is Elite (> 800)

  // Check history
  const history = await reputationScore.getReputationHistory(user1.address);
  console.log("   History count:", history.length);
  expect(history.length).to.be.greaterThan(0);

  console.log("\n✨ All tests passed!");
  console.log("\n📋 Summary:");
  console.log("   MockBrevisCoprocessor:", mockBrevisAddress);
  console.log("   ReputationScore:", reputationScoreAddress);
  console.log("   Circuit ID: 1");
  console.log("   User1 final score: 850");
}

// Helper function để check expectations
function expect(actual) {
  return {
    to: {
      equal: (expected) => {
        if (actual !== expected) {
          throw new Error(`Expected ${expected}, got ${actual}`);
        }
      },
      be: {
        true: () => {
          if (actual !== true) {
            throw new Error(`Expected true, got ${actual}`);
          }
        },
        false: () => {
          if (actual !== false) {
            throw new Error(`Expected false, got ${actual}`);
          }
        },
        greaterThan: (value) => {
          if (actual <= value) {
            throw new Error(`Expected > ${value}, got ${actual}`);
          }
        },
      },
    },
  };
}

main()
  .then(() => process.exit(0))
  .catch((error) => {
    console.error("❌ Test failed:", error);
    process.exit(1);
  });

