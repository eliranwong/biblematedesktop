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

Optionally synchronize `~/biblemate/notes/` across devices using your own Google Drive OAuth credentials. Google requires an OAuth 2.0 **Client ID** and **Client Secret** so BibleMate AI Desktop can sign in to your Google account and store notes privately in your Google Drive app folder.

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
2. In **Notes**, click **Connect Google Drive** (or the **Sync** button) to sign in with Google in your browser and grant access.
3. Click **Sync Now** anytime (or let auto-sync run after saving a note).
4. **Safe Conflict Handling**: If both local and remote copies were edited independently, BibleMate saves a conflict copy in `~/biblemate/notes/conflicts/` rather than overwriting your work.

---

## `.zip` Backup & Import

- **Export Notes Zip**: Package your entire `~/biblemate/notes/` folder into a `.zip` archive via the native OS Save dialog.
- **Import Notes Archive**: Restore or merge notes from a `.zip` backup archive.
