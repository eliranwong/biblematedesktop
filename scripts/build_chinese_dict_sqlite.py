#!/usr/bin/env python3
"""
Build ~/biblemate/data/lookup/chinese.sqlite combining:
  - MOEDict (教育部重編國語辭典修訂本, Chinese-to-Chinese)
  - CC-CEDICT (Chinese-to-English + Traditional/Simplified mapping)

Usage:
  python3 scripts/build_chinese_dict_sqlite.py \
    --cedict /path/to/cedict.txt.gz \
    --moedict /path/to/dict-revised.json.xz \
    --out ~/biblemate/data/lookup/chinese.sqlite
"""

import argparse
import gzip
import json
import lzma
import os
import re
import sqlite3


TONE_MARKS = {
    "a": "āáǎàa",
    "e": "ēéěèe",
    "i": "īíǐìi",
    "o": "ōóǒòo",
    "u": "ūúǔùu",
    "ü": "ǖǘǚǜü",
    "A": "ĀÁǍÀA",
    "E": "ĒÉĚÈE",
    "I": "ĪÍǏÌI",
    "O": "ŌÓǑÒO",
    "U": "ŪÚǓÙU",
    "Ü": "ǕǗǙǛÜ",
}

CEDICT_LINE_RE = re.compile(r"^(\S+)\s+(\S+)\s+\[([^\]]+)\]\s+/(.+)/\s*$")


def numbered_pinyin_to_marks(raw: str) -> str:
    """Convert CC-CEDICT numbered pinyin like 'en1 dian3' to 'ēn diǎn'."""
    out = []
    for syl in raw.split():
        s = syl.replace("u:", "ü").replace("U:", "Ü")
        if len(s) >= 2 and s[-1] in "12345":
            tone = int(s[-1]) - 1
            body = s[:-1]
            lower = body.lower()
            idx = -1
            if "a" in lower:
                idx = lower.index("a")
            elif "e" in lower:
                idx = lower.index("e")
            elif "ou" in lower:
                idx = lower.index("o")
            else:
                for i in range(len(lower) - 1, -1, -1):
                    if lower[i] in "iouü":
                        idx = i
                        break
            if idx >= 0 and body[idx] in TONE_MARKS:
                body = body[:idx] + TONE_MARKS[body[idx]][tone] + body[idx + 1 :]
            out.append(body)
        else:
            out.append(s)
    return " ".join(out)


def clean_moedict_title(title: str) -> str:
    # Strip private-use/markup wrappers like {[8e40]} if present
    return re.sub(r"\{\[[^\]]+\]\}", "", title or "").strip()


def split_related(raw) -> list[str]:
    if not raw:
        return []
    if isinstance(raw, list):
        items = raw
    else:
        items = re.split(r"[、,，\s]+", str(raw))
    out = []
    for item in items:
        s = item.strip()
        if s and s not in out:
            out.append(s)
            if len(out) >= 6:
                break
    return out


def build_db(cedict_path: str, moedict_path: str, out_path: str) -> None:
    out_path = os.path.expanduser(out_path)
    os.makedirs(os.path.dirname(out_path), exist_ok=True)
    if os.path.exists(out_path):
        os.remove(out_path)

    print(f"Parsing CC-CEDICT {cedict_path} ...")
    cedict_rows: list[tuple[str, str, str, str]] = []
    t2s_word: dict[str, str] = {}
    t2s_char: dict[str, str] = {}

    c_open = gzip.open if cedict_path.endswith(".gz") else open
    with c_open(cedict_path, "rt", encoding="utf-8") as f:
        for line in f:
            if not line or line.startswith("#"):
                continue
            m = CEDICT_LINE_RE.match(line.strip())
            if not m:
                continue
            trad, simp, py_raw, defs_raw = m.groups()
            py = numbered_pinyin_to_marks(py_raw)
            defs = [d.strip() for d in defs_raw.split("/") if d.strip()]
            if not defs:
                continue
            cedict_rows.append((trad, simp, py, json.dumps(defs[:8], ensure_ascii=False)))
            if trad not in t2s_word:
                t2s_word[trad] = simp
            if len(trad) == 1 and len(simp) == 1 and trad not in t2s_char:
                t2s_char[trad] = simp

    def to_simp(trad: str) -> str:
        if trad in t2s_word:
            return t2s_word[trad]
        return "".join(t2s_char.get(ch, ch) for ch in trad)

    print(f"Parsed {len(cedict_rows)} CC-CEDICT entries ({len(t2s_char)} char mappings).")

    print(f"Parsing MOEDict {moedict_path} ...")
    m_open = lzma.open if moedict_path.endswith(".xz") else open
    with m_open(moedict_path, "rt", encoding="utf-8") as f:
        moe_data = json.load(f)

    moedict_rows: list[tuple[str, str, str, str, str]] = []
    for item in moe_data:
        trad = clean_moedict_title(item.get("title", ""))
        if not trad:
            continue
        simp = to_simp(trad)
        for het in item.get("heteronyms") or []:
            py = (het.get("pinyin") or "").strip()
            bopo = (het.get("bopomofo") or "").strip()
            defs_out = []
            for d in (het.get("definitions") or [])[:8]:
                def_txt = (d.get("def") or "").strip()
                if not def_txt:
                    continue
                entry_def: dict = {"def": def_txt}
                pos = (d.get("type") or "").strip()
                if pos:
                    entry_def["pos"] = pos
                examples = []
                for ex in (d.get("example") or [])[:2]:
                    s = str(ex).strip()
                    if s:
                        examples.append(s)
                if not examples:
                    for q in (d.get("quote") or [])[:1]:
                        s = str(q).strip()
                        if s:
                            examples.append(s)
                if examples:
                    entry_def["examples"] = examples
                syns = split_related(d.get("synonyms"))
                if syns:
                    entry_def["synonyms"] = syns
                ants = split_related(d.get("antonyms"))
                if ants:
                    entry_def["antonyms"] = ants
                defs_out.append(entry_def)
            if defs_out:
                moedict_rows.append(
                    (trad, simp, py, bopo, json.dumps(defs_out, ensure_ascii=False))
                )

    print(
        f"Writing SQLite DB to {out_path}: "
        f"{len(moedict_rows)} MOEDict entries, {len(cedict_rows)} CC-CEDICT entries ..."
    )

    conn = sqlite3.connect(out_path)
    cur = conn.cursor()
    cur.executescript(
        """
        PRAGMA journal_mode = OFF;
        PRAGMA synchronous = OFF;
        PRAGMA temp_store = MEMORY;

        CREATE TABLE meta (
            key TEXT PRIMARY KEY,
            value TEXT NOT NULL
        );

        CREATE TABLE moedict (
            id INTEGER PRIMARY KEY,
            trad TEXT NOT NULL,
            simp TEXT NOT NULL,
            pinyin TEXT NOT NULL DEFAULT '',
            bopomofo TEXT NOT NULL DEFAULT '',
            defs TEXT NOT NULL
        );

        CREATE TABLE cedict (
            id INTEGER PRIMARY KEY,
            trad TEXT NOT NULL,
            simp TEXT NOT NULL,
            pinyin TEXT NOT NULL DEFAULT '',
            defs TEXT NOT NULL
        );
        """
    )

    cur.executemany(
        "INSERT INTO meta (key, value) VALUES (?, ?)",
        [
            ("sources", "MOEDict (教育部重編國語辭典修訂本) + CC-CEDICT"),
            ("licenses", "CC BY-ND 3.0 TW (MOEDict) + CC BY-SA 4.0 (CC-CEDICT)"),
        ],
    )

    cur.executemany(
        "INSERT INTO moedict (trad, simp, pinyin, bopomofo, defs) VALUES (?, ?, ?, ?, ?)",
        moedict_rows,
    )
    cur.executemany(
        "INSERT INTO cedict (trad, simp, pinyin, defs) VALUES (?, ?, ?, ?)",
        cedict_rows,
    )

    cur.executescript(
        """
        CREATE INDEX idx_moedict_trad ON moedict(trad);
        CREATE INDEX idx_moedict_simp ON moedict(simp);
        CREATE INDEX idx_cedict_trad ON cedict(trad);
        CREATE INDEX idx_cedict_simp ON cedict(simp);
        ANALYZE;
        VACUUM;
        """
    )
    conn.commit()
    conn.close()
    size_mb = os.path.getsize(out_path) / (1024 * 1024)
    print(f"Done: {out_path} ({size_mb:.1f} MB)")


def main() -> None:
    p = argparse.ArgumentParser()
    p.add_argument("--cedict", required=True, help="Path to CC-CEDICT .txt or .txt.gz")
    p.add_argument("--moedict", required=True, help="Path to MOEDict dict-revised.json or .json.xz")
    p.add_argument("--out", default="~/biblemate/data/lookup/chinese.sqlite", help="Output SQLite path")
    args = p.parse_args()
    build_db(args.cedict, args.moedict, args.out)


if __name__ == "__main__":
    main()
