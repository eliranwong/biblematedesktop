# Settings Reference

Preferences are stored in `~/biblemate/settings.json` and edited through the **Settings** dialog (gear icon in the top toolbar). Appearance changes preview live; clicking **Cancel** restores your previous state.

---

## Appearance & Window
- **Language** (`ui_language`): `eng` (English), `tc` (繁體中文), `sc` (简体中文).
- **Font Size (%)** (`font_size`): `50%` to `200%` (default `100`).
- **Primary / Secondary / Negative Colors** (`primary_color`, `secondary_color`, `negative_color`): Hex codes or color picker (defaults `#827e67`, `#c7c279`, `#ff384f`).
- **Dark Mode** (`dark_mode`): Light or dark theme (default `true`).
- **Hover Tooltip** (`hover_tooltip`): Instant word tooltips on hover (default `true`).
- **Note marks** (`notes`): Show note badges beside verses with saved notes (default `true`).
- **Show Tabs** (`show_tabs`): Display tab bars in Bible and Tool panes (default `true`).
- **Bible Tabs / Tool Tabs** (`default_number_of_tabs1`, `default_number_of_tabs2`): `1` to `10` tabs (default `3`).
- **Fullscreen**: Toggle desktop fullscreen mode.

---

## Bible & Study Resources
- **Primary Bible** (`primary_bible`): Default `NET`.
- **Secondary Bible** (`secondary_bible`): Default `KJV`.
- **Verse Comparison** (`verse_comparison_mode`, `verse_comparison_bibles`): *Default* or *Custom* list of translations.
- **Chapter Comparison** (`chapter_comparison_mode`, `chapter_comparison_bibles`): *Default* or *Custom* list of translations.
- **Favorite Commentaries** (`favorite_commentaries`): Up to 3 commentaries for quick-switching (leave empty for AI Commentary, Cambridge, and Biblical Illustrator).
- **Hebrew Lexicon / Greek Lexicon** (`hebrew_lexicon`, `greek_lexicon`): Defaults `TBESH` and `TBESG`.
- **OPB OT Translation 1 & 2 / NT Translation 1 & 2** (`opb_ot_trans1`, `opb_ot_trans2`, `opb_nt_trans1`, `opb_nt_trans2`): Clause modules for Original Parallel Bible (defaults `KJV`, `NET`).
- **ODB OT / NT Translation** (`odb_ot_trans`, `odb_nt_trans`): Translations for Original Discourse Bible (defaults `NET`).

---

## Semantic Searches
- **Similar articles** (`top_similar_entries`): `3` to `30` (default `5`).
- **Similar verses** (`top_similar_verses`): `5` to `100` (default `20`).

---

## Data & Local HTTP API
- **Check for library updates**: Compare `~/biblemate/data/` against GitHub and download updates.
- **More Bible audio**: Download additional Bible audio recordings.
- **Custom Data Folder** (`data_dir_override`): Override `~/biblemate/data`.
- **Enable Local HTTP API** (`enable_local_http_api`) & **Port** (`http_port`, default `33355`): Enable `127.0.0.1:33355/api/data` and `/api` (requires restart).
- **Rescan Data**: Refresh Bible, commentary, book, lexicon, and audio lists after modifying `data_custom/`.
