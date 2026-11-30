# BibleMate AI Desktop Documentation

Complete, standalone documentation for **BibleMate AI Desktop** (`BibleMateAI` / `BibleMateAI.app`) — a native, local-first Bible study application built with Go (Wails v2) and Vue 3 + Quasar.

See the [main README](../README.md) for a high-level overview and build instructions.

---

## Where to Start

| I want to... | Go to |
|---|---|
| Install, set up libraries, and learn the basics | [Basics](basics/README.md) |
| Understand panes, tabs, and Multi-Tool Workspace | [Layout & Workspace](layout/README.md) |
| Read Bible translations and original-language modes | [Bibles & Original Languages](bibles/README.md) |
| Use commentaries, cross-references, morphology, audio, or notes | [Study Tools](tools/README.md) |
| Search verses (Literal/Regex/Semantic), lexicons, maps, or family graphs | [Search & Reference](search/README.md) |
| Use AI CLIs (`agy`, `claude`, `grok`, `codex`) in BibleMate | [BibleMate Agents](agents/README.md) |
| Add custom resources, use deep links, or enable the Local HTTP API | [Integrations & API](integrations/README.md) |
| Configure preferences and `~/biblemate/settings.json` | [Settings Reference](settings/README.md) |
| Build from source, run tests, or contribute | [Development Guide](development/README.md) |

---

## Documentation Map

### [Basics](basics/README.md)
- [Getting Started & Library Setup](basics/getting_started.md) — First launch, automatic GitHub library sync, offline mode, Ollama semantic search
- [Navigation, Quick Search & Shortcuts](basics/navigation_and_shortcuts.md) — Toolbar, Quick Search jump box, Back/Forward (`Alt+Left`/`Alt+Right`), Bookmarks, History, Share & QR Code
- [Languages, Fonts & Appearance](basics/languages_and_fonts.md) — English / 繁體中文 / 简体中文 UI, Hebrew & Greek fonts, font scaling, dark mode, theme colors

### [Layout & Workspace](layout/README.md)
- Resizable two-pane splitter, Bible-only / Split / Tools-only layouts, Left Drawer, Bible & Tool tabs (1–10), and **Multi-Tool Workspace** (1–5 columns, presets, per-pane sync)

### [Bibles & Original Languages](bibles/README.md)
- [Bible Translations & Reader Features](bibles/bible_translations.md) — Prose paragraphs, headings, red-letter text, footnotes, Apocrypha/NT book lists, verse & chapter menus, exports
- [Original-Language Modes (`ORB`, `OIB`, `OPB`, `ODB`, `OLB`)](bibles/original_language_bibles.md) — Reader, Interlinear, Parallel, Discourse, and Linguistic modes, hover tooltips, audio, and mutual highlighting

### [Study Tools](tools/README.md)
- [Commentaries, Book Analysis, Chapter Summary & Parousia](tools/commentary_and_analysis.md)
- [Cross-References, Treasury (TSKe) & Word Morphology](tools/xrefs_treasury_morphology.md)
- [Indexes, Vocabulary & Chapter/Verse Comparison](tools/indexes_comparison_study.md)
- [Bible Audio, Podcast, Timelines, Chronology, Reading Plan & Books](tools/audio_podcast_timelines_reading.md)
- [Notes, Notepad, Google Drive Sync & Archives](tools/notes_and_notepad.md)

### [Search & Reference](search/README.md)
- [Bible Verse Search](search/verse_search.md) — Literal, Regex, Semantic, scope prefixes, study IDs, distribution charts, word-diff comparison, exports
- [Study & Reference Search](search/study_and_reference_search.md) — Promises, Parallels, Dictionaries, Encyclopedias, Lexicons, Topics, Characters, Locations, Names, Family Graph, and Maps

### [BibleMate Agents](agents/README.md)
- Unified AI workspace for `agy`, `claude`, `grok`, and `codex`, personas & skills, `/` slash commands, quoting, live execution panels, and local database lookups

### [Integrations & API](integrations/README.md)
- [Custom Resources (`~/biblemate/data_custom/`)](integrations/custom_resources.md)
- [Deep Links (`biblemate://`) & Local HTTP API](integrations/deep_links_and_local_api.md)

### [Settings Reference](settings/README.md)
- Every option in the Settings dialog and `~/biblemate/settings.json`

### [Development Guide](development/README.md)
- Go + Wails v2 + Vue 3 + Quasar architecture, media server, pure-Go exporters, building, and testing
