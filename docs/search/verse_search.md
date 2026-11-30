# Bible Verse Search

## Three Search Modes

1. **Literal Search**: Exact text matching (with an optional **Case Sensitive** toggle).
2. **Regex Search**: Regular expression pattern matching (e.g., `Jesus.*?love`). Matched words are highlighted in the results.
3. **Semantic Search**: Ranks verses by meaning using local vector databases (`~/biblemate/data/vectors/*.db`) and Ollama's `paraphrase-multilingual` embedding model. Configure the number of similar verses returned (`5`–`100`) in Settings.

Your last used search mode and case-sensitivity setting are remembered automatically.

---

## Scope, Prefixes & Study IDs

### Scope Controls
- **Testament Buttons**: **All**, **OT**, or **NT** (re-runs the search on that canon).
- **Book Filter**: Select one or more specific books (e.g., *Psalms*, *Proverbs*) beside the testament buttons. Clearing the selection returns to the testament scope.
- **Translation Picker**: Search across one or multiple Bible translations (excludes original-language reader modes; defaults to the active Bible in Area 1).

### Query Prefixes
Type prefixes directly in the search box:
- `OT:::love` — Search Old Testament
- `NT:::grace` — Search New Testament
- `John:::love` or `Matt,John:::love` — Search specific books
- `創世記:::神` — Works with English, Traditional Chinese, and Simplified Chinese book names
- `NET:::love` or `NET,KJV:::John 3:16` — Search or compare specific translations
- `semantic:::love of God` — Force semantic search
- `約 3:16` or `約 3:16；羅 5:8` — Open Chinese or English verse references directly

### Study ID Search
Searching a study index ID loads all verses linked to that entry:
- `BP994` — Person ID (e.g., David)
- `BL636` — Location ID
- `AMT232` — Dictionary article ID

### Morphology Search
Clicking a word in **Morphology** or a word tooltip runs a `morphology.sqlite` query such as `E70001|preposition,%` or `G26|`, optionally showing a parsing breakdown (most common forms first) to narrow results.

---

## Distribution Charts, Filtering & Exports

- **Distribution Bar Chart**: Displays Old/New Testament totals and per-book hit counts.
  - Clicking a book bar switches to that book's chapter breakdown (and loads hidden hits if the result exceeded the initial 100-verse page).
  - Clicking a chapter bar filters to that chapter; clicking again clears the filter.
  - Export any chart as a **`.png` image**.
- **In-Results Filter & Removal**: Type in the filter box to narrow results already on screen (rebuilding the distribution bars live), or click a hit's close button to remove it.
- **Pagination**: Displays 100 verses at a time with **Load more** for the rest.
- **Multi-Translation Word Diff**: When searching multiple translations, differing words are highlighted against the first translation while preserving word tooltips and formatting.
- **Row Context Menu**: Open in Bible pane, open in current/new tab, copy verse, **Quote in BibleMate Agents**, or open **Verse Comparison**.
- **Exports**: Export either the **visible/filtered verses** or **all matches** to `.txt`, `.docx`, or `.xlsx` (multi-translation results place each translation in its own column in `.xlsx`).
