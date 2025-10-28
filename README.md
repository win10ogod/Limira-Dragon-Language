# Limira Dragon Language (RetroTerm Chat)

Limira Dragon Language 是一個以去中心化與 P2P 為核心設計理念的匿名聊天工具。本倉庫提供伺服端、桌面端與網頁端的單一 Monorepo 結構，並依循產品需求文件（PRD）中所定義的模組化架構、金鑰生命週期以及 UI 風格要求。

## 專案總覽

- **伺服端 (Go)**：提供最小化的註冊與節點協助服務，並內建管理員介面。
- **桌面端 (Go/Fyne)**：跨平台客戶端，負責金鑰管理、P2P 溝通與復古終端機介面。
- **網頁端 (Vite + JS)**：提供瀏覽器使用者介面與 WebRTC/WebTransport 的 P2P 連線。
- **Proto 定義**：集中管理應用層封包格式與控制面通訊協定。
- **文件**：PRD、架構設計與 API 文件入口。

## Monorepo 目錄結構

```
retroterm-chat/
├─ README.md
├─ docs/
├─ proto/
├─ server/
├─ clients/
├─ scripts/
└─ .github/
```

詳盡的目錄與檔案說明可見於各子目錄的 `README.md` 或 `docs` 內的相關文件。

## 起始工作流程

1. 閱讀 [`docs/prd/limira-dragon-language-prd.md`](docs/prd/limira-dragon-language-prd.md) 了解完整需求。
2. 依據 `proto/` 內的 Protobuf 定義產生對應的程式碼。
3. 在伺服端與客戶端模組中實作對應的金鑰生命週期、P2P 溝通與 UI 功能。
4. 透過 `scripts/` 中的腳本或 Makefile/Taskfile 建置、測試與發佈。

## 後續計畫

- 依照 PRD 定義的里程碑（M0–M3）逐步完成金鑰流程、P2P 群聊、管理介面與插件系統。
- 建置 CI/CD 工作流程，涵蓋 Go Lint/Test、Web Lint/Test 與多平台封裝。
- 強化文件（架構、API、部署）與自動化測試矩陣，確保專案品質。

