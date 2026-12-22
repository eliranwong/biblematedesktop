# 数据访问、绑定与扩展

---

## SQLite 连接池与内存查询（`internal/db/`）

- `internal/db/pool.go` 管理 `~/biblemate/data/` 与 `~/biblemate/data_custom/` 下 `.bible`、`.commentary`、`.lexicon`、`.book`、`.clause`、`morphology.sqlite`、`images.sqlite`、`study_titles.sqlite`（替代旧版 2.2 GB 的 `vectors/*.db` 标题表）与 `lookup/*.sqlite` 的并发读取访问。
- `internal/db/tooltips.go` 提供 2 毫秒内的内存查询，支持希伯来文／希腊文形态学与 Strong's 词典。
- `internal/db/fuzzy.go` 提供基于 `study_titles.sqlite`（由 `scripts/build_study_titles_sqlite.py` 构建）的离线模糊（Damerau-Levenshtein＋字符 trigram）、圣经发音归一化与 WordNet 词形／同义词回退搜索。
- `internal/db/smart_search.go` 提供离线**智能圣经搜索**：使用内存倒排索引（含 CJK 双字 bigram）、`english.sqlite`（WordNet）的英文词形／同义词与古英语扩展、`chinese.sqlite`（萌典）的中文同义词与繁简互通扩展，并结合 Okapi BM25 与多概念覆盖加权排序。
- `internal/db/original_lookup.go` 提供离线**希伯来文与希腊文词汇查询**（`LookupOriginalWord`，并在打开原文圣经时通过 `WarmOriginalIndex`／`WarmOriginalLookup` 在后台预热）：使用延迟构建并按文件 `mtime` 自动更新的内存索引读取 `morphology.sqlite`（MT＋NT）与 `morphologyLXX.sqlite`（LXX，与 NT 合并并含 LXX 中文释义），支持希腊文多调重音／词尾 `ς` 归一化、希伯来文吟诵符号／元音剥除，以及 1–2 个希伯来文不可分前缀（`ו`、`ה`、`ב`、`ל`、`כ`、`מ`、`ש`）自动拆解。
- `internal/db/word_study.go` 提供一键**原文字词研经（Original Word Study）**（`GetWordStudy`），汇总任何 Strong's／ETCBC／LXX 编号或希伯来文／希腊文字词的译词分布、书卷分布、形态学分布，以及通过 `mapping_BHSA_LXX.sqlite`（`hebrew_to_greek_main`／`greek_main_to_hebrew`，`Conf >= 50`）计算的 **MT ↔ LXX 对应词**，由延迟加载的 `WordStudyTool.vue`（`wordstudy:::H2617`）呈现。
- `internal/tts/`（`tts.go`、`download.go`）提供 `SpeakEnglish`、`SpeakChinese` 与 `SpeakOriginal`（`hebrew`／`greek`，发音前通过 `PrepareOriginalForTTS` 清除希伯来文吟诵符号并将多调希腊文转为单调）。在 Linux 上，`EnsureLinuxModel` 会按需自动下载 Piper 模型（`en_US-lessac-high`、`en_GB-cori-high`、`zh_CN-huayan-medium`、`he_IL-saspeech-medium`、`el_GR-rapunzelina-medium`）与 Sherpa-ONNX（`vits-cantonese-hf-xiaomaiiwn`）到 `~/biblemate/data/tts/`。

### `morphology.sqlite` 与 `morphologyLXX.sqlite` 必须保留的字段

**智能圣经搜索**（`internal/db/smart_search.go`）与**希伯来文／希腊文词汇查询**（`internal/db/original_lookup.go`）均直接查询 `morphology` 数据表，并在文件修改时间变化时自动重建缓存。更新或重新构建这两个数据库时，**务必保留数据表名称 `morphology` 与以下字段**：

| 数据库 | 必须保留的字段 | 用途 |
|---|---|---|
| **`morphology.sqlite`** | `Book`, `Chapter`, `Verse`, `Word`, `Lexeme`, `LexicalEntry` | **智能圣经搜索**（`Book <= 39` 视为 MT 希伯来文、`Book >= 40` 视为 NT 希腊文；匹配 `LexicalEntry` 的 Strong's／ETCBC 编号与 `Lexeme`/`Word` 原文字词）与**原文词汇查询** |
| **`morphology.sqlite`** | `Transliteration`, `Pronunciation`, `Gloss`, `Interlinear`, `Morphology` | **希伯来文／希腊文词汇查询**显示（查询时使用 `COALESCE` 兼容空值，但保留才能显示完整音译、发音、释义与形态学解析） |
| **`morphologyLXX.sqlite`** | `Word`, `Lexeme`, `Transliteration`, `Pronunciation`, `Interlinear`, `LiteralTranslation`, `InterlinearChinese`, `Morphology`, `LexicalEntry` | **希腊文词汇查询**（将 LXX 条目与 NT 合并，并通过 `InterlinearChinese` 提供中文释义；`Interlinear` 为空时以 `LiteralTranslation` 回退） |

> [!IMPORTANT]
> 若重命名 `morphology` 数据表或删除／改名上述字段，`LookupOriginalWord` 或智能搜索的原文匹配将会失效。请在 `morphology.sqlite` 中保持标准书卷编号（`1–39` 旧约、`40–66` 新约）。
- `internal/install/modules.go` 提供**动态可选／按需下载模块管理**（桌面版与移动版均启用 `SelectiveMode: true`）。清单直接从 GitHub Git Trees API 动态获取（公开仓库 `eliranwong/biblematedata` 与配置开发者令牌时的私有仓库 `accordbible/data_custom`），无需硬编码模块列表：
  - `ClassifyDataArchive(rel)` 定义**核心数据**（`bibles/NET.bible`、`bibles/KJV.bible`、`commentaries/cAIC.commentary` 以及所有非模块路径如 `data/*`、`lexicons/*`、`lookup/*`、`clauses/*`、`original/*`、顶层研经 `.sqlite`）与**可选数据**（其他所有 `bibles/*`、`commentaries/*`、`books/*`，以及自定义仓库中的所有 `bibles/*`、`commentaries/*`、`books/*`）；`IsLegacyVectorArchive` 一律跳过旧版 `vectors/*`。
  - 初次同步与**检查数据更新**一律下载／更新核心数据，对可选模块则仅更新**已安装**的项目；未安装的可选模块会在打开时通过 `EnsureModuleInstalled` 自动按需下载并通过 `module-progress` 推送进度通知，或在 **设置 → 管理模块**（`ListAvailableModules`、`InstallModule`、`UninstallModule`）手动管理。注释书同时兼容不带或带有 `c` 前缀的文件名（例如 `CBSC` 与 `cCBSC.commentary`）。

---

## Wails 绑定（`app.go`）

`app.go`（以及 `app_update.go`、`journey_map.go`、`playlist.go`、`workspace_files.go`）中 `*App` 的每个导出方法都会由 Wails 绑定至前端（`frontend/wailsjs/go/main/App`）。
> [!NOTE]
> `main.go` 调用了 `keepWailsMethods()`，确保 Go 链接器保留通过反射调用的 `App` 方法。

主要方法分组：
- **设置与资源**：`GetSettings`、`SaveSettings`、`GetResources`、`RescanResources`、`GetTranslations`
- **圣经与搜索**：`GetBibleChapterHTML`、`GetBibleChapterVerses`、`CompareVerse`、`SearchBible`、`SearchBibleAll`、`GetTooltipData`
- **研经工具**：`GetCommentary`、`GetCommentarySpan`、`GetMorphology`、`GetXrefs`、`GetTSKE`、`GetChapterIndexes`、`GetBookIndexes` 等
- **笔记与导出**：`GetNote`、`SaveNote`、`GetNotepad`、`SaveNotepad`、`ConnectGoogleDrive`、`SyncNotesNow`、`ExportTXT`、`ExportDOCX`、`ExportXLSX`、`SavePNG`
- **代理**：`GetAgentBackends`、`GetAgentCatalog`、`StreamWorkspacePrompt`、`RunAgentLookup`

---

## 查询引擎（`internal/api/query_engine.go`）

三冒号查询引擎同时驱动**快速搜索框**与可选的**本地 HTTP API**（`/api/data`、`/api`）。它解析 `keyword:::options:::query` 字符串，并分发至与 GUI 相同的 `internal/db` 与 `internal/parser` 函数。

---

## 添加研经工具步骤

1. **后端**：在 `internal/db/` 添加查询函数，并在 `app.go` 暴露 `*App` 方法（视需要在 `internal/api/query_engine.go` 添加对应 `case`）。
2. **前端组件**：在 `frontend/src/components/tools/` 创建 Vue 组件（接收当前标签页属性，并在同步开启时响应 `store.currentBook/Chapter/Verse`）。
3. **注册工具**：将工具 ID 与标签加入 `frontend/src/utils/toolMenu.ts`（`toolOptions`、`toolLabel`），并在 `App.vue` / `MultiTool.vue` 中接线。
4. **多语言翻译**：在 `internal/i18n/translations_data.json` 添加英文、繁体中文（`tc`）与简体中文（`sc`）字符串。

---

## 动态语音目录与自定义数据（`internal/install/`）

- **公开语音目录（`audio_catalog.json`）**：托管于 `eliranwong/biblematedata` 根目录（`audio` 数组包含 `{ label, module, repo, folder }`）。`RefreshPublicAudioCatalog` 会在运行时拉取并缓存至 `data/.audio_catalog.json`（离线时回退到内置 `audioCatalog`），无需重新发布应用即可增改公开语音仓库。
- **私有 `data_custom` 与自定义语音（`custom_catalog.json`）**：托管于 `accordbible/data_custom`，通过可选的只读 GitHub Fine-grained PAT（`developer_data_token`，权限 `Contents: Read-only`）并经由 `install.WithToken(ctx, token)` 作用域传递访问权限。
  - `VerifyDeveloperDataToken`（`VerifyCustomAccess`）负责校验仓库读取权限并做 5 分钟内存缓存；跨域重定向时自动剥离 `Authorization` 请求头。
  - `syncCustomData` 基于 `data_custom/.manifest.json` 执行带可用空间检查的 SHA 增量同步，并将 `custom_catalog.json` 缓存至 `data_custom/.custom_catalog.json`。
  - 下载的私有语音存放于 `data_custom/audio/bibles/<module>/<folder>`，仅在令牌验证通过时合并进 `ListBibleAudio`、`ResolveBibleAudioLabel`、`EstimateBibleAudio` 与 `InstallBibleAudio`。

### 逐步创建 `data_custom` 专用 Fine-grained PAT（开发者指南）

只需创建**一个 Fine-grained Personal Access Token（PAT）**（优于 Classic PAT），即可同时只读访问 `accordbible/data_custom` 以及组织下所有独立的私有语音仓库：

1. 使用已加入 `accordbible` 组织（且具备私有仓库只读权限）的 GitHub 账号登录。
2. 前往 **Settings → Developer settings → Personal access tokens → Fine-grained tokens**（`https://github.com/settings/personal-access-tokens/new`），点击 **Generate new token**。
3. 填写 **Token name**（例如 `BibleMate data_custom read-only`）并选择 **Expiration**（有效期）。
4. 在 **Resource owner** 中选择组织 **`accordbible`**。
5. 在 **Repository access** 中选择 **All repositories**（推荐，以便同一令牌涵盖 `data_custom` 与所有私有语音仓库），或选择 **Only select repositories** 并勾选 `data_custom` 及所需语音仓库。
6. 展开 **Permissions → Repository permissions**，设置：
   - **Contents**：**Read-only**
   - **Metadata**：**Read-only** *（自动勾选）*
7. 点击 **Generate token** 并复制生成的令牌（以 `github_pat_` 开头）。
8. 在 BibleMate 中打开 **设置 → 数据 → 开发者数据令牌**，粘贴该令牌并移出输入框（或保存设置）。应用会自动校验权限；通过后，**检查数据更新**与**更多语音**将自动包含 `data_custom` 及私有语音仓库。

> [!NOTE]
> 组织管理员需在 **Organization Settings → Personal access tokens → Settings** 中允许使用 Fine-grained PAT。将成员移出组织后，其令牌将立即失去后续下载权限。

---

## 重建词汇查询数据库（`~/biblemate/data/lookup/`）

离线词汇查询使用的 SQLite 数据库（`english.sqlite` 与 `chinese.sqlite`）均可通过 `scripts/` 中的 Python 脚本重复构建。每当上游数据更新时，重新运行对应脚本并重新打包发布即可。

### 前置依赖
- Python 3.10+（仅使用标准库，无需额外 `pip` 依赖）
- `opencc` 命令行工具（合并圣经专名时用于繁转简）：
  - macOS：`brew install opencc`
  - Ubuntu／Debian：`sudo apt install opencc`

### 1. 重建 `english.sqlite`（WordNet ＋ 圣经专名）

1. **构建 WordNet 基础库**（来源：[Open English WordNet (OEWN) Plus](https://en-word.net/downloads) 的 WN-LMF `.xml.gz` 与 WNDB `.zip`）：
   ```bash
   python3 scripts/build_wordnet_sqlite.py \
     --xml /path/to/oewn-2026-plus.xml.gz \
     --zip /path/to/oewn-2026-plus.zip \
     --out ~/biblemate/data/lookup/english.sqlite
   ```
2. **合并（或重新合并）圣经专名**（来源：[accordbible/bible-names](https://github.com/accordbible/bible-names) 的 `v3_additional_features` 与 `rebuild_v2_with_v3_fixes_applied/name_master.tsv`）：
   ```bash
   python3 scripts/merge_bible_names_into_english_sqlite.py \
     --src-db ~/biblemate/data/lookup/english.sqlite \
     --out-db ~/biblemate/data/lookup/english.sqlite \
     --features-dir /path/to/bible-names/v3_additional_features \
     --master-tsv /path/to/bible-names/rebuild_v2_with_v3_fixes_applied/name_master.tsv
   ```
   - 此步骤具备**幂等性**：仅会重建 `bible_names` 与 `bible_name_aliases` 表（保留 WordNet 数据表），通过 `opencc -c t2s.json` 自动生成简体中文字段，并重建索引与执行 `VACUUM`。
   - 若仅更新 `bible-names`，只需重跑步骤 2 即可。

### 2. 重建 `chinese.sqlite`（萌典 ＋ CC-CEDICT）

下载最新 [CC-CEDICT](https://www.mdbg.net/chinese/dictionary?page=cedict)（`cedict_1_0_ts_utf-8_mdbg.txt.gz`）与 [萌典（MOEDict）](https://github.com/g0v/moedict-data)（`dict-revised.json.xz` 或 `.json`），然后执行：
```bash
python3 scripts/build_chinese_dict_sqlite.py \
  --cedict /path/to/cedict_1_0_ts_utf-8_mdbg.txt.gz \
  --moedict /path/to/dict-revised.json.xz \
  --out ~/biblemate/data/lookup/chinese.sqlite
```

### 3. 验证
运行 Go 查询单元测试以验证重建结果：
```bash
go test -v ./internal/db/... -run "TestLookup"
```
