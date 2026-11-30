# Settings Reference

All preferences in **Settings** are stored locally in `~/biblemate/biblematedesktop.json`.

---

## Settings Categories & `biblematedesktop.json` Keys

### General & Appearance
| Key | Default | Description |
|---|---|---|
| `ui_language` | `"eng"` | Interface language: `"eng"` (English), `"tc"` (繁體中文), `"sc"` (简体中文) |
| `dark_mode` | `true` | Enable Dark Mode |
| `font_size` | `100` | Text scale percentage |
| `primary_color` | `"#827e67"` | Primary theme color |
| `secondary_color` | `"#c7c279"` | Secondary theme color |
| `negative_color` | `"#ff384f"` | Negative / accent color |

### Bibles & Original-Language Translations
| Key | Default | Description |
|---|---|---|
| `primary_bible` | `"NET"` | Primary Bible translation |
| `secondary_bible` | `"KJV"` | Secondary Bible translation |
| `opb_ot_trans1`, `opb_ot_trans2` | `"KJV"`, `"NET"` | Two OT translations for `OPB` |
| `opb_nt_trans1`, `opb_nt_trans2` | `"KJV"`, `"NET"` | Two NT translations for `OPB` |
| `odb_ot_trans`, `odb_nt_trans` | `"NET"`, `"NET"` | OT and NT translations for `ODB` |
| `hover_tooltip` | `true` | Show original-language hover tooltips |
| `hebrew_lexicon` | `"TBESH"` | Default Hebrew lexicon |
| `greek_lexicon` | `"TBESG"` | Default Greek lexicon |

### Study Tools, Comparison & Search
| Key | Default | Description |
|---|---|---|
| `favorite_commentary` | `"AIC"` | Primary commentary module |
| `favorite_commentaries` | `[]` | Pinned commentary favorites bar |
| `favorite_encyclopedia` | `"ISB"` | Default encyclopedia |
| `favorite_lexicon` | `"Morphology"` | Default lexicon tab |
| `default_tool` | `"Agents"` | Default tool on fresh launch |
| `verse_comparison_bibles` | `[]` | Translations used in Verse Comparison |
| `chapter_comparison_bibles` | `[]` | Translations used in Chapter Comparison |
| `compare_chapter_verse_by_verse` | `false` | Verse-by-Verse vs. Side-by-Side layout |
| `compare_chapter_diff` | `false` | Enable word-diff highlighting |
| `search_mode` | `1` | `1`=Literal, `2`=Regex, `3`=Semantic |
| `search_case_sensitivity` | `false` | Case-sensitive literal search |
| `top_similar_verses` | `20` | Max semantic verse hits |
| `top_similar_entries` | `5` | Max semantic reference hits |
| `verses_limit` | `2000` | Maximum verses returned per query |

### Layout, Tabs & Multi-Tool
| Key | Default | Description |
|---|---|---|
| `layout` | `2` | `1`=Bible Only, `2`=Split (Both), `3`=Tools Only |
| `show_tabs` | `true` | Show tab bars |
| `default_number_of_tabs1` | `3` | Default Bible tabs (1–10) |
| `default_number_of_tabs2` | `3` | Default Tool tabs (1–10) |
| `layout_swap_button` | `true` | Show floating layout swap button |
| `bible_select_button` | `true` | Show floating Go / Bible select button |
| `multitool_cols` | `2` | Multi-Tool columns (1–5) |
| `multitool_height_scale` | `1.0` | Multi-Tool pane height scale (`0.5`–`2.5`) |
| `multitool_custom_presets` | `{}` | Saved custom Multi-Tool layouts |
| `auto_scroll` | `true` | Synchronized scrolling |

### Audio, Notes, Updates & API
| Key | Default | Description |
|---|---|---|
| `loop_audio` / `loop_podcast` | `true` / `true` | Loop audio or podcast playback |
| `media_rate` | `1` | Playback speed (`0.75`–`2`) |
| `notes` | `true` | Show note indicators in Bible text |
| `workspace_backend` | `"agy"` | Default CLI in BibleMate Agents (`agy`, `claude`, `grok`, `codex`) |
| `check_library_on_launch` | `true` | Auto-check GitHub library updates on launch |
| `check_app_on_launch` | `true` | Auto-check BibleMate AI Desktop app updates on launch |
| `data_dir_override` | `""` | Custom path for `data/` folder |
| `enable_local_http_api` | `false` | Enable `127.0.0.1` REST API |
| `http_port` | `33355` | Local HTTP API port |
| `google_client_id`, `google_client_secret`, `google_redirect_uri` | `""` | Optional Google Drive OAuth credentials for Notes sync |
