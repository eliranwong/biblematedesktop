# Indexes, Vocabulary & Chapter/Verse Comparison

## Book, Chapter & Verse Indexes

BibleMate AI Desktop provides three interconnected index dashboards:

- **Verse Indexes**:
  - Navigate with the reference box or Previous/Next arrows.
  - Lists **People**, **Places**, **Topics**, **Dictionaries**, **Encyclopedias**, and matching **Promises & Parallels** for the verse.
  - Bottom shortcut bar launches Cross-References, Treasury, Commentary, Morphology, Verse Comparison, Audio, Chapter Index, or the Verse Note in a new study tab.
- **Chapter Indexes** & **Book Indexes**:
  - Shortcuts to Chapter Summary / Book Analysis, Chapter Map / Book Timeline, Podcast, Audio, Verse/Chapter/Book Indexes, and Notes.
  - **People Relationship Graph**: Interactive graph of people mentioned in the book or chapter (drag nodes, click a person to open their Character article).
  - **Chapter/Book Map**: Shows all places with coordinates on a map; click **Map these** or any pin to open Maps or the Location article.
  - **Grouped Study Chips**: Topics, Dictionaries, and Encyclopedias grouped by module (e.g., `AMT`, `DCG`) with live filtering.
  - **Vocabulary Analysis**:
    - **Original-Language Lemmas** (`morphology.sqlite`): Top 15 lemmas in a chapter (top 20 in a book) plus rare words occurring 3 times or fewer across the entire Bible—marked with `1x` (orange, *hapax legomena*) and `2x`/`3x` (amber) badges. Clicking a lemma opens its Strong's entry.
    - **Translation Vocabulary** (`tagged_translations.sqlite`): Lists translation words for the Area 1 Bible (falling back to NET, CUV, or CUVs), with an option to hide common words and click any word to search it.
  - **Study Sheet Export**: Copy or export the index lists, frequent/rare original words, and translation vocabulary as a `.txt` study sheet.

---

## Chapter Comparison

Compare multiple Bible translations side-by-side or verse-by-verse for any chapter:

- **Two Display Modes** (preference saved automatically):
  - **Verse-by-Verse Table**: Sticky verse numbers on the left, sticky translation headers on top, and flexible columns (minimum 240px wide per translation).
  - **Side-by-Side**: Full formatted chapters side-by-side with clickable verse links.
- **Word-Diff Highlighting**: In Verse-by-Verse mode, enable **Differences** to highlight words in later columns that differ from the first translation. Works for both space-separated languages (English) and character-based languages (Chinese, e.g., highlighting `愛` vs `爱` between CUV and CUVs).
- **Default vs. Custom Versions**:
  - *Default*: Uses the active Bible window translation, Primary Bible, Secondary Bible, and Interlinear (when installed).
  - *Custom*: Uses your configured **Chapter Comparison** list in Settings (changes made on the Compare page are saved back).
- **Formatting & Links**: Preserves red-letter text, footnotes, cross-references, note marks, and verse highlights. Clicking a verse number opens that verse in the Bible pane.
- **Exports**: Export `.txt`, `.docx` (table format), or `.xlsx` matching the active view.

---

## Verse Comparison

Compare a single verse (or search hit) across up to **6 translations** with word-diff highlighting against the first translation. Configurable as *Default* (Primary Bible + Interlinear + active translation) or *Custom* in Settings.
