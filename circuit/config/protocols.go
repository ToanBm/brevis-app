package config

import (
	"github.com/ethereum/go-ethereum/common"
)

// ProtocolType định nghĩa loại protocol
type ProtocolType string

const (
	ProtocolTypeDEX       ProtocolType = "DEX"
	ProtocolTypeLending   ProtocolType = "Lending"
	ProtocolTypeStaking   ProtocolType = "Staking"
	ProtocolTypeNFTMarket ProtocolType = "NFTMarket"
	ProtocolTypeBridge    ProtocolType = "Bridge"
	ProtocolTypeYieldFarm ProtocolType = "YieldFarm"
)

// ProtocolInfo chứa thông tin về một protocol
type ProtocolInfo struct {
	Name       string
	Type       ProtocolType
	Addresses  []common.Address // Có thể có nhiều addresses (V2, V3, etc.)
	ChainID    uint64
	LaunchDate uint64 // Timestamp
	IsVerified bool
}

// Ethereum Mainnet Protocols
var EthereumProtocols = map[common.Address]*ProtocolInfo{
	// DEX Protocols
	common.HexToAddress("0x7a250d5630B4cF539739dF2C5dAcb4c659F2488D"): {
		Name:       "Uniswap V2 Router",
		Type:       ProtocolTypeDEX,
		Addresses:  []common.Address{common.HexToAddress("0x7a250d5630B4cF539739dF2C5dAcb4c659F2488D")},
		ChainID:    1,
		LaunchDate: 1609459200, // 2021-01-01
		IsVerified: true,
	},
	common.HexToAddress("0xE592427A0AEce92De3Edee1F18E0157C05861564"): {
		Name:       "Uniswap V3 Router",
		Type:       ProtocolTypeDEX,
		Addresses:  []common.Address{common.HexToAddress("0xE592427A0AEce92De3Edee1F18E0157C05861564")},
		ChainID:    1,
		LaunchDate: 1619827200, // 2021-05-01
		IsVerified: true,
	},
	common.HexToAddress("0xd9e1cE17f2641f24aE83637ab66a2cca9C378B9F"): {
		Name:       "SushiSwap Router",
		Type:       ProtocolTypeDEX,
		Addresses:  []common.Address{common.HexToAddress("0xd9e1cE17f2641f24aE83637ab66a2cca9C378B9F")},
		ChainID:    1,
		LaunchDate: 1609459200,
		IsVerified: true,
	},
	common.HexToAddress("0x99C9FC46f92E8a1c0deC1b1747d010903E884bE1"): {
		Name:       "Optimism Bridge",
		Type:       ProtocolTypeBridge,
		Addresses:  []common.Address{common.HexToAddress("0x99C9FC46f92E8a1c0deC1b1747d010903E884bE1")},
		ChainID:    1,
		LaunchDate: 1640995200,
		IsVerified: true,
	},

	// Lending Protocols
	common.HexToAddress("0x7d2768dE32b0b80b7a3454c06BdAc94A69DDc7A9"): {
		Name:       "Aave V2 Lending Pool",
		Type:       ProtocolTypeLending,
		Addresses:  []common.Address{common.HexToAddress("0x7d2768dE32b0b80b7a3454c06BdAc94A69DDc7A9")},
		ChainID:    1,
		LaunchDate: 1609459200,
		IsVerified: true,
	},
	common.HexToAddress("0x3d9819210A31b4961b30EF54bE2aeD79B9c9Cd3B"): {
		Name:       "Compound Comptroller",
		Type:       ProtocolTypeLending,
		Addresses:  []common.Address{common.HexToAddress("0x3d9819210A31b4961b30EF54bE2aeD79B9c9Cd3B")},
		ChainID:    1,
		LaunchDate: 1569888000,
		IsVerified: true,
	},

	// Staking Protocols
	common.HexToAddress("0xae7ab96520DE3A18E5e111B5EaAb095312D7fE84"): {
		Name:       "Lido Staking",
		Type:       ProtocolTypeStaking,
		Addresses:  []common.Address{common.HexToAddress("0xae7ab96520DE3A18E5e111B5EaAb095312D7fE84")},
		ChainID:    1,
		LaunchDate: 1619827200,
		IsVerified: true,
	},

	// NFT Marketplaces
	common.HexToAddress("0x7Be8076f4EA4A4AD08075C2508e481d6C946D12b"): {
		Name:       "OpenSea Wyvern Exchange",
		Type:       ProtocolTypeNFTMarket,
		Addresses:  []common.Address{common.HexToAddress("0x7Be8076f4EA4A4AD08075C2508e481d6C946D12b")},
		ChainID:    1,
		LaunchDate: 1609459200,
		IsVerified: true,
	},
	common.HexToAddress("0x00000000006c3852cbEf3e08E8dF289169EdE581"): {
		Name:       "OpenSea Seaport",
		Type:       ProtocolTypeNFTMarket,
		Addresses:  []common.Address{common.HexToAddress("0x00000000006c3852cbEf3e08E8dF289169EdE581")},
		ChainID:    1,
		LaunchDate: 1654041600,
		IsVerified: true,
	},
}

// IdentifyProtocol xác định protocol từ address
func IdentifyProtocol(address common.Address) *ProtocolInfo {
	return EthereumProtocols[address]
}

// GetProtocolsByType lấy tất cả protocols theo type
func GetProtocolsByType(protocolType ProtocolType) []*ProtocolInfo {
	var result []*ProtocolInfo
	for _, info := range EthereumProtocols {
		if info.Type == protocolType {
			result = append(result, info)
		}
	}
	return result
}

// IsProtocolAddress kiểm tra xem address có phải là protocol không
func IsProtocolAddress(address common.Address) bool {
	_, exists := EthereumProtocols[address]
	return exists
}

