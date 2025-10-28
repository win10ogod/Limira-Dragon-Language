# 產品需求文件（PRD）— Limira-Dragon-Language

> 本文件彙整 Limira Dragon Language（RetroTerm Chat）之完整產品需求與設計規範，涵蓋目錄結構、流程設計、金鑰生命週期與非功能性要求等。所有開發工作皆需以此為依據。

## 1. 產品簡述

* **定位**：去中心化、偏 P2P 的匿名聊天工具，介面採復古終端機風格。
* **身份與金鑰**：首次啟動生成**唯一 256-bit 主密鑰 K256**，推導出**1024-bit 密碼 P1024**供本機加密與快速登入；日後不再生成新主密鑰。
* **資料最小化**：伺服器僅保存：`user_id`、`username`、`K256`。通訊與群聊皆走 P2P（多對單、單對單、單對多）。
* **端別**：
  * 伺服端（Go，含管理員介面）。
  * 用戶端：桌面端（Go，Linux/macOS/Windows）、網頁端（JS）。

## 2. 核心需求與非功能性要求

### 2.1 核心功能

1. **首啟與金鑰生命週期**
   * 單次隨機產生 `K256`（32 bytes）。
   * 推導 `P1024`（128 bytes）並建立本機加密儲存。
   * 將 `K256` 以純文字 `.txt` 匯出備份（未加密，交由使用者自行保管）。
   * 之後每次啟動，從本機持有之 `P1024` **反向推導**出 `K256` 用於授權與通訊初始化。
2. **身分與 ID 生成**
   * 以 `K256` 為種子，生成固定的 X25519 靜態金鑰對：
     `sk_id = HKDF(K256, "identity")[:32] (clamp)`；`pk_id = X25519_base(sk_id)`
   * `user_id = base32(blake3(pk_id))`（長度 26–32 字元，僅大寫與數字，不含易混淆字元）。
3. **P2P 通訊**
   * 單聊：基於雙方 `pk_id` 進行 X25519 DH，導出會話金鑰；訊息以 AEAD（XChaCha20-Poly1305）加密。
   * 群聊：採「Sender Keys」模型。群建立者生成 `group_secret`（32 bytes），透過單聊安全分發；每位發送者再派生「發送者金鑰」，訊息以（counter-based KDF）導出訊息金鑰。
4. **NAT 穿透與瀏覽器支援**
   * Go/桌面端：libp2p（QUIC、TCP）、AutoNAT、AutoRelay。
   * Web/JS：libp2p（WebRTC、WebTransport），需 STUN/TURN/Relay（最小部署）。
   * 自動回退：直連 → 中繼（relay） → TURN。
5. **伺服器職責（極簡）**
   * 註冊/更新：保存 `user_id`、`username`、`K256`（僅此三者）。
   * 開放「Rendezvous/Bootstrap」服務（節點發現、初始連線協助）。
   * 不承載訊息內容；不提供離線儲存。
6. **管理員介面**
   * 使用者列表（僅顯示 `user_id`、`username`、`created_at/last_seen`）。
   * 節點與中繼監控、版本/健康檢查、基本參數管理（Rendezvous 節點、Relay 池）。
7. **復古終端機 UI（兩端一致理念）**
   * 單色主題（綠/琥珀/磷光三套）、等寬字體、噪點/掃描線可開關。
   * 鍵盤導向、命令列（`/join`, `/msg`, `/add`, `/keys export` 等）。
   * 高度模組化的 UI 與指令擴充機制。

### 2.2 非功能性要求

* **延遲**：同區域網路端到端 < 100ms；跨區域 < 300ms（在直連或單中繼條件下）。
* **吞吐**：文字訊息 ≥ 200 msg/s（壓測條件）。
* **穩定性**：連線在封包遺失 5% 情況下保持會話；自動重試 ≤ 3s 完成重連。
* **可擴充**：模組化傳輸/發現/編解碼/指令插件機制。
* **可移植**：桌面端單一程式碼基底，產出 Windows/macOS/Linux。
* **隱私**：伺服器端無訊息內容；客戶端預設端對端加密。

## 3. 金鑰與憑證設計（精確規格）

### 3.1 主密鑰與 1024-bit 密碼

* `K256`：32 bytes 隨機數（CSPRNG）。
* `P1024` 結構（128 bytes）—可逆驗證容器：
  * `P1024 = K256 (32) || EKM (80) || TAG (16)`
  * `PRK = HKDF-Extract(salt="p1024:v1", IKM=K256)`
  * `EKM = HKDF-Expand(PRK, info="expand", L=80)`
  * `TAG = HMAC-SHA256(K256, K256||EKM)[:16]`
* **反向推導**：讀取 `P1024` 之前 32 bytes 作為候選 `K256`，重算 `EKM` 與 `TAG` 驗證一致後即確定 `K256`。

### 3.2 本機儲存

* 檔案：`$APPDIR/keys/v1/key.container`（二進位）
  * 內容：`P1024` 使用 OS 安全庫加密儲存：
    * Windows：DPAPI
    * macOS：Keychain
    * Linux：libsecret/KWallet
* 檔案：`$APPDIR/keys/v1/key.vault`
  * 內容：`Enc = AEAD_Encrypt(K256, key=HKDF(P1024, "vault-key", 32))`（XChaCha20-Poly1305）
* 備份：`K256.txt`（十六進位，無加密，顯示存放路徑與校驗和）

### 3.3 身分與會話金鑰

* 身分靜態金鑰（X25519）：`sk_id = HKDF(K256,"identity")[:32] (clamp)`；`pk_id = X25519(sk_id)`.
* 單聊會話：`shared = X25519(sk_self, pk_peer)` → `k_sess = HKDF(shared || transcript, "dm", 32)`。
* 群聊：`group_secret` 32 bytes；逐訊息 `k_msg = HKDF(group_secret || sender_secret || counter, "gm", 32)`。

## 4. 通訊協議（應用層）

### 4.1 訊息封包（Protobuf）

```protobuf
message Envelope {
  bytes sender_pk   = 1;   // 32
  bytes receiver_id = 2;   // user_id or group_id (as bytes)
  uint64 counter    = 3;
  bytes nonce       = 4;   // 24 (XChaCha20)
  bytes ciphertext  = 5;   // AEAD payload
  bytes mac         = 6;   // AEAD tag (16)
  uint32 ver        = 7;   // protocol version
}
```

* 內容（密文內）：`Message{ kind, ts, body, attachments_meta }`。

### 4.2 傳輸

* **libp2p** 多傳輸堆疊：
  * 桌面：QUIC（優先）、TCP/TLS、/p2p-circuit（relay）。
  * Web：WebRTC（優先）、WebTransport、/p2p-circuit。
* **發現**：Rendezvous/Bootstrap + Kademlia DHT；可以 `user_id` 定位最近節點記錄。

## 5. 伺服端（Go）— 功能與 API

### 5.1 職責

* 註冊/更新使用者檔案。
* Rendezvous/Bootstrap 節點列表服務。
* 中繼（relay）與 TURN 帳務/配額（選用）。
* **不**儲存訊息內容。

### 5.2 REST/gRPC API（最小集合）

* `POST /api/v1/register`
  請求：`{ user_id, username, k256_hex, client_ver }`
  響應：`{ ok, assigned_bootstrap[], relay_hints[] }`
* `GET /api/v1/resolve/:user_id` → `{ username, last_seen, hints }`
* `GET /api/v1/bootstrap` → 節點列表
* `GET /api/v1/relay` → 中繼列表

### 5.3 管理員介面（Web）

* 登入（本地管理帳號，不關聯使用者身分）。
* 使用者清單、搜尋、基本欄位查看。
* 節點健康度、流量/連線數統計、版本分布。
* 配置頁：Rendezvous/Relay/TURN/限速參數。

## 6. 用戶端—桌面（Go）功能

* 建議 UI 框架：**Fyne**（純 Go、跨平台）。
* 功能：
  * 首啟導覽與備份 `K256.txt`。
  * 連線狀態指示（直連/中繼/TURN）。
  * 單聊、群聊、檔案傳輸（P2P，以流式子通道）。
  * 命令列與熱鍵（`Ctrl+K` Command Palette）。
  * 主題/外觀、插件管理、網路診斷（NAT、連線測試）。

## 7. 用戶端—Web（JS）功能

* 建議建置：Vite + 原生 JS（可選 TS），libp2p WebRTC/WebTransport。
* 功能與桌面端一致之最小子集（無本機檔案直傳，改為瀏覽器可用之 File API 流式）。

## 8. 模組化與插件機制

* 插件類型：
  1. **Transport Provider**（擴充或替換底層傳輸）
  2. **Codec/Filter**（壓縮、內容過濾）
  3. **UI Theme**（樣式包）
  4. **Commands**（新增 `/` 指令）
* 桌面端（Go）：以 `hashicorp/go-plugin`（gRPC）或 WASI 子程序方式載入；明確定義 `PluginManifest`。
* Web 端（JS）：以動態 `import()` 載入 ES module，掛載至 `window.RTC.plugins`.

## 9. 專案目錄結構（Monorepo）

```
retroterm-chat/
├─ LICENSE
├─ README.md
├─ Makefile
├─ Taskfile.yml
├─ docs/
│  ├─ prd/...
│  ├─ arch/...
│  └─ api/...
├─ proto/                  # Protobuf IDL（訊息/控制面）
│  ├─ envelope.proto
│  └─ control.proto
├─ server/                 # Go 伺服端（遵循 Go 標準布局）
│  ├─ cmd/
│  │  └─ retroterm-server/
│  │     └─ main.go
│  ├─ internal/
│  │  ├─ api/              # REST/gRPC handlers
│  │  ├─ admin/            # 管理介面（HTTP）
│  │  ├─ bootstrap/        # Rendezvous/Bootstrap
│  │  ├─ relay/            # 中繼/配額（選用）
│  │  ├─ storage/          # DB 抽象（Postgres/SQLite）
│  │  ├─ crypto/           # 伺服端必要加解密（磁碟加密）
│  │  ├─ config/           # 參數與環境讀取
│  │  ├─ logging/
│  │  ├─ metrics/
│  │  └─ version/
│  ├─ pkg/
│  │  └─ pb/               # 由 proto 產生之 Go 程式碼
│  ├─ webadmin/            # 管理前端（可獨立 Vite 專案）
│  ├─ migrations/          # DB schema 遷移
│  ├─ deployments/
│  │  ├─ docker/
│  │  └─ k8s/
│  ├─ go.mod
│  └─ go.sum
├─ clients/
│  ├─ desktop/             # Go 桌面端（Fyne）
│  │  ├─ cmd/
│  │  │  └─ retroterm/
│  │  │     └─ main.go
│  │  ├─ internal/
│  │  │  ├─ ui/            # 視圖、theme、widgets
│  │  │  ├─ p2p/           # libp2p/peer store/發現
│  │  │  ├─ crypto/        # K256/P1024/會話金鑰
│  │  │  ├─ storage/       # key.container/vault、設定
│  │  │  ├─ transport/     # 檔案傳輸、子通道
│  │  │  ├─ commands/      # / 指令架構與內建指令
│  │  │  ├─ plugins/       # 插件宿主與 ABI
│  │  │  ├─ config/
│  │  │  ├─ logging/
│  │  │  └─ telemetry/     # 選用、預設關閉
│  │  ├─ pkg/
│  │  ├─ assets/           # 字體/音效/圖示
│  │  ├─ go.mod
│  │  └─ go.sum
│  └─ web/                 # JS 網頁端（Vite）
│     ├─ public/
│     ├─ src/
│     │  ├─ app/
│     │  ├─ components/
│     │  ├─ pages/
│     │  ├─ services/      # libp2p 包裝/信令
│     │  ├─ state/         # 狀態管理（例如 Zustand/原生）
│     │  ├─ hooks/
│     │  ├─ styles/        # 終端機主題 CSS 變數
│     │  └─ plugins/       # Web 端插件註冊點
│     ├─ vite.config.js
│     └─ package.json
├─ scripts/
│  ├─ dev.sh
│  ├─ build_all.sh
│  └─ release.sh
└─ .github/
   ├─ workflows/           # CI（lint/test/build/release）
   └─ ISSUE_TEMPLATE/
```

## 10. 資料庫 Schema（伺服端）

* `users`
  * `user_id` VARCHAR(64) PK
  * `username` VARCHAR(64) UNIQUE
  * `k256_hex` CHAR(64) **not null**
  * `created_at` TIMESTAMP
  * `last_seen` TIMESTAMP
* `bootstrap_nodes`（地址、多位址、多傳輸）
* `relay_nodes`

> 伺服端磁碟層面需全盤或欄位加密；此項屬實作層安全強化，不變更對外行為。

## 11. 主要流程（時序）

### 11.1 首次啟動

1. 產生 `K256`。
2. 推導 `P1024` 並建立 `key.container`（使用 OS 安全庫加密存放 `P1024`）。
3. 以 `P1024` → `vault-key` 加密儲存 `K256` 至 `key.vault`。
4. 匯出 `K256.txt`（顯示存放路徑與校驗和）。
5. 生成 `sk_id/pk_id`，計算 `user_id`。
6. 呼叫 `POST /register` 上報 `user_id, username, k256_hex`。
7. 拉取 bootstrap/relay hints，初始化 libp2p 節點。

### 11.2 再次啟動（登入）

1. 解鎖 `key.container` → 取得 `P1024`。
2. 反向推導 `K256`（驗證 `TAG`）。
3. 生成/驗證 `sk_id/pk_id` 與 `user_id`。
4. 啟動 P2P 節點、建立 DHT、Rendezvous 會合。

### 11.3 單聊建立

1. 本端取得對方 `user_id` → 解析對方節點資訊（DHT/伺服端 hints）。
2. 直連或透過 relay。
3. 雙方以 X25519 導出 `k_sess`，交換「已認證指紋」訊息（以應用層 AEAD 加密）。
4. 傳輸 `Envelope`；收方驗證重放（`counter`）並解密。

### 11.4 群聊建立與成員變更

1. 建群端生成 `group_secret` 與 `group_id`。
2. 經由單聊分發 `group_secret` 給各成員。
3. 成員本地維護 `member_list` 與最新 `epoch`。
4. 新成員加入或成員退出 → 新 `epoch` 並重分發 `group_secret`（forward secrecy 由應用層負責重新派發）。

### 11.5 檔案傳輸

1. 以控制訊息協商子通道。
2. 直連優先，否則 relay/TURN。
3. 以同一 `k_sess`（或衍生子金鑰 `HKDF(k_sess,"file",32)`）做分段加密傳輸。

## 12. 復古終端機 UI 規格（精要）

* **主題變數**：`--crt-bg`, `--crt-scanline-alpha`, `--phosphor-primary`, `--phosphor-dim`。
* **字體**：等寬（DejaVu Sans Mono/Fira Mono）＋像素化渲染開關。
* **視覺效果**：掃描線（CSS overlay）、微閃爍（requestAnimationFrame 控制）。
* **可用命令**：`/add <user_id>`、`/msg <user_id> <text>`、`/join <name>`、`/members`、`/keys export`、`/net diag`、`/theme set <name>`。

## 13. 測試與驗收標準

* **單元測試**：crypto（K256/P1024 反向推導、AEAD 正確性）、封包編解碼、重放防護（counter 單調）。
* **整合測試**：NAT 場景（全錐/受限/對稱）、relay 回退、Web↔桌面互通。
* **壓力測試**：200 msg/s 無遺失；1GB 檔案於 relay 模式下完成傳輸。
* **安全檢查**：P1024 容器完整性（`TAG` 檢驗）、`user_id` 與 `pk_id` 一致性。
* **UI 驗收**：命令列可達、無滑鼠操作可完成常用工作流；三套主題切換即時生效。
* **管理端**：節點健康頁面 5s/次更新，能下發/移除 bootstrap/relay 節點。

## 14. 建置與發行

* **CI**：
  * Go：`golangci-lint`、`go test ./...`、`goreleaser`（桌面端產物：.msi/.dmg/.AppImage）。
  * Web：ESLint、Vitest、`vite build`。
* **容器**：伺服端提供 `Dockerfile` 與 `docker-compose.yml`（含 Rendezvous/Relay/TURN 可選服務）。
* **設定**：環境變數優先，支援 `server/config.yaml` 與 `clients/*/config.json`。

## 15. 風險與約束（客觀列示）

* 伺服器保存 `K256` 屬高敏感資料；需磁碟層加密與最小化存取控制。
* Web 端需 TURN/Relay 以對抗嚴格 NAT；需佈建基本基礎設施確保可用性。
* 群聊目前採 Sender Keys，無全自動成員重鍵排程（可後續引入 MLS）。

## 16. 里程碑（MVP → GA）

1. **M0（2 週）**：金鑰生命週期、`user_id` 生成、伺服端註冊 API、桌面端直連單聊。
2. **M1（2–3 週）**：Web 端互通、Relay/Bootstrap、群聊（Sender Keys）。
3. **M2（2 週）**：管理介面 MVP、檔案傳輸、NAT 測試矩陣。
4. **M3（GA）**：插件機制、主題系統、壓測與硬化。

## 17. 驗收清單（出廠門檻）

* 首啟只生成一次 `K256`，`P1024` 反向推導成功且可驗證 `TAG`。
* 伺服器資料僅含 `user_id/username/K256`，無訊息內容。
* 桌面/Web 相互可單聊、群聊；NAT 受限下可透過 relay 完成。
* 備份 `K256.txt` 生成且含校驗資訊；UI 有明確提醒。
* 管理介面可見使用者清單、節點健康、可下發新增/移除 bootstrap/relay。

---

### 備註（實作指引，非功能變更）

* 建議 libp2p 垃圾訊息與重放防護：`counter` + 時間窗 + peer-indexed LRU。
* 建議訊息壓縮：`zstd`（在 AEAD 前進行），由「Codec 插件」承載。

---

此 PRD 可直接用於規劃版本、建立專案骨架與啟動開發。

