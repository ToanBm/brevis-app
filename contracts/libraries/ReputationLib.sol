// SPDX-License-Identifier: MIT
pragma solidity ^0.8.19;

import "../ReputationScore.sol";

library ReputationLib {
    /**
     * @dev Calculate reputation tier từ score
     */
    function getTier(uint256 score)
        internal
        pure
        returns (string memory)
    {
        if (score <= 200) return "Beginner";
        if (score <= 400) return "Intermediate";
        if (score <= 600) return "Advanced";
        if (score <= 800) return "Expert";
        return "Elite";
    }
    
    /**
     * @dev Validate reputation data
     */
    function validateReputationData(ReputationData memory data)
        internal
        pure
        returns (bool)
    {
        // Check score range
        if (data.reputationScore > 1000) return false;
        
        // Check component scores
        if (data.txActivityScore > 100) return false;
        if (data.protocolDiversityScore > 100) return false;
        if (data.volumeScore > 100) return false;
        if (data.ageScore > 100) return false;
        if (data.consistencyScore > 100) return false;
        
        // Check timestamp
        if (data.computedAt == 0) return false;
        
        return true;
    }
}

