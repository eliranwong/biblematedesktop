# Custom Resources (`~/biblemate/data_custom/`)

BibleMate AI Desktop automatically creates and scans `~/biblemate/data_custom/` alongside `~/biblemate/data/`, allowing you to add personal or third-party study modules without modifying core files.

## Supported Custom Folders & Formats

| Path / File | Purpose |
|---|---|
| `~/biblemate/data_custom/bibles/*.bible` | Custom Bible translations (appear in Bible menus, search, comparison, and local API) |
| `~/biblemate/data_custom/clauses/*.clause` | Custom clause modules for Original Parallel Bible (`OPB`) |
| `~/biblemate/data_custom/commentaries/*.commentary` | Custom commentary modules (e.g., Constable, Chinese study Bibles) |
| `~/biblemate/data_custom/books/*.book` | Custom reference books (with optional media files served via `/bookmedia/`) |
| `~/biblemate/data_custom/audio/bibles/<VERSION>/` | Custom Bible audio recordings |

## Rescanning & Custom Data Directory

- **Rescan Data**: After adding or removing files in `data_custom/`, open **Settings** and click **Rescan Data** to refresh available modules immediately without restarting.
- **Custom Data Folder Override**: If your main `data/` library lives on another drive or folder, set **Custom Data Folder** (`data_dir_override`) in Settings (leave blank for `~/biblemate/data`).
