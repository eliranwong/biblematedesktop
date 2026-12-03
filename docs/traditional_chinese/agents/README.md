# BibleMate 代理

**BibleMate 代理**是 BibleMate AI Desktop 中的統一 AI 工作區（整合並取代了網頁版的 Chat、Partner、Agent 與 Studio 模式）。隨時可從頂部工具列的**機器人圖示**、左側抽屜或工具窗格 `+` 選單開啟。

---

## 對研經的影響

無需將經文複製貼上到缺少上下文的瀏覽器聊天視窗，**BibleMate 代理**直接在您的 `~/biblemate/` 研經目錄內運作：
- **免額外 API 金鑰**：直接使用您本機已登入的 AI CLI（`agy`、`claude`、`grok`、`codex`）。
- **可點擊經文的回覆**：AI 回覆中的每處經文引用皆可點擊，直接在聖經窗格開啟。
- **感知工作區**：代理能讀寫 `~/biblemate/` 中的 Markdown 研經檔案、套用 BibleMate 的角色與技能，並將 AI 推理與即時本地資料庫查詢結合。

---

## 支援的本地 CLI

BibleMate 代理會自動從 `PATH` 與常見安裝路徑（`~/.local/bin`、`~/.grok/bin`、`/opt/homebrew/bin`、`/usr/local/bin`、`~/.nvm`）偵測已登入的 CLI：

| CLI | 名稱 | 工作區資料夾 |
|---|---|---|
| `agy` | **Antigravity** | `~/biblemate/.agents` |
| `claude` | **Claude Code** | `~/biblemate/.claude` |
| `grok` | **Grok Build** | `~/biblemate/.grok` |
| `codex` | **Codex** | `~/biblemate/.codex` |

未安裝或不可用的 CLI 會顯示為停用狀態。

### 安裝與登入

在終端機中安裝並登入以下任一 CLI，然後重新啟動 BibleMate AI Desktop（或重新開啟**代理**標籤頁）即可自動偵測：

- **Antigravity (`agy`)**
  - **下載**：[antigravity.google/download](https://antigravity.google/download)（該頁面提供不同平台的下載選項，請注意選擇 **CLI** 版本）。
  - **登入**：在終端機執行 `agy`，依提示完成登入驗證。
- **Claude Code (`claude`)**
  - **下載**：[code.claude.com/docs/en/quickstart](https://code.claude.com/docs/en/quickstart)
  - **登入**：安裝後在終端機執行 `claude`，依互動提示完成登入流程。
- **Grok Build (`grok`)**
  - **下載**：[grok.com/news/grok-build-cli](https://grok.com/news/grok-build-cli)
  - **登入**：安裝後在終端機執行 `grok`，依提示完成登入驗證。
- **Codex (`codex`)**
  - **下載**：[learn.chatgpt.com/docs/codex/cli#getting-started](https://learn.chatgpt.com/docs/codex/cli#getting-started)
  - **登入**：安裝後在終端機執行 `codex`，依提示完成登入流程。

---

## 角色、技能與斜線指令（`/`）

- **角色（Personas）與技能（Skills）**：依需要切換**角色**與**技能**選擇器以引導代理的研經視角；選項會從該 CLI 位於 `~/biblemate/` 的工作區資料夾動態載入，並支援輸入篩選。
- **斜線指令自動補全（`/`）**：在輸入框輸入 `/` 會開啟可捲動選單，列出該 CLI 工作區內的所有本地查詢、技能與指令檔。使用`向上／向下鍵`瀏覽，按 `Tab` 或 `Enter` 插入。
- **新對話**：清除目前 CLI 工作階段並展開全新對話。

---

## 即時執行面板與工作區檔案

當 CLI 執行時，三個可折疊面板會即時串流進度，並在回合結束時自動收合（隨時可重新展開）：
1. **思考獨白（Thinking Monologue）**：即時推理串流（來自 Antigravity 的對話紀錄、Grok 的訊息串流或 Codex 的推理摘要）。
2. **工具執行（Tool Execution）**：即時工具呼叫與子代理規劃步驟。
3. **系統日誌（System Log）**：CLI 執行狀態與診斷日誌。

### 互動連結與工作區瀏覽器
- **經文連結**：點擊代理回覆中的任何經文引用（例如 `Psalm 121:3–4`），即會在聖經窗格開啟。
- **檔案與網頁連結**：相對路徑檔案連結會從 `~/biblemate/` 解析並在內建工作區檔案檢視／編輯器開啟；外部網址則在預設瀏覽器開啟。
- **工作區資料夾瀏覽器**：點擊**資料夾**按鈕即可瀏覽 `~/biblemate/` 研經檔案、閱讀或編輯 Markdown，或匯出檔案。

---

## 引用文字與經文

- **引用反白文字**：在聖經窗格、研經工具、代理回覆或輸入框中反白選取任何文字，點擊**引用反白內容**（或從單節右鍵選單／搜索結果選擇**在代理中引用**）。
- **引用本節經文**：將目前選取的聖經經文插入提示詞。
- 引用的片段會在發送前以可移除的標籤顯示於輸入框上方。

---

## 即時本地查詢（無需啟動 AI CLI）

對話下方的快捷按鈕——或輸入對應的 `/` 指令——會立即查詢您本地的 `~/biblemate/data/` 資料庫，完全不消耗 AI CLI 配額：

| 指令 | 範例 | 動作 |
|---|---|---|
| `/bible` | `/bible NET John 3:16` | 載入聖經經文 |
| `/commentary` | `/commentary AIC John 3:16` | 載入註釋條目 |
| `/lexicon` | `/lexicon BDB H430` | 載入原文詞典條目 |
| `/search` | `/search NET love` | 搜尋聖經經文 |
| `/summary` | `/summary John 3` | 載入整章摘要 |
| `/analysis` | `/analysis John` | 載入書卷分析 |
| `/testimony` | `/testimony faith` | 列出或搜尋本地見證 |

任何非上述本地查詢的提示詞，皆會透過您選定的 AI CLI 串流執行。

---

## 快捷鍵

- `Ctrl + S` / `Cmd + S`：送出提示詞
- `Ctrl + Enter` / `Cmd + Enter`：送出提示詞

---

## 遠端代理伺服器（選用替代方案）

如果您不想在這台電腦安裝本地 AI CLI，或希望多台電腦共用同一部主力工作站／雲端伺服器，BibleMate AI Desktop 支援改用 **BibleMate 遠端代理伺服器**（`biblemate-server`）：

1. 開啟 **設定 → BibleMate 代理**，將模式由 **本機 CLI** 切換為 **遠端代理伺服器**。
2. 填入 **遠端代理伺服器網址**（例如 `http://192.168.1.50:33356` 或 `https://...`）與 **遠端代理權杖（選填）**，然後點擊**儲存**。
3. 開啟 **BibleMate 代理** 面板，即可直接載入並即時串流遠端伺服器上已登入的 CLI、角色設定（Personas）與技能（Skills）。

👉 **詳細架設教學：** [遠端代理伺服器設定指南](remote_agent_server.md)
