# Layout & Workspace

BibleMate AI Desktop uses a native **two-pane workspace** designed for fast, side-by-side Bible study.

---

## Resizable Two-Pane Layout & Modes

- **Draggable Splitter**: Drag the vertical divider between the **Bible Pane** (left / Area 1) and the **Study Tools Pane** (right / Area 2). Your preferred split width is saved automatically across restarts.
- **Three Layout Modes** (switchable from the top toolbar or `biblemate://` deep links):
  1. **Bible Only** (`layout = 1`): Full-window Bible reader.
  2. **Split / Both** (`layout = 2`): Two-pane side-by-side workspace.
  3. **Tools Only** (`layout = 3`): Full-window study tools, search, or BibleMate Agents.
- **Independent Pane Scrolling**: Each pane fills the exact height below the fixed toolbar and scrolls independently.

---

## Left Drawer

Open the Left Drawer from the top-left menu button to access:
1. **Bible Reading Modes** with an **Area 1 (Bible Area) / Area 2 (Tool Area)** target toggle:
   - *Bible Translation*
   - *Original Reader (ORB)*
   - *Original Interlinear (OIB)*
   - *Original Parallel (OPB)*
   - *Original Discourse (ODB)*
   - *Original Linguistic (OLB)*
2. **Study Tools**: Book Indexes, Chapter Indexes, Verse Indexes, Book Analysis, Chapter Summary, Cross-references, Treasury, Commentary, Morphology, Chapter Comparison, Verse Comparison, Bible Timelines, Bible Chronology, Bible Audio, Bible Podcast, Bible Reading Plan, Books, Notes, Notepad, Multi-Tool Workspace.
3. **Search**: Verses, Parallels, Promises, Topics, Relationships, Characters, Names, Maps, Locations, Dictionaries, Encyclopedia, Lexicons.
4. **BibleMate Agents**: Focus or open the Agents workspace.
5. **Bookmarks**: Quick-access list of your 10 most recent bookmarks.

---

## Tab Management (Bible & Tool Panes)

- **1 to 10 Tabs per Pane**: Configure **Bible Tabs** and **Tool Tabs** counts in Settings (`default_number_of_tabs1` and `default_number_of_tabs2`). On launch or when saved, each pane ensures at least that many tabs are open.
- **Bible Pane `+` Button**: Lists all installed Bible translations and original-language modes; picking one opens a new Bible tab at your current passage.
- **Tool Pane `+` Buttons**:
  - **Bible `+` Button** (before the tool `+` button): Opens a parallel Bible tab inside the Tool Pane.
  - **Tool `+` Button**: Opens a menu in the same order as the Left Drawer (*Book Indexes* through *Lexicons*, then *BibleMate Agents*, plus *Multi-Tool Workspace*).
- **Smart Tab Reuse**: Opening a study tool in a new tool tab automatically fills an unused tool-menu tab if one is open, or adds a new tab when all existing tabs are in use.
- **Tab Context Menu**: Reorder tabs left or right (order is saved) or choose **Close other tabs** to keep only the active tab.
- **Tab Visibility**: Toggle **Show Tabs** in Settings if you prefer a minimal single-view header.

---

## Multi-Tool Workspace

**Multi-Tool Workspace** lets you view multiple study tools simultaneously in a configurable grid:

### Built-In Presets
- **Chapter Study**: Commentary, Treasury, Chapter Summary
- **Verse Deep Dive**: Cross-references, Morphology, Verse Indexes
- **Word & Topic Study**: Lexicons, Dictionaries, Verse Search
- **Study & Notes**: Study tools alongside Notes

### Grid & Pane Controls
- **Columns**: Choose **1 to 5 columns**.
- **Pane Height**: Scale pane height from **0.5× to 2.5×** (default fills most of the window height).
- **Custom Presets**: Save your current multi-tool arrangement as a named preset, or delete saved presets from the **Presets** menu. Your last layout is automatically restored when opening Multi-Tool Workspace without a preset name.
- **Per-Pane Controls**:
  - **Sync**: Follow the active Bible passage, or lock the pane to its own passage.
  - **Refresh**: Copy the current Bible passage into that pane (or use the toolbar Sync button to update all following panes).
  - **Switch Tool / Duplicate**: Change a pane's tool or add a second copy of the same tool via **Add tool**.
  - **Reorder / Expand / Collapse / Close**: Move panes earlier or later, expand a pane to full width, collapse to its title bar, or close it.
  - Links clicked inside a Multi-Tool pane open in a tab beside the grid so your workspace layout stays intact.
