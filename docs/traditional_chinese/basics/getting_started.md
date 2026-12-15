# 快速入門與資料庫設定

**BibleMate AI Desktop** 是一款原生、本地優先的桌面應用程式。與需要另行安裝伺服器的網頁版或 Python 環境不同，BibleMate AI Desktop 會在啟動時自動檢查並準備好所需的資料庫，安裝完成後即可完全離線使用。

---

## 自動資料庫設定運作方式

每次啟動時（當設定中的**啟動時檢查資料庫更新**開啟時）：

1. **自動檢查**：BibleMate AI Desktop 會檢查 `~/biblemate/data/`（或您在設定中指定的自訂資料夾），並將已安裝檔案與 GitHub 發佈清單比對。
2. **下載與解壓縮**：
   - 自動下載並解壓縮缺少的聖經資料庫、註釋模組、原文詞典、廣播播放清單、預設聖經語音（`NET`、`AHGB`、`BHS5`、`OGNT`）以及代理工作區。
   - 新壓縮檔會先安全解壓縮，再取代舊檔案。
   - 更新代理工作區時，您的個人**筆記**（`~/biblemate/notes/`）、**設定**（`~/biblemate/biblematedesktop.json`）與自訂 **`data_custom/`** 資料夾都會完整保留。
3. **既有使用者免重複下載**：若您先前已安裝過 `biblemateweb` 或 `UniqueBible`，在沒有 `.installed_manifest.json` 的情況下，BibleMate AI Desktop 會自動辨識並記錄既有檔案，不會重複下載。
4. **離線模式**：若無法連線至 GitHub 且本地資料庫已存在，應用程式會直接使用本地檔案正常啟動。
5. **自訂資料夾**：啟動時會自動建立 `~/biblemate/data_custom/` 下的子目錄，方便您隨時放入自訂模組。

您隨時可在**設定 → 檢查資料庫更新**手動執行檢查，或透過**設定 → 更多聖經語音**下載其他譯本的語音。

---

## 目錄結構（`~/biblemate/`）

預設情況下，BibleMate AI Desktop 將所有資料、筆記與設定儲存在 `~/biblemate/`：

| 路徑 | 用途 |
|---|---|
| `~/biblemate/data/` | 核心 SQLite 資料庫（`.bible`、`.clause`、`.commentary`、`.lexicon`、`.book`、`morphology.sqlite`、`images.sqlite`、`vectors/*.db`、`audio/`、`podcast/`） |
| `~/biblemate/data_custom/` | 您自訂的聖經、註釋、參考書、子句與語音檔案 |
| `~/biblemate/notes/` | 本地優先的 Markdown 單節、整章、書卷筆記與全局 `notepad.md`（`notes/conflicts/` 存放同步衝突備份） |
| `~/biblemate/biblematedesktop.json` | 桌面應用程式偏好設定、書籤、閱讀歷史、經文螢光標記、讀經計畫進度、佈局狀態與 Google Drive 憑證 |
| `~/biblemate/.installed_manifest.json` | 記錄已安裝的 GitHub 資料庫版本，用於增量更新 |
| `~/biblemate/biblemateweb.config` | 共用網頁設定（僅當 `biblematedesktop.json` 中的兩個 Google 欄位為空時，才會讀取此處的憑證） |

---

## 研經入門第一步

1. **開啟經文**：點擊上方工具列的**書卷／章／節**選擇器（或在**快速搜索**欄輸入 `John 3:16` 或 `約 3:16` 後按 `Enter`）。
2. **開啟平行譯本或研經工具**：使用右側的**工具窗格**（切換標籤頁、點擊 `+` 或左側抽屜選單），開啟**聖經註釋**、**經文串珠**、**單詞形態學分析**或第二本聖經譯本。
3. **懸停查看原文**：將聖經窗格切換為 `AHGB-Int`、`AHGB`、`AHGB-Par`、`AHGB-Dis` 或 `AHGB-Lin`，將滑鼠移至任何希伯來文或希臘文單詞上方，即可查看文法解析、Strong's 編號、詞義與發音語音。
4. **撰寫本地筆記**：在工具窗格開啟**筆記**，以 Markdown 記錄單節、整章或書卷心得，內含的經文引用會自動成為可點擊連結。

---

## 選用：啟用語義搜索

語義搜索使用儲存在 `~/biblemate/data/vectors/*.db` 的本地向量嵌入，依*語義*而非僅靠關鍵字排序經文與研經條目。啟用步驟：

1. 安裝 [Ollama](https://ollama.com/download)。
2. 下載多語言嵌入模型：
   ```bash
   ollama pull paraphrase-multilingual
   ```
3. 在**經文**、**字典**、**百科全書**、**主題**、**人物**、**地點**、**應許**、**平行經文**或**名字**中進行語義搜索時，請確保 Ollama 正在運行。

---

## 選用：啟用 BibleMate 代理

**BibleMate 代理**直接整合您本機已登入的 AI CLI：
- **Antigravity**（`agy`）
- **Claude Code**（`claude`）
- **Grok Build**（`grok`）
- **Codex**（`codex`）

只需在終端機安裝並登入上述任一 CLI，BibleMate AI Desktop 會自動從 `PATH` 及常見路徑（`~/.local/bin`、`~/.grok/bin`、`/opt/homebrew/bin`、`/usr/local/bin`、`~/.nvm`）偵測，無需在 BibleMate 內額外設定 API 金鑰。
