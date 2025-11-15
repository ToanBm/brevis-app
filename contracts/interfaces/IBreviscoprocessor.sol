// SPDX-License-Identifier: MIT
pragma solidity ^0.8.19;

interface IBreviscoprocessor {
    /**
     * @dev Verify ZK proof từ Brevis circuit
     * @param circuitId ID của circuit
     * @param proof ZK proof bytes
     * @param publicInputs Public inputs cho verification
     * @return verified True nếu proof valid
     */
    function verifyProof(
        uint256 circuitId,
        bytes calldata proof,
        bytes calldata publicInputs
    ) external view returns (bool);

    /**
     * @dev Get circuit info
     */
    function getCircuitInfo(uint256 circuitId)
        external
        view
        returns (
            address verifier,
            bytes32 vkHash,
            bool active
        );
}

