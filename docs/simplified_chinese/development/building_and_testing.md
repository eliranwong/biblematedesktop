# 构建、测试与签名

## 前置条件

- **Go 1.23+**（模块目标为 Go 1.26）
- **Node.js 20+**
- **Wails CLI v2**（非 v3）：
  ```bash
  go install github.com/wailsapp/wails/v2/cmd/wails@latest
  ```
  > **故障排除（`open ./build/config.yml: no such file or directory`）：** 本项目使用 **Wails v2**（`wails.json`），而 Wails v3 会查找 `./build/config.yml`。如果遇到此错误，请运行 `which wails` 和 `wails version` 确认当前使用的是 Wails v2（而非 v3），并确保 `$(go env GOPATH)/bin` 在 `PATH` 中位于任何 v3 可执行文件之前。
- **仅限 Linux**：`libgtk-3-dev` 与 `libwebkit2gtk-4.0-dev`（或搭配 `-tags webkit2_41` 使用 `libwebkit2gtk-4.1-dev`）

---

## 开发与正式构建命令

```bash
# 开发模式（含热重载）
wails dev

# macOS（Universal 通用二进制，支持 Apple Silicon + Intel -> build/bin/BibleMateAI.app）
wails build -platform darwin/universal -clean

# Windows（amd64 + NSIS 安装包）
wails build -platform windows/amd64 -nsis -clean

# Windows（arm64）
wails build -platform windows/arm64 -clean

# Linux（amd64）
wails build -platform linux/amd64 -clean

# Linux（arm64）
wails build -platform linux/arm64 -clean
```

---

## 运行测试

运行 Go 单元／集成测试，并验证 TypeScript + Vite 前端构建：

```bash
go test ./internal/parser/ ./internal/db/ . -count=1
cd frontend && npm run build
```

也可运行全部 Go 包测试：
```bash
go test ./... -count=1
```

---

## macOS 代码签名与公证

默认情况下，`wails build` 仅会对 `BibleMateAI.app` 进行临时（ad-hoc）签名，导致用户从网络下载后会被 macOS Gatekeeper 拦截。若要公开发布：

### 前置条件
1. **Apple Developer Program** 会员资格（每年 \$99）。
2. 钥匙串中已安装 **Developer ID Application** 证书（`security find-identity -v -p codesigning`）。
3. 于 `account.apple.com` 生成的**App 专用密码（App-Specific Password）**。

### 步骤
1. 构建 Universal 应用程序：
   ```bash
   wails build -platform darwin/universal -clean
   ```
2. 使用 Hardened Runtime 与时间戳进行签名：
   ```bash
   codesign --deep --force --verify --verbose \
     --timestamp \
     --options runtime \
     --sign "Developer ID Application: Your Name (TEAMID)" \
     build/bin/BibleMateAI.app
   ```
3. 使用 `ditto` 打包为临时 zip 供公证使用：
   ```bash
   ditto -c -k --keepParent build/bin/BibleMateAI.app /tmp/BibleMateAI-notarize.zip
   ```
4. 一次性将公证凭据保存至钥匙串：
   ```bash
   xcrun notarytool store-credentials "AC_PASSWORD" \
     --apple-id "your@email.com" \
     --team-id "TEAMID" \
     --password "xxxx-xxxx-xxxx-xxxx"
   ```
5. 提交公证、等待完成并装订票据（staple）：
   ```bash
   xcrun notarytool submit /tmp/BibleMateAI-notarize.zip --keychain-profile "AC_PASSWORD" --wait
   xcrun stapler staple build/bin/BibleMateAI.app
   ```
