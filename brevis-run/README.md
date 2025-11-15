# Brevis Runner

Pipeline tự động:

1. Gọi Go CLI `get-circuit-id` để chạy `PrepareRequest()` ➜ lấy `requestId` (proofId) + `nonce` + `calldata`.
2. Gửi transaction `sendRequest` lên Brevis Coprocessor bằng `calldata` (gateway đánh dấu job đã thanh toán).
3. Chạy Go helper `cmd/poll-status` (gRPC) để poll gateway và nhận `proof/publicInputs/output`.
4. Submit proof lên contract `ReputationScore`.
5. In ra score/tier mới nhất của user.

## Chuẩn bị

1. Cập nhật `brevis-run/config.js`:
   - `RPC_URL`: endpoint Sepolia của bạn.
   - `PRIVATE_KEY`: ví đã deploy contract (0x prefix).
   - `BREVIS_GRPC`: endpoint gRPC (mặc định `appsdkv3.brevis.network:443`).
   - Rà lại `RECEIPT_TX`, `RECEIPT_LOG_POS`, `RECEIPT_CONTRACT` nếu muốn dùng tx khác.
   - (Optional) `REQUEST_GAS_LIMIT`, `REQUEST_FEE_WEI` nếu muốn override gas/value khi gửi `sendRequest`.
2. Đảm bảo máy đã cài Go (>=1.21) vì pipeline gọi `go run`.
3. Cài dependencies:

```bash
cd brevis-run
npm install
```

## Chạy pipeline

```bash
cd brevis-run
npm run run -- 0xUSER_ADDRESS
```

Script sẽ hiển thị toàn bộ log từng bước và dừng nếu gateway trả lỗi.

## Output

- `proofId` + `nonce` được log sau bước PrepareRequest.
- Khi proof thành công, tx hash và block number được log.
- Kết thúc sẽ in `reputationScore` và `tier` của user trên contract Sepolia.


