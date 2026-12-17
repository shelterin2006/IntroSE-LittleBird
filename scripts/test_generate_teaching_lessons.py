"""Companion unit tests for scripts/generate_teaching_lessons.py (TASK-79)."""

from __future__ import annotations

import copy
import json
import tempfile
import unittest
from pathlib import Path

from generate_teaching_lessons import (
    build_lesson_packages,
    generate_packages,
    main,
    validate_directory,
    validate_package,
)


class GenerateTeachingLessonsTest(unittest.TestCase):
    def test_generated_70_packages_cover_10_tests_across_all_7_parts(self) -> None:
        packages = build_lesson_packages()
        self.assertEqual(len(packages), 70)
        parts_covered: dict[int, int] = {}
        mixed_reading_count = 0
        teaching_only_count = 0
        for filename, pkg in packages.items():
            errors = validate_package(pkg, filename)
            self.assertEqual(errors, [], f"unexpected errors for {filename}: {errors}")
            part = pkg["lesson"]["toeicPart"]
            parts_covered[part] = parts_covered.get(part, 0) + 1
            self.assertGreaterEqual(len(pkg["teachings"]), 2)
            if part <= 4:
                self.assertEqual(pkg["lesson"]["skill"], "listening")
                self.assertEqual(pkg["questions"], [])
                teaching_only_count += 1
            else:
                self.assertEqual(pkg["lesson"]["skill"], "reading")
                if pkg["questions"]:
                    mixed_reading_count += 1
                    expected_q = 4 if part == 6 else 5
                    self.assertEqual(len(pkg["questions"]), expected_q)
                else:
                    teaching_only_count += 1
        self.assertEqual(parts_covered, {1: 10, 2: 10, 3: 10, 4: 10, 5: 10, 6: 10, 7: 10})
        self.assertEqual(mixed_reading_count, 9)
        self.assertEqual(teaching_only_count, 61)

    def test_cli_generate_and_validate_preserves_vietnamese_utf8(self) -> None:
        with tempfile.TemporaryDirectory() as tmp:
            out_dir = Path(tmp)
            self.assertEqual(main(["--output-dir", str(out_dir)]), 0)
            self.assertEqual(main(["--validate", str(out_dir)]), 0)
            raw = (out_dir / "vocab-part6-office-communication.json").read_text(encoding="utf-8")
            self.assertIn("phân phát", raw)
            self.assertIn("Mẹo làm nhanh TOEIC Part 6", raw)

    def test_rejects_missing_explanation(self) -> None:
        pkg = copy.deepcopy(build_lesson_packages()["vocab-part6-office-communication.json"])
        pkg["questions"][0]["explanation"] = "   "
        errors = validate_package(pkg)
        self.assertTrue(any("explanation" in e for e in errors))

    def test_rejects_duplicate_option_text_and_wrong_option_count(self) -> None:
        pkg = copy.deepcopy(build_lesson_packages()["vocab-part6-office-communication.json"])
        pkg["questions"][0]["options"][1]["text"] = "Distribute"
        errors = validate_package(pkg)
        self.assertTrue(any("duplicate option text" in e for e in errors))

        pkg2 = copy.deepcopy(build_lesson_packages()["vocab-part6-office-communication.json"])
        pkg2["questions"][0]["options"].pop()
        errors2 = validate_package(pkg2)
        self.assertTrue(any("exactly 4 options" in e for e in errors2))

    def test_rejects_invalid_correct_option_label(self) -> None:
        pkg = copy.deepcopy(build_lesson_packages()["grammar-part5-tenses-connectors.json"])
        pkg["questions"][0]["correctOptionLabel"] = "E"
        errors = validate_package(pkg)
        self.assertTrue(any("correctOptionLabel" in e for e in errors))

    def test_rejects_invalid_teaching_kind_phase_position_and_missing_tips(self) -> None:
        pkg = copy.deepcopy(build_lesson_packages()["grammar-part5-tenses-connectors.json"])
        pkg["teachings"][0]["kind"] = "unknown_kind"
        pkg["teachings"][0]["displayPhase"] = "during"
        pkg["teachings"][1]["position"] = 5
        pkg["teachings"][1]["kind"] = "examples"
        errors = validate_package(pkg)
        self.assertTrue(any(".kind" in e for e in errors))
        self.assertTrue(any(".displayPhase" in e for e in errors))
        self.assertTrue(any(".position" in e for e in errors))
        self.assertTrue(any("tips_tricks" in e for e in errors))

    def test_rejects_part_skill_mismatch_and_passage_blank_rules(self) -> None:
        part5 = copy.deepcopy(build_lesson_packages()["grammar-part5-tenses-connectors.json"])
        part5["lesson"]["skill"] = "listening"
        part5["questions"][0]["prompt"] = "No blank in this sentence."
        part5["questions"][0]["passage"] = "Should be null on Part 5."
        errors = validate_package(part5)
        self.assertTrue(any("lesson.skill" in e for e in errors))
        self.assertTrue(any("Part 5 prompt must include a blank" in e for e in errors))
        self.assertTrue(any("must be null for Part 5" in e for e in errors))

        part7 = copy.deepcopy(build_lesson_packages()["reading-part7-workplace-notices.json"])
        part7["questions"][0]["passage"] = ""
        errors7 = validate_package(part7)
        self.assertTrue(any("passage: must be non-empty" in e for e in errors7))

        part1 = copy.deepcopy(build_lesson_packages()["teaching-part1-photos.json"])
        part1["lesson"]["skill"] = "reading"
        part1["questions"] = [{"position": 1}]
        errors1 = validate_package(part1)
        self.assertTrue(any("must be 'listening' for Part 1" in e for e in errors1))
        self.assertTrue(any("must have 0 questions" in e for e in errors1))

    def test_rejects_duplicate_slug_across_files_and_unknown_top_key(self) -> None:
        with tempfile.TemporaryDirectory() as tmp:
            out_dir = Path(tmp)
            generate_packages(out_dir)
            dup = json.loads((out_dir / "vocab-part6-office-communication.json").read_text(encoding="utf-8"))
            dup["extraField"] = True
            (out_dir / "duplicate.json").write_text(json.dumps(dup), encoding="utf-8")
            _, errors = validate_directory(out_dir)
            self.assertTrue(any("duplicate slug" in e for e in errors))
            self.assertTrue(any("unknown top-level keys" in e for e in errors))


if __name__ == "__main__":
    unittest.main()
