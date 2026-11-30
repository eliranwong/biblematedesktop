# Navigation, Quick Search & Shortcuts

## Dynamic Window Title

The desktop window title updates live to reflect your active Bible and study tool, for example:

```text
[NET] John 3:16 · Commentary
```

When the interface language is set to Traditional or Simplified Chinese, the tool name in the window title matches the localized tab name (e.g., `經文註釋`).

---

## Top Toolbar

The top toolbar provides one-click access to:
- **Menu (Drawer Toggle)**: Open or close the Left Drawer.
- **BibleMate Title**: Click to open the **Share Card & QR Code** dialog.
- **Layout Switcher**: Toggle between **Bible Only**, **Split (Both)**, and **Tools Only** views.
- **Back / Forward**: Step backward and forward through your passage and tool history.
- **Quick Search / Jump Box**: Jump to any Bible version, passage, or study tool.
- **Sync Toggle**: Link or unlink synchronized scrolling and passage following between the Bible pane and study tools.
- **Note Marks Toggle**: Show or hide note indicator badges next to verses.
- **Quick Tool Icons**: Direct icons for **Bible**, **Parallel Bible**, **Chapter Comparison**, **Multi-Tool Workspace**, and **BibleMate Agents** (robot icon).
- **Bookmarks & History**: Open your saved bookmarks, verse highlights, and reading history.
- **Share Link**: Copy a `biblemate://` deep link for the current passage and active tool.
- **Settings**: Open the Settings dialog.

---

## Quick Search / Jump Box

The header's Quick Search box understands Bible versions, references, and tool prefixes:

| Input Example | Action |
|---|---|
| `NET` or `net` / `CUV` or `cuv` | Switch the active Bible pane to that translation |
| `John 3:16` or `John 3` | Open that verse or chapter in the active Bible pane |
| `NET:::John 3:16` | Open John 3:16 in NET |
| `bible:::kjv:::John 3` | Open KJV John 3 in the other pane |
| `commentary:::John 3:16` | Open Commentary on John 3:16 |
| `xrefs:::Romans 8` | Open Cross-References for Romans 8 |
| `parousia_zh:::` | Open the Chinese Parousia teaching outline |
| `John 3:16; Rom 5:8` or `love of God` | Open **Verse Search** with that query |

### Multilingual Book Suggestions
Typing a book name—short or full—in **English**, **Traditional Chinese**, or **Simplified Chinese** displays matching book suggestions (for example, typing `利未記` or `利未记` suggests Leviticus). Selecting a suggestion opens chapter 1 of that book.

---

## Passage Picker & Chapter Navigation

- **Single-Line Pickers**: Version, Book, Chapter, and Verse selectors sit on a single aligned row.
- **Type-to-Filter**: Typing inside the Book, Chapter, or Verse dropdown filters the list immediately (so jumping to Psalm 119 or Leviticus doesn't require scrolling). The currently open item remains visible.
- **Closed vs. Open Display**: Closed version and book fields show compact short codes (e.g., `NET`, `CUV`, `Lev`), while the open dropdown displays full names (`NET — New English Translation`, `Lev — Leviticus`).
- **Previous / Next Chapter**: Available at the bottom of the chapter reader (with generous bottom spacing so the last verse can sit comfortably near the top of the window). Stepping past Revelation wraps to Genesis, and stepping before Genesis wraps to Revelation.
- **Translation-Specific Book Lists**: NT-only texts (e.g., `SBLGNT`) start at Matthew, and Bibles with Apocrypha/deuterocanonical books (e.g., `NRSV` with `Baruch` or `Esther (Greek)`) list only the books and chapters present in that database.

---

## History, Bookmarks & Highlights

- **Back & Forward**: Toolbar buttons and `Alt+Left` / `Alt+Right` step through changes to Bible chapter, translation, or study tool (and restore the active tab). Stepping between verses in the same chapter does not clutter history.
- **Bookmarks**: Toggle bookmarks per verse or chapter (the menu shows *Remove bookmark* when already saved). Bookmarks remember the translation they were saved in and appear in both the Left Drawer and the **Bookmarks & History** dialog.
- **Highlights**: Color-coded verse highlights (*Key Verse* yellow, *Promise* green, *Doctrine* blue, *Prayer* pink) adapt automatically to light and dark mode, including multi-line poetic verses.
- **Reading History**: Automatically logs visited passages with localized version and book names; individual bookmarks/highlights or entire lists can be cleared.

---

## Share Card & QR Code

Clicking the **BibleMate** title in the top bar opens the Share Card with:
1. A web URL (`https://web.biblemate.ai/...`) for the open passage and tool.
2. A scannable **QR Code** for mobile devices.
3. A local `biblemate://` deep link for opening directly in BibleMate AI Desktop.

---

## Keyboard Shortcuts

| Shortcut | Context | Action |
|---|---|---|
| `Alt + Left` | Global | Navigate Back |
| `Alt + Right` | Global | Navigate Forward |
| `Up Arrow` | Empty search box | Restore the last search query (Verse Search, Commentary, Study Searches, Maps, Promises, Parallels, Names) |
| `Ctrl + S` / `Cmd + S` | BibleMate Agents prompt | Send prompt |
| `Ctrl + Enter` / `Cmd + Enter` | BibleMate Agents prompt | Send prompt |
| `Tab` / `Enter` | Agents `/` command menu | Insert selected slash command |
| `Esc` | Agents `/` command menu | Dismiss command suggestions |
