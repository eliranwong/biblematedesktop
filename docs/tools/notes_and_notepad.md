# Notes, Notepad, Google Drive Sync & Archives

## Local-First Markdown Notes

All personal study notes are stored locally as plain Markdown files under `~/biblemate/notes/`:

- **Four Note Scopes**:
  - **Verse Notes**: Per-verse notes (displayed with a note indicator next to the verse number in the Bible pane).
  - **Chapter Notes**: Per-chapter notes (chapter button turns gold when saved).
  - **Book Notes**: Per-book notes (book button turns gold when saved).
  - **Global Notepad**: A scratchpad for general study notes and appended verses/chapters.
- **Full-Pane Editor & Reader**:
  - Toggle between **Edit** and **Read** modes using the full height of the pane.
  - **Read Mode** automatically turns scripture references (English and Chinese, e.g., `John 3:16`, `約翰 12:40`) into clickable links that open in the Bible pane.
- **Notes Library & Filtering**:
  - Browse all saved verse, chapter, and book notes sorted in canonical Bible order.
  - Filter by reference or full-text content (including single-character Chinese queries) with matching excerpts.
  - Jump directly by typing `John 3:16`, `John 3`, or a book name.
- **Import & Export**: Download or import individual Markdown notes, or clear the Notepad.

---

## Google Drive Two-Way Sync

Verse notes support optional two-way synchronization with Google Drive's app folder (compatible with `biblemateweb`):

1. **Local-First Saving**: Notes are always saved to `~/biblemate/notes/` first.
2. **Automatic Two-Way Sync**: When online and signed in, changes sync both ways with Google Drive.
3. **Conflict Protection**: If a note was edited on both devices while offline, the newer version is kept as the active note and the older copy is preserved safely under `~/biblemate/notes/conflicts/`.
4. **Configuration & Sign-In**: Put `google_client_id` and `google_client_secret` in `~/biblemate/biblematedesktop.json`. `~/biblemate/biblemateweb.config` is used only when those two settings are empty.
   - **Temporary Callback Server**: During interactive sign-in, the app temporarily listens on `http://127.0.0.1:33355/auth` (the same address the web app registers; the Google client also needs `http://localhost:33355/auth`) and closes the listener as soon as sign-in completes. Normal app usage and background syncing do not keep port `33355` open.
   - **Avoiding Port Conflicts with `biblemateweb`**: If `biblemateweb` is already running on port `33355` when you click sign in, the port will be busy. Either stop `biblemateweb` briefly while signing in once, or set `google_redirect_uri` in `~/biblemate/biblematedesktop.json` to another loopback `http://127.0.0.1:<port>/<path>` or `http://localhost:<port>/<path>` address that is registered on your Google OAuth client.
   - Check sync status, sign in, or trigger **Sync Now** directly from the Notes toolbar.

---

## Note Archives (`biblemate_notes.zip`)

- **Export Notes Archive**: Packages all verse, chapter, book notes, and the Notepad into a single `biblemate_notes.zip` containing both Markdown files and `biblemateweb`-compatible JSON (`verse_id` + text).
- **Import Notes Archive**: Imports `biblemate_notes.zip`, single web JSON note files, or Markdown files named like `43_3_16.md` directly into `~/biblemate/notes/`.
