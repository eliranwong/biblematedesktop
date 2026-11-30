# Original-Language Modes (`ORB`, `OIB`, `OPB`, `ODB`, `OLB`)

BibleMate AI Desktop includes five original-language Bible views built on **BHS5** (Biblia Hebraica Stuttgartensia, RTL) and **OGNT** (OpenGNT, LTR):

| Code | Name | Description |
|---|---|---|
| `ORB` | **Original Reader Bible** | Clean Hebrew (RTL) and Greek (LTR) text without interlinear clutter. |
| `OIB` | **Original Interlinear Bible** | Word-by-word cards showing original word, lexical form, Strong's link, morphology parsing, and English gloss. |
| `OPB` | **Original Parallel Bible** | Original text paired with **2 Old Testament** and **2 New Testament** clause-aligned translations. |
| `ODB` | **Original Discourse Bible** | Dynamic clause injection with main-verb underlining, OT quotation shading, reported speech (dotted), speech-inside-speech (dashed), and **1 OT + 1 NT** translation. |
| `OLB` | **Original Linguistic Bible** | Interactive linguistic clause view with clickable `c1` / `°°` clause markers. |

---

## Key Features in Original-Language Panes

### Instant Hover Tooltips & Audio
- **Sub-2ms In-Memory Lookups**: Hovering (or clicking to pin) any Hebrew or Greek word opens a tooltip with its lexical entry, morphology parsing from `morphology.sqlite`, Strong's definition, and **BHS5/OGNT pronunciation audio**.
- Clicking the original word inside a tooltip searches for that word in its original-language Bible.
- Clicking a lexical form or parsing line in `OIB` / `ODB` opens its Strong's entry in your configured Hebrew/Greek lexicon.

### Mutual Word, Strong's & Clause Highlighting
- **Word & Strong's Highlighting**: Hovering a Hebrew or Greek word highlights that word, its clause, and every matching Strong's occurrence across parallel panes (e.g., hovering `אֱלֹהִים` / `H430` highlights all 32 occurrences in Genesis 1).
- **Equals Sign (`=`) Pinning**: Clicking the `=` marker after an original word pins the highlight between the original word and matching translation words; clicking it again clears the pin.
- **Clause Markers (`c1`, `°°`)**: In `OLB` and `ODB`, clicking a clause marker highlights every word in that clause and scrolls the clause heading into view. Clicking it again clears the highlight.

### Textual & Ketiv/Qere Markers
- **Ketiv/Qere**: Where written consonants differ from the traditional reading, the alternate consonants appear beside that specific word.
- **Restored / Missing Letters**: Marked clearly as `†` or `－`.

---

## Configuring Parallel & Discourse Translations

In **Settings → Bible & Study Resources**:
- **OPB OT Translation 1 & 2**: Choose two OT clause modules (defaults: `KJV`, `NET`).
- **OPB NT Translation 1 & 2**: Choose two NT clause modules (defaults: `KJV`, `NET`).
- **ODB OT Translation & ODB NT Translation**: Choose any installed translation Bible (defaults: `NET`).

Saving these settings immediately reloads any open `OPB` or `ODB` chapter.
