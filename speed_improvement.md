# Bible Verse Search Speed Improvement Plan

## Background

Searching Bible verses in `biblematedesktop` and `biblematemobile` currently feels sluggish, especially for common words (e.g., `"Jesus"`, `"God"`), regex queries, and queries containing apostrophes. This document summarizes the root causes found in the current Go SQLite search path, lessons adapted from the earlier [`gobible`](file:///Users/admin/dev/gobible/internal/bible/search.go) project, and two implementation strategies (which can also be offered together behind a Settings toggle).

---

## Root Causes in the Current Implementation

Inspecting the `.bible` SQLite schemas (`NET.bible`, `KJV.bible`) and [`internal/db/bibles.go`](internal/db/bibles.go) / [`internal/db/pool.go`](internal/db/pool.go) reveals three bottlenecks:

```sql
CREATE TABLE Verses (Book INT, Chapter INT, Verse INT, Scripture TEXT);
CREATE TABLE VersesPlain (Book INT, Chapter INT, Verse INT, Scripture TEXT);
```

Neither `Verses` nor `VersesPlain` has any indexes on `Book` or `(Book, Chapter, Verse)`.

1. **N+1 Full Table Scans (Primary Bottleneck)**
   - In `SearchBibleContent` (`internal/db/bibles.go`), when `VersesPlain` exists and HTML output is requested (`hasPlain > 0 && htmlOut`), the query scans `VersesPlain` and then runs a separate lookup **per matching verse** (up to `versesLimit`, default 2,000):
     ```sql
     SELECT Scripture FROM Verses WHERE Book=? AND Chapter=? AND Verse=?
     ```
   - Because `Verses` is unindexed, a search returning 1,000 hits performs **~1,000 full table scans of ~31,088 rows** (~31 million row scans) for a single Bible.
   - A similar per-verse `QueryRow` pattern also affects reference lookups and `LoadIndexedVerses` (used for morphology, cross-references, and study-ID / person searches).

2. **Per-Row SQLite → Go `REGEXP` Callback Overhead**
   - `biblematedesktop` and `biblematemobile` use `modernc.org/sqlite` (pure-Go SQLite).
   - For regex searches—and for any literal search containing an apostrophe (which `literalVersePattern` converts into a regex)—SQLite calls the registered Go `REGEXP` scalar function (`internal/db/pool.go`) **31,088 times per Bible**, performing `fmt.Sprint` conversions and an `RWMutex` map lookup on every row.

3. **Single-Threaded Search Per Bible**
   - `SearchBibleContent` only parallelizes *across* multiple selected Bibles (`for _, dbPath := range dbPaths`). Searching a single Bible runs on one CPU core.

---

## Adapting `gobible`'s Concurrent Search Approach

In `gobible/internal/bible/search.go`, `Search()` spawned 67 goroutines (`Book = 1..66` plus `Book > 66`) running `WHERE ... AND Book = ?` concurrently on SQLite and reassembling results in canonical order.

- **What to keep**: Splitting a Bible's verses into independent slices and searching them concurrently across CPU cores, then merging results in canonical `(Book, Chapter, Verse)` order.
- **What to adapt**: Because `.bible` tables are unindexed and read-only (`mode=ro`) with a bounded connection pool (`SetMaxOpenConns(8)`), firing 67 concurrent SQLite `WHERE Book = ?` queries would trigger **67 full table scans** instead of 1. Concurrency should therefore happen **in Go** (across `runtime.NumCPU()` worker goroutines) after reading from SQLite, not by multiplying SQLite table scans.

---

## Option 1 (Recommended Default): Bounded In-Memory LRU Cache + Concurrent Go Worker Pool

### Design
1. **Load Once, Cache Bounded LRU**:
   - Maintain a thread-safe LRU cache of the most recently searched Bibles (e.g., `maxBibles = 4` on desktop, `2` on mobile; configurable or evictable when toggled off).
   - On cache miss, load the Bible in **at most 2 sequential scans** (zero N+1 queries):
     - Scan `Verses` once into a slice of structs `{Book, Chapter, Verse, Rich, Plain, LowerPlain}` sorted in canonical order, plus a `map[[3]int]int` index from `(Book, Chapter, Verse)` to slice offset.
     - If `VersesPlain` exists, scan it once and populate `Plain` / `LowerPlain` via the `(Book, Chapter, Verse)` index map.
   - Memory footprint: ~31,088 verses is roughly **5–15 MB per Bible** (plain + rich text), well within desktop and modern mobile memory budgets.

2. **Concurrent Search in Go**:
   - Split the cached slice into `W = runtime.NumCPU()` contiguous chunks.
   - Each worker filters by `bookFilter` (using a fast `[100]bool` bitset/array lookup) and matches in pure Go:
     - **Literal (case-insensitive)**: `strings.Contains(v.LowerPlain, lowerQuery)` (or apostrophe-folded equivalent).
     - **Literal (case-sensitive)**: `strings.Contains(v.Plain, query)`.
     - **Regex**: compile `*regexp.Regexp` once before fanning out, then call `re.MatchString(v.Plain)` concurrently (Go's `*regexp.Regexp` is safe for concurrent use).
   - Because each chunk covers a contiguous range of the already-sorted slice, concatenating worker outputs `results[0]`, `results[1]`, ..., `results[W-1]` preserves canonical `(Book, Chapter, Verse)` order with no per-Bible sort.

3. **Bonus: O(1) Reference & Indexed Lookups**:
   - `LoadIndexedVerses`, `FetchVersesByRef`, and reference-based searches can use the cached `map[[3]int]int` index directly (or fall back to a single-pass scan), turning hundreds of full table scans into sub-millisecond lookups.

### Expected Performance
- **Cold cache (first search on a Bible)**: ~40–100 ms (one-time load).
- **Warm cache (all subsequent searches)**: **~1–5 ms** for literal search, **~5–20 ms** for regex search.
- **Memory**: ~10–15 MB per cached Bible (capped by LRU size; cleared immediately if the user disables caching).

---

## Option 2 (Lighter Alternative): Single-Pass Streaming + Concurrent Go Workers (No Full-Bible RAM Cache)

### Design
For devices with tight RAM constraints—or users who prefer zero persistent Bible text in memory:

1. **Eliminate N+1 Queries**:
   - Scan `VersesPlain` (or `Verses` if no `VersesPlain`) **once** in a single sequential pass, streaming batches of rows (e.g., 1,024–2,048 rows per batch) into a bounded pool of `runtime.NumCPU()` Go workers to evaluate the literal/regex matcher concurrently in Go (avoiding SQLite's `REGEXP` callback completely).
   - Collect matching `(Book, Chapter, Verse)` coordinates into a `map[[3]int]int` (recording only the hits within `versesLimit`, plus full `BookCounts` / `ChapterCounts`).
   - If `hasPlain > 0 && htmlOut` and there is at least 1 hit, perform **one** sequential pass over `Verses` (optionally restricted by `Book IN (...)` of only the matched books) and fill in `Rich` text for any `(Book, Chapter, Verse)` present in the hit map.
   - Total SQLite scans per search: **at most 2** (regardless of whether there are 5 hits or 2,000 hits), down from up to **2,001 scans**.

2. **Fix N+1 in `LoadIndexedVerses` / Reference Lookups**:
   - Instead of `conn.QueryRow(...)` in a loop for every reference, collect the requested `(Book, Chapter, Verse)` set into a map and do **one** sequential scan of `Verses` (filtered by `Book IN (...)` of the requested books).

### Expected Performance
- **Every search**: **~40–100 ms** (consistent, no warm-up needed, drastically faster than current multi-second N+1 searches).
- **Memory**: Near zero persistent RAM overhead (only transient batch buffers + matched results).

---

## Combining Both Behind a Settings Toggle

Both approaches share the exact same Go matcher (`literal`, case-sensitive, apostrophe-folding, `regex`, `bookFilter`) and result assembly logic—the only difference is the **verse source**:

- **Setting**: `cache_bible_search` (boolean, default `true`), shown in Settings as **`In-Memory Search`** (replacing the removed `Show Tabs` toggle; tabs are now always shown), with a tooltip explaining the speed vs. RAM trade-off.
- **When enabled (`true`, default)**: Uses the bounded LRU in-memory Bible cache (`4` Bibles on desktop, `2` on mobile) + in-memory Morphology inverted index + concurrent Go worker pool (Option 1).
- **When disabled (`false`)**: Immediately calls `ClearBibleSearchCache()` (releasing both cached Bibles and the Morphology index) and routes searches through the single-pass concurrent streaming path (Option 2).
- Works identically on both `biblematedesktop` and `biblematemobile`.

---

## Morphology Search (`morphology.sqlite`) Optimization

The `morphology` table in `morphology.sqlite` contains **564,594 rows** with no explicit indexes, and every morphology query executes both `MorphologyRefs` and `MorphologyBreakdown`. It is wired to the same **`In-Memory Search`** toggle:

1. **In-Memory Mode (`cache_bible_search = true`, default)**:
   - Loads `morphology.sqlite` once into a compact inverted index (`map[lexicalEntry][]morphEntry`), interning the ~2,428 distinct `Morphology` and `MorphologyCode` strings (~6 MB total RAM for all 564k rows).
   - Both `MorphologyRefs` and `MorphologyBreakdown` become O(1) map lookups (**< 1 ms**).
2. **Streaming / Low-RAM Mode (`cache_bible_search = false`)**:
   - Uses SQLite's built-in `rowid` B-tree index (`SELECT MIN(rowid), MAX(rowid) FROM morphology`) to split the 564,594 rows into `runtime.NumCPU()` contiguous `WHERE rowid BETWEEN ? AND ?` ranges scanned concurrently across goroutines, merging and sorting results in Go with zero persistent RAM.

---

## Android Temp-File Safeguard

On Android, `/tmp` is not writable by an untrusted app, so SQLite `ORDER BY` queries over unindexed 31k–564k row tables can fail when spilling a temp B-tree to disk. Both `biblematedesktop` and `biblematemobile` avoid this by:
- Omitting `ORDER BY` from full-table SQLite scans and sorting in Go (`sort.Slice`), and
- Passing `&_pragma=temp_store(MEMORY)` in `OpenReadOnly` (`internal/db/pool.go`).

---

## Tier 1 & Tier 2 Search Improvements (All Wired to `In-Memory Search`)

1. **Study Title Search — Dictionaries, Encyclopedias, Topics, Characters, Locations, Bible Names (`study_search_cache.go`)**:
   - **In-Memory mode**: Caches only the lightweight `(path, entry, foldedLower)` title list (~3 MB for 49k MSC titles instead of scanning the 818 MB vector DB) and searches concurrently across CPU cores (< 1–5 ms).
   - **Streaming mode**: Concurrent `WHERE rowid BETWEEN ? AND ?` SQLite range scans with Go-side ranking.
2. **Lexicon Search (`study_search_cache.go`)**:
   - **In-Memory mode**: Bounded LRU cache (`2` lexicons on desktop, `1` on mobile) + concurrent Go workers.
   - **Streaming mode**: Concurrent `WHERE rowid BETWEEN ? AND ?` SQLite scans with Go-side ranking and pagination.
3. **Semantic / Vector Search (`vectors.go`)**:
   - Parallelizes 768-d JSON vector decoding and unit-normalization across CPU cores during load.
   - Parallelizes dot-product similarity scoring across CPU cores with per-worker top-K pruning.
   - Respects `In-Memory Search`: disabling it clears `bibleVecCache` / `entryVecCache` via `ClearVectorCaches()` and avoids retaining vectors in RAM.
4. **Encyclopedia / Dictionary / EXLB Full-Text Search & Reference Book Search (`study_search_cache.go`)**:
   - Uses concurrent `WHERE rowid BETWEEN ? AND ?` SQLite scans across CPU cores (zero RAM caching for large 56–198 MB HTML databases) with Go-side sorting and snippet extraction only for returned hits.
