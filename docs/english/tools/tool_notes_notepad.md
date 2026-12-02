# Notes, Notepad & Google Drive Sync

**BibleMate AI Desktop** takes a **local-first** approach to your personal study notes: every note is stored as a standard **Markdown (`.md`)** file on your own computer in `~/biblemate/notes/`, with optional two-way Google Drive sync and `.zip` backup archives.

---

## How It Impacts Bible Study

Your insights, sermon outlines, and devotional reflections belong to you:
- **Future-Proof Plain Markdown**: Even outside BibleMate, your notes are clean `.md` files you can read, search, or back up anywhere.
- **Scripture-Aware Writing**: Any Bible reference you write (like `John 3:16` or `Rom 8:28`) automatically becomes a clickable link when rendered, letting you build a personal cross-referenced study library.

---

## Notes (`Notes`) & Topic Notes (`Notepad`)

### Verse, Chapter & Book Notes (`Notes`)
- **Three Scopes**: Switch seamlessly between **Verse** (`<b>_<c>_<v>.md`), **Chapter** (`<b>_<c>_0.md`), and **Book** (`<b>_0_0.md`) notes for your current passage.
- **Note Indicators**: Verses and books with saved notes display an indicator icon in the Bible reader.
- **Search All Notes**: Search across every verse, chapter, book, notepad, and topic note file and jump straight to matching passages.
- **Live Reference Linking**: Clickable Bible links in preview mode open passages in the Bible pane.
- **Quick Save Shortcut**: Press `Ctrl + S` (Windows/Linux) or `Cmd + S` (macOS) while editing to save without leaving the editor.

### Global Notepad & Multiple Topic Notes (`Notepad`)
- **Default Notepad (`notepad.md`)**: A persistent, general-purpose Markdown scratchpad (`~/biblemate/notes/notepad.md`) for quick study notes or pasting quotes from BibleMate Agents and the Bible reader.
- **Multiple Topic Notes (`~/biblemate/notes/topics/*.md`)**: Click **Add Note** (`note_add`) in the Notepad toolbar to create separate topical Markdown files (for example `faith.md` or `prayer.md`) inside `~/biblemate/notes/topics/`.
- **Topics Drawer**: Click **Topics** to browse, filter, and switch between `Notepad` and all saved topic notes.
- **Manage & Export**: Delete individual topic notes from the toolbar (or use **Clear notepad** in the menu for `notepad.md`). **Save as** in Notepad/Topics defaults to `~/biblemate/notes/topics/`.
- **Quick Save Shortcut**: Press `Ctrl + S` / `Cmd + S` to save at any time.

---

## Google Drive Two-Way Sync

Optionally synchronize your notes across devices using your own Google Drive OAuth credentials. Google requires an OAuth 2.0 **Client ID** and **Client Secret** so BibleMate AI Desktop can sign in to your Google account and store notes privately in your Google Drive app folder (`drive.appdata`).

### What Is Synced (and What Is Not)
- **Synced**:
  - **Verse, Chapter, and Book notes** (`~/biblemate/notes/<b>_<c>_<v>.md`, stored on Drive as `<b_c_v>.json` alongside `bible_index.json` for compatibility with BibleMate Web).
  - **Global Notepad** (`~/biblemate/notes/notepad.md`, stored on Drive as `topic_notepad.json`).
  - **Topic notes** (`~/biblemate/notes/topics/<name>.md`, stored on Drive as `topic_<name>.json`).
- **Not Synced**:
  - Local conflict copies in `~/biblemate/notes/conflicts/`.
  - Arbitrary `.md` files placed directly in `~/biblemate/notes/` root that do not match `<b>_<c>_<v>.md` or `notepad.md` (place topical study notes in `~/biblemate/notes/topics/` so they sync).

### When Sync Runs
Once Google Drive is connected, syncing works **both automatically and manually**:
1. **After saving or deleting a note (2-second debounce)**: Saving or deleting a note in **Notes**, **Notepad / Topics**, or **BibleMate Agents** (including files edited directly on disk by an Agent CLI) schedules a sync 2 seconds after your last edit.
2. **On app startup**: Runs automatically 3 seconds after launch if you are signed in.
3. **Background polling**: Runs every 1 minute while the app is open to pick up changes made on other devices.
4. **Manual sync**: Click the **Google Drive** cloud button in **Notes**, **Notepad / Topics**, or the **Saved studies** panel in **BibleMate Agents** to sync immediately.

### Save Notifications & Offline Behavior
- **Local-First**: Saving always writes to disk immediately and shows **`Saved!`**, even when offline or before Google Drive is configured.
- **Sync Confirmation**: When Google Drive is connected and online, once the background sync completes without errors you will also see **`Saved and synced!`**.
- **Safe Conflict Handling**: If both local and remote copies of a note changed independently since the last sync, BibleMate keeps the newer copy as the active note and saves the other version in `~/biblemate/notes/conflicts/` so nothing is ever lost.

### How to Create a Google Client ID & Client Secret

1. **Create a Google Cloud Project**
   - Open [Google Cloud Console](https://console.cloud.google.com/) and sign in with your Google account.
   - Click the project selector at the top of the page and choose **New Project**.
   - Enter a name (for example, `BibleMate Notes`), click **Create**, and make sure the new project is selected.
2. **Enable the Google Drive API**
   - Open **APIs & Services → Library** (or search for it in the top search bar).
   - Search for **Google Drive API**, select it, and click **Enable**.
3. **Set Up the OAuth Consent Screen**
   - Open **APIs & Services → OAuth consent screen** (or **Google Auth Platform**).
   - Click **Get Started** (or choose **External** and click **Create**), then enter an **App name** (e.g., `BibleMate Notes`) and your Google email for **User support email** and **Developer contact information**.
   - Under **Audience** (or **Test users**), leave the app in **Testing** mode and click **+ Add Users** to add your own Google email address. *(Staying in Testing mode lets you use your own account without submitting the app for Google verification.)*
   - *(Optional)* If you add scopes manually under **Data Access / Scopes**, include `https://www.googleapis.com/auth/drive.appdata`.
4. **Create & Copy the Client ID and Client Secret**
   - Open **APIs & Services → Credentials** (or **Google Auth Platform → Clients**).
   - Click **+ Create Credentials → OAuth client ID** (or **Create client**).
   - Set **Application type** to **Desktop app** (recommended—no redirect URI setup is required).
     - *(If you use **Web application** instead, add `http://127.0.0.1:33355/auth` under **Authorized redirect URIs**.)*
   - Enter a name (e.g., `BibleMate Desktop`) and click **Create**.
   - Copy the **Client ID** and **Client secret** shown in the confirmation dialog. *(You can always find them again later by clicking your client name on the **Credentials / Clients** page.)*

### Connect & Sync in BibleMate AI Desktop

1. Open **Settings** in BibleMate AI Desktop, paste the values into **Google client ID** and **Google client secret**, and save. *(Alternatively, you can add `google_client_id` and `google_client_secret` to `~/biblemate/biblematedesktop.json` or `~/biblemate/biblemateweb.config`; `google_redirect_uri` can be left blank to use the default `http://127.0.0.1:33355/auth`.)*
2. In **Notes**, **Notepad**, or the **Saved studies** panel in **BibleMate Agents**, click the **Google Drive** cloud button to sign in with Google in your browser and grant access.
3. Click the **Google Drive** cloud button anytime to sync immediately, or let auto-sync run automatically after saving, at startup, and every minute in the background.

---

## `.zip` Backup & Import

- **Export Notes Zip**: Package your entire `~/biblemate/notes/` folder into a `.zip` archive via the native OS Save dialog.
- **Import Notes Archive**: Restore or merge notes from a `.zip` backup archive.
