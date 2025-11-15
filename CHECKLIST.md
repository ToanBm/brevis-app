# Brevis Reputation App - Build Checklist

## ✅ ĐÃ HOÀN THÀNH

### 1. Design & Architecture
- [x] Định nghĩa metrics và công thức tính điểm (APP_DESIGN.md)
- [x] Thiết kế kiến trúc tổng thể (Circuit + Smart Contract + Frontend)
- [x] Xác định metrics: TxCount, Volume, ActiveDays, ProtocolCount, etc.

### 2. Circuit Implementation (Go + Brevis SDK)
- [x] Setup Go module với Brevis SDK v0.3.33
- [x] Fix dependencies (replace directives cho poseidon-goldilocks-go, gnark, go-ethereum)
- [x] Implement `ReputationCircuit` struct
- [x] Implement `Allocate()` method (96 receipts, 0 slots, 32 transactions)
- [x] Implement `Define()` method với circuit logic:
  - [x] Filter receipts theo user address
  - [x] Tính txCount, totalVolume, activeDays, protocolCount
  - [x] Normalize metrics thành scores (0-100)
  - [x] Tính final reputation score (weighted average)
  - [x] Output results qua `api.OutputXXX()`
- [x] Xóa code sai (RPC/indexer scanning)
- [x] Test compile thành công

### 3. Compile & Build Tools
- [x] Tạo `compile.go` - function để compile circuit
- [x] Tạo `cmd/compile/main.go` - CLI tool để compile
- [x] Fix RPC requirement (dùng public RPC nếu không có)

### 4. Request Builder
- [x] Tạo `request_builder.go` - Builder để tạo BrevisRequest
- [x] Implement `NewReputationRequestBuilder()`
- [x] Implement `AddReceipt()` - thêm receipt với fields
- [x] Implement `BuildCircuitInput()` - build circuit input
- [x] Placeholder cho `AddTransferEvents()` (cần implement query logs)

### 5. Smart Contract (Solidity)
- [x] Implement `ReputationScore.sol` - main contract
- [x] Implement `IBrevisCoprocessor.sol` - Brevis interface
- [x] Implement `IReputationScore.sol` - ReputationScore interface
- [x] Implement `ReputationLib.sol` - utility functions
- [x] Implement `MockBrevisCoprocessor.sol` - mock cho testing
- [x] Setup Hardhat project
- [x] Tạo test files và deployment scripts

---

## ⏳ ĐANG LÀM / CHƯA HOÀN THÀNH

### 6. Circuit Compilation
- [x] **Chạy compile thành công** ✅
  - [x] Download SRS (đã tải vào ~/kzgsrs)
  - [x] Generate proving key và verifying key (pk: 257MB, vk: 34KB)
  - [x] Compiled circuit files trong ~/circuitOut/reputation/

### 7. BrevisRequest Builder (Hoàn thiện)
- [x] **Request Builder cơ bản** ✅
  - [x] Tạo `ReputationRequestBuilder`
  - [x] Implement `AddReceipt()` - thêm receipt với fields
  - [x] Implement `BuildCircuitInput()` - build circuit input
- [ ] **Implement query logs từ RPC** ⚠️ **PRIORITY 4 - OPTIONAL**
  - [ ] ⚠️ **Note**: Không cần thiết cho production! Brevis network tự động query data
  - [ ] Chỉ hữu ích cho local testing/debugging với real transaction hashes
  - [ ] Query Transfer events từ token contracts
  - [ ] Query Swap events từ Uniswap/DEX
  - [ ] Filter logs theo user address
  - [ ] Map logs thành ReceiptData với đúng LogPos
  - [ ] Tạo helper functions để query common events:
    - [ ] ERC20 Transfer events
    - [ ] Uniswap Swap events
    - [ ] Protocol-specific events

### 8. Test với Real Data
- [x] **Tạo test function** ✅
  - [x] Test BuildCircuitInput() với real transaction hash
  - [x] Note: BuildCircuitInput() cần RPC để verify transaction hash
  - [x] Khi gửi request lên Brevis network, Brevis sẽ tự động fetch data (không cần RPC)
- [ ] **Test với Brevis Network** (sau khi register circuit)
  - [ ] Gửi BrevisRequest với user address
  - [ ] Brevis network tự động query blockchain data
  - [ ] Brevis network generate proof và submit onchain
  - [ ] Verify proof trên smart contract

### 9. Register Circuit lên Brevis Network
- [x] **Chuẩn bị files** ✅
  - [x] compiledCircuit (330MB)
  - [x] vk (verification key - 34KB)
  - [x] pk (proving key - 257MB)
- [x] **Register circuit lên Brevis** ✅ **HOÀN THÀNH**
  - [x] Dùng Brevis SDK `PrepareRequest()` để register
  - [x] Fix LogPos từ Etherscan index → Brevis SDK index (98 → 3)
  - [x] Fix RPC URL và chainId (Sepolia: 11155111)
  - [x] Add receipt với đúng LogPos để Brevis Gateway fetch proofs
  - [x] Nhận Circuit ID thành công
- [x] **Lưu Circuit ID** ✅
  - [x] Circuit ID: `0x1e1b8e2c2563f6335d7245cb3aaaa71466258ae7b7afa11ef1e62848618dce83`
  - [x] Đã lưu vào SETUP.md
  - [x] Network: Sepolia Testnet (Chain ID: 11155111)

### 10. Smart Contract Deployment
- [x] **Test contract với mock Brevis (local)** ✅ **HOÀN THÀNH**
  - [x] Tạo MockBrevisCoprocessor contract
  - [x] Tạo test script `test-mock.js`
  - [x] Fix `extractUserAddress()` - đọc đúng từ 32-byte padded public inputs
  - [x] Fix publicInputs format - pad address thành 32 bytes
  - [x] Test submitReputationProof() - thành công ✅
  - [x] Test getReputation() - thành công ✅
  - [x] Test update reputation - thành công ✅
  - [x] Test reputation history - thành công ✅
  - [x] Verify tất cả functions hoạt động đúng ✅
  - [x] **Tất cả tests pass** ✅
- [x] **Deploy lên Sepolia testnet** *(2025-11-14)*
  - [x] Setup Hardhat config cho Sepolia
  - [x] Fund wallet với Sepolia ETH
  - [x] Deploy ReputationScore contract → `0xA7C7b4C9bB71144A3762De194281CDC0E90Cd48F`
  - [x] Set Circuit ID vào contract (`0x1e1b8e2c2563f6335d7245cb3aaaa71466258ae7b7afa11ef1e62848618dce83`)
  - [x] Set Brevis Coprocessor address (`0xa082F86d9d1660C29cf3f962A31d7D20E367154F`)
  - [ ] Verify contract trên Etherscan *(pending - Hardhat Verify chưa hỗ trợ API V2, sẽ thực hiện thủ công hoặc đợi plugin update)*
  - [x] Deployer: `0x1Fb1c67aF97ee108A488C00e875cE919541e1271`, timestamp: `2025-11-14T14:10:27Z`
- [ ] Test contract với real Brevis (testnet)

### 11. Frontend (React/Next.js)
- [ ] **Setup frontend project**
  - [ ] Tạo Next.js/React app
  - [ ] Setup wagmi/ethers để connect wallet
  - [ ] Setup Brevis SDK (TypeScript) để gửi request
- [ ] **UI Components**
  - [ ] Wallet connect button
  - [ ] Input form: user address, block range
  - [ ] Loading state khi đang compute
  - [ ] Display reputation score và breakdown
  - [ ] Display raw metrics
  - [ ] Transaction history
- [ ] **Integration**
  - [ ] Connect với Brevis network
  - [ ] Gửi BrevisRequest với user address
  - [ ] Poll cho kết quả
  - [ ] Submit proof lên smart contract
  - [ ] Read reputation score từ contract

### 12. Backend Service (Optional)
- [ ] Tạo service để trigger computation
- [ ] Queue system cho requests
- [ ] Cache results
- [ ] API endpoints

---

## 📋 CHECKLIST THEO ĐỘ ƯU TIÊN

### Priority 1: Core Functionality (Bắt buộc)
1. ✅ Circuit implementation
2. ✅ **Compile circuit thành công** ✅ (pk, vk, compiledCircuit đã có)
3. ✅ **Test contract với MockBrevis (local)** ✅ **HOÀN THÀNH**
4. ✅ **Register circuit lên Brevis Network** ✅ **HOÀN THÀNH HÔM NAY**
5. ✅ **Deploy smart contract lên Sepolia testnet** (ReputationScore: `0xA7C7b4C9bB71144A3762De194281CDC0E90Cd48F`, chờ verify thủ công)
6. ⏳ **Test với Brevis Network thật**

### Priority 2: Request Builder (Quan trọng)
7. ⏳ **Test với nhiều receipts**

### Priority 3: Frontend (UI)
9. ⏳ Setup frontend project
10. ⏳ UI components
11. ⏳ Integration với Brevis

### Priority 4: Optional / Polish (Tùy chọn - Không cần thiết cho production)
12. ⏳ **Implement query logs từ RPC** ⚠️ **OPTIONAL - CHỈ CHO LOCAL TESTING**
    - ⚠️ **Không cần thiết cho production!** Brevis network tự động query data
    - Chỉ hữu ích cho local testing/debugging với real transaction hashes
    - Đã move xuống Priority 4 vì không cần thiết cho production
13. ⏳ Backend service
14. ⏳ Caching & optimization
15. ⏳ Documentation

---

## 🚧 BLOCKERS / VẤN ĐỀ CẦN GIẢI QUYẾT

1. ~~**Brevis registration**~~: ✅ Đã hoàn thành! Dùng `PrepareRequest()` qua SDK
2. ~~**Circuit ID**~~: ✅ Đã có! `0x1e1b8e2c2563f6335d7245cb3aaaa71466258ae7b7afa11ef1e62848618dce83`
3. ~~**Query logs từ RPC**~~: ⚠️ Không cần thiết! Brevis network tự động query data. Chỉ cần cho local testing (optional).

---

## 📝 NOTES

- Circuit đã implement đúng Brevis SDK architecture (không dùng RPC/indexer trong circuit)
- Compile cần RPC hợp lệ để check ChainID (đã fix dùng public RPC)
- **Request Builder**: Đã có cơ bản. Query logs từ RPC là optional (chỉ cho local testing), không cần cho production vì Brevis network tự động query data
- **Smart Contract**: Đã test thành công với MockBrevisCoprocessor. Fix được 2 bugs:
  - `extractUserAddress()`: Cần đọc từ 32-byte padded public inputs
  - publicInputs format: Address phải được pad thành 32 bytes (left-padded với zeros)
- **Query logs từ RPC**: Đã move xuống Priority 4 (Optional) vì không cần thiết cho production
- **Etherscan Verify**: Plugin Hardhat hiện chưa hỗ trợ API V2 nên verify tự động bị chặn; tạm thời bỏ qua hoặc verify thủ công trực tiếp trên Etherscan.
- Frontend chưa bắt đầu

---

## ✅ HOÀN THÀNH HÔM NAY (Latest Session)

### Register Circuit lên Brevis Network
- ✅ Fix LogPos mapping: Etherscan index (98) → Brevis SDK index (3)
- ✅ Fix RPC URL: Đổi từ Mainnet → Sepolia (`https://sepolia.infura.io/v3/...`)
- ✅ Fix chainId: Đổi từ 1 (Mainnet) → 11155111 (Sepolia)
- ✅ Add receipt với đúng LogPos để Brevis Gateway fetch proofs
- ✅ Gọi `PrepareRequest()` thành công qua Brevis SDK
- ✅ Nhận Circuit ID: `0x1e1b8e2c2563f6335d7245cb3aaaa71466258ae7b7afa11ef1e62848618dce83`
- ✅ Lưu Circuit ID vào SETUP.md

### Automation Pipeline (WIP)
- ✅ Tạo thư mục `brevis-run/` với scripts Node.js để tự động hóa: PrepareRequest → sendRequest → poll → download proof → submit contract.
- ✅ Tích hợp Go CLI `cmd/get-circuit-id` (Step 1) và config `.env`.
- ✅ Viết Go helper `cmd/poll-status` dùng gRPC (`GatewayClient.GetQueryStatus`) trả về `proof/publicInputs/output`.
- ⚠️ Pending: Gateway trả `QS_TO_BE_PAID` và `code:1013 proof not found` dù `sendRequest` tx đã mined (tx `0x462006f46b66c26f8cc1333f855e159ed54b2840fbc972d3558559517b16d8b1`, block 9633793). Cần trao đổi Brevis team về việc job chưa được backend ghi nhận (requestId `0x7688…c14bb`, nonce `1763193600072`).

### Deploy ReputationScore lên Sepolia *(2025-11-14)*
- ✅ Deploy contract bằng `scripts/deploy.js` → `0xA7C7b4C9bB71144A3762De194281CDC0E90Cd48F`
- ✅ Deployer: `0x1Fb1c67aF97ee108A488C00e875cE919541e1271` (balance đủ gas)
- ✅ Constructor params: Brevis Coprocessor `0xa082F86d9d1660C29cf3f962A31d7D20E367154F`, Circuit ID `0x1e1b8e2...e83`
- ⚠️ Verify pending: Hardhat Verify chưa hỗ trợ Etherscan API V2 → sẽ làm thủ công sau khi plugin cập nhật

### Smart Contract Testing (Previous Session)
- ✅ Test contract với MockBrevisCoprocessor thành công
- ✅ Fix `extractUserAddress()` - đọc đúng từ 32-byte padded public inputs
- ✅ Fix publicInputs format - pad address thành 32 bytes
- ✅ Test tất cả functions: submit proof, get reputation, update reputation, history tracking
- ✅ Tất cả tests pass

### Checklist Updates
- ✅ Đánh dấu "Register circuit lên Brevis Network" là hoàn thành
- ✅ Đánh dấu "Test contract với mock Brevis" là hoàn thành
- ✅ Move "Query logs từ RPC" xuống Priority 4 (Optional)
- ✅ Clarify rằng không cần thiết cho production

---

## 🎯 VIỆC TIẾP THEO CHO NGÀY MAI

### 1. Test với Brevis Network thật
- [ ] Gửi BrevisRequest với user address thật
- [ ] Brevis network tự động fetch blockchain data
- [ ] Brevis network generate proof và submit onchain
- [ ] Verify proof trên smart contract đã deploy
- [ ] Test end-to-end flow: Request → Proof → Verify → Get Reputation
- [ ] Ghi lại kết quả/test logs

### 2. Verify contract trên Etherscan (khi có API/Hardhat hỗ trợ)
- [ ] Theo dõi bản cập nhật Hardhat Verify hỗ trợ API V2 **hoặc** verify thủ công trên Etherscan UI
- [ ] Khi verify xong: lưu link verify + tx hash vào SETUP.md & CHECKLIST.md
- [ ] Cập nhật script `npm run verify` nếu cần (sau khi plugin hỗ trợ)

---

**Last Updated**: 2025-11-14 - Đã deploy ReputationScore lên Sepolia (`0xA7C7b4C9bB71144A3762De194281CDC0E90Cd48F`), sẵn sàng test với Brevis network thật; verify trên Etherscan sẽ thực hiện sau khi có API V2/Hardhat hỗ trợ.

