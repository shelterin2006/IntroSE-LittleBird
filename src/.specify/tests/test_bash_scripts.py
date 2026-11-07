"""Exercise Bash entry points in isolated projects, including paths with spaces."""

import importlib.util
import json
import os
from pathlib import Path
import shutil
import subprocess
import sys
import tempfile
import unittest


SCRIPTS = Path(__file__).resolve().parents[1] / "scripts" / "bash"
BASH = os.environ.get("SPECKIT_TEST_BASH", "bash")


class BashScriptsTest(unittest.TestCase):
    def setUp(self):
        self.temp = tempfile.TemporaryDirectory(prefix="speckit space ' ")
        self.addCleanup(self.temp.cleanup)
        self.root = Path(self.temp.name)
        self.specify = self.root / ".specify"
        shutil.copytree(SCRIPTS, self.specify / "scripts" / "bash")
        self.templates = self.specify / "templates"
        self.templates.mkdir()
        for name in ("spec", "plan", "tasks", "checklist"):
            (self.templates / f"{name}-template.md").write_text(
                f"# {name.title()}\n\nTemplate content.\n\n", encoding="utf-8", newline="\n"
            )
        (self.specify / "integration.json").write_text(
            json.dumps({
                "default_integration": "agy",
                "integration_settings": {"agy": {"invoke_separator": "-"}},
            }), encoding="utf-8", newline="\n"
        )
        self.env = {
            key: value for key, value in os.environ.items()
            if not key.startswith(("SPECIFY_", "SPECKIT_PYTHON"))
        }
        self.env["SPECKIT_PYTHON_EXECUTABLE"] = sys.executable

    def run_script(self, name, *args, env=None, succeeds=True, cwd=None):
        result = subprocess.run(
            [BASH, str(self.specify / "scripts" / "bash" / f"{name}.sh"), *args],
            cwd=cwd or self.root,
            env={**self.env, **(env or {})},
            capture_output=True,
            text=True,
            encoding="utf-8",
            timeout=30,
            check=False,
        )
        if succeeds:
            self.assertEqual(result.returncode, 0, result.stderr)
        else:
            self.assertNotEqual(result.returncode, 0, result.stdout)
        return result

    def json_script(self, name, *args, **kwargs):
        return json.loads(self.run_script(name, "--json", *args, **kwargs).stdout)

    def feature(self):
        result = self.json_script("create-new-feature", "Add user authentication")
        state = json.loads((self.specify / "feature.json").read_text(encoding="utf-8"))
        return result, self.root / state["feature_directory"]

    def test_help_works_without_feature_context(self):
        for name in ("check-prerequisites", "create-new-feature", "resolve-template",
                     "setup-plan", "setup-tasks"):
            with self.subTest(script=name):
                self.assertIn("Usage:", self.run_script(name, "--help").stdout)
        self.assertFalse((self.specify / "feature.json").exists())

    def test_core_template_preserves_trailing_newlines(self):
        expected = (self.templates / "spec-template.md").read_text(encoding="utf-8")
        self.assertEqual(self.run_script("resolve-template", "spec-template").stdout, expected)
        result = self.json_script("resolve-template", "spec-template")
        self.assertEqual(result["TEMPLATE_CONTENT"], expected)
        self.assertEqual(result["TEMPLATE_NAME"], "spec-template")

    def test_override_template_wins_including_empty_content(self):
        overrides = self.templates / "overrides"
        overrides.mkdir()
        path = overrides / "spec-template.md"
        for content in ("# Override\n", ""):
            path.write_text(content, encoding="utf-8", newline="\n")
            result = self.json_script("resolve-template", "spec-template")
            self.assertEqual(result["TEMPLATE_CONTENT"], content)

    def test_invalid_or_missing_template_is_an_error(self):
        for name in ("../spec-template", "missing-template"):
            with self.subTest(template=name):
                result = self.run_script("resolve-template", name, "--json", succeeds=False)
                self.assertEqual(result.stdout, "")

    def test_unknown_options_are_rejected(self):
        for name in ("check-prerequisites", "resolve-template", "setup-plan", "setup-tasks"):
            with self.subTest(script=name):
                self.assertIn("Unknown option", self.run_script(
                    name, "--unknown", succeeds=False
                ).stderr)

    def test_dry_run_has_no_filesystem_side_effects(self):
        result = self.json_script("create-new-feature", "--dry-run", "--number", "010",
                                  "--short-name", "user-auth", "Add user authentication")
        self.assertEqual(result["BRANCH_NAME"], "010-user-auth")
        self.assertTrue(result["DRY_RUN"])
        self.assertFalse((self.root / "specs").exists())
        self.assertFalse((self.specify / "feature.json").exists())

    def test_feature_creation_and_existing_feature_reuse(self):
        result, feature = self.feature()
        self.assertEqual(result["FEATURE_NUM"], "001")
        self.assertEqual((feature / "spec.md").read_bytes(),
                         (self.templates / "spec-template.md").read_bytes())
        (feature / "spec.md").write_text("# Keep my specification\n", encoding="utf-8", newline="\n")
        reused = self.json_script("create-new-feature", "--allow-existing-branch",
                                  "--number", "1", "Add user authentication")
        self.assertEqual(reused["BRANCH_NAME"], result["BRANCH_NAME"])
        self.assertEqual((feature / "spec.md").read_text(encoding="utf-8"),
                         "# Keep my specification\n")

    def test_number_conflicts_advance_and_timestamp_dirs_are_ignored(self):
        (self.root / "specs" / "004-existing").mkdir(parents=True)
        (self.root / "specs" / "20260101-120000-example").mkdir()
        result = self.json_script("create-new-feature", "--number", "4", "New lesson review")
        self.assertEqual(result["FEATURE_NUM"], "005")

    def test_invalid_feature_numbers_fail_without_state(self):
        for number in ("-1", "abc", "9223372036854775808"):
            with self.subTest(number=number):
                self.run_script("create-new-feature", "--number", number,
                                "New lesson review", succeeds=False)
        self.assertFalse((self.specify / "feature.json").exists())

    def test_timestamp_naming_and_unicode_short_name(self):
        result = self.json_script("create-new-feature", "--timestamp", "--dry-run",
                                  "--short-name", "học-từ-vựng", "Vocabulary review")
        self.assertRegex(result["BRANCH_NAME"], r"^\d{8}-\d{6}-học-từ-vựng$")

    def test_setup_plan_preserves_existing_content_and_json_stdout(self):
        result, feature = self.feature()
        plan = self.json_script("setup-plan")
        self.assertEqual(plan["BRANCH"], result["BRANCH_NAME"])
        self.assertEqual((feature / "plan.md").read_bytes(),
                         (self.templates / "plan-template.md").read_bytes())
        (feature / "plan.md").write_text("# My plan\n", encoding="utf-8", newline="\n")
        self.json_script("setup-plan")
        self.assertEqual((feature / "plan.md").read_text(encoding="utf-8"), "# My plan\n")

    def test_missing_or_empty_plan_template_does_not_create_plan(self):
        _, feature = self.feature()
        template = self.templates / "plan-template.md"
        template.unlink()
        self.run_script("setup-plan", "--json", succeeds=False)
        self.assertFalse((feature / "plan.md").exists())
        template.write_text("", encoding="utf-8", newline="\n")
        self.run_script("setup-plan", "--json", succeeds=False)
        self.assertFalse((feature / "plan.md").exists())

    def test_task_setup_returns_template_and_available_docs(self):
        _, feature = self.feature()
        self.json_script("setup-plan")
        (feature / "research.md").write_text("# Research\n", encoding="utf-8", newline="\n")
        (feature / "contracts" / "v1").mkdir(parents=True)
        result = self.json_script("setup-tasks")
        self.assertEqual(result["AVAILABLE_DOCS"], ["research.md", "contracts/"])
        self.assertEqual(result["TASKS_TEMPLATE_CONTENT"],
                         (self.templates / "tasks-template.md").read_text(encoding="utf-8"))
        self.assertTrue(result["TASKS_TEMPLATE"].endswith("/tasks-template.md"))
        self.assertFalse((feature / "tasks.md").exists())

    def test_task_setup_requires_spec_and_plan(self):
        _, feature = self.feature()
        self.run_script("setup-tasks", "--json", succeeds=False)
        self.json_script("setup-plan")
        (feature / "spec.md").unlink()
        self.run_script("setup-tasks", "--json", succeeds=False)

    def test_required_docs_and_empty_plan_validation(self):
        _, feature = self.feature()
        self.json_script("setup-plan")
        self.run_script("check-prerequisites", "--require-tasks", succeeds=False)
        (feature / "tasks.md").write_text("# Tasks\n", encoding="utf-8", newline="\n")
        result = self.json_script("check-prerequisites", "--require-spec", "--require-tasks",
                                  "--include-tasks", "--template", "checklist-template")
        self.assertEqual(result["AVAILABLE_DOCS"], ["tasks.md"])
        self.assertEqual(result["TEMPLATE_CONTENT"],
                         (self.templates / "checklist-template.md").read_text(encoding="utf-8"))
        (feature / "plan.md").write_text("", encoding="utf-8", newline="\n")
        self.assertIn("empty", self.run_script(
            "check-prerequisites", "--json", succeeds=False
        ).stderr)

    def test_paths_only_does_not_persist_and_environment_overrides_state(self):
        self.feature()
        state = (self.specify / "feature.json").read_bytes()
        result = self.json_script("check-prerequisites", "--paths-only", env={
            "SPECIFY_FEATURE_DIRECTORY": "specs/099-other feature",
        })
        self.assertEqual(result["BRANCH"], "099-other feature")
        self.assertTrue(result["FEATURE_DIR"].endswith("/specs/099-other feature"))
        self.assertEqual((self.specify / "feature.json").read_bytes(), state)

    def test_no_persist_environment_applies_across_commands(self):
        env = {"SPECIFY_FEATURE_NO_PERSIST": "true"}
        result = self.json_script("create-new-feature", "New lesson review", env=env)
        env["SPECIFY_FEATURE_DIRECTORY"] = f"specs/{result['BRANCH_NAME']}"
        self.json_script("setup-plan", env=env)
        self.json_script("check-prerequisites", env=env)
        self.assertFalse((self.specify / "feature.json").exists())

    def test_project_override_works_from_another_directory(self):
        self.feature()
        result = self.json_script("check-prerequisites", "--paths-only",
                                  env={"SPECIFY_INIT_DIR": self.root.as_posix()},
                                  cwd=self.root.parent)
        self.assertTrue(result["FEATURE_SPEC"].endswith("/spec.md"))
        self.run_script("setup-plan", env={"SPECIFY_INIT_DIR": "missing"}, succeeds=False)

    def test_missing_context_has_no_filesystem_side_effects(self):
        self.run_script("check-prerequisites", "--json", succeeds=False)
        self.run_script("setup-plan", "--json", succeeds=False)
        self.assertFalse((self.specify / "feature.json").exists())
        self.assertFalse((self.root / "specs").exists())

    @unittest.skipUnless(importlib.util.find_spec("yaml"), "Preset composition requires PyYAML")
    @unittest.skipIf(os.name == "nt", "POSIX Python paths are verified on macOS/Linux CI")
    def test_preset_composition_and_override_precedence(self):
        presets = self.specify / "presets"
        (presets / "learning").mkdir(parents=True)
        (presets / ".registry").write_text(json.dumps({
            "presets": {"learning": {"priority": 1, "enabled": True}}
        }), encoding="utf-8", newline="\n")
        (presets / "learning" / "preset.yml").write_text(
            "provides:\n  templates:\n    - type: template\n      name: spec-template\n"
            "      file: wrapper.md\n      strategy: wrap\n", encoding="utf-8", newline="\n"
        )
        (presets / "learning" / "wrapper.md").write_text(
            "Before\n{CORE_TEMPLATE}\nAfter\n", encoding="utf-8", newline="\n"
        )
        expected = (self.templates / "spec-template.md").read_text(encoding="utf-8")
        result = self.json_script("resolve-template", "spec-template")
        self.assertEqual(result["TEMPLATE_CONTENT"], f"Before\n{expected}\nAfter\n")
        overrides = self.templates / "overrides"
        overrides.mkdir()
        (overrides / "spec-template.md").write_text("Override\n", encoding="utf-8", newline="\n")
        self.assertEqual(self.json_script("resolve-template", "spec-template")["TEMPLATE_CONTENT"],
                         "Override\n")


if __name__ == "__main__":
    unittest.main(verbosity=2)
