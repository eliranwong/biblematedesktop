# BibleMate AI Desktop Documentation

Complete documentation for **BibleMate AI Desktop** (`BibleMateAI` / `BibleMateAI.app`) — a native, local-first, AI-powered Bible study application built with Go (Wails v2) and Vue 3 + Quasar.

See the [main README](../../README.md) for download links and quick-start build commands.

> [!IMPORTANT]
> A core strength of **BibleMate AI Desktop** is **deep resource integration**: from any verse, chapter, or book, you are one click away from translations, original Hebrew/Greek texts, morphology, lexicons, 30+ commentaries, cross-references, maps, family graphs, local-first Markdown notes, native `.docx`/`.xlsx`/`.png` exports, and local AI CLI agents.

---

## Where to Start

| I want to... | Go to |
|---|---|
| Install, set up libraries, and learn the basics | [Basics](basics/README.md) |
| Understand panes, tabs, and the Multi-Tool Workspace | [Layout & Workspace](layout/README.md) |
| Read Bible translations and original-language modes (`AHGB`–`AHGB-Lin`) | [Bibles & Original Languages](bibles/README.md) |
| Use commentaries, cross-references, morphology, audio, or notes | [Study Tools](tools/README.md) |
| Search verses (Literal/Regex/Semantic), lexicons, maps, or family graphs | [Search & Reference](search/README.md) |
| Use local AI CLIs (`agy`, `claude`, `grok`, `codex`) in BibleMate | [BibleMate Agents](agents/README.md) |
| Add custom resources, use `biblemate://` deep links, or enable the Local HTTP API | [Integrations & API](integrations/README.md) |
| Configure preferences and `~/biblemate/biblematedesktop.json` | [Settings Reference](settings/README.md) |
| Build from source, run tests, sign/notarize, or contribute | [Development Guide](development/README.md) |

---

## For Users

### [Basics](basics/README.md)
- [Getting Started & Library Setup](basics/getting_started.md) — First launch, automatic GitHub library sync, offline mode, directory layout, optional Ollama & Agents
- [Navigation, Quick Search & Shortcuts](basics/navigation_and_shortcuts.md) — Toolbar, Quick Search jump box, Back/Forward (`Alt+Left`/`Alt+Right`), Bookmarks, History, Share & QR Code
- [Languages, Fonts & Appearance](basics/languages_and_fonts.md) — English / 繁體中文 / 简体中文 UI, Hebrew & Greek fonts, font scaling, dark mode, theme colors
- [FAQ & Troubleshooting](basics/faq.md) — Common questions, Gatekeeper, library sync, semantic search, and agent discovery

### [Layout & Workspace](layout/README.md)
- Resizable two-pane splitter, Bible-Only / Split / Tools-Only layouts, Left Drawer, Bible & Tool tabs, per-pane sync, and **Multi-Tool Workspace** (1–5 columns, height scale, built-in & custom presets)

### [Bibles & Original Languages](bibles/README.md)
- [Bible Translations & Reader Features](bibles/bible_translations.md) — Prose paragraphs, headings, poetry, red-letter text, footnotes, Apocrypha/NT book lists, verse highlighting, context menus, and exports
- [Original-Language Modes (`AHGB`, `AHGB-Int`, `AHGB-Par`, `AHGB-Dis`, `AHGB-Lin`)](bibles/original_language_bibles.md) — Reader, Interlinear, Parallel, Discourse, and Linguistic modes, hover tooltips, audio, and mutual highlighting

### [Study Tools](tools/README.md)
- [Bible Commentary](tools/tool_commentary.md) — 30+ classic commentaries, AI Commentaries, favorites bar, direct syntax, clickable citations & footnotes
- [Book Analysis](tools/tool_analysis.md) — 10-section book studies for all 66 books
- [Chapter Summary](tools/tool_summary.md) — Concise AI-generated chapter overviews and navigation
- [Cross-References](tools/tool_xrefs.md) — ScrollMapper expansion, distribution bar charts (PNG export), filtering
- [Treasury of Scripture Knowledge (TSKe)](tools/tool_treasury.md) — Classic verse-by-verse cross-reference treasure trove
- [Word Morphology](tools/tool_morphology.md) — Per-word Hebrew/Greek parsing cards, tag filtering, and lexicon links
- [Indexes & Vocabulary](tools/tool_indexes.md) — Book, Chapter, and Verse Indexes, People Relationship Graphs, Chapter Maps, and `1x` hapax / `2-3x` rare word badges
- [Chapter & Verse Comparison](tools/tool_comparison.md) — Sticky Chapter Comparison with English/Chinese word-diff highlighting and Verse Comparison across 6 translations
- [Bible Audio & Podcast](tools/tool_audio_podcast.md) — Numeric-sorted chapter audio, BHS5/OGNT word-by-word playback, speed/loop, `.m3u` podcasts
- [Timelines, Chronology, Reading Plan & Books](tools/tool_timelines_chronology_reading.md) — Interactive SVG timelines, BCE/CE chronology, 365-day reading plan, and `.book` reference library
- [Notes, Notepad & Sync](tools/tool_notes_notepad.md) — Local-first Markdown notes, global Notepad, live reference linking, Google Drive two-way sync, `.zip` archives
- [Word Lookup & Offline Pronunciation (TTS)](tools/tool_word_lookup.md) — Offline English (WordNet) & Chinese (MOEDict/CC-CEDICT) lookup, accent settings, platform TTS setup (macOS/Windows/Linux/Mobile), and troubleshooting

### [Search & Reference](search/README.md)
- [Bible Verse Search](search/verse_search.md) — Literal, Regex, Semantic (Ollama), scope prefixes, study IDs, distribution charts, word-diff comparison, exports
- [Study & Reference Search](search/study_and_reference_search.md) — Promises, Parallels, Topics, Dictionaries, Encyclopedias, Lexicons, Characters, Locations, Names (2,619+), Family Graph, Maps & Journey

### [BibleMate Agents](agents/README.md)
- Unified AI workspace for `agy`, `claude`, `grok`, and `codex`, personas & skills, `/` slash commands, quoting, live execution panels, workspace file editor, and instant local `/bible`, `/commentary`, `/lexicon`, `/search`, `/summary`, `/analysis`, `/testimony` lookups

### [Integrations & API](integrations/README.md)
- [Integrations Overview](integrations/README.md) — Context menus, Resource Map, one-click study workflows
- [Custom Resources (`~/biblemate/data_custom/`)](integrations/custom_resources.md) — Adding custom Bibles, commentaries, books, clauses, audio, and podcasts
- [Deep Links (`biblemate://`) & Local HTTP API](integrations/deep_links_and_local_api.md) — Deep link parameters, QR codes, single-instance routing, REST endpoints (`127.0.0.1:33355`)

### [Settings Reference](settings/README.md)
- Every option in the Settings dialog, in-app updates, and `~/biblemate/biblematedesktop.json`

---

## For Developers

### [Development Guide](development/README.md)
- [Architecture](development/architecture.md) — Go (Wails v2) + Vue 3 + Quasar + Pinia, media server & asset middleware, pure-Go SQLite & exporters, single-instance & auto-updater
- [Project Structure](development/project_structure.md) — Backend (`main.go`, `app.go`, `internal/*`) and Frontend (`src/*`) map
- [Data Access, Bindings & Extending](development/data_and_api.md) — SQLite pool, `app.go` Wails bindings, query engine, adding a tool, i18n bundles
- [Building, Testing & Signing](development/building_and_testing.md) — `wails dev`, cross-platform builds, running tests, macOS code signing & notarization
