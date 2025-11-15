package queries

import (
	"github.com/ethereum/go-ethereum/common"
)

// TransactionQuery định nghĩa query cho transactions
// Note: Sẽ được implement đầy đủ khi có Brevis SDK
type TransactionQuery struct {
	From       common.Address
	To         *common.Address // Optional
	StartBlock uint64
	EndBlock   uint64
	MinValue   *uint64          // Optional
	MaxValue   *uint64          // Optional
	Protocols  []common.Address // Filter by protocols
}

// TransactionQueryBuilder giúp build transaction queries
type TransactionQueryBuilder struct {
	from       common.Address
	to         *common.Address // Optional
	startBlock uint64
	endBlock   uint64
	minValue   *uint64         // Optional
	maxValue   *uint64         // Optional
	protocols []common.Address // Filter by protocols
}

// NewTransactionQueryBuilder tạo builder mới
func NewTransactionQueryBuilder(
	from common.Address,
	startBlock, endBlock uint64,
) *TransactionQueryBuilder {
	return &TransactionQueryBuilder{
		from:       from,
		startBlock: startBlock,
		endBlock:   endBlock,
	}
}

// ToProtocol filter transactions đến protocol address
func (b *TransactionQueryBuilder) ToProtocol(protocol common.Address) *TransactionQueryBuilder {
	b.protocols = append(b.protocols, protocol)
	return b
}

// WithValueRange filter theo giá trị
func (b *TransactionQueryBuilder) WithValueRange(min, max uint64) *TransactionQueryBuilder {
	b.minValue = &min
	b.maxValue = &max
	return b
}

// Build tạo TransactionQuery
func (b *TransactionQueryBuilder) Build() TransactionQuery {
	query := TransactionQuery{
		From:       b.from,
		StartBlock: b.startBlock,
		EndBlock:   b.endBlock,
	}

	if b.minValue != nil {
		query.MinValue = b.minValue
	}

	if b.maxValue != nil {
		query.MaxValue = b.maxValue
	}

	if len(b.protocols) > 0 {
		query.Protocols = b.protocols
	}

	return query
}

// BuildAllUserTransactions query tất cả transactions của user
func BuildAllUserTransactions(
	userAddress common.Address,
	startBlock, endBlock uint64,
) TransactionQuery {
	return NewTransactionQueryBuilder(userAddress, startBlock, endBlock).
		Build()
}

// BuildProtocolTransactions query transactions đến các protocols
func BuildProtocolTransactions(
	userAddress common.Address,
	protocols []common.Address,
	startBlock, endBlock uint64,
) []TransactionQuery {
	var queries []TransactionQuery

	for _, protocol := range protocols {
		query := NewTransactionQueryBuilder(userAddress, startBlock, endBlock).
			ToProtocol(protocol).
			Build()
		queries = append(queries, query)
	}

	return queries
}

