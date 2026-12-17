#!/usr/bin/env python3
"""Render one tutorial per ETS 2024 map gig in a single shared format.

Source data lives in scripts/lesson_tutorials/part{1..7}.json (one file per TOEIC Part, ten
tutorials each: Tests 01-10). Every tutorial renders to the same five sections, in this order:

  1. strategy     "Goal & game plan"            Part overview, this gig's focus, 3-step routine
  2. vocabulary | grammar  "Key vocabulary/grammar"  5-7 terms or patterns with explanations
  3. examples     "Worked example"              an original example with answer and reasoning
  4. tips_tricks  "Tips & traps"                3-4 traps to avoid (shown before and after)
  5. strategy     "Checklist before you submit" 3 checks

Outputs (stdlib only):
  - src/database/seeds/teaching_lessons/tutorial-ets2024-tNN-part-P.json  (content.DraftImport
    plus "tutorialFor": the ETS lesson slug the tutorial belongs to)
  - src/database/seeds/content_translations.json  (EN/VI entries; entries whose package no longer
    exists are dropped)

Usage:
  python scripts/generate_lesson_tutorials.py --check [DATA_FILE ...]
  python scripts/generate_lesson_tutorials.py --write
"""

from __future__ import annotations

import argparse
import json
import re
import sys
from pathlib import Path
from typing import Any

from generate_teaching_lessons import validate_package

ROOT = Path(__file__).resolve().parent.parent
DATA_DIR = Path(__file__).resolve().parent / "lesson_tutorials"
PACKAGE_DIR = ROOT / "src" / "database" / "seeds" / "teaching_lessons"
TRANSLATIONS = ROOT / "src" / "database" / "seeds" / "content_translations.json"

LANGS = ("en", "vi")
VI_MARKS = re.compile(r"[ăâđêôơưáàảãạấầẩẫậắằẳẵặéèẻẽẹếềểễệíìỉĩịóòỏõọốồổỗộớờởỡợúùủũụứừửữựýỳỷỹỵ]", re.IGNORECASE)

SECTION_TITLES = {
    "plan": {"en": "1 · Goal & game plan", "vi": "1 · Mục tiêu & cách làm"},
    "vocabulary": {"en": "2 · Key vocabulary", "vi": "2 · Từ vựng trọng tâm"},
    "grammar": {"en": "2 · Key grammar", "vi": "2 · Ngữ pháp trọng tâm"},
    "example": {"en": "3 · Worked example", "vi": "3 · Ví dụ mẫu"},
    "traps": {"en": "4 · Tips & traps", "vi": "4 · Mẹo & bẫy thường gặp"},
    "checklist": {"en": "5 · Checklist before you submit", "vi": "5 · Checklist trước khi nộp bài"},
}
LABELS = {
    "en": {"gig": "This gig", "plan": "Game plan", "answer": "Answer", "why": "Why", "tutorial": "Tutorial"},
    "vi": {"gig": "Gig này", "plan": "Cách làm", "answer": "Đáp án", "why": "Vì sao", "tutorial": "Hướng dẫn"},
}

# (field, max length) limits keep every rendered section well inside the content validators.
LIMITS = {"topic": 80, "summary": 300, "overview": 600, "focus": 600, "routine": 240, "term": 90,
          "explain": 260, "prompt": 1200, "answer": 240, "why": 600, "trap": 300, "check": 240}


def ets_slug(test: int, part: int) -> str:
    return f"ets2024-t{test:02d}-part-{part}"


def tutorial_slug(test: int, part: int) -> str:
    return f"tutorial-{ets_slug(test, part)}"


def _text(value: Any, path: str, limit: int, errors: list[str]) -> None:
    if not isinstance(value, str) or not value.strip():
        errors.append(f"{path}: must be a non-empty string")
    elif len(value) > limit:
        errors.append(f"{path}: length {len(value)} exceeds {limit}")


def _bilingual(value: Any, path: str, limit: int, errors: list[str]) -> None:
    if not isinstance(value, dict) or set(value) != set(LANGS):
        errors.append(f"{path}: must be an object with exactly 'en' and 'vi'")
        return
    for lang in LANGS:
        _text(value[lang], f"{path}.{lang}", limit, errors)
    en, vi = value.get("en"), value.get("vi")
    if isinstance(en, str) and isinstance(vi, str):
        if en.strip() == vi.strip() and len(en) > 12:
            errors.append(f"{path}.vi: identical to the English text")
        elif len(vi) > 12 and not VI_MARKS.search(vi):
            errors.append(f"{path}.vi: has no Vietnamese diacritics")


def _items(value: Any, path: str, low: int, high: int, errors: list[str]) -> list[Any]:
    if not isinstance(value, list) or not low <= len(value) <= high:
        errors.append(f"{path}: must be a list of {low}-{high} items")
        return []
    return value


def check_part(data: Any, source: str) -> list[str]:
    """Validate one scripts/lesson_tutorials/partN.json file."""
    errors: list[str] = []
    if not isinstance(data, dict):
        return [f"{source}: root must be an object"]
    unknown = set(data) - {"part", "overview", "routine", "tutorials"}
    if unknown:
        errors.append(f"{source}: unknown keys {sorted(unknown)}")
    part = data.get("part")
    if not isinstance(part, int) or isinstance(part, bool) or part not in range(1, 8):
        return errors + [f"{source}.part: must be 1..7"]
    _bilingual(data.get("overview"), f"{source}.overview", LIMITS["overview"], errors)
    for i, step in enumerate(_items(data.get("routine"), f"{source}.routine", 3, 3, errors), 1):
        _bilingual(step, f"{source}.routine[{i}]", LIMITS["routine"], errors)
    tutorials = _items(data.get("tutorials"), f"{source}.tutorials", 10, 10, errors)
    tests = sorted(t.get("test") for t in tutorials if isinstance(t, dict) and isinstance(t.get("test"), int))
    if tutorials and tests != list(range(1, 11)):
        errors.append(f"{source}.tutorials: must cover Tests 1-10 exactly once (got {tests})")
    for t in tutorials:
        if not isinstance(t, dict):
            errors.append(f"{source}.tutorials: every entry must be an object")
            continue
        p = f"{source}.test{t.get('test')}"
        unknown = set(t) - {"test", "topic", "summary", "focus", "knowledgeKind", "knowledge", "example", "traps", "checklist"}
        if unknown:
            errors.append(f"{p}: unknown keys {sorted(unknown)}")
        _bilingual(t.get("topic"), f"{p}.topic", LIMITS["topic"], errors)
        _bilingual(t.get("summary"), f"{p}.summary", LIMITS["summary"], errors)
        _bilingual(t.get("focus"), f"{p}.focus", LIMITS["focus"], errors)
        if t.get("knowledgeKind") not in ("vocabulary", "grammar"):
            errors.append(f"{p}.knowledgeKind: must be 'vocabulary' or 'grammar'")
        for i, item in enumerate(_items(t.get("knowledge"), f"{p}.knowledge", 5, 7, errors), 1):
            if not isinstance(item, dict) or set(item) != {"term", "en", "vi"}:
                errors.append(f"{p}.knowledge[{i}]: must have exactly term, en, vi")
                continue
            _text(item["term"], f"{p}.knowledge[{i}].term", LIMITS["term"], errors)
            _bilingual({"en": item["en"], "vi": item["vi"]}, f"{p}.knowledge[{i}]", LIMITS["explain"], errors)
        ex = t.get("example")
        if not isinstance(ex, dict) or set(ex) != {"prompt", "answer", "en", "vi"}:
            errors.append(f"{p}.example: must have exactly prompt, answer, en, vi")
        else:
            _text(ex["prompt"], f"{p}.example.prompt", LIMITS["prompt"], errors)
            _text(ex["answer"], f"{p}.example.answer", LIMITS["answer"], errors)
            _bilingual({"en": ex["en"], "vi": ex["vi"]}, f"{p}.example.why", LIMITS["why"], errors)
        for i, trap in enumerate(_items(t.get("traps"), f"{p}.traps", 3, 4, errors), 1):
            _bilingual(trap, f"{p}.traps[{i}]", LIMITS["trap"], errors)
        for i, check in enumerate(_items(t.get("checklist"), f"{p}.checklist", 3, 3, errors), 1):
            _bilingual(check, f"{p}.checklist[{i}]", LIMITS["check"], errors)
    return errors


def render_sections(part: dict[str, Any], t: dict[str, Any], lang: str) -> list[dict[str, Any]]:
    """Return the five tutorial sections, in the shared order, for one language."""
    label = LABELS[lang]
    routine = "\n".join(f"{i}. {step[lang]}" for i, step in enumerate(part["routine"], 1))
    kind = t["knowledgeKind"]
    ex = t["example"]
    return [
        {"kind": "strategy", "displayPhase": "before", "title": SECTION_TITLES["plan"][lang],
         "body": f"{part['overview'][lang]}\n\n{label['gig']}: {t['focus'][lang]}\n\n{label['plan']}:\n{routine}"},
        {"kind": kind, "displayPhase": "before", "title": SECTION_TITLES[kind][lang],
         "body": "\n".join(f"• {item['term']} — {item[lang]}" for item in t["knowledge"])},
        {"kind": "examples", "displayPhase": "before", "title": SECTION_TITLES["example"][lang],
         "body": f"{ex['prompt']}\n\n{label['answer']}: {ex['answer']}\n{label['why']}: {ex[lang]}"},
        {"kind": "tips_tricks", "displayPhase": "both", "title": SECTION_TITLES["traps"][lang],
         "body": "\n".join(f"• {trap[lang]}" for trap in t["traps"])},
        {"kind": "strategy", "displayPhase": "before", "title": SECTION_TITLES["checklist"][lang],
         "body": "\n".join(f"☐ {check[lang]}" for check in t["checklist"])},
    ]


def lesson_title(part: int, topic: str, lang: str) -> str:
    return f"{LABELS[lang]['tutorial']} · Part {part} · {topic}"


def render(part: dict[str, Any]) -> list[tuple[str, dict[str, Any], dict[str, Any]]]:
    """Render (filename, DraftImport package, translation entry) for every tutorial of one Part."""
    number = part["part"]
    skill = "listening" if number <= 4 else "reading"
    out = []
    for t in sorted(part["tutorials"], key=lambda item: item["test"]):
        slug = tutorial_slug(t["test"], number)
        sections = {lang: render_sections(part, t, lang) for lang in LANGS}
        package = {
            "lesson": {
                "slug": slug,
                "title": lesson_title(number, t["topic"]["en"], "en"),
                "description": t["summary"]["en"],
                "toeicPart": number,
                "skill": skill,
            },
            "teachings": [dict(section, position=i) for i, section in enumerate(sections["en"], 1)],
            "questions": [],
            "tutorialFor": ets_slug(t["test"], number),
        }
        translation = {
            "slug": slug,
            "lesson": {lang: {"title": lesson_title(number, t["topic"][lang], lang), "description": t["summary"][lang]} for lang in LANGS},
            "teachings": [
                {"position": i, **{lang: {"title": sections[lang][i - 1]["title"], "body": sections[lang][i - 1]["body"]} for lang in LANGS}}
                for i in range(1, len(sections["en"]) + 1)
            ],
            "questions": [],
        }
        out.append((f"{slug}.json", package, translation))
    return out


def load_parts(paths: list[Path]) -> tuple[list[dict[str, Any]], list[str]]:
    parts, errors = [], []
    for path in paths:
        try:
            data = json.loads(path.read_text(encoding="utf-8"))
        except (OSError, json.JSONDecodeError) as exc:
            errors.append(f"{path.name}: cannot read JSON ({exc})")
            continue
        part_errors = check_part(data, path.name)
        errors.extend(part_errors)
        if not part_errors:
            for filename, package, _ in render(data):
                errors.extend(validate_package(package, filename))
            parts.append(data)
    numbers = [p["part"] for p in parts]
    if len(numbers) != len(set(numbers)):
        errors.append(f"duplicate Part files: {sorted(numbers)}")
    return parts, errors


def write(parts: list[dict[str, Any]]) -> int:
    if sorted(p["part"] for p in parts) != list(range(1, 8)):
        raise ValueError("--write needs all seven Part files")
    for stale in PACKAGE_DIR.glob("tutorial-*.json"):
        stale.unlink()
    entries: dict[str, dict[str, Any]] = {}
    for part in parts:
        for filename, package, translation in render(part):
            (PACKAGE_DIR / filename).write_text(json.dumps(package, ensure_ascii=False, indent=2) + "\n", encoding="utf-8")
            entries[translation["slug"]] = translation
    packaged = {json.loads(p.read_text(encoding="utf-8"))["lesson"]["slug"] for p in PACKAGE_DIR.glob("*.json")}
    existing = json.loads(TRANSLATIONS.read_text(encoding="utf-8"))
    kept = [e for e in existing if e["slug"] in packaged and e["slug"] not in entries]
    merged = kept + [entries[slug] for slug in sorted(entries)]
    TRANSLATIONS.write_text(json.dumps(merged, ensure_ascii=False, indent=2) + "\n", encoding="utf-8")
    return len(entries)


def main(argv: list[str] | None = None) -> int:
    parser = argparse.ArgumentParser(description="Validate and render the shared-format ETS gig tutorials.")
    mode = parser.add_mutually_exclusive_group(required=True)
    mode.add_argument("--check", nargs="*", type=Path, metavar="DATA_FILE", help="Validate data files (default: all Parts).")
    mode.add_argument("--write", action="store_true", help="Validate all Parts, then write packages and translations.")
    args = parser.parse_args(argv)
    paths = args.check if args.check else sorted(DATA_DIR.glob("part*.json"))
    parts, errors = load_parts(paths)
    if errors:
        print("\n".join(errors), file=sys.stderr)
        return 1
    if args.write:
        try:
            count = write(parts)
        except ValueError as exc:
            print(exc, file=sys.stderr)
            return 1
        print(f"wrote {count} tutorials to {PACKAGE_DIR.relative_to(ROOT)}")
        return 0
    print(f"ok: {len(parts)} Part file(s), {sum(len(p['tutorials']) for p in parts)} tutorials")
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
