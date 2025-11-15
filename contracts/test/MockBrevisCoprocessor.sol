// SPDX-License-Identifier: MIT
pragma solidity ^0.8.19;

import "../interfaces/IBreviscoprocessor.sol";

/**
 * @title MockBrevisCoprocessor
 * @dev Mock contract for testing purposes
 */
contract MockBrevisCoprocessor is IBreviscoprocessor {
    mapping(uint256 => bool) public verifiedProofs;
    mapping(uint256 => bool) public activeCircuits;
    
    function setVerifiedProof(uint256 circuitId, bool verified) external {
        verifiedProofs[circuitId] = verified;
    }
    
    function setActiveCircuit(uint256 circuitId, bool active) external {
        activeCircuits[circuitId] = active;
    }
    
    function verifyProof(
        uint256 circuitId,
        bytes calldata /* proof */,
        bytes calldata /* publicInputs */
    ) external view override returns (bool) {
        return verifiedProofs[circuitId];
    }
    
    function getCircuitInfo(uint256 circuitId)
        external
        view
        override
        returns (
            address verifier,
            bytes32 vkHash,
            bool active
        )
    {
        return (
            address(this),
            bytes32(0),
            activeCircuits[circuitId]
        );
    }
}

