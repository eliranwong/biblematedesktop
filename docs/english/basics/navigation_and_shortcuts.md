# Navigation, Quick Search & Shortcuts

Efficient navigation lets you move effortlessly between passages, compare cross-references, and return to earlier studies without losing your train of thought.

---

## Top Toolbar

The top toolbar gives you single-click access to core controls:

- **Left Drawer Toggle**: Opens/closes the slide-out navigation menu containing all Study Tools, Search categories, and Settings.
- **Bible Selector & Reference Picker**: Choose the active translation and jump to any Book, Chapter, and Verse via the **Bible Selection Dialog**.
- **Quick Search Box**: Jump directly to any verse, tool, search, or query syntax (`Ctrl+F` / `Cmd+F`).
- **Back / Forward Buttons**: Step backward or forward through your reading history (`Alt+Left` / `Alt+Right`).
- **Bookmarks & History**: Save favorite passages and revisit recently read chapters.
- **Layout Toggle**: Switch between **Bible Area Only**, **Bible + Tool Areas**, and **Tools Only**.
- **Fullscreen Toggle**: Expand the window to fill the screen, or click again to exit fullscreen.
- **Sync Toggle**: Enable or disable synchronized navigation between the Bible pane and Tool pane.
- **BibleMate Agents (Robot Icon)**: Open the unified AI workspace directly.
- **Share / QR Code**: Copy a `biblemate://` deep link or display a scannable QR code for the current passage and active tool.
- **Settings (Gear Icon)**: Open preferences (including Dark Mode, Font Size, Keep Audio, Fullscreen, Semantic Searches, Cloud Notes Sync, Study Resources), library updates, audio downloads, and app updates.

---

## Quick Search Box

The **Quick Search** box in the top toolbar is a universal command bar. Type any of the following and press `Enter`:

| Input | Action |
|---|---|
| `John 3:16` or `創 1:1` | Jumps to that verse in the active Bible pane (supports English & Chinese abbreviations) |
| `Rom 8:28; 1 Cor 13:4` | Opens multiple passages |
| `NET:::John 3:16` | Opens `John 3:16` specifically in the `NET` translation |
| `barnes:::John 3:16` | Opens Barnes' Commentary on `John 3:16` in the Tool pane |
| `xrefs:::Rom 8:28` | Opens Cross-References for `Rom 8:28` |
| `.help` | Lists supported triple-colon (`:::`) query commands |
| `.resources` | Lists all discovered Bible, commentary, lexicon, and reference codes |

---

## Bookmarks & Reading History

- **Bookmarks**: Click the bookmark icon in the toolbar to bookmark the current passage or jump to any saved bookmark. Bookmarks are persisted in `~/biblemate/biblematedesktop.json`.
- **Reading History**: Every passage jump is recorded in your reading history. Use the **Back** and **Forward** buttons (or `Alt+Left` / `Alt+Right`) to retrace your steps—ideal when following a chain of cross-references and returning to your main text.

---

## Share Link & QR Code

Click the **Share** button in the toolbar to:
- Copy a `biblemate://` deep link capturing your current Bible translation, book/chapter/verse, active tool, tool query, and layout.
- Display a **QR Code** (generated locally in pure Go) so you can scan and open the exact same passage in **BibleMate AI Web** or another device.

---

## Keyboard Shortcuts

| Shortcut | Context | Action |
|---|---|---|
| `Alt + Left` | Global | Navigate Back in reading history |
| `Alt + Right` | Global | Navigate Forward in reading history |
| `Ctrl + F` / `Cmd + F` | Global | Focus and select the Quick Search box |
| `Ctrl + B` / `Cmd + B` | Global | Switch layout to **Bible Area Only** |
| `Ctrl + T` / `Cmd + T` | Global | Switch layout to **Tool Area Only** |
| `Ctrl + P` / `Cmd + P` | Global | Switch layout to **Bible + Tool Areas** |
| `Ctrl + W` / `Cmd + W` | Global | Toggle **Fullscreen** / Exit Fullscreen |
| `Ctrl + D` / `Cmd + D` | Global | Toggle **Left Menu Drawer** open/close |
| `Ctrl + M` / `Cmd + M` | Global | Open **Multi-Tool Workspace** |
| `Ctrl + G` / `Cmd + G` | Global | Open **BibleMate Agents** |
| `Ctrl + S` / `Cmd + S` | Notes / Notepad / Agents Edit Mode | Save current note |
| `Ctrl + S` / `Cmd + S` | BibleMate Agents Chat | Send prompt |
| `Ctrl + Enter` / `Cmd + Enter` | BibleMate Agents Chat | Send prompt |
| `Arrow Up` / `Arrow Down` | Agents `/` Menu | Navigate slash-command suggestions |
| `Tab` / `Enter` | Agents `/` Menu | Insert selected slash command |
| `Arrow Up` | Tool Input Boxes | Restore previous search/reference query |
