package circuit

import (
	"github.com/brevis-network/brevis-sdk/sdk"
)

// ReputationInput định nghĩa input cho reputation circuit
type ReputationInput struct {
	// User address cần phân tích
	UserAddress [20]byte

	// Time range để query dữ liệu
	StartBlock uint64
	EndBlock   uint64

	// Optional: Custom parameters
	// Có thể thêm các parameters khác như weights, thresholds
}

// ReputationOutput định nghĩa output từ circuit
type ReputationOutput struct {
	// Final reputation score (0-1000)
	ReputationScore uint64

	// Breakdown của từng metric (0-100)
	TxActivityScore       uint64
	ProtocolDiversityScore uint64
	VolumeScore           uint64
	AgeScore              uint64
	ConsistencyScore      uint64

	// Raw metrics để reference
	TxCount        uint64
	ActiveDays     uint64
	ProtocolCount  uint64
	TotalVolume    uint64 // Wei
	AccountAgeDays uint64

	// Timestamp khi tính toán
	ComputedAt uint64
}

// MetricsData chứa raw metrics đã tính toán
type MetricsData struct {
	TxCount       uint64
	ActiveDays    uint64
	ProtocolCount uint64
	TotalVolume   uint64
	AccountAge    uint64
	// ... các metrics khác
}

// NormalizedScores chứa các scores đã normalize (0-100)
type NormalizedScores struct {
	TxActivity       uint64
	ProtocolDiversity uint64
	Volume           uint64
	Age              uint64
	Consistency      uint64
}

// ReputationCircuit implement AppCircuit interface cho Brevis SDK
// Brevis sẽ tự động fetch blockchain data và cung cấp qua DataInput
// Circuit chỉ cần đọc data và tính toán reputation score
type ReputationCircuit struct {
	// Circuit inputs - Brevis sẽ cung cấp data dựa trên inputs này
	UserAddr sdk.Uint248
}

// Đảm bảo ReputationCircuit implement sdk.AppCircuit interface
var _ sdk.AppCircuit = &ReputationCircuit{}

// Allocate định nghĩa số lượng data mà circuit cần từ Brevis
// Brevis sẽ fetch và verify data này trước khi đưa vào circuit
func (c *ReputationCircuit) Allocate() (maxReceipts, maxSlots, maxTransactions int) {
	// Cần nhiều receipts để analyze transactions và events
	// Lưu ý: maxReceipts phải là bội số của 32 (Brevis requirement)
	// Cần transactions để tính volume và activity
	// Không cần slots (storage data) cho MVP
	return 96, 0, 32 // 96 = 32 * 3, 32 = 32 * 1
}

// Define là nơi implement circuit logic
// Brevis đã fetch và verify data, circuit chỉ cần đọc và tính toán
func (c *ReputationCircuit) Define(api *sdk.CircuitAPI, in sdk.DataInput) error {
	u248 := api.Uint248

	// Brevis cung cấp receipts (logs/events) đã được verify
	// Receipts chứa transaction info và events
	receipts := sdk.NewDataStream(api, in.Receipts)

	// Filter receipts liên quan đến user (dựa trên events có user address)
	// Ví dụ: Transfer events có from/to = userAddr
	userReceipts := sdk.Filter(receipts, func(r sdk.Receipt) sdk.Uint248 {
		// Check nếu receipt có field nào đó match với user address
		// Đây là simplified - thực tế cần check từng field trong r.Fields
		if len(r.Fields) > 0 {
			// Giả sử field đầu tiên có thể là address (from/to trong Transfer event)
			fieldAddr := api.ToUint248(r.Fields[0].Value)
			return u248.IsEqual(fieldAddr, c.UserAddr)
		}
		return sdk.ConstUint248(0)
	})

	// Check if receipts are empty
	receiptCount := sdk.Count(userReceipts)
	empty := u248.IsEqual(receiptCount, sdk.ConstUint248(0))
	zero := sdk.ConstUint248(0)

	// 1. Tính transaction count (số receipts unique)
	txCountRaw := sdk.Count(userReceipts)
	txCount := u248.Select(empty, zero, txCountRaw)

	// 2. Tính block numbers từ receipts
	blockNums := sdk.Map(userReceipts, func(r sdk.Receipt) sdk.Uint248 {
		return api.ToUint248(r.BlockNum)
	})
	// Nếu không có receipts thì minBlock, maxBlock = 0
	minBlockRaw := sdk.Min(blockNums)
	maxBlockRaw := sdk.Max(blockNums)
	minBlock := u248.Select(empty, zero, minBlockRaw)
	maxBlock := u248.Select(empty, zero, maxBlockRaw)

	// 3. Tính active days từ block range
	blockRange := u248.Sub(maxBlock, minBlock)
	blocksPerDay := sdk.ConstUint248(7200) // ~7200 blocks/day on Ethereum
	activeDaysRaw, _ := u248.Div(blockRange, blocksPerDay)
	activeDays := u248.Select(empty, zero, activeDaysRaw)

	// 4. Tính protocol diversity (số unique contracts)
	// Group receipts by contract address
	contracts := sdk.Map(userReceipts, func(r sdk.Receipt) sdk.Uint248 {
		if len(r.Fields) > 0 {
			return api.ToUint248(r.Fields[0].Contract)
		}
		return sdk.ConstUint248(0)
	})
	// Simplified: count unique contracts (thực tế cần GroupBy)
	protocolCountRaw := sdk.Count(contracts)
	protocolCount := u248.Select(empty, zero, protocolCountRaw)

	// 5. Tính total volume từ Transfer events
	// Giả sử có Transfer events với value trong Fields
	volumes := sdk.Map(userReceipts, func(r sdk.Receipt) sdk.Uint248 {
		if len(r.Fields) > 0 {
			// Field value có thể là amount trong Transfer event
			return api.ToUint248(r.Fields[0].Value)
		}
		return sdk.ConstUint248(0)
	})
	totalVolumeRaw := sdk.Sum(volumes)
	totalVolume := u248.Select(empty, zero, totalVolumeRaw)

	// 6. Normalize và tính reputation score
	// Normalize tx count (0-100 scale, max 1000 tx = 100)
	maxTxCount := sdk.ConstUint248(1000)
	txActivityScoreRaw, _ := u248.Div(u248.Mul(txCount, sdk.ConstUint248(100)), maxTxCount)
	txActivityScoreRaw = u248.Select(empty, zero, txActivityScoreRaw)
	// Cap at 100 using Select: if score > 100 then 100 else score
	isGt100 := u248.IsGreaterThan(txActivityScoreRaw, sdk.ConstUint248(100))
	txActivityScore := u248.Select(isGt100, sdk.ConstUint248(100), txActivityScoreRaw)

	// Normalize volume (simplified)
	volumeInEthRaw, _ := u248.Div(totalVolume, sdk.ConstUint248(1000000000000000000)) // Convert wei to ETH
	volumeScoreRaw, _ := u248.Div(volumeInEthRaw, sdk.ConstUint248(10)) // Simplified normalization
	volumeScoreRaw = u248.Select(empty, zero, volumeScoreRaw)
	isGt100Vol := u248.IsGreaterThan(volumeScoreRaw, sdk.ConstUint248(100))
	volumeScore := u248.Select(isGt100Vol, sdk.ConstUint248(100), volumeScoreRaw)

	// Normalize active days (0-100 scale, max 365 days = 100)
	maxDays := sdk.ConstUint248(365)
	ageScoreRaw, _ := u248.Div(u248.Mul(activeDays, sdk.ConstUint248(100)), maxDays)
	ageScoreRaw = u248.Select(empty, zero, ageScoreRaw)
	isGt100Age := u248.IsGreaterThan(ageScoreRaw, sdk.ConstUint248(100))
	ageScore := u248.Select(isGt100Age, sdk.ConstUint248(100), ageScoreRaw)

	// Normalize protocol count (0-100 scale, max 20 protocols = 100)
	maxProtocols := sdk.ConstUint248(20)
	protocolScoreRaw, _ := u248.Div(u248.Mul(protocolCount, sdk.ConstUint248(100)), maxProtocols)
	protocolScoreRaw = u248.Select(empty, zero, protocolScoreRaw)
	isGt100Proto := u248.IsGreaterThan(protocolScoreRaw, sdk.ConstUint248(100))
	protocolScore := u248.Select(isGt100Proto, sdk.ConstUint248(100), protocolScoreRaw)

	// Calculate final reputation score (weighted average)
	// Weights: TxActivity 30%, ProtocolDiversity 25%, Volume 20%, Age 15%, Consistency 10%
	score1, _ := u248.Div(u248.Mul(txActivityScore, sdk.ConstUint248(30)), sdk.ConstUint248(100))
	score2, _ := u248.Div(u248.Mul(protocolScore, sdk.ConstUint248(25)), sdk.ConstUint248(100))
	score3, _ := u248.Div(u248.Mul(volumeScore, sdk.ConstUint248(20)), sdk.ConstUint248(100))
	score4, _ := u248.Div(u248.Mul(ageScore, sdk.ConstUint248(15)), sdk.ConstUint248(100))
	
	finalScore := u248.Add(u248.Add(score1, score2), u248.Add(score3, score4))
	// Scale to 0-1000
	finalScore = u248.Mul(finalScore, sdk.ConstUint248(10))

	// Output results
	api.OutputUint(248, finalScore)      // Reputation score (0-1000)
	api.OutputUint(248, txActivityScore) // Tx activity score (0-100)
	api.OutputUint(248, protocolScore)   // Protocol diversity score (0-100)
	api.OutputUint(248, volumeScore)     // Volume score (0-100)
	api.OutputUint(248, ageScore)        // Age score (0-100)
	api.OutputUint(248, txCount)         // Raw tx count
	api.OutputUint(248, activeDays)      // Active days
	api.OutputUint(248, protocolCount)   // Protocol count
	api.OutputUint(248, totalVolume)     // Total volume (wei)
	api.OutputUint(248, minBlock)        // First block
	api.OutputUint(248, maxBlock)        // Last block
	api.OutputAddress(c.UserAddr)        // User address

	return nil
}
