# Get Circuit ID Script

Script để lấy Circuit ID từ Brevis Network bằng cách gửi request qua Brevis SDK.

## Cách dùng:

```bash
cd circuit

# Build script
go build -o get-circuit-id cmd/get-circuit-id/main.go

# Chạy script
./get-circuit-id

# Hoặc với options
./get-circuit-id \
  --circuit ./reputation \
  --rpc https://sepolia.infura.io/v3/<KEY> \
  --user 0xUSER_ADDRESS \
  --refundee 0xREFUNDEE_ADDRESS \
  --app 0xA7C7b4C9bB71144A3762De194281CDC0E90Cd48F \
  --receipt-tx 0xd88d92b0be78ce14c61afcb3860f7e7605c1063cd51b7f048e46638ea4cce4e9 \
  --log-pos 3 \
  --contract 0x5b071b590a59395fe4025a0ccc1fcc931aac1830 \
  --out /tmp/brevis-circuit-id
```

## Options:

- `--circuit`: Thư mục chứa vk và compiledCircuit (default: `./reputation`)
- `--rpc`: RPC URL (default: `https://eth.llamarpc.com`)
- `--user`: User address cần compute
- `--refundee`: Address nhận refund phí Brevis (bắt buộc)
- `--app`: Địa chỉ contract ReputationScore trên chain đích (bắt buộc)
- `--receipt-tx`: Transaction hash chứa log cần query (bắt buộc)
- `--log-pos`: Index của log trong receipt (0-based, bắt buộc khi có receipt)
- `--contract`: Địa chỉ contract phát ra log (ví dụ ERC20 token)
- `--out`: Output directory (default: `/tmp/brevis-circuit-id`)
- `--help`: Hiển thị help

## Lưu ý:

Script hiện tại đã:
1. Thêm receipt thực vào Brevis request
2. Gọi `PrepareRequest()` với `refundee` + `app` thực tế
3. Trả về `requestId` (Circuit ID) và `feeValue`

Đảm bảo bạn cung cấp đúng receipt/log để Brevis Gateway fetch dữ liệu chính xác. Xem `SETUP.md` mục "Register Circuit" để biết thêm chi tiết.

## Troubleshooting:

- Nếu không tìm thấy vk file: Kiểm tra đường dẫn `--circuit`
- Nếu BuildCircuitInput() fail: Có thể cần add receipts trước
- Để lấy Circuit ID thực sự: Cần implement PrepareRequest() call

