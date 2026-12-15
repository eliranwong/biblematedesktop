# Getting Started & Library Setup

**BibleMate AI Desktop** is a native, local-first desktop application. Unlike web or Python setups where you must run separate server installers, BibleMate AI Desktop checks and prepares its data libraries automatically on startup and runs completely offline once installed.

---

## How Automatic Library Setup Works

On every launch (when **Check for library updates on launch** is enabled in Settings):

1. **Automatic Check**: BibleMate AI Desktop inspects `~/biblemate/data/` (or your custom data folder if configured in Settings) and compares installed files against the GitHub release manifest.
2. **Download & Unpack**:
   - Missing Bible databases, commentary modules, lexicons, podcast playlists, default Bible audio (`NET`, `AHGB`, `BHS5`, `OGNT`), and the agent workspace are downloaded and unpacked automatically.
   - New archives are unpacked safely before old files are replaced.
   - Your personal **notes** (`~/biblemate/notes/`), **settings** (`~/biblemate/biblematedesktop.json`), and custom **`data_custom/`** folder are preserved when the agent workspace updates.
3. **Zero Re-Download for Existing Users**: If you already have `~/biblemate/data/` from an earlier BibleMate installation (e.g. `biblemateweb` or `UniqueBible`) without a `.installed_manifest.json`, BibleMate AI Desktop recognizes and records your existing files instead of downloading them again.
4. **Offline Mode**: If GitHub is unreachable and your local libraries are already present, the application launches immediately using your local files.
5. **Custom Data Folders**: Subdirectories under `~/biblemate/data_custom/` are created automatically on startup so you can drop in your own modules anytime.

You can manually trigger a library check anytime from **Settings → Check for library updates**, or download additional Bible audio recordings via **Settings → More Bible audio**.

---

## Directory Layout (`~/biblemate/`)

By default, BibleMate AI Desktop stores all data, notes, and configuration under `~/biblemate/`:

| Path | Purpose |
|---|---|
| `~/biblemate/data/` | Core SQLite databases (`.bible`, `.clause`, `.commentary`, `.lexicon`, `.book`, `morphology.sqlite`, `images.sqlite`, `vectors/*.db`, `audio/`, `podcast/`) |
| `~/biblemate/data_custom/` | Your own custom Bibles, commentaries, reference books, clauses, and audio |
| `~/biblemate/notes/` | Local-first Markdown verse, chapter, and book notes + global `notepad.md` (`notes/topics/` stores topic notes; `notes/conflicts/` stores sync conflict copies) |
| `~/biblemate/biblematedesktop.json` | Desktop application preferences, bookmarks, reading history, verse highlights, reading plan progress, layout state, and Google Drive credentials |
| `~/biblemate/.installed_manifest.json` | Recorded GitHub library versions for incremental updates |
| `~/biblemate/biblemateweb.config` | Shared web configuration (Google Drive reads client credentials from here only if the fields in `biblematedesktop.json` are empty) |

---

## First Steps in Bible Study

1. **Open a Passage**: Click the **Book / Chapter / Verse** selector in the top toolbar (or type `John 3:16` in the **Quick Search** box and press `Enter`).
2. **Open a Parallel Translation or Study Tool**: Use the **Tool Pane** on the right (switch tabs or click `+` / the Left Drawer) to open **Commentary**, **Cross-references**, **Word Morphology**, or a second Bible translation.
3. **Hover Over Original Words**: Switch a Bible pane to `AHGB-Int`, `AHGB`, `AHGB-Par`, `AHGB-Dis`, or `AHGB-Lin` (or click **Morphology**) and hover over any Hebrew or Greek word to see its parsing, Strong's number, gloss, and pronunciation audio.
4. **Take Local-First Notes**: Open **Notes** in the Tool Pane to write verse, chapter, or book notes in Markdown with live clickable Bible references.

---

## Optional: Enable Semantic Search

Semantic search ranks verses and study articles by *meaning* rather than exact keywords using local vector embeddings stored in `~/biblemate/data/vectors/*.db`. To enable query embedding:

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
