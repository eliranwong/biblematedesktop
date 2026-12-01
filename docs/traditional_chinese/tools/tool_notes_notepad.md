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

可選用您自己的 Google Drive OAuth 憑證在多台裝置間同步 `~/biblemate/notes/`。Google 需要 OAuth 2.0 **用戶端 ID（Client ID）**與**用戶端密鑰（Client Secret）**，BibleMate AI Desktop 才能登入您的 Google 帳號並將筆記私密儲存在您的 Google Drive 應用程式專用資料夾中。

### 如何建立 Google 用戶端 ID 與用戶端密鑰

1. **建立 Google Cloud 專案**
   - 開啟 [Google Cloud Console](https://console.cloud.google.com/) 並使用您的 Google 帳號登入。
   - 點擊頁面頂端的專案選擇器，然後點擊**新增專案（New Project）**。
   - 輸入專案名稱（例如 `BibleMate Notes`），點擊**建立（Create）**，並確認頂端已選取該新專案。
2. **啟用 Google Drive API**
   - 開啟左側選單 **API 和服務 → 程式庫（APIs & Services → Library）**（或在頂端搜尋列直接搜尋）。
   - 搜尋 **Google Drive API**，點選後點擊**啟用（Enable）**。
3. **設定 OAuth 同意畫面**
   - 開啟 **API 和服務 → OAuth 同意畫面（OAuth consent screen）**（或新版控制台中的 **Google Auth Platform**）。
   - 點擊**開始（Get Started）**（或選擇**外部（External）**並點擊**建立**），填寫**應用程式名稱**（例如 `BibleMate Notes`），並在**使用者支援電子郵件**與**開發人員聯絡資訊**填入您的 Google 電子郵件。
   - 在**目標對象（Audience）**或**測試使用者（Test users）**中保持**測試中（Testing）**狀態，點擊 **+ 新增使用者（Add Users）**並加入您自己的 Google 電子郵件。*（保持測試狀態即可直接供個人帳號登入，無需送交 Google 公開驗證。）*
   - *（選用）*若您在**資料存取權 / 範圍（Data Access / Scopes）**手動新增權限範圍，請加入 `https://www.googleapis.com/auth/drive.appdata`。
4. **建立並複製用戶端 ID 與用戶端密鑰**
   - 開啟 **API 和服務 → 憑證（Credentials）**（或 **Google Auth Platform → 用戶端 / Clients**）。
   - 點擊 **+ 建立憑證 → OAuth 用戶端 ID**（或 **建立用戶端 / Create client**）。
   - 將**應用程式類型**設為**電腦版應用程式（Desktop app）**（推薦——無需手動設定重新導向 URI）。
     - *（若選擇**網頁應用程式**，請在**已授權的重新導向 URI** 中新增 `http://127.0.0.1:33355/auth`。）*
   - 輸入名稱（例如 `BibleMate Desktop`）並點擊**建立（Create）**。
   - 在彈出的視窗中複製 **用戶端 ID（Client ID）** 與 **用戶端密鑰（Client secret）**。*（日後隨時可在**憑證 / 用戶端**頁面點擊該用戶端名稱重新檢視。）*

### 在 BibleMate AI Desktop 中填入憑證並連接

1. 開啟 BibleMate AI Desktop 的**設定**，將上述數值分別貼到 **Google 用戶端 ID** 與 **Google 用戶端密鑰** 後儲存。*（也可在 `~/biblemate/biblematedesktop.json` 或 `~/biblemate/biblemateweb.config` 中填寫 `google_client_id` 與 `google_client_secret`；`google_redirect_uri` 留空即可，預設使用 `http://127.0.0.1:33355/auth`。）*
2. 在**筆記**中點擊**連接 Google Drive**（或**同步**按鈕），在瀏覽器中登入 Google 並授予權限。
3. 隨時點擊**立即同步**（或在儲存筆記後自動執行背景同步）。
4. **安全的衝突處理**：若本地與雲端在同步前各自被修改，BibleMate 會將衝突複本儲存於 `~/biblemate/notes/conflicts/`，絕不覆蓋您的心血。

---

## `.zip` 備份與匯入

- **匯出筆記 Zip**：透過系統原生儲存對話框將整個 `~/biblemate/notes/` 資料夾打包為 `.zip` 備份。
- **匯入筆記封存檔**：從 `.zip` 備份檔還原或合併筆記。
