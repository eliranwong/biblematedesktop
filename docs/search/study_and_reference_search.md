# Study & Reference Search

## Promises & Parallels

Stored in `collections3.sqlite`:
- **Outline & Search**: Browse by chapter outline (`promises_:::` / `parallels_:::`), filter by title or `tool.number` key (e.g., `0.2`), or press Enter on an unmatched query for **semantic search** fallback.
- **Hide List**: Toggle the topic list hidden while reading an article.
- **Expanded Verses & Distribution**: Every `bcv` link and range expands into full verse cards in the active Bible, complete with distribution bar charts (PNG exportable), filtering, row removal, and `.txt` / `.docx` / `.xlsx` exports.

---

## Dictionaries & Encyclopedias

- **Modules**: 15+ dictionaries (Easton's, Smith's, Fausset's, Vine's, American Tract Society, Buck's, etc.) and 6+ encyclopedias (ISBE, Kitto, McClintock & Strong, Hastings DAC/DCG/HAS).
- **Title Index & Typeahead**: Typing 2+ characters shows matching titles with their module code (e.g., `EAS0`, `ISB`). Pressing Enter when no title matches runs a **semantic search** and lists the closest articles to choose from.
- **Images & Links**: Loads embedded plates from `images.sqlite`, supports `searchEntry` and cross-references, adapts dark-mode colors, and exports as `.txt` or `.docx`.
- **Show All Verses**: Displays a **Show All Verses** button under entries that have indexed scripture references.

---

## Lexicons

- **Browse & Meaning Search**: Leave the search box empty to browse 80 entries at a time (with **More**), or type an English meaning (e.g., `love` → `G26` ἀγάπη) to search article text.
- **Smart Module Switching**: Typing `G26` or `g0026` opens the Greek lexicon, `H7225` opens the Hebrew lexicon, `BDB1` opens Brown-Driver-Briggs, and `E70001` opens Morphology. Staying on a chosen lexicon keeps subsequent searches in that module.
- **Louw-Nida & GK Links**: Clickable Louw-Nida domains (e.g., `25.43`), Goodrick-Kohlenberger numbers (`gk('G0001')`), and BDB/BDAG/HALOT/LSJ cross-references.

---

## Topics, Characters & Locations

- **Topics**: Reads English, Traditional Chinese (`exlbt_tc.db`), and Simplified Chinese (`exlbt_sc.db`) topic indexes based on your UI language, with semantic search fallback.
- **Characters**: Displays occurrence counts, vital data, and a **Relationships** button to jump to the Family Graph.
- **Locations**: Displays an interactive map of the place (with a button to re-center), **Maps** search link, and **Google Maps** / **Google Earth** links when coordinates are available.

---

## Bible Names

- **2,619+ Names**: Lists all names alphabetically (or in Traditional/Simplified Chinese order) with meanings beside each name.
- **Search & Semantic Fallback**: Matches either name or meaning, with semantic search fallback on Enter. Clicking a name opens Characters, Locations, Dictionaries, or Encyclopedias in a new tab.
- **Exports**: Export visible rows to `.txt` or `.xlsx`.

---

## Relationships (Family Graph)

- **Default & Search**: Opens on David (`BP994`) by default; search by name or `BP` ID.
- **Interactive Graph**: Displays parents, spouses, children, siblings, and half-siblings as separate rows and as a draggable, zoomable, pannable relationship graph.
- **Actions**: Click any person to center the graph on them, open their Character article, or click **Show All Verses**.

---

## Maps

Powered by **OpenStreetMap** and **Leaflet**:
- **Search Modes**: Search by place name, `BL` ID (e.g., `BL636`), two IDs (`BL1, BL2`), or a scripture reference (`John 3`, `Josh 10:1`).
- **Cumulative Pins & Controls**: Searches add pins to the map; use **All** to show every mapped biblical place, **Fit** to frame pins, or **Clear** to reset. Clicking a pin popup opens its Location article.
- **Distance Measurement**: Select **From** and **To** places from the full mapped list to draw a line between them and calculate the distance in **kilometres (km)** and **miles (mi)** to two decimal places.
- *(Note: Map tiles require an internet connection; the place list and coordinate lookups work offline.)*
