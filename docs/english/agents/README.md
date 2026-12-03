# BibleMate Agents

**BibleMate Agents** is the unified AI workspace in BibleMate AI Desktop (replacing the separate Chat, Partner, Agent, and Studio modes of the web version). Open it anytime from the **robot icon** in the top toolbar, the Left Drawer, or a Tool Pane `+` menu.

---

## How It Impacts Bible Study

Instead of copy-pasting verses into a browser chatbot without context, **BibleMate Agents** runs directly inside your `~/biblemate/` study directory:
- **Zero Separate API Keys**: Uses your existing signed-in local AI CLIs (`agy`, `claude`, `grok`, `codex`).
- **Scripture-Linked Replies**: Every Bible reference in an AI response is clickable and opens directly in your Bible pane.
- **Workspace-Aware**: Agents can read and write Markdown study files in `~/biblemate/`, use BibleMate's personas and skills, and combine AI reasoning with instant local database lookups.

---

## Supported Local CLIs

BibleMate Agents automatically detects signed-in CLIs on `PATH` and common install locations (`~/.local/bin`, `~/.grok/bin`, `/opt/homebrew/bin`, `/usr/local/bin`, `~/.nvm`):

| CLI | Label | Workspace Folder |
|---|---|---|
| `agy` | **Antigravity** | `~/biblemate/.agents` |
| `claude` | **Claude Code** | `~/biblemate/.claude` |
| `grok` | **Grok Build** | `~/biblemate/.grok` |
| `codex` | **Codex** | `~/biblemate/.codex` |

Uninstalled or unavailable CLIs appear disabled.

### Installing & Signing In

Install and sign in to any of the CLIs in your terminal, then restart BibleMate AI Desktop (or reopen the **Agents** tab) so it can detect them:

- **Antigravity (`agy`)**
  - **Download**: [antigravity.google/download](https://antigravity.google/download) (this page offers downloads for different platforms—be sure to look for the **CLI** download).
  - **Sign in**: Run `agy` in your terminal and follow the sign-in prompt to authenticate.
- **Claude Code (`claude`)**
  - **Download**: [code.claude.com/docs/en/quickstart](https://code.claude.com/docs/en/quickstart)
  - **Sign in**: After installing, run `claude` in your terminal and complete the interactive sign-in flow.
- **Grok Build (`grok`)**
  - **Download**: [grok.com/news/grok-build-cli](https://grok.com/news/grok-build-cli)
  - **Sign in**: After installing, run `grok` in your terminal and follow the sign-in prompt to authenticate.
- **Codex (`codex`)**
  - **Download**: [learn.chatgpt.com/docs/codex/cli#getting-started](https://learn.chatgpt.com/docs/codex/cli#getting-started)
  - **Sign in**: After installing, run `codex` in your terminal and complete the sign-in flow.

---

## Personas, Skills & Slash Commands (`/`)

- **Personas & Skills**: Toggle **Persona** and **Skill** selectors to shape how the agent approaches your study; options load dynamically from the active CLI's workspace folder in `~/biblemate/` and can be filtered by typing.
- **Slash Command Autocomplete (`/`)**: Type `/` in the prompt box to open a scrollable menu of every local lookup, skill, and command file in that CLI's workspace folder. Use `Arrow Up` / `Arrow Down` to navigate and `Tab` or `Enter` to insert.
- **New Conversation**: Clears the current CLI session to start fresh.

---

## Live Execution Panels & Workspace Files

While a CLI is running, three collapsible panels stream live progress and collapse automatically when the turn finishes (you can reopen them anytime):
1. **Thinking Monologue**: Live reasoning stream (from Antigravity's transcript, Grok's message stream, or Codex's reasoning summary).
2. **Tool Execution**: Live tool calls and subagent planner steps.
3. **System Log**: CLI execution status and diagnostics.

### Interactive Links & Workspace Browser
- **Scripture Links**: Clicking any scripture reference in an Agent reply (e.g., `Psalm 121:3–4`) opens it in the Bible pane.
- **File & Web Links**: Relative file links resolve from `~/biblemate/` and open in the built-in workspace file viewer/editor; external URLs open in your default browser.
- **Workspace Folder Browser (`Saved studies`)**:
  - Click the **Folder** button to browse `~/biblemate/` study files, create new topic notes (defaulting to `~/biblemate/notes/topics/`), rename, delete, or export them.
  - Click anywhere outside the file panel (such as the chat or editor area) to close it automatically.
  - **Edit Mode & Saving**: When editing a Markdown file, clicking **Save** (or pressing `Ctrl + S` / `Cmd + S`) saves your changes and keeps you in edit mode so you can continue writing; click **Read** when you want to switch back to reader mode.
  - **Automatic Note Sync & Live Refresh**: Creating, editing, renaming, or deleting files under `~/biblemate/notes/`—whether via the Agents UI or an external Agent CLI—automatically rebuilds the note index, triggers Google Drive sync (showing `Saved and synced!` once synced online), and refreshes open Notes/Notepad tabs and the file browser. You can also click the **Google Drive** cloud button in the **Saved studies** toolbar to sync manually.

---

## Quoting Text & Verses

- **Quote Highlight**: Highlight text anywhere in the Bible pane, a study tool, an Agent reply, or the prompt box, then click **Quote highlight** (or use **Quote in Agents** from a verse context menu or search hit).
- **Quote This Verse**: Inserts the currently selected Bible verse into the prompt.
- Quoted snippets appear as a removable chip above the prompt until sent.

---

## Instant Local Lookups (No CLI Required)

The quick-action buttons below the conversation—or typing the corresponding `/` command—query your local `~/biblemate/data/` databases instantaneously without invoking an AI CLI:

| Command | Example | Action |
|---|---|---|
| `/bible` | `/bible NET John 3:16` | Load Bible verse(s) |
| `/commentary` | `/commentary AIC John 3:16` | Load commentary entry |
| `/lexicon` | `/lexicon BDB H430` | Load lexicon entry |
| `/search` | `/search NET love` | Search Bible verses |
| `/summary` | `/summary John 3` | Load chapter summary |
| `/analysis` | `/analysis John` | Load book analysis |
| `/testimony` | `/testimony faith` | List or search local testimonies |

Any prompt that is not one of these local lookups streams from your selected AI CLI.

---

## Shortcuts

- `Ctrl + S` / `Cmd + S`: Save the open note when in edit mode (or send the prompt when in chat)
- `Ctrl + Enter` / `Cmd + Enter`: Send prompt

---

## Remote Agent Server (Optional Alternative)

Prefer not to install AI CLIs on this computer (or want to share one central workstation/server across multiple computers)? BibleMate AI Desktop can connect to a **BibleMate Remote Agent Server** (`biblemate-server`) instead of running local CLIs:

1. Open **Settings → BibleMate Agents** and switch from **Local CLI** to **Remote Agent Server**.
2. Enter your **Remote Agent Server URL** (for example `http://192.168.1.50:33356` or `https://...`) and **Remote Agent Token (optional)**, then click **Save**.
3. Open **BibleMate Agents**—installed CLIs, personas, and skills on the remote server load automatically and stream live.

👉 **Step-by-step server setup guide:** [Remote Agent Server Setup](remote_agent_server.md)
