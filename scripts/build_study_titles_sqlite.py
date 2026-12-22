#!/usr/bin/env python3
"""
Build ~/biblemate/data/study_titles.sqlite by extracting the lightweight
(path, entry) title tables from ~/biblemate/data/vectors/*.db (stripping all
embedding vectors).

This replaces ~2.2 GB of vector databases with a single ~5-8 MB SQLite title
index used by Dictionaries, Encyclopedias, Topics, Characters, Locations,
Promises, and Parallels.

Usage:
  python3 scripts/build_study_titles_sqlite.py \
    --vectors-dir ~/biblemate/data/vectors \
    --out ~/biblemate/data/study_titles.sqlite
"""

import argparse
import os
import sqlite3

SOURCES = [
    ("dictionary.db", ["Dictionary"]),
    ("encyclopedia.db", ["DAC", "DCG", "HAS", "ISB", "KIT", "MSC"]),
    ("exlbt.db", ["exlbt"]),
    ("exlbt_tc.db", ["exlbt_tc"]),
    ("exlbt_sc.db", ["exlbt_sc"]),
    ("exlbp.db", ["exlbp", "exlbp_tc", "exlbp_sc"]),
    ("exlbl.db", ["exlbl", "exlbl_tc", "exlbl_sc"]),
    ("collection.db", ["PARALLEL", "PROMISES"]),
]


def build(vectors_dir: str, out_path: str) -> None:
    vectors_dir = os.path.expanduser(vectors_dir)
    out_path = os.path.expanduser(out_path)
    os.makedirs(os.path.dirname(out_path), exist_ok=True)
    if os.path.exists(out_path):
        os.remove(out_path)

    dst = sqlite3.connect(out_path)
    dcur = dst.cursor()
    dcur.executescript(
        """
        PRAGMA journal_mode = OFF;
        PRAGMA synchronous = OFF;
        PRAGMA temp_store = MEMORY;
        CREATE TABLE meta (key TEXT PRIMARY KEY, value TEXT NOT NULL);
        """
    )

    total_rows = 0
    for filename, tables in SOURCES:
        src_path = os.path.join(vectors_dir, filename)
        if not os.path.exists(src_path):
            print(f"Skipping missing {src_path}")
            continue
        src = sqlite3.connect(f"file:{src_path}?mode=ro", uri=True)
        scur = src.cursor()
        for table in tables:
            dcur.execute(
                f'CREATE TABLE "{table}" (path TEXT NOT NULL, entry TEXT NOT NULL DEFAULT \'\')'
            )
            rows = scur.execute(
                f'SELECT COALESCE(path, \'\'), COALESCE(entry, \'\') FROM "{table}" WHERE path IS NOT NULL AND path != \'\''
            ).fetchall()
            dcur.executemany(
                f'INSERT INTO "{table}" (path, entry) VALUES (?, ?)',
                rows,
            )
            dcur.execute(f'CREATE INDEX "idx_{table}_path" ON "{table}"(path)')
            dcur.execute(f'CREATE INDEX "idx_{table}_entry" ON "{table}"(entry)')
            total_rows += len(rows)
            print(f"  {filename} -> {table}: {len(rows)} rows")
        src.close()

    dcur.execute("INSERT INTO meta (key, value) VALUES (?, ?)", ("total_rows", str(total_rows)))
    dcur.executescript("ANALYZE; VACUUM;")
    dst.commit()
    dst.close()

    size_mb = os.path.getsize(out_path) / (1024 * 1024)
    print(f"Done: {out_path} ({size_mb:.2f} MB, {total_rows} total rows)")


def main() -> None:
    p = argparse.ArgumentParser()
    p.add_argument("--vectors-dir", default="~/biblemate/data/vectors")
    p.add_argument("--out", default="~/biblemate/data/study_titles.sqlite")
    args = p.parse_args()
    build(args.vectors_dir, args.out)


if __name__ == "__main__":
    main()
