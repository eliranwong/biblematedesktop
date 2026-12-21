# BibleMate AI Desktop 繁體中文文檔

**BibleMate AI Desktop**（`BibleMateAI` / `BibleMateAI.app`）的完整文檔 —— 一款以 Go（Wails v2）與 Vue 3 + Quasar 打造的原生、本地優先、AI 驅動聖經研讀桌面應用程式。

概覽與下載連結請參閱[主 README](../../README.md)。

> [!IMPORTANT]
> **BibleMate AI Desktop** 的核心優勢在於**研經資源的深度整合**：從任何經文、整章或書卷出發，只需一次點擊即可前往聖經譯本、希伯來文／希臘文原文文本、形態學分析、原文詞典、30 多部經典聖經註釋、經文串珠、地圖、人物關係圖、本地優先 Markdown 筆記、原生 `.docx`/`.xlsx`/`.png` 匯出，以及本地 AI CLI 代理。

---

## 從何開始

| 我想要... | 請前往 |
|---|---|
| 安裝、設定資料庫並學習基礎操作 | [基礎教學](basics/README.md) |
| 了解雙窗格、標籤頁與多工具工作區 | [介面與工作區](layout/README.md) |
| 閱讀聖經譯本與原文模式（`AHGB`–`AHGB-Lin`） | [聖經與原文](bibles/README.md) |
| 使用註釋、經文串珠、形態學、語音或筆記 | [研經工具](tools/README.md) |
| 搜索經文（字面／正則／語義）、詞典、地圖或家族圖譜 | [搜索與參考](search/README.md) |
| 在 BibleMate 中使用本地 AI CLI（`agy`、`claude`、`grok`、`codex`） | [BibleMate 代理](agents/README.md) |
| 新增自訂資源、使用 `biblemate://` 深層連結或啟用本地 HTTP API | [整合與 API](integrations/README.md) |
| 調整偏好設定與 `~/biblemate/biblematedesktop.json` | [設定參考](settings/README.md) |
| 從原始碼建置、執行測試、簽署或參與貢獻 | [開發指南](development/README.md) |

---

## 使用者指南

### [基礎教學](basics/README.md)
- [快速入門與資料庫設定](basics/getting_started.md) — 首次啟動、GitHub 資料庫自動同步、離線模式、目錄結構、Ollama 語義搜索與本地 AI 代理
- [導覽、快速搜索與快捷鍵](basics/navigation_and_shortcuts.md) — 工具列、快速搜索跳轉欄、上一頁／下一頁（`Alt+Left`/`Alt+Right`）、書籤、閱讀歷史、分享連結與 QR Code
- [語言、字型與外觀](basics/languages_and_fonts.md) — 英文／繁體中文／簡體中文介面、字型縮放、希伯來文與希臘文字型、深色模式、主題色彩
- [常見問題 FAQ 與疑難排解](basics/faq.md) — macOS Gatekeeper、資料庫更新、離線使用、語義搜索與代理偵測

### [介面與工作區](layout/README.md)
- 可調整大小的雙窗格分隔線、僅聖經／雙窗格／僅工具佈局、左側抽屜選單、聖經與工具標籤頁、獨立窗格同步，以及**多工具工作區**（1–5 欄、高度縮放、內建與自訂預設佈局）

### [聖經與原文](bibles/README.md)
- [聖經譯本與閱讀器功能](bibles/bible_translations.md) — 連貫段落、標題、詩體縮排、紅字標示、腳註、次經／新約書卷清單、經文螢光標記、右鍵選單與匯出
- [原文聖經模式（`AHGB`、`AHGB-Int`、`AHGB-Par`、`AHGB-Dis`、`AHGB-Lin`）](bibles/original_language_bibles.md) — 原文閱讀、逐字直譯、原文平行、語篇分析與語言學模式，懸停提示、發音語音與雙向聯動高亮

### [研經工具](tools/README.md)
- [聖經註釋](tools/tool_commentary.md) — 30+ 經典註釋書、AI 註釋、常用列、直接語法、可點擊經文與腳註
- [書卷分析](tools/tool_analysis.md) — 66 卷書十段結構分析
- [整章摘要](tools/tool_summary.md) — 簡潔的 AI 整章概覽與章節導覽
- [經文串珠](tools/tool_xrefs.md) — ScrollMapper 串珠展開與書卷／章節分佈長條圖（支援 PNG 匯出）
- [經文寶庫 (TSKe)](tools/tool_treasury.md) — 經典逐詞經文串珠與人物／地點／Strong's 連結
- [單詞形態學分析](tools/tool_morphology.md) — 希伯來文／希臘文逐詞文法解析卡、詞性篩選與詞典連結
- [索引與詞彙表](tools/tool_indexes.md) — 書卷、整章與單節索引、人物關係圖、整章地圖與 `1x` 孤例詞／`2-3x` 罕見詞標記
- [整章與單節譯本對照](tools/tool_comparison.md) — 固定表頭整章對照（支援中英文逐詞差異高亮）與最多 6 譯本單節對照
- [聖經語音與廣播](tools/tool_audio_podcast.md) — 數字排序章節語音、BHS5/OGNT 逐詞播放、倍速／循環與 `.m3u` 廣播
- [時間軸、時序、讀經計畫與參考書](tools/tool_timelines_chronology_reading.md) — 互動式 SVG 時間軸、BCE/CE 聖經時序、365 天讀經計畫與 `.book` 參考書庫
- [筆記、筆記本與同步](tools/tool_notes_notepad.md) — 本地優先 Markdown 筆記、全局筆記本、即時經文連結、Google Drive 雙向同步與 `.zip` 備份
- [詞彙查詢與離線發音（TTS）](tools/tool_word_lookup.md) — 離線英文（WordNet）與中文（萌典／CC-CEDICT）查詞、口音設定、各平台 TTS 設定（macOS／Windows／Linux／手機）與疑難排解

### [搜索與參考](search/README.md)
- [聖經經文搜索](search/verse_search.md) — 字面、正則表達式與語義搜索（Ollama）、範圍前綴、研經代碼、分佈圖、詞彙差異對比與匯出
- [研經與參考資料搜索](search/study_and_reference_search.md) — 應許、平行經文、主題、字典、百科全書、原文詞典、人物、地點、名字（2,619+）、關係圖譜、地圖與旅程地圖

### [BibleMate 代理](agents/README.md)
- 整合 `agy`、`claude`、`grok`、`codex` 的統一 AI 工作區，支援角色（Personas）、技能（Skills）、`/` 斜線指令、引用經文、即時思考／工具／系統面板、工作區檔案編輯器與即時本地查詢

### [整合與 API](integrations/README.md)
- [資源整合概覽](integrations/README.md) — 右鍵選單、資源地圖與一鍵跨工具工作流
- [自訂資源（`~/biblemate/data_custom/`）](integrations/custom_resources.md) — 新增自訂聖經、註釋、參考書、子句與語音
- [深層連結（`biblemate://`）與本地 HTTP API](integrations/deep_links_and_local_api.md) — 深層連結參數、QR Code、單實例路由、REST 端點（`127.0.0.1:33355`）

### [設定參考](settings/README.md)
- 設定對話框所有選項、應用程式內更新與 `~/biblemate/biblematedesktop.json` 完整說明

---

## 開發者指南

### [開發指南](development/README.md)
- [系統架構](development/architecture.md) — Go（Wails v2）+ Vue 3 + Quasar + Pinia、媒體伺服器與資產中介軟體、純 Go SQLite 與匯出器、單實例與自動更新
- [專案結構](development/project_structure.md) — 後端（`main.go`、`app.go`、`internal/*`）與前端（`src/*`）目錄結構
- [資料存取、綁定與擴充](development/data_and_api.md) — SQLite 連線池、`app.go` Wails 綁定、查詢引擎、新增工具與多語系翻譯包
- [建置、測試與簽署](development/building_and_testing.md) — `wails dev`、跨平台正式建置、測試執行與 macOS 程式碼簽署及公證
