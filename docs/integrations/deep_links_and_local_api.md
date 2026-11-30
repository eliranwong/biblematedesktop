# Deep Links (`biblemate://`) & Local HTTP API

## Deep Links (`biblemate://`)

BibleMate AI Desktop registers the `biblemate://` URL scheme (via `wails.json`) and supports single-instance handoff: launching a `biblemate://` link while the app is already running delivers the navigation directly to the open window. (Before the app bundle is installed, links can also be passed as a command-line argument to the binary.)

### Example
```text
biblemate://?bb=43&bc=3&bv=16&bbt=NET&tool=commentary
```
Opens **John 3:16** in **NET** alongside **Commentary**.

### Supported Parameters

| Parameter | Meaning | Example |
|---|---|---|
| `bb`, `bc`, `bv` | Bible book (1–66), chapter, verse | `bb=43&bc=3&bv=16` |
| `bbt` | Bible translation code | `bbt=NET` |
| `tb`, `tc`, `tv`, `tbt` | Tool pane book, chapter, verse, translation | `tbt=KJV&tb=43&tc=3&tv=16` |
| `tool` | Study tool name (compatible with `biblemateweb` names such as `reading`, `bookindexes`, `chapterindexes`, `commentary`, `xrefs`, `morphology`, `agents`, etc.) | `tool=commentary` |
| `tq` | Tool query string | `tq=love` |
| `l` | Layout (`1` = Bible only, `2` = Split, `3` = Tools only) | `l=2` |
| `lang` | UI language (`eng`, `tc`, `sc`) | `lang=tc` |
| `d` | Dark mode (`1`/`true` or `0`/`false`) | `d=1` |
| `s` | Sync (`1`/`true` or `0`/`false`) | `s=1` |
| `fs` | Font size percentage (`50`–`200`) | `fs=110` |
| `pc`, `sc`, `nc` | Primary, Secondary, Negative hex colors | `pc=%23827e67` |

---

## Local HTTP API (Optional)

You can expose a local REST API for scripts or CLI clients:

1. Open **Settings → Data & Local HTTP API**.
2. Enable **Enable Local HTTP API (restart required)** and set **Port** (default `33355`).
3. Restart BibleMate AI Desktop.

### Endpoints

- **JSON endpoint** (compatible with `biblemateapi`):
  ```bash
  curl "http://127.0.0.1:33355/api/data?query=.help&language=eng"
  ```
  Returns JSON with `query`, `custom`, and `content`.
- **Plain-text endpoint**:
  ```bash
  curl "http://127.0.0.1:33355/api?q=verses:::John%203:16&language=eng"
  ```

### Reserved Commands & Query Syntax

- `.help` — Returns the API query guide.
- `.resources` — Returns JSON listing installed Bibles, commentaries, lexicons, dictionaries, encyclopedias, and topics.
- **Triple-colon syntax**: `{keyword}:::{options}*:::{query}`
  - `chapter:::John 3`
  - `comparechapter:::KJV,CUV:::John 3`
  - `verses:::John 3:16; Rom 5:8`
  - `search:::OT:::love` (literal + semantic)
  - `literal:::KJV:::love`, `regex:::Jesus.*?love`, `semantic:::Jesus love`
  - `morphology:::John 3:16`, `commentary:::Barnes:::John 3:16`, `treasury:::John 3:16`, `xrefs:::John 3:16`
  - `chronology:::70 AD`, `promises:::1.1`, `parallels:::1.1`
  - `topics:::NAV100`, `characters:::BP100`, `locations:::BL100`, `names:::Joshua`
  - `dictionaries:::EAS100`, `encyclopedias:::ISBE100`, `lexicons:::H1`
