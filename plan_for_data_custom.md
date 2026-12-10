# Plan: Private `data_custom` & Custom Audio Distribution via GitHub Fine-Grained PAT

This plan covers adding on-demand download, verification, and incremental updates for private `data_custom` datasets and custom audio repositories across **BibleMate Desktop** (`biblematedesktop`) and **BibleMate Mobile** (`biblematemobile` — Android Play Store & iOS App Store).

---

## 1. Problem & Goal

- Both `biblematedesktop` and `biblematemobile` already resolve custom resources from `~/biblemate/data_custom` (or the app sandbox's `biblemate/data_custom` on mobile) alongside the default `data` directory (`internal/config/config.go`).
- On Android Play Store and iOS App Store installs, the app sandbox folder is not directly writable by users, so manually copying `data_custom` files is not possible.
- **Goal**: Allow authorized Organization members to download and update `data_custom` and custom audio packages directly inside the app using a single **GitHub Fine-grained Personal Access Token (PAT)** with read-only access—requiring no extra backend server and no OAuth app setup.

---

## 2. GitHub Organization & Repository Structure (Upload Guide)

### A. Organization Settings (One-time Admin Setup)
1. Create or use a GitHub Organization (e.g. `eliranwong-custom` or your chosen org).
2. In **Organization Settings → Personal access tokens → Settings**:
   - Allow **Fine-grained personal access tokens** to access organization resources.
   - Choose whether admin approval is required (setting **Do not require administrator approval** makes onboarding smoother for invited members; removing a member from the org still revokes their access immediately).
3. Invite authorized users as Organization **Members** (or add them to a read-only Team granted **Read** access to all custom repositories).

### B. Private `data_custom` Repository
Structure this repository the same way as the public `eliranwong/biblematedata` repo so the existing `internal/install` archive/part/SHA sync logic works seamlessly:

```text
<org>/<custom-data-repo>  (Private, branch: main)
├── biblemate/
│   └── data_custom/
│       ├── bibles/
│       │   ├── CustomBible1.bible.zip
│       │   ├── LargeBible.bible.zip.part01   # split <= 95 MB if > 100 MB
│       │   └── LargeBible.bible.zip.part02
│       ├── commentaries/
│       │   └── ...
│       ├── dictionaries/
│       ├── lexicons/
│       ├── books/
│       └── ...
└── custom_catalog.json   # Manifest of separate private custom audio repos (optional)
```

> **Note on file size limits**: GitHub enforces a 100 MB per-file limit. Any `.zip` larger than ~95 MB should be split into `.zip.part01`, `.zip.part02`, etc. (`partName` in `internal/install/github.go` already reassembles these automatically).

### C. Separate Private Audio Repositories
Place each custom audio set in its own private repository under the **same Organization**, matching the existing public `MP3_*` repo layout (e.g. `.zip` archives per book/batch):

```text
<org>/MP3_CustomBible1_default   (Private, branch: main)
├── 01_Gen.zip
├── 02_Exo.zip
└── ...
```

### D. Dynamic Custom Audio Manifest (`custom_catalog.json`)
Store a small `custom_catalog.json` at the root of `<org>/<custom-data-repo>` so private audio repo names are **not hardcoded in public source code** and new audio sets can be added without releasing a new app version:

```json
{
  "audio": [
    {
      "label": "CustomBible1 (Cantonese; verse-by-verse)",
      "module": "CustomBible1",
      "repo": "<org>/MP3_CustomBible1_default",
      "folder": "default"
    }
  ]
}
```

---

## 3. Member Authentication Flow (Fine-Grained PAT)

Each authorized user creates **one** Fine-grained PAT on GitHub:
1. Go to **GitHub → Settings → Developer settings → Personal access tokens → Fine-grained tokens → Generate new token**.
2. **Resource owner**: select your Organization.
3. **Repository access**: **All repositories** (or select `data_custom` + desired audio repos).
4. **Permissions → Repository permissions**:
   - **Contents**: **Read-only**
   - **Metadata**: **Read-only** (auto-selected)
5. Copy the token (`github_pat_...`) and paste it into **BibleMate Settings → Custom Data (`data_custom`)**.

One token covers the main `data_custom` repository **and** all separate private audio repositories under that Organization.

---

## 4. Go Backend Architecture (`biblematedesktop` & `biblematemobile/go`)

### A. Settings & Storage (`internal/config/config.go`)
Add fields to `Settings`:
```go
CustomDataRepo  string `json:"custom_data_repo"`   // e.g. "<org>/<custom-data-repo>" (or default constant + optional override)
CustomDataToken string `json:"custom_data_token"`  // Fine-grained PAT (stored locally; masked in UI)
```
- **Security**:
  - Never include `custom_data_token` in share deep links, exported logs, or cloud-synced settings.
  - Preserve `custom_data_token` (or optionally clear it) according to `keptOnReset` behavior in `SettingsDialog.vue`.
- **Audio path resolution**:
  - Verify `GetAudioList` / `GetBibleAudio` / media HTTP handler check both `data/audio/...` and `data_custom/audio/...` (with `data_custom` taking precedence or merging cleanly) so custom audio downloads land in `data_custom/audio/bibles/<module>/<folder>` and play immediately without clobbering default `data/audio`.

### B. Token-Scoped GitHub Requests (`internal/install/github.go`)
- Add a context helper `WithToken(ctx context.Context, token string) context.Context` (or explicit `token string` parameter) so `ghRequest(ctx, method, rawURL)` uses the user's PAT **only** for private-repo calls without mutating process env vars or sending the token to public repos.
- **Private blob downloads**:
  - `listBlobs(ctx, repo, rev)` (`GET https://api.github.com/repos/{repo}/git/trees/{rev}?recursive=1`) already uses `ghRequest` and works with Fine-grained PATs (`Contents: Read-only`).
  - For `downloadOnce`: use `https://api.github.com/repos/{repo}/contents/{escapedPath}?ref={branch}` with `Accept: application/vnd.github.raw+json` when a token is present (or `raw.githubusercontent.com` with `Authorization: Bearer <token>` and automatic fallback to the Contents API). Using the GitHub API raw media type guarantees compatibility with Fine-grained PATs and avoids redirect header-stripping quirks.
  - Also ensure `ghClient.CheckRedirect` does **not** forward the `Authorization` header to third-party storage hosts (like `objects.githubusercontent.com` signed S3 URLs, which reject requests carrying an extra GitHub `Authorization` header!).

### C. Verification, Manifest & Sync (`internal/install/setup.go`)
Add clean, dedicated entry points alongside existing public `Prepare`:

1. **`VerifyCustomAccess(ctx, repo, token) CustomAccessResult`**
   - Calls `GET https://api.github.com/repos/{repo}` with `Authorization: Bearer <token>`.
   - Returns `{ ok: bool, repo: string, private: bool, error?: string }`:
     - `200` → verified (`ok: true`).
     - `401` → `"Invalid or expired GitHub token."`
     - `403` → `"Token lacks Contents (Read-only) permission or org access."`
     - `404` → `"Repository not found or your account does not have read access."`
2. **`LoadCustomCatalog(ctx, dataCustomDir, repo, token) ([]AudioModule, error)`**
   - Fetches `custom_catalog.json` from `<org>/<custom-data-repo>` and caches it locally in `data_custom/.custom_catalog.json` so offline launches still know installed custom audio modules.
   - Merges custom audio entries into `AudioChoices(dataDir)` (tagged with `custom: true` and `private: true`).
3. **`PrepareCustomData(ctx, req Request) Report`**
   - Runs the same SHA-tracked incremental sync (`manifest.json` stored in `data_custom/.manifest.json`, separate from `data/.manifest.json`) targeting `biblemate/data_custom/` → `<baseDir>/data_custom/`.
   - Emits existing `library-progress` events (`phase: "custom_data"`, `action: "download"`, `index`, `total`, `bytes`, `size`, `name`) so the existing `LibrarySetup.vue` progress bar works out of the box!
   - Checks free disk space (`diskFreeBytes`) and supports `EstimateCustomData(ctx, dataDir, repo, token)` before downloading so users see total download size & required free space (crucial on mobile!).
4. **`EstimateCustomAudio` / `InstallCustomAudio`**
   - Reuses `EstimateAudio` and `syncAudio` with `WithToken(ctx, token)` and target directory `data_custom/audio/bibles/<module>/<folder>`.

### D. App Bindings (`app.go` in both `biblematedesktop` and `biblematemobile/go`)
Expose methods:
- `VerifyCustomDataAccess(repo, token string) install.CustomAccessResult`
- `EstimateCustomData() install.AudioEstimate` (or `CustomEstimate`)
- `InstallCustomData() install.Report` (calls `a.cfg.ScanResources()` on completion so newly downloaded Bibles/commentaries/lexicons/dictionaries appear immediately without restarting!)
- Update `ListBibleAudio`, `EstimateBibleAudio`, and `InstallBibleAudio` to seamlessly support custom catalog items using `s.CustomDataToken`.

---

## 5. Frontend UI (`biblematedesktop` & `biblematemobile`)

### A. Settings Dialog (`SettingsDialog.vue`)
Under the **Data** section, add a **Custom Data (`data_custom`)** subsection:
1. **GitHub Token (Fine-grained PAT)** password input (with eye toggle + clear button) and a short hint/link explaining the required read-only permissions (`Contents: Read-only`).
2. **Verify Access** button:
   - Calls `VerifyCustomDataAccess`, displays a green badge (`Access verified`) or clear error message.
3. **Download / Update `data_custom`** button (enabled when token is set):
   - Runs size & free-space check (`Checking size…` → confirmation dialog showing Download Size, Required Space, Available Space — reusing the `useAudioDownload.ts` UX pattern).
   - Triggers `LibrarySetup.vue` progress overlay with live progress bar, file counter, and status.
   - On completion, refreshes `store.resources = await callGo('GetResources')` so all custom Bibles, commentaries, dictionaries, lexicons, and books are immediately selectable.
4. **Custom Audio**:
   - Once verified and `custom_catalog.json` is fetched, custom audio packages automatically appear inside **More Audio** (with a subtle `Custom` badge) and in on-demand tooltip/Audio-tab downloads.

### B. Internationalization (`translations_data.json`)
Add Traditional Chinese and Simplified Chinese translations for all new UI labels, error messages, and progress states in both desktop and mobile `translations_data.json`.

### C. Cross-Repo Sync Discipline
Follow `.cursor/rules/shared-mobile-fixes.mdc` / `shared-desktop-fixes.mdc`:
- Apply targeted edits to `SettingsDialog.vue`, `App.vue`, `LibrarySetup.vue`, `app.go`, and `internal/install/*` in both repos without overwriting mobile-specific code.
- Run `npm run cap:sync` in `biblematemobile/frontend` and rebuild `Mobilecore.xcframework` / Android AAR after Go changes.

---

## 6. Optional Complementary Enhancement (Offline / Non-GitHub Fallback)

If you also want an offline path on mobile later:
- **iOS**: Enable `UIFileSharingEnabled` and `LSSupportsOpeningDocumentsInPlace` in `Info.plist` so users can drop files into `Documents/biblemate/data_custom` via the iOS **Files** app or Finder.
- **Android**: Add an optional **"Import `data_custom` ZIP"** button in Settings using a file picker that streams and extracts a user-selected `.zip` into the app sandbox's `data_custom/`.

---

## 7. Verification & Testing Checklist

1. **Go unit tests (`internal/install`)**:
   - Mock HTTP server testing `VerifyCustomAccess` (`200`, `401`, `403`, `404`).
   - Test `CheckRedirect` strips `Authorization` when redirecting to a different host (e.g. GitHub → S3/CDN).
   - Test `PrepareCustomData` incremental SHA manifest (`data_custom/.manifest.json`) skips unchanged files and re-downloads updated files.
   - Test `LoadCustomCatalog` parsing & local offline cache fallback.
2. **Live end-to-end tests**:
   - **Desktop (macOS/Windows/Linux)**: Paste Fine-grained PAT → Verify → Estimate → Download `data_custom` → confirm custom modules load immediately; download one private custom audio repo → confirm playback.
   - **Mobile (Android Play Store build & iOS)**: Same flow inside the sandbox; verify disk space check, progress bar, audio playback (via `resolveAudioSrc` on iOS), and persistence across app restarts.
   - **Revocation test**: Revoke token or remove test user from Org → verify clean `401`/`404` message in Settings while already-downloaded local files remain usable.

---

## 8. Details to Confirm Once Your Upload Is Ready

When you finish uploading to GitHub and come back to implement this, please share:
1. **Organization name** and **`data_custom` repository name** (e.g. `myorg/biblematedata-custom`) and default branch (`main`).
2. Whether `data_custom` files sit under `biblemate/data_custom/` or at the repo root (so we match the prefix).
3. Whether you want the repository name hardcoded as a default (with optional override in Settings) or entered by the user.
4. Example **custom audio repository** name(s) and folder layout so we can match `custom_catalog.json` exactly.
