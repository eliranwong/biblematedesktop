# 筆記、筆記本與 Google Drive 同步

**BibleMate AI Desktop** 對您的個人研經筆記採用**本地優先（Local-First）**設計：每則筆記都以標準 **Markdown（`.md`）** 檔案儲存在您電腦上的 `~/biblemate/notes/`，並可選用 Google Drive 雙向同步與 `.zip` 備份封存。

---

## 對研經的影響

您的亮光、講道大綱與靈修筆記完全屬於您自己：
- **持久通用的純 Markdown 格式**：即使在 BibleMate 之外，您的筆記依然是乾淨的 `.md` 檔案，方便閱讀、搜尋或備份。
- **支援經文自動連結**：筆記中寫下的任何經文出處（例如 `John 3:16` 或 `Rom 8:28`）在預覽模式下會自動成為可點擊連結，助您建立個人化的跨經文研經庫。

---

## 筆記（`Notes`）與筆記本（`Notepad`）

### 單節、整章與書卷筆記（`Notes`）
- **三種範圍**：在目前經文的**單節**、**整章**與**書卷**筆記之間無縫切換。
- **筆記標記**：已有筆記的經節與書卷會在聖經閱讀器中顯示圖示標記。
- **搜尋全部筆記**：搜尋 `~/biblemate/notes/` 內的所有筆記檔案，並直接跳轉至對應經文。
- **即時經文連結**：預覽模式下的經文連結點擊後會在聖經窗格開啟。

### 全局筆記本（`Notepad`）
- 常駐的通用 Markdown 草稿本（`notepad.md`），適合整理講道大綱、禱告事項、主題研究或貼上 BibleMate 代理的回覆。

---

## Google Drive 雙向同步

可選用您自己的 Google Drive OAuth 憑證在多台裝置間同步 `~/biblemate/notes/`：
1. 開啟**設定 → 筆記／同步**（或筆記工具列的**同步**按鈕）。
2. 在 `~/biblemate/biblematedesktop.json`（或 `~/biblemate/biblemateweb.config`）填入 `google_client_id`、`google_client_secret` 與 `google_redirect_uri`。
3. 點擊**連接 Google Drive** 透過 OAuth2 完成授權。
4. 隨時點擊**立即同步**（或在儲存筆記後自動執行背景同步）。
5. **安全的衝突處理**：若本地與雲端在同步前各自被修改，BibleMate 會將衝突複本儲存於 `~/biblemate/notes/conflicts/`，絕不覆蓋您的心血。

---

## `.zip` 備份與匯入

- **匯出筆記 Zip**：透過系統原生儲存對話框將整個 `~/biblemate/notes/` 資料夾打包為 `.zip` 備份。
- **匯入筆記封存檔**：從 `.zip` 備份檔還原或合併筆記。
