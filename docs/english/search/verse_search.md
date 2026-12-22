# Bible Verse Search

Search across any Bible translation—or multiple translations simultaneously—using **Literal**, **Regular Expression**, or **Smart** search modes. All three modes run **100% offline** on both Desktop and Mobile with no external server (such as Ollama) or vector database required.

> [!TIP]
> **Search with Selected Text**: Select any word or phrase in the Bible Area or Tool Area, then open **Verses** from the **Left Drawer** or the **`+` Add Tool Tab** menu—the search runs automatically with your selected text (Bible Area selection takes priority if both panes have a selection).

---

## Three Search Modes

| Mode | Description | Requirements |
|---|---|---|
| **Literal** (`1`) | Fast substring/keyword matching (with optional **Case Sensitivity**) | Works offline out of the box |
| **Regex** (`2`) | Full regular-expression pattern matching (e.g. `forgiv(e\|es\|en\|ing)`) | Works offline out of the box |
| **Smart** (`3`) | Offline **Okapi BM25** relevance ranking with **WordNet (English) & MOEDict (Chinese) synonym, lemma, inflection, archaic KJV, and TC↔SC expansion** | Built-in; uses `~/biblemate/data/lookup/english.sqlite` (English) & `chinese.sqlite` (Chinese) when available |

---

## How Smart Bible Search Works

**Smart Bible Search** replaces the older Ollama vector-embedding search with a fast, pure-Go information-retrieval engine designed specifically for Bible study across **every** installed translation (English, Chinese, and more).

### 1. On-Demand In-Memory Inverted Index

The first time you run **Smart** search on a Bible translation (e.g., `NET`, `KJV`, or `CUV`), BibleMate reads all verses once (~150–300 ms) and caches an inverted index in memory:

- Strips HTML tags and folds Latin case and diacritics.
- **English / Latin**: tokenizes into lowercase words (e.g., `"Jesus wept."` → `["jesus", "wept"]`).
- **Chinese (CJK)**: emits both single characters and 2-character bigrams (e.g., `"耶穌哭了"` → `["耶", "耶穌", "穌", "穌哭", "哭", "哭了", "了"]`), so Chinese Smart Search works natively without an external segmenter.
- Every subsequent Smart Search on that Bible runs in **< 5 ms**.

### 2. Query Expansion (Lemmas, Inflections & Synonyms)

Common stop words (`the`, `of`, `to`, `your`, `and`, `in`, `unto`, `ye`, etc.) are filtered out (unless the entire query consists of stop words). Each remaining word becomes a **concept group** with weighted expansion terms:

| Expansion Type | Weight | Examples |
|---|---|---|
| **Exact query word** | `1.00` | `weep` → `weep` |
| **Base lemma & inflections** | `0.82–0.85` | Irregular (`wept` ↔ `weep`), regular (`weeping`, `weeps`, `enemy` ↔ `enemies`), and archaic/KJV (`spake` → `speak`, `cometh` → `come`, `begat` → `beget`) |
| **WordNet synonyms** (top 2 senses, single-word) | `0.40–0.45` | `weep` → `cry`, `cried`; `anxious` → `worried`, `uneasy`; `mercy` → `compassion`, `pity` |
| **Chinese synonyms & TC↔SC bridging** | `0.40–0.45` / `0.90` | Uses `chinese.sqlite` (MOEDict) to bridge Traditional ↔ Simplified (e.g., `慈愛` ↔ `慈爱`) and expand MOEDict synonyms, plus `english.sqlite` for biblical names (`亞伯拉罕` ↔ `亚伯拉罕`) |
| **Original-language terms** | `1.15× IDF` | Matches common Hebrew/Greek transliterations (`chesed`, `agape`, `logos`, `shalom`, `ruach`, `charis`, `pistis`, etc.), Strong's IDs (`H2617`, `G26`), or Hebrew/Greek script directly against `morphology.sqlite` |

### 3. Highlighting, Expansion Chips & Exclusions

- **Dual-color highlighting**: Exact query terms are highlighted strongly, while expanded lemmas and synonyms receive a softer tint so you can scan results at a glance.
- **Removable expansion chips**: A compact chip bar above the results shows how each word was expanded (e.g. `weep → wept ×, weeping ×, cry ×`). Click **`×`** on any chip — or type `-word` directly in the query (e.g. `Jesus weep -cry`) — to exclude noisy expansions immediately.

### 4. Okapi BM25 Ranking & Coverage Bonus

Each candidate verse $d$ is scored against each term $t$ using **Okapi BM25** ($k_1 = 1.5$, $b = 0.75$):

- **IDF (Inverse Document Frequency)**: Rare, specific terms (`wept`, `enemies`) carry far more weight than very common words (`said`, `lord`).
- **Term-frequency saturation**: Mentioning a word twice scores higher than once, but repeating it many times won't drown out verses that match *all* concepts in your query.
- **Length normalization**: Shorter, focused verses (such as **John 11:35**, *"Jesus wept."*) rank higher than long passages that happen to mention the word once.
- **Best-match-per-concept**: Within a concept group, a verse takes only its *highest* weighted BM25 score among exact, lemma/inflection, and synonym matches so synonyms cannot artificially stack above an exact match.
- **Multi-concept coverage bonus**: Verses matching multiple distinct concepts ($m > 1$) receive a multiplier of `1 + 0.35 × (m − 1)`, surfacing passages that address the *whole* query first.

Results respect any active **book or testament filter** and return the top **Similar verses** count configured in **Settings → Smart Searches** (default `20`, range `5`–`200`).

### Worked Examples

- **`Jesus weep`** → expands `weep` to `{weep: 1.0, wept: 0.85, weeping: 0.82, cry: 0.45, cried: 0.40}` → ranks **John 11:35** (*"Jesus wept."*) at the top (Literal search returns 0 hits).
- **`love your enemies`** → ignores `your`, expands `love` + `enemies`/`enemy` → surfaces **Matthew 5:44** and **Luke 6:27, 35**.
- **`covenant mercy`** → boosts verses that mention *both* concepts (or close synonyms such as *compassion* / *pity*) over verses mentioning only one.

### What Smart Search Does Well vs. Limitations

- **Strengths**: Handles inflections (`weep`/`wept`/`weeping`), KJV ↔ modern forms, typos-via-word-family, close synonyms, multi-word ranking, and Chinese bigrams on **every** installed translation — fast, offline, and identical on Desktop and Mobile.
- **Limitations**: It does not perform cross-lingual meaning search (e.g., an English sentence against a Chinese Bible) or match abstract paraphrases that share no words or WordNet synonyms (e.g., `"the prodigal son"` against Luke 15). For broader conceptual discovery, use **Topics**, **Cross-References**, or **BibleMate Agents**.

---

## Search Scope, Study IDs & Multi-Translation Comparison

- **Book & Testament Filtering (Remembered)**: Restrict searches to `All`, `OT`, `NT`, or any custom selection of books via **Select Book**. Your scope and book selection are automatically remembered even if you close and re-open the **Verses** tab or restart the app. Triggering a search with an explicit pre-defined scope from the Bible search menu (**Search `<Bible>`** → `All`, **Search OT**, **Search NT**, **Search `<Book>`**) or via an explicit `:::` scope prefix immediately overrides and updates the remembered selection, while general searches without a scope prefix (e.g., Quick Search or Selection Action Bar) preserve your remembered book filter.
- **Scope Prefixes & Study IDs**: Filter by Strong's numbers, morphological tags, or study prefixes.
- **Distribution Bar Chart**: Visualize how many hits occur in each book of the Bible and export the chart as a **`.png`** image.
- **Word-Diff Comparison**: Search across multiple translations at once and highlight wording differences.
- **Send to Agents**: Click **Quote in Agents** on any search hit to ask **BibleMate Agents** to analyze it.
- **Search History (Last 20 Queries)**: Click the **History** (`history`) icon inside the search box to re-run any of your last 20 searches or clear history (`↑` in an empty search box still restores your most recent query).
- **Exports**: Export search results cleanly as **`.txt`**, **`.docx`**, or **`.xlsx`**.
