#!/usr/bin/env python3
"""
Build ~/biblemate/data/lookup/english.sqlite from Open English WordNet (OEWN) Plus
WN-LMF XML (.xml.gz) and optional WNDB (.zip) exception files.

Usage:
  python3 scripts/build_wordnet_sqlite.py \
    --xml /path/to/oewn-2026-plus.xml.gz \
    --zip /path/to/oewn-2026-plus.zip \
    --out ~/biblemate/data/lookup/english.sqlite
"""

import argparse
import gzip
import json
import os
import sqlite3
import xml.etree.ElementTree as ET
import zipfile
from collections import defaultdict


POS_MAP = {
    "n": "n",
    "v": "v",
    "a": "a",
    "s": "a",  # adjective satellite -> adjective
    "r": "r",
}

EXC_FILES = {
    "noun.exc": "n",
    "verb.exc": "v",
    "adj.exc": "a",
    "adv.exc": "r",
}


def build_db(xml_path: str, zip_path: str | None, out_path: str) -> None:
    out_path = os.path.expanduser(out_path)
    os.makedirs(os.path.dirname(out_path), exist_ok=True)
    if os.path.exists(out_path):
        os.remove(out_path)

    print(f"Parsing {xml_path} ...")
    entries: list[tuple[int, str, str, str, str]] = []
    senses: list[tuple[int, str, int]] = []
    synset_lemmas: dict[str, list[str]] = defaultdict(list)
    synsets_raw: dict[str, tuple[str, str, list[str]]] = {}
    morph_exc_set: set[tuple[str, str, str]] = set()
    version = "OEWN 2026 Plus"

    entry_id = 0
    opener = gzip.open if xml_path.endswith(".gz") else open
    with opener(xml_path, "rb") as f:
        for event, elem in ET.iterparse(f, events=("end",)):
            tag = elem.tag
            if tag == "Lexicon":
                v = elem.get("version") or ""
                lbl = elem.get("label") or ""
                if lbl or v:
                    version = f"{lbl} {v}".strip()
                elem.clear()
            elif tag == "LexicalEntry":
                lem = elem.find("Lemma")
                if lem is not None:
                    written = (lem.get("writtenForm") or "").strip()
                    raw_pos = (lem.get("partOfSpeech") or "").strip()
                    pos = POS_MAP.get(raw_pos, raw_pos)
                    if written and pos:
                        prons: list[str] = []
                        for p in lem.findall("Pronunciation"):
                            txt = (p.text or "").strip()
                            if txt and txt not in prons:
                                prons.append(txt)
                                if len(prons) >= 2:
                                    break
                        pron_str = ", ".join(prons)
                        entry_id += 1
                        written_lower = written.lower()
                        entries.append((entry_id, written, written_lower, pos, pron_str))

                        for form in elem.findall("Form"):
                            fw = (form.get("writtenForm") or "").strip().lower()
                            if fw and fw != written_lower:
                                morph_exc_set.add((fw, written_lower, pos))

                        sense_order = 0
                        for sense in elem.findall("Sense"):
                            syn_id = (sense.get("synset") or "").strip()
                            if syn_id:
                                sense_order += 1
                                senses.append((entry_id, syn_id, sense_order))
                                if written not in synset_lemmas[syn_id]:
                                    synset_lemmas[syn_id].append(written)
                elem.clear()
            elif tag == "Synset":
                syn_id = (elem.get("id") or "").strip()
                raw_pos = (elem.get("partOfSpeech") or "").strip()
                pos = POS_MAP.get(raw_pos, raw_pos)
                def_el = elem.find("Definition")
                definition = (def_el.text or "").strip() if def_el is not None else ""
                examples: list[str] = []
                for ex in elem.findall("Example"):
                    ex_txt = (ex.text or "").strip()
                    if ex_txt:
                        examples.append(ex_txt)
                        if len(examples) >= 2:
                            break
                if syn_id and definition:
                    synsets_raw[syn_id] = (pos, definition, examples)
                elem.clear()

    if zip_path and os.path.exists(zip_path):
        print(f"Reading exception files from {zip_path} ...")
        with zipfile.ZipFile(zip_path, "r") as zf:
            for name in zf.namelist():
                base = os.path.basename(name)
                pos = EXC_FILES.get(base)
                if not pos:
                    continue
                with zf.open(name) as ef:
                    for raw_line in ef:
                        line = raw_line.decode("utf-8", errors="ignore").strip()
                        if not line:
                            continue
                        parts = line.split()
                        if len(parts) < 2:
                            continue
                        inflected = parts[0].replace("_", " ").lower()
                        for lem_raw in parts[1:]:
                            lemma = lem_raw.replace("_", " ").lower()
                            if inflected and lemma and inflected != lemma:
                                morph_exc_set.add((inflected, lemma, pos))

    print(
        f"Writing SQLite DB to {out_path}: "
        f"{len(entries)} entries, {len(synsets_raw)} synsets, "
        f"{len(senses)} senses, {len(morph_exc_set)} irregular forms ..."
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

        CREATE TABLE entries (
            id INTEGER PRIMARY KEY,
            lemma TEXT NOT NULL,
            lemma_lower TEXT NOT NULL,
            pos TEXT NOT NULL,
            pron TEXT NOT NULL DEFAULT ''
        );

        CREATE TABLE synsets (
            id TEXT PRIMARY KEY,
            pos TEXT NOT NULL,
            definition TEXT NOT NULL,
            examples TEXT NOT NULL DEFAULT '',
            synonyms TEXT NOT NULL DEFAULT ''
        );

        CREATE TABLE senses (
            entry_id INTEGER NOT NULL,
            synset_id TEXT NOT NULL,
            sense_order INTEGER NOT NULL
        );

        CREATE TABLE morph_exc (
            inflected TEXT NOT NULL,
            lemma TEXT NOT NULL,
            pos TEXT NOT NULL
        );
        """
    )

    cur.executemany(
        "INSERT INTO meta (key, value) VALUES (?, ?)",
        [
            ("source", "Open English WordNet"),
            ("version", version),
            ("license", "CC BY 4.0"),
        ],
    )

    cur.executemany(
        "INSERT INTO entries (id, lemma, lemma_lower, pos, pron) VALUES (?, ?, ?, ?, ?)",
        entries,
    )

    synset_rows = []
    for syn_id, (pos, definition, examples) in synsets_raw.items():
        ex_json = json.dumps(examples, ensure_ascii=False) if examples else ""
        syns = synset_lemmas.get(syn_id, [])
        syn_json = json.dumps(syns, ensure_ascii=False) if syns else ""
        synset_rows.append((syn_id, pos, definition, ex_json, syn_json))

    cur.executemany(
        "INSERT INTO synsets (id, pos, definition, examples, synonyms) VALUES (?, ?, ?, ?, ?)",
        synset_rows,
    )

    cur.executemany(
        "INSERT INTO senses (entry_id, synset_id, sense_order) VALUES (?, ?, ?)",
        senses,
    )

    cur.executemany(
        "INSERT INTO morph_exc (inflected, lemma, pos) VALUES (?, ?, ?)",
        sorted(morph_exc_set),
    )

    cur.executescript(
        """
        CREATE INDEX idx_entries_lower ON entries(lemma_lower);
        CREATE INDEX idx_senses_entry ON senses(entry_id, sense_order);
        CREATE INDEX idx_morph_exc ON morph_exc(inflected);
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
    p.add_argument("--xml", required=True, help="Path to OEWN WN-LMF .xml or .xml.gz")
    p.add_argument("--zip", default=None, help="Optional path to OEWN WNDB .zip containing *.exc files")
    p.add_argument("--out", default="~/biblemate/data/lookup/english.sqlite", help="Output SQLite path")
    args = p.parse_args()
    build_db(args.xml, args.zip, args.out)


if __name__ == "__main__":
    main()
