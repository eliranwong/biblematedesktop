#!/usr/bin/env python3
"""
Merge biblical names from /Users/admin/dev/bible-names (v3_additional_features +
name_master.tsv) into ~/biblemate/data/lookup/english.sqlite, converting
Traditional Chinese fields to Simplified Chinese with OpenCC (t2s.json).

Usage:
  python3 scripts/merge_bible_names_into_english_sqlite.py \
    --src-db ~/biblemate/data/lookup/wordnet.sqlite \
    --out-db ~/biblemate/data/lookup/english.sqlite \
    --features-dir /Users/admin/dev/bible-names/v3_additional_features \
    --master-tsv /Users/admin/dev/bible-names/rebuild_v2_with_v3_fixes_applied/name_master.tsv
"""

import argparse
import csv
import os
import shutil
import sqlite3
import subprocess


def opencc_t2s_batch(texts: list[str]) -> list[str]:
    """Convert a list of Traditional Chinese strings to Simplified Chinese via opencc."""
    if not texts:
        return []
    sentinel = "\n<<<BM_SEP>>>\n"
    payload = sentinel.join(t.replace("\r", " ").replace("\n", " ") for t in texts)
    proc = subprocess.run(
        ["opencc", "-c", "t2s.json"],
        input=payload.encode("utf-8"),
        stdout=subprocess.PIPE,
        stderr=subprocess.PIPE,
        check=True,
    )
    out = proc.stdout.decode("utf-8")
    parts = out.split(sentinel)
    if len(parts) != len(texts):
        raise RuntimeError(f"opencc batch mismatch: expected {len(texts)}, got {len(parts)}")
    return parts


def read_tsv(path: str) -> list[dict[str, str]]:
    with open(path, "r", encoding="utf-8", newline="") as f:
        return list(csv.DictReader(f, delimiter="\t"))


def merge(src_db: str, out_db: str, features_dir: str, master_tsv: str) -> None:
    src_db = os.path.expanduser(src_db)
    out_db = os.path.expanduser(out_db)
    features_dir = os.path.expanduser(features_dir)
    master_tsv = os.path.expanduser(master_tsv)

    if os.path.abspath(src_db) != os.path.abspath(out_db):
        if not os.path.exists(src_db):
            raise FileNotFoundError(f"Source DB not found: {src_db}")
        os.makedirs(os.path.dirname(out_db), exist_ok=True)
        shutil.copy2(src_db, out_db)

    meanings = read_tsv(os.path.join(features_dir, "name_meanings.tsv"))
    categories = read_tsv(os.path.join(features_dir, "name_categories.tsv"))
    first_occ = read_tsv(os.path.join(features_dir, "name_first_occurrence.tsv"))
    translits = read_tsv(os.path.join(features_dir, "name_transliterations.tsv"))
    aliases = read_tsv(os.path.join(features_dir, "name_aliases.tsv"))
    master = read_tsv(master_tsv) if os.path.exists(master_tsv) else []

    cat_map = {(r["testament"], r["lexeme"]): r for r in categories}
    occ_map = {(r["testament"], r["lexeme"]): r for r in first_occ}
    tr_map = {(r["testament"], r["lexeme"]): r for r in translits}
    master_map = {(r["testament"], r["lexeme"]): r for r in master}

    # Batch-convert ABT_TC and meaning_TC to Simplified Chinese using OpenCC
    tc_names = [r.get("ABT_TC", "").strip() for r in meanings]
    tc_meanings = [r.get("meaning_TC", "").strip() for r in meanings]
    print(f"Converting {len(tc_names)} names and meanings to Simplified Chinese via OpenCC...")
    sc_names = opencc_t2s_batch(tc_names)
    sc_meanings = opencc_t2s_batch(tc_meanings)

    rows = []
    key_to_id: dict[tuple[str, str], int] = {}
    for idx, r in enumerate(meanings, start=1):
        testament = r["testament"].strip()
        lexeme = r["lexeme"].strip()
        key = (testament, lexeme)
        key_to_id[key] = idx

        cat_r = cat_map.get(key, {})
        occ_r = occ_map.get(key, {})
        tr_r = tr_map.get(key, {})
        m_r = master_map.get(key, {})

        abt_en = r.get("ABT_EN", "").strip()
        abt_tc = tc_names[idx - 1]
        abt_sc = sc_names[idx - 1]
        meaning_en = r.get("meaning_EN", "").strip()
        meaning_tc = tc_meanings[idx - 1]
        meaning_sc = sc_meanings[idx - 1]
        confidence = r.get("confidence", "").strip()
        lexical_entry = r.get("LexicalEntry", "").strip()
        category = cat_r.get("category", "").strip()
        translit = tr_r.get("transliteration", "").strip()
        script = tr_r.get("script", "").strip()

        def to_int(val: str) -> int:
            try:
                return int(val.strip())
            except Exception:
                return 0

        first_book_no = to_int(occ_r.get("first_book_no", ""))
        first_book = occ_r.get("first_book", "").strip()
        first_chapter = to_int(occ_r.get("first_chapter", ""))
        first_verse = to_int(occ_r.get("first_verse", ""))
        first_ref = occ_r.get("first_reference", "").strip()

        occ_count = to_int(m_r.get("count", ""))
        exlbp_ids = m_r.get("exlbpIDs", "").strip()
        exlbl_ids = m_r.get("exlblIDs", "").strip()

        rows.append((
            idx,
            lexical_entry,
            testament,
            lexeme,
            script,
            translit,
            abt_en,
            abt_en.lower(),
            abt_tc,
            abt_sc,
            category,
            meaning_en,
            meaning_tc,
            meaning_sc,
            confidence,
            first_book_no,
            first_book,
            first_chapter,
            first_verse,
            first_ref,
            occ_count,
            exlbp_ids,
            exlbl_ids,
        ))

    alias_rows = []
    for a in aliases:
        key = (a["testament"].strip(), a["lexeme"].strip())
        nid = key_to_id.get(key)
        if nid:
            alias_rows.append((a["alias_group"].strip(), a.get("note", "").strip(), nid))

    conn = sqlite3.connect(out_db)
    cur = conn.cursor()
    cur.executescript(
        """
        PRAGMA journal_mode = OFF;
        PRAGMA synchronous = OFF;
        PRAGMA temp_store = MEMORY;

        DROP TABLE IF EXISTS bible_name_aliases;
        DROP TABLE IF EXISTS bible_names;

        CREATE TABLE bible_names (
            id INTEGER PRIMARY KEY,
            lexical_entry TEXT NOT NULL DEFAULT '',
            testament TEXT NOT NULL,
            lexeme TEXT NOT NULL,
            script TEXT NOT NULL DEFAULT '',
            transliteration TEXT NOT NULL DEFAULT '',
            abt_en TEXT NOT NULL DEFAULT '',
            abt_en_lower TEXT NOT NULL DEFAULT '',
            abt_tc TEXT NOT NULL DEFAULT '',
            abt_sc TEXT NOT NULL DEFAULT '',
            category TEXT NOT NULL DEFAULT '',
            meaning_en TEXT NOT NULL DEFAULT '',
            meaning_tc TEXT NOT NULL DEFAULT '',
            meaning_sc TEXT NOT NULL DEFAULT '',
            confidence TEXT NOT NULL DEFAULT '',
            first_book_no INTEGER NOT NULL DEFAULT 0,
            first_book TEXT NOT NULL DEFAULT '',
            first_chapter INTEGER NOT NULL DEFAULT 0,
            first_verse INTEGER NOT NULL DEFAULT 0,
            first_reference TEXT NOT NULL DEFAULT '',
            occ_count INTEGER NOT NULL DEFAULT 0,
            exlbp_ids TEXT NOT NULL DEFAULT '',
            exlbl_ids TEXT NOT NULL DEFAULT '',
            UNIQUE(testament, lexeme)
        );

        CREATE TABLE bible_name_aliases (
            alias_group TEXT NOT NULL,
            note TEXT NOT NULL DEFAULT '',
            name_id INTEGER NOT NULL
        );
        """
    )

    cur.executemany(
        """
        INSERT INTO bible_names (
            id, lexical_entry, testament, lexeme, script, transliteration,
            abt_en, abt_en_lower, abt_tc, abt_sc, category,
            meaning_en, meaning_tc, meaning_sc, confidence,
            first_book_no, first_book, first_chapter, first_verse, first_reference,
            occ_count, exlbp_ids, exlbl_ids
        ) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
        """,
        rows,
    )

    cur.executemany(
        "INSERT INTO bible_name_aliases (alias_group, note, name_id) VALUES (?, ?, ?)",
        alias_rows,
    )

    cur.execute(
        "INSERT OR REPLACE INTO meta (key, value) VALUES (?, ?)",
        ("bible_names_count", str(len(rows))),
    )

    cur.executescript(
        """
        CREATE INDEX idx_bnames_en_lower ON bible_names(abt_en_lower);
        CREATE INDEX idx_bnames_tc ON bible_names(abt_tc);
        CREATE INDEX idx_bnames_sc ON bible_names(abt_sc);
        CREATE INDEX idx_bnames_lexeme ON bible_names(lexeme);
        CREATE INDEX idx_bnames_alias_group ON bible_name_aliases(alias_group);
        CREATE INDEX idx_bnames_alias_name ON bible_name_aliases(name_id);
        ANALYZE;
        VACUUM;
        """
    )
    conn.commit()
    conn.close()
    size_mb = os.path.getsize(out_db) / (1024 * 1024)
    print(f"Done: {out_db} ({size_mb:.1f} MB) — merged {len(rows)} biblical names and {len(alias_rows)} alias links.")


def main() -> None:
    p = argparse.ArgumentParser()
    p.add_argument("--src-db", default="~/biblemate/data/lookup/english.sqlite")
    p.add_argument("--out-db", default="~/biblemate/data/lookup/english.sqlite")
    p.add_argument("--features-dir", default="/Users/admin/dev/bible-names/v3_additional_features")
    p.add_argument("--master-tsv", default="/Users/admin/dev/bible-names/rebuild_v2_with_v3_fixes_applied/name_master.tsv")
    args = p.parse_args()
    merge(args.src_db, args.out_db, args.features_dir, args.master_tsv)


if __name__ == "__main__":
    main()
