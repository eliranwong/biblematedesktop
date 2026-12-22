# 資料存取、綁定與擴充

---

## SQLite 連線池與記憶體查詢（`internal/db/`）

- `internal/db/pool.go` 管理 `~/biblemate/data/` 與 `~/biblemate/data_custom/` 下 `.bible`、`.commentary`、`.lexicon`、`.book`、`.clause`、`morphology.sqlite`、`images.sqlite`、`study_titles.sqlite`（取代舊版 2.2 GB 的 `vectors/*.db` 標題表）與 `lookup/*.sqlite` 的並行讀取存取。
- `internal/db/tooltips.go` 提供 2 毫秒內的記憶體查詢，支援希伯來文／希臘文形態學與 Strong's 詞典。
- `internal/db/fuzzy.go` 提供基於 `study_titles.sqlite`（由 `scripts/build_study_titles_sqlite.py` 建置）的離線模糊（Damerau-Levenshtein＋字元 trigram）、聖經發音正規化與 WordNet 詞形／同義詞回退搜索。
- `internal/db/smart_search.go` 提供離線**智能聖經搜索**：以記憶體倒排索引（含 CJK 雙字 bigram）、`english.sqlite`（WordNet）的英文詞形／同義詞與古英語擴展、`chinese.sqlite`（萌典）的中文同義詞與繁簡互通擴展，並結合 Okapi BM25 與多概念覆蓋加權排序。
- `internal/db/original_lookup.go` 提供離線**希伯來文與希臘文詞彙查詢**（`LookupOriginalWord`，並於開啟原文聖經時透過 `WarmOriginalIndex`／`WarmOriginalLookup` 於背景預熱）：以延遲建置並依檔案 `mtime` 自動更新的記憶體索引讀取 `morphology.sqlite`（MT＋NT）與 `morphologyLXX.sqlite`（LXX，與 NT 合併並含 LXX 中文釋義），支援希臘文多調重音／詞尾 `ς` 正規化、希伯來文吟誦符號／元音剝除，以及 1–2 個希伯來文不可分前綴（`ו`、`ה`、`ב`、`ל`、`כ`、`מ`、`ש`）自動拆解。
- `internal/db/word_study.go` 提供一鍵**原文字詞研經（Original Word Study）**（`GetWordStudy`），彙整任何 Strong's／ETCBC／LXX 編號或希伯來文／希臘文字詞的譯詞分佈、書卷分佈、形態學分佈，以及透過 `mapping_BHSA_LXX.sqlite`（`hebrew_to_greek_main`／`greek_main_to_hebrew`，`Conf >= 50`）計算的 **MT ↔ LXX 對應詞**，由延遲載入的 `WordStudyTool.vue`（`wordstudy:::H2617`）呈現。
- `internal/tts/`（`tts.go`、`download.go`）提供 `SpeakEnglish`、`SpeakChinese` 與 `SpeakOriginal`（`hebrew`／`greek`，發音前透過 `PrepareOriginalForTTS` 清除希伯來文吟誦符號並將多調希臘文轉為單調）。在 Linux 上，`EnsureLinuxModel` 會按需自動下載 Piper 模型（`en_US-lessac-high`、`en_GB-cori-high`、`zh_CN-huayan-medium`、`he_IL-saspeech-medium`、`el_GR-rapunzelina-medium`）與 Sherpa-ONNX（`vits-cantonese-hf-xiaomaiiwn`）至 `~/biblemate/data/tts/`。

### `morphology.sqlite` 與 `morphologyLXX.sqlite` 必須保留的欄位

**智能聖經搜索**（`internal/db/smart_search.go`）與**希伯來文／希臘文詞彙查詢**（`internal/db/original_lookup.go`）皆直接查詢 `morphology` 資料表，並在檔案修改時間變更時自動重建快取。更新或重新建置這兩個資料庫時，**務必保留資料表名稱 `morphology` 與以下欄位**：

| 資料庫 | 必須保留的欄位 | 用途 |
|---|---|---|
| **`morphology.sqlite`** | `Book`, `Chapter`, `Verse`, `Word`, `Lexeme`, `LexicalEntry` | **智能聖經搜索**（`Book <= 39` 視為 MT 希伯來文、`Book >= 40` 視為 NT 希臘文；比對 `LexicalEntry` 的 Strong's／ETCBC 編號與 `Lexeme`/`Word` 原文字詞）與**原文詞彙查詢** |
| **`morphology.sqlite`** | `Transliteration`, `Pronunciation`, `Gloss`, `Interlinear`, `Morphology` | **希伯來文／希臘文詞彙查詢**顯示（查詢時使用 `COALESCE` 相容空值，但保留才能顯示完整音譯、發音、釋義與形態學解析） |
| **`morphologyLXX.sqlite`** | `Word`, `Lexeme`, `Transliteration`, `Pronunciation`, `Interlinear`, `LiteralTranslation`, `InterlinearChinese`, `Morphology`, `LexicalEntry` | **希臘文詞彙查詢**（將 LXX 條目與 NT 合併，並透過 `InterlinearChinese` 提供中文釋義；`Interlinear` 為空時以 `LiteralTranslation` 回退） |

> [!IMPORTANT]
> 若重新命名 `morphology` 資料表或刪除／改名上述欄位，`LookupOriginalWord` 或智能搜索的原文比對將會失效。請在 `morphology.sqlite` 中維持標準書卷編號（`1–39` 舊約、`40–66` 新約）。
- `internal/install/modules.go` 提供**動態可選／按需下載模組管理**（桌面版與行動版皆啟用 `SelectiveMode: true`）。清單直接從 GitHub Git Trees API 動態取得（公開倉庫 `eliranwong/biblematedata` 與設有開發者權杖時的私有倉庫 `accordbible/data_custom`），無需硬編碼模組名單：
  - `ClassifyDataArchive(rel)` 定義**核心資料**（`bibles/NET.bible`、`bibles/KJV.bible`、`commentaries/cAIC.commentary` 以及所有非模組路徑如 `data/*`、`lexicons/*`、`lookup/*`、`clauses/*`、`original/*`、頂層研經 `.sqlite`）與**可選資料**（其他所有 `bibles/*`、`commentaries/*`、`books/*`，以及自訂倉庫中的所有 `bibles/*`、`commentaries/*`、`books/*`）；`IsLegacyVectorArchive` 一律略過舊版 `vectors/*`。
  - 初次同步與**檢查資料更新**一律下載／更新核心資料，對可選模組則僅更新**已安裝**的項目；未安裝的可選模組會在開啟時透過 `EnsureModuleInstalled` 自動按需下載並透過 `module-progress` 推送進度通知，或於 **設定 → 管理模組**（`ListAvailableModules`、`InstallModule`、`UninstallModule`）手動管理。註釋書同時相容不帶或帶有 `c` 前綴的檔名（例如 `CBSC` 與 `cCBSC.commentary`）。

---

## Wails 綁定（`app.go`）

`app.go`（以及 `app_update.go`、`journey_map.go`、`playlist.go`、`workspace_files.go`）中 `*App` 的每個匯出方法都會由 Wails 綁定至前端（`frontend/wailsjs/go/main/App`）。
> [!NOTE]
> `main.go` 呼叫了 `keepWailsMethods()`，確保 Go 連結器保留透過反射呼叫的 `App` 方法。

主要方法群組：
- **設定與資源**：`GetSettings`、`SaveSettings`、`GetResources`、`RescanResources`、`GetTranslations`
- **聖經與搜索**：`GetBibleChapterHTML`、`GetBibleChapterVerses`、`CompareVerse`、`SearchBible`、`SearchBibleAll`、`GetTooltipData`
- **研經工具**：`GetCommentary`、`GetCommentarySpan`、`GetMorphology`、`GetXrefs`、`GetTSKE`、`GetChapterIndexes`、`GetBookIndexes` 等
- **筆記與匯出**：`GetNote`、`SaveNote`、`GetNotepad`、`SaveNotepad`、`ConnectGoogleDrive`、`SyncNotesNow`、`ExportTXT`、`ExportDOCX`、`ExportXLSX`、`SavePNG`
- **代理**：`GetAgentBackends`、`GetAgentCatalog`、`StreamWorkspacePrompt`、`RunAgentLookup`

---

## 查詢引擎（`internal/api/query_engine.go`）

三冒號查詢引擎同時驅動**快速搜索欄**與選用的**本地 HTTP API**（`/api/data`、`/api`）。它解析 `keyword:::options:::query` 字串，並分派至與 GUI 相同的 `internal/db` 與 `internal/parser` 函式。

---

## 新增研經工具步驟

1. **後端**：在 `internal/db/` 加入查詢函式，並在 `app.go` 暴露 `*App` 方法（視需要於 `internal/api/query_engine.go` 加入對應 `case`）。
2. **前端元件**：在 `frontend/src/components/tools/` 建立 Vue 元件（接收作用中標籤頁屬性，並在同步開啟時響應 `store.currentBook/Chapter/Verse`）。
3. **註冊工具**：將工具 ID 與標籤加入 `frontend/src/utils/toolMenu.ts`（`toolOptions`、`toolLabel`），並在 `App.vue` / `MultiTool.vue` 中接線。
4. **多語系翻譯**：在 `internal/i18n/translations_data.json` 加入英文、繁體中文（`tc`）與簡體中文（`sc`）字串。

---

## 動態語音目錄與自訂資料（`internal/install/`）

- **公開語音目錄（`audio_catalog.json`）**：託管於 `eliranwong/biblematedata` 根目錄（`audio` 陣列包含 `{ label, module, repo, folder }`）。`RefreshPublicAudioCatalog` 會在執行期擷取並快取至 `data/.audio_catalog.json`（離線時回退至內建 `audioCatalog`），無需重新發佈應用程式即可增改公開語音倉庫。
- **私有 `data_custom` 與自訂語音（`custom_catalog.json`）**：託管於 `accordbible/data_custom`，透過選用的唯讀 GitHub Fine-grained PAT（`developer_data_token`，權限 `Contents: Read-only`）並經由 `install.WithToken(ctx, token)` 作用域傳遞存取權限。
  - `VerifyDeveloperDataToken`（`VerifyCustomAccess`）負責驗證倉庫讀取權限並進行 5 分鐘記憶體快取；跨網域重新導向時自動移除 `Authorization` 標頭。
  - `syncCustomData` 依據 `data_custom/.manifest.json` 執行含可用空間檢查的 SHA 增量同步，並將 `custom_catalog.json` 快取至 `data_custom/.custom_catalog.json`。
  - 下載的私有語音存放於 `data_custom/audio/bibles/<module>/<folder>`，僅在權杖驗證通過時合併進 `ListBibleAudio`、`ResolveBibleAudioLabel`、`EstimateBibleAudio` 與 `InstallBibleAudio`。

### 逐步建立 `data_custom` 專用 Fine-grained PAT（開發者指南）

只需建立**一個 Fine-grained Personal Access Token（PAT）**（優於 Classic PAT），即可同時唯讀存取 `accordbible/data_custom` 以及組織下所有獨立的私有語音倉庫：

1. 使用已加入 `accordbible` 組織（且具備私有倉庫唯讀權限）的 GitHub 帳號登入。
2. 前往 **Settings → Developer settings → Personal access tokens → Fine-grained tokens**（`https://github.com/settings/personal-access-tokens/new`），點擊 **Generate new token**。
3. 填寫 **Token name**（例如 `BibleMate data_custom read-only`）並選擇 **Expiration**（有效期限）。
4. 在 **Resource owner** 中選擇組織 **`accordbible`**。
5. 在 **Repository access** 中選擇 **All repositories**（建議，讓同一權杖涵蓋 `data_custom` 與所有私有語音倉庫），或選擇 **Only select repositories** 並勾選 `data_custom` 及所需語音倉庫。
6. 展開 **Permissions → Repository permissions**，設定：
   - **Contents**：**Read-only**
   - **Metadata**：**Read-only** *（自動勾選）*
7. 點擊 **Generate token** 並複製產生的權杖（以 `github_pat_` 開頭）。
8. 在 BibleMate 中開啟 **設定 → 資料 → 開發者資料權杖**，貼上該權杖並移出輸入框（或儲存設定）。應用程式會自動驗證權限；通過後，**檢查資料更新**與**更多語音**將自動包含 `data_custom` 及私有語音倉庫。

> [!NOTE]
> 組織管理員需於 **Organization Settings → Personal access tokens → Settings** 中允許使用 Fine-grained PAT。將成員移出組織後，其權杖將立即失去後續下載權限。

---

## 重建詞彙查詢資料庫（`~/biblemate/data/lookup/`）

離線詞彙查詢所使用的 SQLite 資料庫（`english.sqlite` 與 `chinese.sqlite`）皆可透過 `scripts/` 中的 Python 腳本重複建置。每當上游資料更新時，重新執行對應腳本並重新打包發布即可。

### 前置需求
- Python 3.10+（僅使用標準函式庫，無需額外 `pip` 套件）
- `opencc` 命令列工具（合併聖經專名時用於繁轉簡）：
  - macOS：`brew install opencc`
  - Ubuntu／Debian：`sudo apt install opencc`

### 1. 重建 `english.sqlite`（WordNet ＋ 聖經專名）

1. **建置 WordNet 基底**（來源：[Open English WordNet (OEWN) Plus](https://en-word.net/downloads) 的 WN-LMF `.xml.gz` 與 WNDB `.zip`）：
   ```bash
   python3 scripts/build_wordnet_sqlite.py \
     --xml /path/to/oewn-2026-plus.xml.gz \
     --zip /path/to/oewn-2026-plus.zip \
     --out ~/biblemate/data/lookup/english.sqlite
   ```
2. **合併（或重新合併）聖經專名**（來源：[accordbible/bible-names](https://github.com/accordbible/bible-names) 的 `v3_additional_features` 與 `rebuild_v2_with_v3_fixes_applied/name_master.tsv`）：
   ```bash
   python3 scripts/merge_bible_names_into_english_sqlite.py \
     --src-db ~/biblemate/data/lookup/english.sqlite \
     --out-db ~/biblemate/data/lookup/english.sqlite \
     --features-dir /path/to/bible-names/v3_additional_features \
     --master-tsv /path/to/bible-names/rebuild_v2_with_v3_fixes_applied/name_master.tsv
   ```
   - 此步驟具**冪等性**：僅會重建 `bible_names` 與 `bible_name_aliases` 資料表（保留 WordNet 資料表），以 `opencc -c t2s.json` 自動生成簡體中文欄位，並重建索引與執行 `VACUUM`。
   - 若僅更新 `bible-names`，只需重跑步驟 2 即可。

### 2. 重建 `chinese.sqlite`（萌典 ＋ CC-CEDICT）

下載最新 [CC-CEDICT](https://www.mdbg.net/chinese/dictionary?page=cedict)（`cedict_1_0_ts_utf-8_mdbg.txt.gz`）與 [萌典（MOEDict）](https://github.com/g0v/moedict-data)（`dict-revised.json.xz` 或 `.json`），然後執行：
```bash
python3 scripts/build_chinese_dict_sqlite.py \
  --cedict /path/to/cedict_1_0_ts_utf-8_mdbg.txt.gz \
  --moedict /path/to/dict-revised.json.xz \
  --out ~/biblemate/data/lookup/chinese.sqlite
```

### 3. 驗證
執行 Go 查詢單元測試以驗證重建結果：
```bash
go test -v ./internal/db/... -run "TestLookup"
```
