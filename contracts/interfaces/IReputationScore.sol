// SPDX-License-Identifier: MIT
pragma solidity ^0.8.19;

import "../ReputationScore.sol";

interface IReputationScore {
    function getReputation(address user)
        external
        view
        returns (ReputationData memory);
    
    function getReputationScore(address user)
        external
        view
        returns (uint256);
    
    function getReputationTier(address user)
        external
        view
        returns (string memory);
    
    function hasReputation(address user)
        external
        view
        returns (bool);
    
    function getReputationHistory(address user)
        external
        view
        returns (ReputationData[] memory);
}

