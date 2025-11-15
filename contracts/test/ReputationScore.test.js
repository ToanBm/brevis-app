const { expect } = require("chai");
const { ethers } = require("hardhat");

describe("ReputationScore", function () {
  let reputationScore;
  let brevisCoprocessor;
  let owner;
  let user1;

  beforeEach(async function () {
    [owner, user1] = await ethers.getSigners();

    // Deploy mock Brevis coprocessor
    const MockBrevis = await ethers.getContractFactory("MockBrevisCoprocessor");
    brevisCoprocessor = await MockBrevis.deploy();
    await brevisCoprocessor.waitForDeployment();

    // Deploy ReputationScore
    const ReputationScore = await ethers.getContractFactory("ReputationScore");
    reputationScore = await ReputationScore.deploy(
      await brevisCoprocessor.getAddress(),
      1 // circuitId
    );
    await reputationScore.waitForDeployment();
  });

  describe("Deployment", function () {
    it("Should set the right owner", async function () {
      expect(await reputationScore.owner()).to.equal(owner.address);
    });

    it("Should set brevis coprocessor address", async function () {
      expect(await reputationScore.brevisCoprocessor()).to.equal(
        await brevisCoprocessor.getAddress()
      );
    });
  });

  describe("Reputation Management", function () {
    it("Should check if user has reputation", async function () {
      expect(await reputationScore.hasReputation(user1.address)).to.be.false;
    });

    it("Should get reputation tier", async function () {
      // This will fail until reputation is set
      await expect(
        reputationScore.getReputationTier(user1.address)
      ).to.be.revertedWith("Reputation not computed");
    });
  });

  // Note: Full tests require mock Brevis coprocessor implementation
  // and proper proof generation
});

