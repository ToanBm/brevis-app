// SPDX-License-Identifier: MIT
pragma solidity ^0.8.19;

import "./interfaces/IBreviscoprocessor.sol";

// Struct chứa reputation score và breakdown
struct ReputationData {
    uint256 reputationScore;        // Final score (0-1000)
    uint256 txActivityScore;         // Transaction activity (0-100)
    uint256 protocolDiversityScore;  // Protocol diversity (0-100)
    uint256 volumeScore;             // Volume score (0-100)
    uint256 ageScore;                // Account age (0-100)
    uint256 consistencyScore;        // Consistency (0-100)
    
    // Raw metrics để reference
    uint256 txCount;
    uint256 activeDays;
    uint256 protocolCount;
    uint256 totalVolume;             // Wei
    uint256 accountAgeDays;
    
    // Metadata
    uint256 computedAt;              // Timestamp
    uint256 blockNumber;             // Block khi compute
}

// Struct cho user reputation record
struct UserReputation {
    ReputationData data;
    bool exists;
    uint256 lastUpdated;
}

/**
 * @title ReputationScore
 * @dev Smart contract để verify và lưu reputation scores từ Brevis ZK proofs
 */
contract ReputationScore {
    // Brevis coprocessor contract address
    IBreviscoprocessor public immutable brevisCoprocessor;
    
    // Circuit ID của reputation circuit
    uint256 public immutable circuitId;
    
    // Mapping: user address => reputation data
    mapping(address => UserReputation) public reputations;
    
    // Mapping: user address => historical scores
    mapping(address => ReputationData[]) public reputationHistory;
    
    // Owner/admin address
    address public owner;
    
    // Events
    event ReputationUpdated(
        address indexed user,
        uint256 reputationScore,
        uint256 timestamp
    );
    
    event ReputationComputed(
        address indexed user,
        ReputationData data
    );
    
    // Modifiers
    modifier onlyOwner() {
        require(msg.sender == owner, "Not owner");
        _;
    }
    
    // Constructor
    constructor(
        address _brevisCoprocessor,
        uint256 _circuitId
    ) {
        require(_brevisCoprocessor != address(0), "Invalid coprocessor address");
        brevisCoprocessor = IBreviscoprocessor(_brevisCoprocessor);
        circuitId = _circuitId;
        owner = msg.sender;
    }
    
    /**
     * @dev Submit proof và verify reputation score
     * @param proof ZK proof từ Brevis
     * @param publicInputs Public inputs cho proof verification
     * @param outputData Output data từ circuit
     */
    function submitReputationProof(
        bytes calldata proof,
        bytes calldata publicInputs,
        ReputationData calldata outputData
    ) external {
        // Verify proof với Brevis coprocessor
        bool verified = brevisCoprocessor.verifyProof(
            circuitId,
            proof,
            publicInputs
        );
        
        require(verified, "Proof verification failed");
        
        // Extract user address từ public inputs
        address user = extractUserAddress(publicInputs);
        
        // Validate output data
        require(
            outputData.reputationScore <= 1000,
            "Invalid reputation score"
        );
        require(
            outputData.computedAt > 0,
            "Invalid timestamp"
        );
        
        // Update reputation
        _updateReputation(user, outputData);
    }
    
    /**
     * @dev Internal function để update reputation
     */
    function _updateReputation(
        address user,
        ReputationData calldata data
    ) internal {
        // Lưu vào history
        reputationHistory[user].push(data);
        
        // Update current reputation
        reputations[user] = UserReputation({
            data: data,
            exists: true,
            lastUpdated: block.timestamp
        });
        
        // Emit events
        emit ReputationUpdated(
            user,
            data.reputationScore,
            block.timestamp
        );
        
        emit ReputationComputed(user, data);
    }
    
    /**
     * @dev Get current reputation score của user
     */
    function getReputation(address user)
        external
        view
        returns (ReputationData memory)
    {
        require(
            reputations[user].exists,
            "Reputation not computed"
        );
        return reputations[user].data;
    }
    
    /**
     * @dev Get reputation score value (0-1000)
     */
    function getReputationScore(address user)
        external
        view
        returns (uint256)
    {
        require(
            reputations[user].exists,
            "Reputation not computed"
        );
        return reputations[user].data.reputationScore;
    }
    
    /**
     * @dev Get reputation history
     */
    function getReputationHistory(address user)
        external
        view
        returns (ReputationData[] memory)
    {
        return reputationHistory[user];
    }
    
    /**
     * @dev Check if user has reputation computed
     */
    function hasReputation(address user)
        external
        view
        returns (bool)
    {
        return reputations[user].exists;
    }
    
    /**
     * @dev Get reputation tier (Beginner, Intermediate, etc.)
     */
    function getReputationTier(address user)
        external
        view
        returns (string memory)
    {
        require(
            reputations[user].exists,
            "Reputation not computed"
        );
        
        uint256 score = reputations[user].data.reputationScore;
        
        if (score <= 200) return "Beginner";
        if (score <= 400) return "Intermediate";
        if (score <= 600) return "Advanced";
        if (score <= 800) return "Expert";
        return "Elite";
    }
    
    /**
     * @dev Extract user address từ public inputs
     * Public inputs format: [userAddress (32 bytes padded), startBlock, endBlock]
     * Address is stored in the rightmost 20 bytes of the first 32-byte word
     */
    function extractUserAddress(bytes calldata publicInputs)
        internal
        pure
        returns (address)
    {
        require(publicInputs.length >= 32, "Invalid public inputs");
        
        // Extract address from first 32 bytes
        // Convert calldata to memory for easier access
        bytes memory publicInputsMem = publicInputs;
        
        address user;
        assembly {
            // publicInputsMem is a memory pointer
            // Memory layout: [length (32 bytes), data...]
            // Read first 32 bytes of data (address is in rightmost 20 bytes)
            let data := mload(add(publicInputsMem, 32))
            // Address is stored in the rightmost 20 bytes (160 bits)
            // Mask to get only the rightmost 20 bytes
            // 0xffffffffffffffffffffffffffffffffffffffff = mask for 20 bytes
            user := and(data, 0xffffffffffffffffffffffffffffffffffffffff)
        }
        
        return user;
    }
    
    /**
     * @dev Owner functions
     */
    function transferOwnership(address newOwner) external onlyOwner {
        require(newOwner != address(0), "Invalid address");
        owner = newOwner;
    }
}

