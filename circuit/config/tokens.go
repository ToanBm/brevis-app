package config

import (
	"github.com/ethereum/go-ethereum/common"
)

// TokenType định nghĩa loại token
type TokenType string

const (
	TokenTypeERC20  TokenType = "ERC20"
	TokenTypeERC721 TokenType = "ERC721"
	TokenTypeERC1155 TokenType = "ERC1155"
	TokenTypeNative TokenType = "Native" // ETH
)

// TokenInfo chứa thông tin về token
type TokenInfo struct {
	Symbol       string
	Name         string
	Decimals     uint8
	Type         TokenType
	Address      common.Address
	ChainID      uint64
	IsVerified   bool
	IsStablecoin bool
}

// Popular Tokens trên Ethereum Mainnet
var EthereumTokens = map[common.Address]*TokenInfo{
	// Native ETH
	common.HexToAddress("0x0000000000000000000000000000000000000000"): {
		Symbol:     "ETH",
		Name:       "Ethereum",
		Decimals:   18,
		Type:       TokenTypeNative,
		Address:    common.HexToAddress("0x0000000000000000000000000000000000000000"),
		ChainID:    1,
		IsVerified: true,
	},

	// Stablecoins
	common.HexToAddress("0xA0b86991c6218b36c1d19D4a2e9Eb0cE3606eB48"): {
		Symbol:       "USDC",
		Name:         "USD Coin",
		Decimals:     6,
		Type:         TokenTypeERC20,
		Address:      common.HexToAddress("0xA0b86991c6218b36c1d19D4a2e9Eb0cE3606eB48"),
		ChainID:      1,
		IsVerified:   true,
		IsStablecoin: true,
	},
	common.HexToAddress("0xdAC17F958D2ee523a2206206994597C13D831ec7"): {
		Symbol:       "USDT",
		Name:         "Tether USD",
		Decimals:     6,
		Type:         TokenTypeERC20,
		Address:      common.HexToAddress("0xdAC17F958D2ee523a2206206994597C13D831ec7"),
		ChainID:      1,
		IsVerified:   true,
		IsStablecoin: true,
	},
	common.HexToAddress("0x6B175474E89094C44Da98b954EedeAC495271d0F"): {
		Symbol:       "DAI",
		Name:         "Dai Stablecoin",
		Decimals:     18,
		Type:         TokenTypeERC20,
		Address:      common.HexToAddress("0x6B175474E89094C44Da98b954EedeAC495271d0F"),
		ChainID:      1,
		IsVerified:   true,
		IsStablecoin: true,
	},

	// Popular Tokens
	common.HexToAddress("0xC02aaA39b223FE8D0A0e5C4F27eAD9083C756Cc2"): {
		Symbol:     "WETH",
		Name:       "Wrapped Ether",
		Decimals:   18,
		Type:       TokenTypeERC20,
		Address:    common.HexToAddress("0xC02aaA39b223FE8D0A0e5C4F27eAD9083C756Cc2"),
		ChainID:    1,
		IsVerified: true,
	},
	common.HexToAddress("0x2260FAC5E5542a773Aa44fBCfeDf7C193bc2C599"): {
		Symbol:     "WBTC",
		Name:       "Wrapped BTC",
		Decimals:   8,
		Type:       TokenTypeERC20,
		Address:    common.HexToAddress("0x2260FAC5E5542a773Aa44fBCfeDf7C193bc2C599"),
		ChainID:    1,
		IsVerified: true,
	},
}

// GetTokenInfo lấy thông tin token từ address
func GetTokenInfo(address common.Address) *TokenInfo {
	return EthereumTokens[address]
}

// IsStablecoin kiểm tra xem token có phải stablecoin không
func IsStablecoin(address common.Address) bool {
	token := EthereumTokens[address]
	return token != nil && token.IsStablecoin
}

