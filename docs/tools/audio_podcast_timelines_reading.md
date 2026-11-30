# Bible Audio, Podcast, Timelines, Chronology, Reading Plan & Books

## Bible Audio

Plays chapter and verse recordings from `~/biblemate/data/audio/bibles/` (and `data_custom/audio/`):

- **Automatic Discovery & Fallback**: Discovers all installed audio versions (`NET`, `CUV`, `OHGB`, `BHS5`, `OGNT`, etc.). Original-language chapters default to `OHGB` verse audio; translations without local audio fall back to `NET`.
- **Numeric Verse Ordering**: Tracks are sorted numerically by verse number (so verse 2 plays before verse 10).
- **BHS5 & OGNT Word-by-Word Playback**: When playing `BHS5` or `OGNT`, word clips are grouped into one row per verse and played sequentially while highlighting the active word (excluding `lex_` files).
- **Playback Controls**: Speed selector (`0.75×`, `1×`, `1.25×`, `1.5×`, `2×`, persisted across sessions), **Loop** toggle, type-to-filter book/chapter/verse menus, and automatic advance to the next chapter when Loop is off. Missing verse files stop cleanly with a notice rather than jumping to verse 1.
- **Sync**: With Sync on, playing audio highlights and follows the active verse in the Bible pane.
- **Download More Audio**: Install additional Bible audio packages from **Settings → More Bible audio**.

---

## Bible Podcast

Plays study podcast playlists from `~/biblemate/data/podcast/`:

- **Classic Mac `.m3u` Support**: Handles CR, LF, CRLF, and tab-delimited playlists, chapter `0` book overviews, hyphenated filenames, and apostrophe restoration.
- **Playback & Navigation**: Book & chapter filter menus, Previous/Next book buttons, shared playback speed (`0.75×`–`2×`), **Loop** toggle (restarts at chapter 1 without replaying the overview), and auto-advance to the next book when Loop is off.
- **Sync**: Follows chapter changes in the Bible pane without restarting on every verse click.

---

## Bible Timelines

Displays the **25 historical timeline charts** from `~/biblemate/data/books/Timelines`:
- Shows one period at a time with Previous/Next buttons and a period selector.
- Opening Timelines from a Bible book automatically selects that book's historical period.
- **Fit Width** toggle (on by default; turn off to inspect full-resolution charts with scrolling).
- **Export Image**: Save the current timeline chart via a native OS Save dialog.

---

## Bible Chronology

Interactive timeline view of biblical events:
- Filter live by year, event title, or scripture reference.
- Click any scripture reference to open those verses in a new tab (using your active translation, or Primary Bible when reading an original-language mode).
- Copy or export filtered rows to `.txt` or `.xlsx`.

---

## Bible Reading Plan

A **365-day Bible reading plan** stored in `reading_plan_completed`:
- **Calendar-Aware**: Opens on today's calendar day of the year.
- **Navigation**: Previous/Next day, **Today**, **Next unread**, and a type-to-filter day picker.
- **Passage Actions**: Each day's passages appear as separate rows—click **Read** to open a passage in the Bible pane, or **Read all** to load all of the day's passages in Verse Search.
- **Progress Tracking**: Check off days to track your completion bar, streak, and 365-day grid, or reset progress anytime.

---

## Reference Books (`.book`)

Read `.book` modules from `~/biblemate/data/books/` and `~/biblemate/data_custom/books/`:
- Preserves stored `rowid` chapter order and remembers your last-read book and chapter.
- **Type-to-Filter** book and chapter menus (with Previous/Next chapter navigation).
- **In-Book Search**: Search across every chapter of the active book with chapter titles and hit excerpts.
- **Rich Links**: Scripture citations, section references (`§`), footnotes, `harmony()`, `promise()`, dictionary/encyclopedia links, and external web URLs all work seamlessly.
- **Copy & Export**: Copy or export chapters as `.txt` or `.docx`.
