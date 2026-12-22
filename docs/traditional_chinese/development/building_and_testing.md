# 建置、測試與簽署

## 前置需求

- **Go 1.23+**（模組目標為 Go 1.26）
- **Node.js 20+**
- **Wails CLI v2**（非 v3）：
  ```bash
  go install github.com/wailsapp/wails/v2/cmd/wails@latest
  ```
  > **疑難排解（`open ./build/config.yml: no such file or directory`）：** 本專案使用 **Wails v2**（`wails.json`），而 Wails v3 會尋找 `./build/config.yml`。若出現此錯誤，請執行 `which wails` 與 `wails version` 確認目前使用的是 Wails v2（而非 v3），並確保 `$(go env GOPATH)/bin` 在 `PATH` 中優先於任何 v3 執行檔。
- **僅限 Linux**：`libgtk-3-dev` 與 `libwebkit2gtk-4.0-dev`（或搭配 `-tags webkit2_41` 使用 `libwebkit2gtk-4.1-dev`）

---

## 開發與正式建置指令

```bash
# 開發模式（含熱重載）
wails dev

# macOS（Universal 通用二進位檔，支援 Apple Silicon + Intel -> build/bin/BibleMateAI.app）
wails build -platform darwin/universal -clean

# Windows（amd64 + NSIS 安裝程式）
wails build -platform windows/amd64 -nsis -clean

# Windows（arm64）
wails build -platform windows/arm64 -clean

# Linux（amd64）
wails build -platform linux/amd64 -clean

# Linux（arm64）
wails build -platform linux/arm64 -clean
```

---

## 執行測試

執行 Go 單元／整合測試，並驗證 TypeScript + Vite 前端建置：

```bash
go test ./internal/parser/ ./internal/db/ . -count=1
cd frontend && npm run build
```

亦可執行全部 Go 套件測試：
```bash
go test ./... -count=1
```

---

## macOS 程式碼簽署與公證

預設情況下，`wails build` 僅會對 `BibleMateAI.app` 進行臨時（ad-hoc）簽署，導致使用者從網路下載後會被 macOS Gatekeeper 阻擋。若要公開發佈：

### 前置需求
1. **Apple Developer Program** 會員資格（每年 \$99）。
2. 鑰匙圈中已安裝 **Developer ID Application** 憑證（`security find-identity -v -p codesigning`）。
3. 於 `account.apple.com` 產生的**應用程式專用密碼（App-Specific Password）**。

### 步驟
1. 建置 Universal 應用程式：
   ```bash
   wails build -platform darwin/universal -clean
   ```
2. 使用 Hardened Runtime 與時間戳記進行簽署：
   ```bash
   codesign --deep --force --verify --verbose \
     --timestamp \
     --options runtime \
     --sign "Developer ID Application: Your Name (TEAMID)" \
     build/bin/BibleMateAI.app
   ```
3. 使用 `ditto` 打包為暫存 zip 供公證使用：
   ```bash
   ditto -c -k --keepParent build/bin/BibleMateAI.app /tmp/BibleMateAI-notarize.zip
   ```
4. 一次性將公證憑證儲存至鑰匙圈：
   ```bash
   xcrun notarytool store-credentials "AC_PASSWORD" \
     --apple-id "your@email.com" \
     --team-id "TEAMID" \
     --password "xxxx-xxxx-xxxx-xxxx"
   ```
5. 提交公證、等待完成並釘選票證（staple）：
   ```bash
   xcrun notarytool submit /tmp/BibleMateAI-notarize.zip --keychain-profile "AC_PASSWORD" --wait
   xcrun stapler staple build/bin/BibleMateAI.app
   ```
