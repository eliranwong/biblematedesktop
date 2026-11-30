# BibleMate Agents

**BibleMate Agents** is the unified AI workspace in BibleMate AI Desktop (replacing the separate Chat, Partner, Agent, and Studio modes of the web version). Open it anytime from the **robot icon** in the top toolbar, the Left Drawer, or a Tool Pane `+` menu.

---

## Supported Local CLIs

BibleMate Agents runs directly through your signed-in local CLI tools inside `~/biblemate/`—no separate API keys are needed inside BibleMate:

| CLI | Label | Workspace Folder |
|---|---|---|
| `agy` | **Antigravity** | `~/biblemate/.agents` |
| `claude` | **Claude Code** | `~/biblemate/.claude` |
| `grok` | **Grok Build** | `~/biblemate/.grok` |
| `codex` | **Codex** | `~/biblemate/.codex` |

Unavailable/uninstalled CLIs are shown as disabled.

---

## Personas, Skills & Slash Commands

- **Personas & Skills**: Toggle **Persona** and **Skill** selectors when needed; options are loaded dynamically from the selected CLI's workspace folder in `~/biblemate/` and can be filtered by typing.
- **Slash Command Autocomplete (`/`)**: Typing `/` in the prompt box opens a scrollable menu of every lookup, skill, and command file in that CLI's workspace folder. Use Arrow keys to navigate and `Tab` or `Enter` to insert.
- **New Conversation**: Starts a fresh CLI session.

---

## Live Execution Panels & Output

While a CLI is running, three collapsible panels stream live progress and close automatically when the turn finishes (you can reopen them anytime):
1. **Thinking Monologue**: Live reasoning stream (from Antigravity's conversation/transcript, Grok's message stream, or Codex's reasoning summary).
2. **Tool Execution**: Live tool calls and subagent planner steps.
3. **System Log**: CLI execution status and logs.

### Interactive Links & Workspace Files
- **Scripture Links**: Clicking a scripture reference in an Agent reply (e.g., `Psalm 121:3–4`) opens it in the Bible pane.
- **File & Web Links**: Relative file links resolve from `~/biblemate/`, opening in the built-in workspace file viewer/editor; external URLs open in your default browser.
- **Workspace Folder Browser**: Click the **Folder** button to browse `~/biblemate/` study files, read or edit Markdown files, or save study output.

---

## Quoting Text & Verses

- **Quote Highlight**: Highlight text anywhere in the Bible pane, a study tool, an Agent reply, or the prompt box, then click **Quote highlight** (or use **Quote in Agents** from a verse context menu or search hit).
- **Quote This Verse**: Inserts the currently selected Bible verse into the prompt.
- Quoted snippets appear as a removable chip above the prompt until you send.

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

- `Ctrl + S` / `Cmd + S`: Send prompt
- `Ctrl + Enter` / `Cmd + Enter`: Send prompt
