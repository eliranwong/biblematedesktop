# Languages, Fonts & Appearance

## Interface Languages

BibleMate AI Desktop supports three complete interface languages, selectable in **Settings → Language**:

- **English** (`eng`)
- **Traditional Chinese / 繁體中文** (`tc`)
- **Simplified Chinese / 简体中文** (`sc`)

Switching language updates:
- Menus, drawer items, toolbars, settings, and dialog notices
- Tab titles (e.g., *Commentary* → `經文註釋`, *Verse Search* → `經文搜索`, *Chapter Comparison* → `整章譯本對照`)
- Dynamic window title tool names
- Book names across Bible tabs, pickers, search results, bookmarks, and reading history
- Study tool headers, distribution chart labels, export headers, and **BibleMate Agents** labels (while keeping CLI `/` slash commands in English so CLIs recognize them)
- Default AI commentary selection (`AIC` / `AIC_tc` / `AIC_sc`) and localized topic/name indexes (`exlbt_tc.db`, `exlbt_sc.db`)

---

## Bundled Fonts & Original-Language Typography

BibleMate AI Desktop bundles dedicated fonts directly in the application:
- **Biblical Hebrew**: `sileot.ttf` and `sileotsr.ttf` (SIL Ezra)
- **Koine Greek**: `KoineGreek.ttf`
- **UI Font**: `nunito-v16-latin-regular.woff2`

### Reading Direction & Sizing
- **Right-to-Left (RTL) Hebrew**: Original Hebrew chapters (`ORB`, `OIB`, `OPB`, `ODB`, `OLB`), Hebrew search hits, and Hebrew comparison cells render right-to-left, while English glosses remain left-to-right beside their words. An English chapter that only quotes a Hebrew letter (such as Psalm 119 acrostic headings) stays left-to-right at full width.
- **Left-to-Right (LTR) Greek & Translations**: Greek chapters and standard translations render left-to-right.
- **Proportional Typography**: Translation chapters use standard reader sizing, commentaries and reference articles sit one step smaller, and section headings remain larger than body text.
- **Font Scaling**: Adjust **Font Size (%)** in Settings from **50%** to **200%** in 5% increments. Changes preview immediately.

---

## Dark Mode & Theme Colors

- **Dark Mode**: Toggle in **Settings → Dark Mode**. Study-HTML rules automatically lighten legacy brown, navy, maroon, green, gray, and black ink as well as bright pastel/white table cells in commentaries, lexicons, encyclopedias, and reference books—even on articles already open when you switch themes.
- **Custom Theme Colors**: Customize **Primary** (default `#827e67`), **Secondary** (default `#c7c279`), and **Negative** (default `#ff384f`) using hex codes or the built-in color picker. Changes preview live; clicking **Cancel** restores your previous theme.
- **Fullscreen**: Toggle desktop fullscreen directly from **Settings → Fullscreen**.
