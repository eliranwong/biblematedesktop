# Data Access, Bindings & Extending

---

## SQLite Pool & In-Memory Lookups (`internal/db/`)

- `internal/db/pool.go` manages concurrent read access to `.bible`, `.commentary`, `.lexicon`, `.book`, `.clause`, `morphology.sqlite`, `images.sqlite`, `study_titles.sqlite` (replacing the legacy 2.2 GB `vectors/*.db` title tables), and `lookup/*.sqlite` under `~/biblemate/data/` and `~/biblemate/data_custom/`.
- `internal/db/tooltips.go` provides sub-2ms in-memory lookups for Hebrew/Greek word morphology and Strong's lexicons.
- `internal/db/fuzzy.go` provides offline fuzzy (Damerau-Levenshtein + character trigrams), biblical phonetic normalization, and WordNet lemma/synonym fallback over `study_titles.sqlite` (built via `scripts/build_study_titles_sqlite.py`).
- `internal/db/smart_search.go` provides offline **Smart Bible Search** using an in-memory inverted index (with CJK bigrams), English lemma/inflection/synonym + KJV archaic expansion via `english.sqlite` (WordNet), Chinese MOEDict synonym + TC↔SC expansion via `chinese.sqlite`, and Okapi BM25 ranking with a multi-concept coverage bonus.

---

## Wails Bindings (`app.go`)

Every exported method on `*App` in `app.go` (plus `app_update.go`, `journey_map.go`, `playlist.go`, `workspace_files.go`) is bound to the frontend by Wails (`frontend/wailsjs/go/main/App`).
> [!NOTE]
> `main.go` calls `keepWailsMethods()` so Go's linker retains reflection-called `App` methods.

Key method groups:
- **Settings & Resources**: `GetSettings`, `SaveSettings`, `GetResources`, `RescanResources`, `GetTranslations`
- **Bibles & Search**: `GetBibleChapterHTML`, `GetBibleChapterVerses`, `CompareVerse`, `SearchBible`, `SearchBibleAll`, `GetTooltipData`
- **Study Tools**: `GetCommentary`, `GetCommentarySpan`, `GetMorphology`, `GetXrefs`, `GetTSKE`, `GetChapterIndexes`, `GetBookIndexes`, etc.
- **Notes & Exports**: `GetNote`, `SaveNote`, `GetNotepad`, `SaveNotepad`, `ConnectGoogleDrive`, `SyncNotesNow`, `ExportTXT`, `ExportDOCX`, `ExportXLSX`, `SavePNG`
- **Agents**: `GetAgentBackends`, `GetAgentCatalog`, `StreamWorkspacePrompt`, `RunAgentLookup`

---

## Query Engine (`internal/api/query_engine.go`)

The triple-colon query engine powers both the **Quick Search** bar and the optional **Local HTTP API** (`/api/data`, `/api`). It parses `keyword:::options:::query` strings and dispatches to the same `internal/db` and `internal/parser` functions used by the GUI.

---

## Adding a New Study Tool

1. **Backend**: Add the query function in `internal/db/` and expose an `*App` method in `app.go` (and optionally a `case` in `internal/api/query_engine.go`).
2. **Frontend Component**: Create a Vue component under `frontend/src/components/tools/` (accepting the active tab prop and reacting to `store.currentBook/Chapter/Verse` when synced).
3. **Register Tool**: Add the tool ID and label to `frontend/src/utils/toolMenu.ts` (`toolOptions`, `toolLabel`) and wire it in `App.vue` / `MultiTool.vue`.
4. **Localization**: Add English, Traditional Chinese (`tc`), and Simplified Chinese (`sc`) strings to `internal/i18n/translations_data.json`.

---

## Dynamic Audio Catalogs & Custom Data (`internal/install/`)

- **Public Audio Catalog (`audio_catalog.json`)**: Hosted at the root of `eliranwong/biblematedata` (`audio` array of `{ label, module, repo, folder }`). `RefreshPublicAudioCatalog` fetches it at runtime and caches it at `data/.audio_catalog.json` (falling back to the built-in `audioCatalog` slice when offline), allowing new or updated public audio repositories without releasing a new app binary.
- **Private `data_custom` & Custom Audio (`custom_catalog.json`)**: Hosted in `accordbible/data_custom` and accessed with an optional read-only GitHub Fine-grained PAT (`developer_data_token`, `Contents: Read-only`) scoped via `install.WithToken(ctx, token)`.
  - `VerifyDeveloperDataToken` (`VerifyCustomAccess`) validates repository access with a 5-minute in-memory cache; cross-host redirects strip the `Authorization` header automatically.
  - `syncCustomData` performs SHA-tracked incremental sync against `data_custom/.manifest.json` with a pre-download storage space check, and caches `custom_catalog.json` at `data_custom/.custom_catalog.json`.
  - Downloaded private audio modules are placed under `data_custom/audio/bibles/<module>/<folder>` and merged into `ListBibleAudio`, `ResolveBibleAudioLabel`, `EstimateBibleAudio`, and `InstallBibleAudio` only when the token is verified.

### Creating a Fine-Grained PAT for `data_custom` (Step-by-Step)

A single **Fine-grained Personal Access Token (PAT)** (recommended over Classic PAT) grants read-only access to both `accordbible/data_custom` and every private custom audio repository under the organization:

1. Sign in to GitHub with an account that is a member of the `accordbible` organization (with read access to the private repositories).
2. Open **Settings → Developer settings → Personal access tokens → Fine-grained tokens** (`https://github.com/settings/personal-access-tokens/new`) and click **Generate new token**.
3. Enter a **Token name** (e.g. `BibleMate data_custom read-only`) and choose an **Expiration**.
4. Under **Resource owner**, select **`accordbible`** (the organization).
5. Under **Repository access**, select **All repositories** (recommended so the same token covers `data_custom` and all separate private audio repos) — or choose **Only select repositories** and pick `data_custom` plus the audio repositories you need.
6. Expand **Permissions → Repository permissions** and set:
   - **Contents**: **Read-only**
   - **Metadata**: **Read-only** *(auto-selected)*
7. Click **Generate token** and copy the generated token (`github_pat_...`).
8. In BibleMate, open **Settings → Data → Developer Data Token**, paste the token, and leave the field (or save settings). The app verifies access automatically; once verified, **Check for data updates** and **More Audio** will include `data_custom` and private audio repositories.

> [!NOTE]
> Organization administrators must allow Fine-grained PATs under **Organization Settings → Personal access tokens → Settings**. Removing a member from the organization immediately revokes their token's access to future downloads.

---

## Rebuilding Word Lookup Databases (`~/biblemate/data/lookup/`)

The offline Word Lookup SQLite databases (`english.sqlite` and `chinese.sqlite`) are built by repeatable Python scripts in `scripts/`. Whenever any upstream dataset updates, re-run the corresponding script and redistribute the updated `.sqlite` archive.

### Prerequisites
- Python 3.10+ (standard library only; no `pip` dependencies required)
- `opencc` CLI (for Traditional → Simplified Chinese conversion when merging Bible Names):
  - macOS: `brew install opencc`
  - Ubuntu/Debian: `sudo apt install opencc`

### 1. Rebuild `english.sqlite` (WordNet + Biblical Names)

1. **Build the WordNet base** from [Open English WordNet (OEWN) Plus](https://en-word.net/downloads) (WN-LMF `.xml.gz` + WNDB `.zip` for irregular `*.exc` tables):
   ```bash
   python3 scripts/build_wordnet_sqlite.py \
     --xml /path/to/oewn-2026-plus.xml.gz \
     --zip /path/to/oewn-2026-plus.zip \
     --out ~/biblemate/data/lookup/english.sqlite
   ```
2. **Merge (or re-merge) Biblical Names** from [accordbible/bible-names](https://github.com/accordbible/bible-names) (`v3_additional_features` + `rebuild_v2_with_v3_fixes_applied/name_master.tsv`):
   ```bash
   python3 scripts/merge_bible_names_into_english_sqlite.py \
     --src-db ~/biblemate/data/lookup/english.sqlite \
     --out-db ~/biblemate/data/lookup/english.sqlite \
     --features-dir /path/to/bible-names/v3_additional_features \
     --master-tsv /path/to/bible-names/rebuild_v2_with_v3_fixes_applied/name_master.tsv
   ```
   - This step is **idempotent**: it drops and recreates only `bible_names` and `bible_name_aliases` (leaving the WordNet tables untouched), converts `ABT_TC` and `meaning_TC` to Simplified Chinese via `opencc -c t2s.json`, rebuilds indexes, and runs `VACUUM`.
   - If only `bible-names` changed, you only need to re-run step 2.

### 2. Rebuild `chinese.sqlite` (MOEDict + CC-CEDICT)

Download the latest [CC-CEDICT](https://www.mdbg.net/chinese/dictionary?page=cedict) (`cedict_1_0_ts_utf-8_mdbg.txt.gz`) and [MOEDict](https://github.com/g0v/moedict-data) (`dict-revised.json.xz` or `.json`), then run:
```bash
python3 scripts/build_chinese_dict_sqlite.py \
  --cedict /path/to/cedict_1_0_ts_utf-8_mdbg.txt.gz \
  --moedict /path/to/dict-revised.json.xz \
  --out ~/biblemate/data/lookup/chinese.sqlite
```

### 3. Verify
Run the Go lookup tests against the rebuilt databases:
```bash
go test -v ./internal/db/... -run "TestLookup"
```
