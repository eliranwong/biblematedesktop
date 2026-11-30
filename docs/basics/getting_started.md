# Getting Started & Library Setup

## First Launch & Automatic Library Setup

Unlike web-based or Python setups where you must run separate installers, **BibleMate AI Desktop** checks and prepares its data libraries automatically on startup:

1. **Automatic Check**: On launch, BibleMate AI Desktop inspects `~/biblemate/data/` (or your custom data folder if configured in Settings) and compares installed files against the GitHub manifest.
2. **Download & Unpack**:
   - Missing databases, podcast playlists, default Bible audio (`NET`, `OHGB`, `BHS5`, `OGNT`), and the agent workspace are downloaded and unpacked automatically.
   - New archives are unpacked before old files are replaced.
   - Your personal **notes**, **settings**, and **`data/`** folder are preserved when the agent workspace updates.
3. **Zero Re-Download for Existing Users**: If you already have `~/biblemate/data/` from an earlier installation without a `.installed_manifest.json`, BibleMate AI Desktop recognizes and records those existing files instead of downloading them again.
4. **Offline Mode**: If GitHub is unreachable and your local libraries are already present, the application starts normally using your local files.
5. **Custom Data Folders**: Directories under `~/biblemate/data_custom/` are created automatically on startup.

You can re-run the library check anytime from **Settings → Check for library updates**, or download additional Bible audio recordings via **Settings → More Bible audio**.

---

## Directory Layout

By default, BibleMate AI Desktop stores all data, notes, and configuration under `~/biblemate/`:

| Path | Purpose |
|---|---|
| `~/biblemate/data/` | Core SQLite databases (`.bible`, `.clause`, `.commentary`, `.lexicon`, `.book`, `morphology.sqlite`, `images.sqlite`, `vectors/*.db`, `audio/`, `podcast/`) |
| `~/biblemate/data_custom/` | Your own custom Bibles, commentaries, reference books, clauses, and audio |
| `~/biblemate/notes/` | Local-first Markdown verse, chapter, and book notes + global Notepad (`notes/conflicts/` for sync conflicts) |
| `~/biblemate/biblematedesktop.json` | Desktop application preferences, bookmarks, reading history, highlights, reading plan progress, layout state, and Google Drive `google_client_id` / `google_client_secret` / `google_redirect_uri` |
| `~/biblemate/.installed_manifest.json` | Recorded GitHub library versions |
| `~/biblemate/biblemateweb.config` | Shared web configuration. Google Drive uses it only when the two client fields in `biblematedesktop.json` are empty |

---

## Optional: Enable Semantic Search

Semantic search ranks verses and study articles by meaning using local vector embeddings stored in `~/biblemate/data/vectors/*.db`. To enable query embedding:

1. Install [Ollama](https://ollama.com/download).
2. Pull the multilingual embedding model:
   ```bash
   ollama pull paraphrase-multilingual
   ```
3. Ensure Ollama is running when performing semantic searches in **Verses**, **Dictionaries**, **Encyclopedias**, **Topics**, **Characters**, **Locations**, **Promises**, **Parallels**, or **Names**.

---

## Optional: Enable BibleMate Agents

**BibleMate Agents** integrates directly with signed-in local AI CLIs:
- **Antigravity** (`agy`)
- **Claude Code** (`claude`)
- **Grok Build** (`grok`)
- **Codex** (`codex`)

Install and sign in to any of these CLIs in your terminal. BibleMate AI Desktop automatically discovers them on `PATH` and common locations (`~/.local/bin`, `~/.grok/bin`, `/opt/homebrew/bin`, `/usr/local/bin`, `~/.nvm`). No separate API key configuration inside BibleMate is required.
