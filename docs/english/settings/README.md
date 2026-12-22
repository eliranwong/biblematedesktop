# Settings Reference

Open **Settings** from the **Gear icon** in the top toolbar or from the **Left Drawer**. All persistent preferences are stored locally in `~/biblemate/biblematedesktop.json`.

Changes in the Settings dialog take effect after clicking **Save** (theme colors, font size, and dark mode preview live while editing and revert if you click **Cancel** or close the dialog without saving).

---

## Settings Panel Options

### 1. Appearance

| Option | Key | Default | Description |
|---|---|---|---|
| **Language** | `ui_language` | `"eng"` | Interface language: **English** (`"eng"`), **繁體中文** (`"tc"`), or **简体中文** (`"sc"`). Updates menus, toolbars, tool labels, book names, dialogs, and localized default commentaries. |
| **Font Size (%)** | `font_size` | `100` | Global text scale slider from `50%` to `200%` (step `5%`). |
| **Line Height** | `line_height` | `1.6` | Reading line-height slider from `1.2` to `2.2` (step `0.1`) for Bible and study text. |
| **Reading Width** | `max_reading_width` | `0` (`Full`) | Optional maximum prose column width (`480px`–`1200px`, or `0` for full width) for comfortable reading on wide displays. |
| **Primary** | `primary_color` | `"#827e67"` | Primary theme color (accepts hex input or interactive color picker). |
| **Secondary** | `secondary_color` | `"#b8b158"` | Secondary highlight/accent theme color. |
| **Negative** | `negative_color` | `"#ff384f"` | Negative / alert accent color. |
| **Dark Mode** | `dark_mode` | `true` | Use dark colors for the window and automatically adapt legacy commentary HTML colors for legibility. *(Note: The top toolbar now hosts the Fullscreen button; toggle Dark Mode here.)* |
| **Bible Grid** | `simple_bible_menu` | `false` | Use a three-step Book → Chapter → Verse grid menu, ideal for mobile screens. |
| **Bible Compare** | `compare_chapter_in_bible_area` | `false` | Open **Chapter Comparison** in the Bible Area instead of the Tool Area. |
| **Hover Tooltip** | `hover_tooltip` | `false` | Show a short original-language / Strong's note when the pointer rests on a word. |
| **Reverse Interlinear** | `reverse_interlinear` | `false` | On a translation, show the original `FormattedWord` as a superscript after each tagged `wh`, `wl`, or `w` word. On **AHGB**, **ARLXX**, and **ARLXX-a**, show an English gloss the same way: `Translation` from `morphology.sqlite` for AHGB, and `RefinedTranslation` from `morphologyLXX.sqlite` for ARLXX and ARLXX-a. A word with an empty gloss stays plain. The other editions in `~/biblemate/data/original/` stay unchanged. When **Mapped words** is also on, the order on a translation is the translation, this word, then the partner. |
| **Larger Interlinear** | `bigger_interlinear` | `false` | Show the reverse interlinear word, the English gloss on AHGB, ARLXX, and ARLXX-a, and the mapped partner at the same size as the word they follow, each after a space. None of them is a superscript. On those three readers the gloss matches the Hebrew or Greek word. |
| **AHGB Bibles** | `show_ahgb_bibles` | `true` | Show AHGB, AHGB-Int, AHGB-Par, AHGB-Dis, and AHGB-Lin in the left menu. |
| **ARLXX Bibles** | `show_arlxx_bibles` | `false` | Show ARLXX, ARLXX-Int, and ARLXX-Par in the left menu. |
| **ARLXX-a Bibles** | `show_arlxx_a_bibles` | `false` | Show ARLXX-a, ARLXX-Int-a, and ARLXX-Par-a in the left menu. |
| **Note marks** | `notes` | `true` | Place a mark beside a verse that has a saved note. |
| **Keep Audio** | `keep_audio_playing` | `false` | Keep **Bible Audio** and **Bible Podcast** (including inside **Multi-Tool Workspace**) playing when switching to other tabs in the Tool Area, until another recording starts. |
| **Focus Button** | `show_focus_button` | `false` *(desktop)* / `true` *(mobile)* | Show or hide the draggable floating **Focus Mode** button (does not toggle Focus Mode itself). |
| **Selection Bar** | `selection_action_bar` | `true` | Show a compact icon-only quick-action bar whenever text is selected in the Bible Area or Tool Area (ignored inside input fields and note editors). Actions in order: **Share** *(mobile)*, **Copy**, **Lookup** (`abc`, [Word Lookup & Offline TTS](../tools/tool_word_lookup.md), also via `Ctrl+E` / `Cmd+E`), **Search Bible**, **Search Tools** menu (**Parallels → Lexicons**), **Verse Note** (auto-appends to the selected verse's note and opens the editor), **Quote in Agents** (quotes the exact selected verse), and **Close**. Adapts automatically to desktop and mobile layouts. |
| **English Accent** | `english_accent` | `"american"` | Preferred English pronunciation accent (`American` / `British`) for offline TTS across macOS, Windows, Linux (Piper), and Mobile. |
| **Chinese Accent** | `chinese_accent` | `"mandarin"` | Preferred Chinese pronunciation accent (`Mandarin` / `Cantonese`) for offline TTS across macOS, Windows, Linux (Piper / Sherpa-ONNX), and Mobile. |
| **Fullscreen** | *(window state)* | `false` | Expand the window to fill the screen; toggle again to exit fullscreen. Also available directly from the **Fullscreen** button in the top toolbar. |

**Septuagint** is its own heading in Settings, after these toggles. It uses the Hebrew–Septuagint map.

| Option | Key | Default | Description |
|---|---|---|---|
| **Septuagint pairing** | `lxx_pair_min_conf` | `50` | How close a Hebrew word and its Septuagint partner must be before they are treated as a pair. The range is `30`–`97`. A higher number keeps only the closer pairs. An empty box, or a number of `0` or less, is saved as `50`. Highlighting, the word tooltip, the word written beside a word, and verse comparison all use this number. |
| **Mapped words** | `lxx_show_mapped_words` | `false` | When on, each Hebrew word shows the Septuagint word it translates, and each Septuagint word shows the Hebrew. A word with no partner, such as אֵת or the Greek ὁ in Genesis 1:1, is marked with a dotted underline. |

---

### 2. Smart Searches

Controls how many closest articles or verses are kept for offline fuzzy/phonetic reference search and Smart Bible Search (BM25 + WordNet lemma/synonym expansion):

| Option | Key | Default | Range | Description |
|---|---|---|---|---|
| **Similar articles** | `top_similar_entries` | `20` | `3`–`100` | Maximum number of closest reference articles returned by fuzzy/phonetic fallback search. |
| **Similar verses** | `top_similar_verses` | `20` | `5`–`200` | Maximum number of closest verses returned by Smart Bible Search. |

---

### 3. BibleMate Agents

- **Overview**: Explains that **BibleMate Agents** runs through your signed-in **Antigravity**, **Claude Code**, **Grok Build**, or **Codex** CLI—no API key is used. Choose the CLI, a persona, and a skill inside the **Agents** panel.
- **Agents instructions**: Opens the localized [BibleMate Agents](../agents/README.md) documentation.

---

### 4. Cloud Notes Sync

Notes can sync two-way through Google Drive using your own Google Cloud OAuth desktop client:

| Option | Key | Default | Description |
|---|---|---|---|
| **Notes sync instructions** | *(link button)* | — | Opens the localized [Notes, Notepad & Sync](../tools/tool_notes_notepad.md) guide with step-by-step Google Cloud OAuth setup instructions. |
| **Google client ID** | `google_client_id` | `""` | Google Cloud OAuth client ID (masked by default with a show/hide visibility toggle). |
| **Google client secret** | `google_client_secret` | `""` | Google Cloud OAuth client secret (masked by default with a show/hide visibility toggle). |

---

### 5. Bible & Study Resources

| Option | Key | Default | Description |
|---|---|---|---|
| **Primary Bible** | `primary_bible` | `"NET"` | Default Bible translation for the primary Bible pane and default lookups. |
| **Secondary Bible** | `secondary_bible` | `"KJV"` | Default secondary Bible translation. |
| **Verse Comparison** | `verse_comparison_mode`, `verse_comparison_bibles` | `"default"`, `[]` | Choose **Default** (uses built-in comparison set) or **Custom** to pick multiple **Comparison Versions** for Verse Comparison. |
| **Chapter Comparison** | `chapter_comparison_mode`, `chapter_comparison_bibles` | `"default"`, `[]` | Choose **Default** or **Custom** to pick multiple **Comparison Versions** for Chapter Comparison. |
| **Favorite commentaries** | `favorite_commentaries` | `[]` | Pin up to **3** commentaries to the Commentary favorites bar. Leave empty for **AI**, **Cambridge**, and **the Biblical Illustrator**. |
| **Hebrew Lexicon** | `hebrew_lexicon` | `"TBESH"` | Default Hebrew lexicon module. |
| **Greek Lexicon** | `greek_lexicon` | `"TBESG"` | Default Greek lexicon module. |
| **AHGB-Par OT Translation 1** | `opb_ot_trans1` | `"KJV"` | First Old Testament clause-level translation for **AHGB-Par** (Original Parallel Bible). |
| **AHGB-Par OT Translation 2** | `opb_ot_trans2` | `"NET"` | Second Old Testament clause-level translation for **AHGB-Par**. |
| **AHGB-Par NT Translation 1** | `opb_nt_trans1` | `"KJV"` | First New Testament clause-level translation for **AHGB-Par**. |
| **AHGB-Par NT Translation 2** | `opb_nt_trans2` | `"NET"` | Second New Testament clause-level translation for **AHGB-Par**. |
| **AHGB-Dis OT Translation** | `odb_ot_trans` | `"NET"` | Old Testament translation shown in **AHGB-Dis** (Original Discourse Bible). |
| **AHGB-Dis NT Translation** | `odb_nt_trans` | `"NET"` | New Testament translation shown in **AHGB-Dis**. |
| **ARLXX-Par Translation 1** | `arlxx_par_trans1` | `"ABT-LXX-L"` | First clause translation for **ARLXX-Par**, chosen from `~/biblemate/data/clauses_lxx`. |
| **ARLXX-Par Translation 2** | `arlxx_par_trans2` | `"ABT-LXX"` | Second clause translation for **ARLXX-Par**. |
| **ARLXX-Par-a Translation 1** | `arlxx_par_a_trans1` | `"ABT-LXX-L-a"` | First clause translation for **ARLXX-Par-a**. |
| **ARLXX-Par-a Translation 2** | `arlxx_par_a_trans2` | `"ABT-LXX-a"` | Second clause translation for **ARLXX-Par-a**. |

---

### 6. Data & Local HTTP API

| Option | Key | Default | Description |
|---|---|---|---|
| **Verse display limit** | `verses_limit` | `2000` | Maximum verses shown at one time (`1`–`50000`, with increment/decrement stepper buttons). |
| **Check for library updates at launch** | `check_library_on_launch` | `true` | Automatically check GitHub for Bible/reference library updates when the app launches. |
| **Check for app updates at launch** | `check_app_on_launch` | `true` | Automatically check GitHub for newer BibleMate AI Desktop releases at launch. |
| **Check for library updates** | *(action button)* | — | Immediately check and download available library updates (`data`, plus `data_custom` when a valid **Developer Data Token** is set). |
| **Check for app updates** | *(action button)* | — | Immediately check for a newer published desktop release. |
| **More Audio** | *(action button)* | — | Opens the **More Audio** dialog to download additional Bible audio recordings (`NET`, `AHGB`, `BHS5`, and `OGNT` are installed automatically). By default only missing or updated files are downloaded; turn on **Replace** to overwrite existing files. Includes private audio sets when a valid **Developer Data Token** is configured. |
| **Manage Modules** | *(action button)* | — | Opens the **Manage Modules** dialog to install or delete individual **Bibles**, **Commentaries**, and **Books** dynamically discovered from `eliranwong/biblematedata` — and from `accordbible/data_custom` (marked with a `Custom` badge) when a valid **Developer Data Token** is configured. Both Desktop and Mobile use **Selective / On-Demand** downloads: Core + starter modules install automatically, existing installed modules upgrade during library checks, and any uninstalled public or custom Bible/Commentary downloads automatically on demand when requested. |

#### Core Data vs. Selective / On-Demand Data

BibleMate classifies files dynamically by folder (no hardcoded lists), keeping interconnected study databases always available while letting large leaf modules install on demand or be deleted to save space:

| Category | Included Files | Behavior |
|---|---|---|
| **Core Data** *(always downloaded & updated)* | Starter Bibles (`bibles/NET.bible`, `bibles/KJV.bible`), starter Commentary (`commentaries/cAIC.commentary`), `cross-reference.sqlite`, `indexes2.sqlite`, `study_titles.sqlite`, `collections3.sqlite`, `images.sqlite`, `morphology.sqlite`, `morphologyLXX.sqlite`, `mapping_BHSA_LXX.sqlite`, `tagged_translations*.sqlite`, `data/*` (dictionaries, encyclopedias, topics/people/places, book analysis, chapter summaries), `lexicons/*`, `lookup/*` (`english.sqlite`, `chinese.sqlite`), `clauses/*`, `clauses_lxx/*`, `original/*` | Downloaded automatically on first launch and kept up to date by **Check for library updates**. Cannot be deleted via Manage Modules. |
| **Selective / On-Demand Data** *(public & custom)* | All other `bibles/*.bible`, all other `commentaries/*.commentary`, all `books/*.book`, plus all `bibles/*`, `commentaries/*`, and `books/*` in `accordbible/data_custom` (when a valid Developer Data Token is set) | Skipped during initial bulk sync when not yet installed; upgraded automatically once installed; downloaded automatically on demand when opened by any feature; installable/deletable anytime in **Settings → Manage Modules**. |
| **On-Demand Media & Voices** | Bible Audio sets (`More Audio`), Bible Podcast, and Linux neural TTS voice models (`~/biblemate/data/tts/`) | Downloaded only when requested; Bible Audio sets can be deleted via **Settings → Delete**. |
| **Retired *(never downloaded)*** | `vectors/*` | Automatically skipped (replaced by `study_titles.sqlite` + offline Smart Search). |
| **Replace** | `replace_audio` | `false` | Toggle next to **More Audio**. When on, audio downloads overwrite existing audio files in place; when off (default), only missing or updated files are downloaded. Hidden while **Delete** is on. |
| **Delete** | *(session toggle)* | off | Toggle next to **Replace**. When on, **More Audio** becomes **Installed Audio** and lists only installed audio sets (with sizes); selecting one shows a confirmation with the space to be freed, then deletes it. If no audio is installed, a notice appears and the toggle returns to off; it also switches off automatically after the last audio set is deleted. Works offline and also covers private audio sets. |
| **Developer Data Token** | `developer_data_token` | `""` | Optional read-only GitHub Fine-grained PAT (`Contents: Read-only`) for downloading experimental developer datasets (`data_custom`) and private audio repositories. Verified automatically on blur; when valid, **Data updates at launch**, **Check for data updates**, and **More Audio** include custom resources. |
| **Enable Local HTTP API (restart required)** | `enable_local_http_api` | `false` | Start the local `127.0.0.1` REST API server on launch (requires app restart to take effect). |
| **Port** | `http_port` | `33355` | Port number for the Local HTTP API. |

---

### 7. Dialog Actions (Bottom Bar)

- **Rescan Data**: Rescans `~/biblemate/data` and `~/biblemate/data_custom` to discover newly added Bibles, commentaries, books, audio, or podcasts.
- **Reset All Preferences**: Restores all settings to their factory defaults after confirmation. **Bookmarks, reading history, verse highlights, saved notes, reading plan progress, Google Drive OAuth credentials, and custom Multi-Tool presets are preserved.**
- **Source code**: Opens the GitHub repository (`eliranwong/biblematedesktop`).
- **Documentation**: Opens the online documentation directory.
- **Cancel / Save**: Discards unsaved changes or saves preferences to `~/biblemate/biblematedesktop.json`.

---

## Additional `biblematedesktop.json` Keys

Some workspace, tool, and state preferences are managed directly in their respective panels or automatically persisted in `~/biblemate/biblematedesktop.json`:

| Key | Default | Description |
|---|---|---|
| `favorite_commentary` | `"AIC"` | Primary commentary module |
| `favorite_encyclopedia` | `"ISB"` | Default encyclopedia |
| `favorite_lexicon` | `"Morphology"` | Default lexicon tab |
| `default_tool` | `"Agents"` | Default tool on fresh launch |
| `compare_chapter_verse_by_verse` | `false` | Verse-by-Verse vs. Side-by-Side layout in Chapter Comparison |
| `compare_chapter_diff` | `false` | Enable word-diff highlighting in Chapter Comparison |
| `search_mode` | `1` | `1`=Literal, `2`=Regex, `3`=Smart |
| `search_case_sensitivity` | `false` | Case-sensitive literal search |
| `layout` | `2` | `1`=Bible Area Only, `2`=Bible + Tool Areas, `3`=Tool Area Only |
| `layout_swap_button` | `true` | Show floating layout swap button |
| `bible_select_button` | `true` | Show floating Go / Bible select button |
| `selection_action_bar` | `true` | Show the **Selection Bar** popup (`Share` on mobile, `Copy`, `Lookup`, `Search Bible`, `Search Tools`, `Verse Note` auto-append, `Quote in Agents`) whenever text is selected (ignores inputs/editors) |
| `highlight_labels` | `{}` | Custom inductive study category names for each highlight color (e.g. *Promises*, *Commands*, *Theology*, *Key Verses*), shown in Verse Tools and Study Hub |
| `multitool_cols` | `2` | Multi-Tool columns (1–5) |
| `multitool_height_scale` | `1.0` | Multi-Tool pane height scale (`0.5`–`2.5`) |
| `multitool_custom_presets` | `{}` | Saved custom Multi-Tool layouts |
| `auto_scroll` | `true` | Synchronized scrolling |
| `loop_audio` / `loop_podcast` | `true` / `true` | Loop audio or podcast playback |
| `media_rate` | `1` | Playback speed: `0.5×`, `0.75×`, `1×`, `1.25×`, `1.5×`, `1.75×`, or `2×` |
| `workspace_backend` | `"agy"` | Default CLI in BibleMate Agents (`agy`, `claude`, `grok`, `codex`) |
| `google_redirect_uri` | `""` | Optional Google Drive OAuth redirect URI |
