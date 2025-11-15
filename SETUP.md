# Setup & Installation Guide - Brevis Reputation App

Ứng dụng phân tích hoạt động người dùng và tính điểm uy tín (Reputation Score) sử dụng Brevis zkCoprocessor.

## 📋 Mục lục
1. [Tổng quan](#tổng-quan)
2. [Prerequisites](#prerequisites)
3. [Cài đặt](#cài-đặt)
4. [Thông tin quan trọng](#thông-tin-quan-trọng)
5. [Design & Metrics](#design--metrics)
6. [Deploy Contract lên Sepolia](#deploy-contract-lên-sepolia)
7. [Register Circuit](#register-circuit)
8. [Testing](#testing)
9. [Circuit ID](#circuit-id)
10. [Troubleshooting](#troubleshooting)

---

## Tổng quan

### Kiến trúc tổng thể

Ứng dụng bao gồm 4 thành phần chính:

1. **Application Circuit** (Go + Brevis SDK) - Tính toán điểm uy tín với ZK proof
2. **Smart Contract** (Solidity) - Verify và lưu điểm uy tín on-chain
3. **Frontend** (React/Next.js + TypeScript SDK) - UI hiển thị điểm và phân tích
4. **Backend Service** (Optional) - Trigger computation và quản lý workflow

### Cấu trúc Project

```
brevis/
├── circuit/          # Application Circuit (Go)
├── contracts/        # Smart Contracts (Solidity)
├── SETUP.md          # File này - Hướng dẫn setup và cài đặt
├── CHECKLIST.md      # Checklist tiến độ
└── ...
```

### Workflow

1. User nhập address → Frontend gửi BrevisRequest
2. Brevis network fetch blockchain data
3. Circuit tính toán reputation score
4. Generate ZK proof
5. Submit proof lên smart contract
6. Contract verify và lưu score
7. Frontend hiển thị kết quả

---

## Prerequisites

### Yêu cầu hệ thống
- **Go**: 1.21+
- **Node.js**: 18+
- **npm** hoặc **yarn**
- **Git**

### Tài khoản cần có
- **Sepolia ETH**: Lấy từ faucet (https://sepoliafaucet.com/)
- **Infura** hoặc **Alchemy** account để lấy RPC URL
- **Brevis account** (nếu dùng Dashboard)

---

## Cài đặt

### 1. Setup Circuit (Go)

```bash
cd circuit
go mod tidy
```

### 2. Setup Contracts (Node.js)

```bash
cd contracts
npm install
```

### 3. Compile Circuit

```bash
cd circuit
go run cmd/compile/main.go
# Hoặc: go build -o compile cmd/compile/main.go && ./compile
```

Sau khi compile thành công, bạn sẽ có:
- `circuit/reputation/vk` (verification key - 34KB)
- `circuit/reputation/compiledCircuit` (330MB)
- `circuit/reputation/pk` (proving key - 257MB)

---

## Thông tin quan trọng

### Brevis RPC
```
https://appsdkv3.brevis.network
```

### BrevisRequest Contract Addresses

| Chain | Address | Explorer |
|-------|---------|----------|
| **Sepolia** (11155111) | `0xa082F86d9d1660C29cf3f962A31d7D20E367154F` | [Etherscan](https://sepolia.etherscan.io/address/0xa082f86d9d1660c29cf3f962a31d7d20e367154f) |
| **Base Sepolia** (84532) | `0x4a97B63b27576d774b6BD288Fa6aAe24F086B84c` | [Basescan](https://sepolia.basescan.org/address/0x4a97B63b27576d774b6BD288Fa6aAe24F086B84c) |
| **Arbitrum Sepolia** (421614) | `0x1CD3530F69a85B826b952033365adC4A008F3654` | [Arbiscan](https://sepolia.arbiscan.io/address/0x1CD3530F69a85B826b952033365adC4A008F3654) |

### ReputationScore Contract (Sepolia)

- Địa chỉ: `0xA7C7b4C9bB71144A3762De194281CDC0E90Cd48F`
- Deployer: `0x1Fb1c67aF97ee108A488C00e875cE919541e1271`
- Ngày deploy: `2025-11-14T14:10:27Z`
- Tình trạng verify: **Pending** (Hardhat Verify chưa hỗ trợ API V2 → cần verify thủ công trên Etherscan hoặc đợi plugin cập nhật)

### Supported Chain Pairs

| Source Chain | Destination Chain |
|-------------|------------------|
| Ethereum Mainnet (1) | Sepolia (11155111) |
| Sepolia (11155111) | Sepolia (11155111) |
| Ethereum Mainnet (1) | Arbitrum Sepolia (421614) |
| Base Sepolia (84532) | Base Sepolia (84532) |

### Configuration File

Copy `contracts/config.example.js` thành `contracts/config.js` và điền thông tin:

```javascript
module.exports = {
  sepoliaRpcUrl: 'https://rpc.sepolia.org', // Public RPC
  privateKey: 'your_private_key_without_0x',
  brevisCoprocessorAddress: '0xa082F86d9d1660C29cf3f962A31d7D20E367154F', // Sepolia
  circuitId: '0x1e1b8e2c2563f6335d7245cb3aaaa71466258ae7b7afa11ef1e62848618dce83', // Circuit ID từ Brevis Network
  brevisRpcUrl: 'https://appsdkv3.brevis.network',
};
```

Hoặc dùng `.env` file trong `contracts/`:

```env
# Public RPC (không cần API key)
SEPOLIA_RPC_URL=https://rpc.sepolia.org
# Hoặc: https://sepolia.infura.io/v3/9aa3d95b3bc440fa88ea12eaa4456161

PRIVATE_KEY=your_private_key_without_0x
BREVIS_COPROCESSOR_ADDRESS=0xa082F86d9d1660C29cf3f962A31d7D20E367154F
CIRCUIT_ID=0x1e1b8e2c2563f6335d7245cb3aaaa71466258ae7b7afa11ef1e62848618dce83
```

⚠️ **QUAN TRỌNG**: 
- KHÔNG commit file `.env` hoặc `config.js` lên git!
- Private key phải là account có Sepolia ETH

---

## Deploy Contract lên Sepolia

### Bước 1: Lấy Sepolia ETH
- Faucet: https://sepoliafaucet.com/
- Hoặc: https://www.alchemy.com/faucets/ethereum-sepolia

### Bước 2: RPC URL

**Public RPC (không cần API key):**
- `https://rpc.sepolia.org`
- `https://sepolia.infura.io/v3/9aa3d95b3bc440fa88ea12eaa4456161` (public key)
- `https://eth-sepolia.g.alchemy.com/v2/demo` (demo key)

**Hoặc tự tạo API key (tốt hơn):**
- **Infura**: https://infura.io/ → tạo project → chọn Sepolia
- **Alchemy**: https://www.alchemy.com/ → tạo app → chọn Ethereum Sepolia

### Bước 3: Setup Environment
Tạo file `.env` trong `contracts/`:

```env
SEPOLIA_RPC_URL=https://rpc.sepolia.org
PRIVATE_KEY=your_private_key_without_0x
BREVIS_COPROCESSOR_ADDRESS=0xa082F86d9d1660C29cf3f962A31d7D20E367154F
CIRCUIT_ID=0x1e1b8e2c2563f6335d7245cb3aaaa71466258ae7b7afa11ef1e62848618dce83
```

### Bước 4: Compile Contracts
```bash
cd contracts
npm run compile
```

### Bước 5: Deploy
```bash
npm run deploy:sepolia
```

Sau khi deploy thành công:
- Contract address
- Deployer address  
- Transaction hash
- Block explorer confirmations / link

> **Deploy gần nhất (2025-11-14)**: ReputationScore đã được deploy lên Sepolia tại `0xA7C7b4C9bB71144A3762De194281CDC0E90Cd48F` (deployer `0x1Fb1c67aF97ee108A488C00e875cE919541e1271`). Dùng địa chỉ này cho toàn bộ bước test Brevis/frontend hiện tại.

### Bước 6: Verify Contract (Optional)
```bash
export REPUTATION_SCORE_ADDRESS=0x...
npm run verify
```

⚠️ **Chú ý**: Từ 2025-11, Etherscan chỉ nhận API V2 (JSON). Plugin `@nomicfoundation/hardhat-verify` hiện vẫn dùng endpoint V1 nên lệnh trên sẽ trả về lỗi (`deprecated V1 endpoint` hoặc `Unexpected token '<'`). Có 2 lựa chọn:
1. **Verify thủ công** trên [Etherscan Verify & Publish](https://sepolia.etherscan.io/address/0xA7C7b4C9bB71144A3762De194281CDC0E90Cd48F#code):
   - Chọn *Compiler Type*: **Solidity (Standard-Json-Input)**
   - Dùng nội dung `input` từ `artifacts/contracts/ReputationScore.sol/ReputationScore.json`
   - Constructor args (ABI-encoded): `0x000000000000000000000000a082f86d9d1660c29cf3f962a31d7d20e367154f1e1b8e2c2563f6335d7245cb3aaaa71466258ae7b7afa11ef1e62848618dce83`
2. **Đợi plugin cập nhật** hỗ trợ API V2, sau đó chạy lại `npm run verify`.

### Brevis Runner (Automation Pipeline)

- Thư mục: `brevis-run/`
- Chức năng: `npm run run -- <USER_ADDRESS>` sẽ tự động gọi `PrepareRequest`, gửi transaction `sendRequest` lên BrevisRequest contract, poll Brevis, tải proof, rồi submit lên contract ReputationScore.
- Node scripts sử dụng `config.js` (RPC URL, PRIVATE_KEY, receipt log...).
- **Tình trạng**:
  - ✅ `prepare-request.js` parse JSON `BREVIS_RUN_RESULT` để lấy `requestId`, `nonce`, `calldata`.
  - ✅ `send-request.js` gửi calldata đến BrevisRequest (`0xa082F86d9d1660C29cf3f962A31d7D20E367154F`).
  - ✅ `poll-status.js` dùng gRPC (`cmd/poll-status`) để lấy proof/publicInputs/output.
  - ⚠️ Gateway vẫn trả `QS_TO_BE_PAID` → `code:1013 proof not found` cho requestId `0x7688…c14bb`, nonce `1763193600072` dù tx `0x462006f46b66c26f8cc1333f855e159ed54b2840fbc972d3558559517b16d8b1` đã mined (block 9633793). Cần liên hệ Brevis để kiểm tra backend/indexer.

---

## Register Circuit

### Cách 1: Qua Brevis Dashboard (Khuyến nghị)

1. Truy cập: https://app.brevis.network/
2. Đăng nhập/Đăng ký
3. Tìm "Register Circuit" hoặc "Deploy Circuit"
4. Upload:
   - `circuit/reputation/vk` (34KB)
   - `circuit/reputation/compiledCircuit` (330MB) - nếu cần
5. Điền thông tin:
   - Name: `ReputationScore`
   - Description: `Reputation score calculation circuit`
6. Submit và nhận Circuit ID
7. Lưu Circuit ID vào `BREVIS_CIRCUIT_ID.md`

### Cách 2: Qua Brevis SDK

```bash
cd circuit

# Set environment variables
export REFUNDEE_ADDR=0xYourAddressHere
export APP_CONTRACT_ADDR=0xYourDeployedContractAddress

# Chạy script
bash register-via-sdk.sh

# Hoặc chạy trực tiếp
go run cmd/get-circuit-id/main.go \
  --circuit ./reputation \
  --rpc https://eth.llamarpc.com
```

**Lưu ý**: SDK method cần `appContract` address, nên deploy contract trước hoặc dùng address tạm thời.

---

## Design & Metrics

### Metrics cần thiết

#### Nhóm A: Activity Metrics
- Transaction Count - Tổng số transactions
- Transaction Volume - Tổng giá trị giao dịch
- Active Days - Số ngày có transaction

#### Nhóm B: Protocol Diversity
- Unique Protocols Count - Số protocols đã tương tác
- Protocol Categories - DEX, Lending, Staking, NFT, Bridges

#### Nhóm C: Financial Metrics
- Total Value Locked (TVL)
- Profitability Score
- Gas Efficiency

#### Nhóm D: Time-based Metrics
- Account Age - Tuổi tài khoản
- Early Adopter Score
- Consistency Score

### Công thức MVP

**5 metrics cốt lõi:**
1. Transaction Activity (30%) - txCount + activeDays
2. Protocol Diversity (25%) - protocolCount + categories
3. Volume Score (20%) - totalVolume (log normalized)
4. Account Age (15%) - days since first tx
5. Consistency (10%) - regularity of transactions

**Công thức:**
```
reputation_score = (
    tx_activity * 0.30 +
    protocol_diversity * 0.25 +
    volume * 0.20 +
    age * 0.15 +
    consistency * 0.10
) * 10  // Scale to 0-1000
```

### Phân loại điểm
- **Beginner**: 0-200
- **Intermediate**: 201-400
- **Advanced**: 401-600
- **Expert**: 601-800
- **Elite**: 801-1000

### Circuit Implementation

Circuit file: `circuit/reputation.go`

- `Allocate()` - Định nghĩa số lượng data (96 receipts, 0 slots, 32 transactions)
- `Define()` - Circuit logic:
  - Filter receipts/transactions theo user address
  - Tính metrics: txCount, volume, activeDays, protocolCount
  - Normalize metrics thành scores (0-100)
  - Tính final reputation score (weighted average)
  - Output results qua `api.OutputXXX()`

### Smart Contracts

**Contracts:**
- `ReputationScore.sol` - Main contract
- `IBrevisCoprocessor.sol` - Brevis interface
- `IReputationScore.sol` - ReputationScore interface
- `ReputationLib.sol` - Utility functions
- `MockBrevisCoprocessor.sol` - Mock cho testing

**Functions:**
- `submitReputationProof()` - Submit proof và lưu score
- `getReputationScore()` - Query score của user
- `getReputation()` - Get full reputation data
- `getReputationTier()` - Get tier (Beginner/Intermediate/Advanced/Expert/Elite)
- `getReputationHistory()` - Get history của updates

---

## Testing

### Local Testing với MockBrevisCoprocessor

```bash
cd contracts

# Deploy với Mock
npm run deploy:mock

# Test với script
npm run test:mock

# Hoặc chạy Hardhat tests
npm test
```

**Mock Data Format:**

```javascript
{
  reputationScore: 750,        // 0-1000
  txActivityScore: 80,         // 0-100
  protocolDiversityScore: 75,  // 0-100
  volumeScore: 70,             // 0-100
  ageScore: 85,                // 0-100
  consistencyScore: 80,         // 0-100
  txCount: 500,
  activeDays: 25,
  protocolCount: 12,
  totalVolume: ethers.parseEther("100"), // Wei
  accountAgeDays: 365,
  computedAt: Math.floor(Date.now() / 1000),
  blockNumber: await provider.getBlockNumber(),
}
```

**Public Inputs Format:**
```javascript
// User address phải được pad thành 32 bytes (left-padded với zeros)
const userAddressBytes = ethers.zeroPadValue(userAddress, 32);
```

**Lưu ý quan trọng:**
- MockBrevisCoprocessor không verify proof thật, chỉ check mapping
- Có thể dùng để test contract logic mà không cần Brevis network
- Để test với Brevis thật, cần deploy lên Sepolia và dùng Circuit ID thật

### Test với Brevis Network thật

Sau khi:
- ✅ Register circuit và có Circuit ID
- ✅ Deploy contract lên Sepolia
- ✅ Set Circuit ID và Brevis Coprocessor address

1. Gửi BrevisRequest với user address
2. Brevis network tự động query blockchain data
3. Brevis network generate proof và submit onchain
4. Verify proof trên smart contract

---

## Circuit ID

### ✅ Circuit ID đã được đăng ký thành công!

**Circuit ID hiện tại:**
```
0x1e1b8e2c2563f6335d7245cb3aaaa71466258ae7b7afa11ef1e62848618dce83
```

**Thông tin:**
- Network: Sepolia Testnet
- Chain ID: 11155111
- Fee: 0 wei (testnet)
- Proof ID: 1e1b8e2c2563f6335d7245cb3aaaa71466258ae7b7afa11ef1e62848618dce83
- Nonce: 1763112642147
- Đăng ký ngày: 2024-12-XX (check terminal output)

### Circuit ID là gì?

**Circuit ID** là một số định danh duy nhất được gán cho mỗi Application Circuit khi bạn deploy nó lên Brevis network.

### Tại sao cần Circuit ID?

1. **Verify Proof**: Smart contract cần biết Circuit ID để verify ZK proof từ đúng circuit
2. **Circuit Management**: Brevis network quản lý tất cả circuits thông qua Circuit ID
3. **Version Control**: Mỗi version của circuit sẽ có Circuit ID riêng

### Quy trình hoạt động

```
1. Develop Circuit (Go)
   ↓
2. Compile Circuit → Generate R1CS
   ↓
3. Generate Proving Keys & Verification Keys
   ↓
4. Deploy/Register Circuit lên Brevis Network
   ↓
5. Nhận Circuit ID từ Brevis
   ↓
6. Update Smart Contract với Circuit ID
   ↓
7. Submit proofs với Circuit ID này
```

### Lưu ý quan trọng

1. **Circuit ID là immutable**: Một khi deploy contract với Circuit ID, không thể thay đổi
2. **Mỗi circuit version có ID riêng**: Nếu update circuit logic, cần register circuit mới và có Circuit ID mới
3. **Circuit ID phải match**: Proof phải được generate từ đúng circuit có Circuit ID đó

### Lưu Circuit ID

Sau khi có Circuit ID, lưu vào file hoặc ghi nhớ để dùng khi deploy contract.

---

## Troubleshooting

### Error: "insufficient funds"
- Cần Sepolia ETH trong account
- Lấy từ faucet: https://sepoliafaucet.com/

### Error: "nonce too low"
- Reset nonce hoặc đợi một chút

### Error: "execution reverted"
- Kiểm tra constructor parameters
- Kiểm tra Brevis Coprocessor address có đúng không
- Verify address trên Etherscan

### Error: "You are using a deprecated V1 endpoint" / "Unexpected token '<'"
- Nguyên nhân: Etherscan đã bỏ API V1, plugin Hardhat Verify hiện vẫn gọi endpoint cũ và nhận HTML thay vì JSON.
- Workaround: Verify thủ công trên Etherscan UI hoặc đợi `@nomicfoundation/hardhat-verify` phát hành bản hỗ trợ API V2, sau đó chạy lại `npm run verify`.

### Error: "Failed to build circuit input"
- Có thể cần thêm receipts/transactions
- Hoặc dùng Brevis Dashboard thay vì SDK

### Error: "PrepareRequest failed"
- Kiểm tra RPC URL có hoạt động không
- Kiểm tra Brevis SDK version (cần >= 0.3.17)
- Kiểm tra network connection

---

## Tài liệu tham khảo

- **Brevis Docs**: https://coprocessor-docs.brevis.network/
- **Brevis Contract Addresses**: https://coprocessor-docs.brevis.network/developer-resources/contract-addresses-and-rpc-endpoints.html
- **Brevis RPC**: https://appsdkv3.brevis.network
- **Brevis Dashboard**: https://app.brevis.network/ (nếu có)
- **Support**: support@brevis.network
- **Discord**: https://discord.gg/brevis

---

## Checklist nhanh

### Setup
- [ ] Cài đặt Go 1.21+
- [ ] Cài đặt Node.js 18+
- [ ] Clone repository
- [ ] `cd circuit && go mod tidy`
- [ ] `cd contracts && npm install`

### Compile Circuit
- [ ] Compile circuit thành công
- [ ] Có file `vk` và `compiledCircuit`

### Deploy Contract
- [ ] Lấy Sepolia ETH từ faucet
- [ ] Setup `.env` hoặc `config.js`
- [ ] Compile contracts: `npm run compile`
- [ ] Deploy: `npm run deploy:sepolia`
- [ ] Lưu contract address

### Register Circuit
- [x] Register circuit qua SDK (`PrepareRequest()`) ✅
- [x] Nhận Circuit ID ✅
- [x] Lưu Circuit ID vào SETUP.md ✅
- [ ] Update contract với Circuit ID khi deploy

### Test
- [ ] Test local với MockBrevisCoprocessor
- [ ] Test với Brevis Network thật
- [ ] Verify end-to-end flow

---

**Last Updated**: 2025-11-14 - Circuit ID `0x1e1b8e2c2563f6335d7245cb3aaaa71466258ae7b7afa11ef1e62848618dce83` + contract ReputationScore đã deploy trên Sepolia tại `0xA7C7b4C9bB71144A3762De194281CDC0E90Cd48F`; verify trên Etherscan chờ API V2/Hardhat plugin mới.

