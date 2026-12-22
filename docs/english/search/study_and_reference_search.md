# Study & Reference Search

BibleMate AI Desktop includes **11 specialized reference & discovery tools**—all powered by a lightweight **offline title index** (`~/biblemate/data/study_titles.sqlite`, ~9.9 MB) with pure-Go **fuzzy, phonetic, and WordNet synonym fallback** when an exact title isn't found (catching typos like `Abarham` → `Abraham`, `Nebuchadnezer` → `Nebuchadnezzar`, and spelling variants like `Melchisedek` ↔ `Melchizedek` or `Cesarea` ↔ `Caesarea` with zero Ollama or vector database required).

> [!TIP]
> **Search with Selected Text**: Highlight text in the Bible Area or Tool Area and open any search tool (`Parallels`, `Promises`, `Topics`, `Relationships`, `Characters`, `Names`, `Maps`, `Journey`, `Locations`, `Dictionaries`, `Encyclopedias`, or `Lexicons`) from the **Left Drawer** or the **`+` Add Tool Tab** menu. The tool opens and searches your selected text automatically (Bible Area selection takes priority if text is selected in both areas).

---

## Topical & Thematic Reference

- **Promises (`Promises`)**: Curated topical collection of biblical promises categorized by life situation and theme.
- **Parallels (`Parallels`)**: Gospel harmonies and Old Testament historical parallels (Kings/Chronicles) with optional **Side by Side** synoptic grid layout and **Highlight Differences** word-diff highlighting.
- **Full-Text Content Fallback**: When searching Dictionaries, Encyclopedias, Topics, Characters, or Locations, if neither exact title match nor fuzzy/phonetic title match returns results, BibleMate automatically searches article bodies (`dictionary.data`, `encyclopedia.data`, `exlb3.data`) so conceptual phrases like `"armor of God"` still surface relevant articles.
- **Study Hub (`StudyHub`)**: Unified view for reviewing **Highlights** (with color filters), searching **Notes & `#tags`**, and practicing **Memory Verses** (with progressive word-hiding, first-letter hints, shuffle, and TTS playback).
- **Passage Overview**: Available in **Multi-Tool Workspace** and **Verse Tools** — opens **Cross-References**, **Verse Indexes**, **Commentary**, and **Verse Note** together in one layout.
- **Topics (`Topics`)**: Search across classic topical indexes:
  - `HIT` — Hitchcock's New and Complete Analysis of the Bible
  - `NAV` — Nave's Topical Bible
  - `TCR` — Thompson Chain References
  - `TOR` — Torrey's New Topical Textbook
  - `TOP` — Topical Bible

---

## Dictionaries, Encyclopedias & Lexicons

- **Dictionaries (`Dictionaries`)**: 15 classic works including *Easton's* (`EAS`), *Smith's* (`SBD`), *Fausset's* (`FAU`), *Vine's NT Words* (`VNT`), *Bullinger's Figures of Speech* (`FOS`), *Freeman's Manners and Customs* (`BMC`), and more.
- **Encyclopedias (`Encyclopedias`)**: 6 major multi-volume encyclopedias including *ISBE* (`ISB`), *Hastings* (`HAS`, `DAC`, `DCG`), *Kitto* (`KIT`), and *McClintock & Strong* (`MSC`).
- **Lexicons (`Lexicons`)**:
  - Browse or search by Strong's number (`H430`, `G26`), Hebrew/Greek lemma, or English/Chinese gloss.
  - Supports **TBESH** (Hebrew), **TBESG** (Greek), **BDB**, **Thayer**, **Morphology**, and custom `.lexicon` databases.

---

## People, Places & Interactive Visuals

- **Characters (`Characters`)**: Biographical profiles of biblical figures with linked verses and events.
- **Bible Names (`Names`)**: Search **2,619+ biblical names** with original-language roots, meanings, and verse occurrences.
- **Relationships (`Relationships`)**: Interactive **People Family & Relationship Graph**—visually explore genealogy, marriage, parent/child, and historical connections.
- **Locations (`Locations`)**: Geographic profiles of biblical cities, regions, mountains, and rivers.
- **Maps (`Maps`)**: Interactive **OpenStreetMap + Leaflet** biblical maps with clickable site markers and **distance measurement** between locations.
- **Journey (`Journey`)**: Plot multi-stop biblical journeys (e.g., Paul's missionary journeys or the Exodus) on an interactive map and export map pictures as **`.png`**.
