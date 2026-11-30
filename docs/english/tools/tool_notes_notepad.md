# Notes, Notepad & Google Drive Sync

**BibleMate AI Desktop** takes a **local-first** approach to your personal study notes: every note is stored as a standard **Markdown (`.md`)** file on your own computer in `~/biblemate/notes/`, with optional two-way Google Drive sync and `.zip` backup archives.

---

## How It Impacts Bible Study

Your insights, sermon outlines, and devotional reflections belong to you:
- **Future-Proof Plain Markdown**: Even outside BibleMate, your notes are clean `.md` files you can read, search, or back up anywhere.
- **Scripture-Aware Writing**: Any Bible reference you write (like `John 3:16` or `Rom 8:28`) automatically becomes a clickable link when rendered, letting you build a personal cross-referenced study library.

---

## Notes (`Notes`) & Notepad (`Notepad`)

### Verse, Chapter & Book Notes (`Notes`)
- **Three Scopes**: Switch seamlessly between **Verse**, **Chapter**, and **Book** notes for your current passage.
- **Note Indicators**: Verses and books with saved notes display an indicator icon in the Bible reader.
- **Search All Notes**: Search across every note file in `~/biblemate/notes/` and jump straight to matching passages.
- **Live Reference Linking**: Clickable Bible links in preview mode open passages in the Bible pane.

### Global Notepad (`Notepad`)
- A persistent, general-purpose Markdown scratchpad (`notepad.md`) for sermon prep, prayer lists, topical research, or pasting quotes from BibleMate Agents.

---

## Google Drive Two-Way Sync

Optionally synchronize `~/biblemate/notes/` across devices using your own Google Drive OAuth credentials:
1. Open **Settings → Notes / Sync** (or the **Sync** button in the Notes toolbar).
2. Configure `google_client_id`, `google_client_secret`, and `google_redirect_uri` in `~/biblemate/biblematedesktop.json` (or `~/biblemate/biblemateweb.config`).
3. Click **Connect Google Drive** to authorize via OAuth2.
4. Click **Sync Now** anytime (or let auto-sync run after saving a note).
5. **Safe Conflict Handling**: If both local and remote copies were edited independently, BibleMate saves a conflict copy in `~/biblemate/notes/conflicts/` rather than overwriting your work.

---

## `.zip` Backup & Import

- **Export Notes Zip**: Package your entire `~/biblemate/notes/` folder into a `.zip` archive via the native OS Save dialog.
- **Import Notes Archive**: Restore or merge notes from a `.zip` backup archive.
