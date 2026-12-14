#!/usr/bin/env python3
"""
Export GitHub Pull Request & Git Audit Log to Markdown.

Hướng dẫn cơ bản:
  Yêu cầu: đã cài và đăng nhập GitHub CLI (`gh auth login`).

  1. Chạy chế độ tương tác (tự quét PR của repo hiện tại):
       python3 scripts/export_pr_log.py

  2. Xuất nhanh theo số PR / khoảng / mới nhất:
       python3 scripts/export_pr_log.py all          # Toàn bộ PR (hoặc -1)
       python3 scripts/export_pr_log.py latest       # PR mới nhất
       python3 scripts/export_pr_log.py last 3       # 3 PR gần nhất
       python3 scripts/export_pr_log.py 1-5          # Từ PR #1 đến #5
       python3 scripts/export_pr_log.py 1 3 7        # Các PR cụ thể

  3. Tùy chọn thêm:
       --repo <owner/repo>   Xuất từ repo khác (mặc định dùng repo local)
       -o <file.md>          Đổi tên file đầu ra (mặc định: GIT_LOG.md)
       --time-only           Chỉ hiển thị HH:MM trong timeline
       --with-date           Hiển thị YYYY-MM-DD HH:MM (mặc định)
       -h, --help            Xem hướng dẫn này
"""

import json
import re
import subprocess
import sys
from datetime import datetime, timedelta, timezone
from typing import Any, Dict, List, Optional, Tuple


class Config:
    TIMEZONE_OFFSET_HOURS: int = 7
    DEFAULT_OUTPUT_FILENAME: str = "GIT_LOG.md"
    DEFAULT_FALLBACK_REPO: str = "shelterin2006/IntroSE-LittleBird"

    PROD_BRANCH_CANDIDATES: Tuple[str, ...] = ("main", "master", "trunk")
    BASE_BRANCH_CANDIDATES: Tuple[str, ...] = ("staging", "develop", "integration")

    MAX_CLI_TITLE_LEN: int = 55
    MAX_BRANCH_NAME_LEN: int = 16
    MAX_COMMIT_LABEL_LEN: int = 28

    DIAGRAM_P1: int = 7
    DIAGRAM_P2: int = 41
    DIAGRAM_P3: int = 75
    DIAGRAM_COL_W: int = 48

    POLICY_TASK_DEV_2TIER: str = (
        "* **Task Development:** `feat/*`, `fix/*`, `chore/*`, `docs/*` branch from "
        "and merge exclusively into `{base_branch}` via approved Pull Requests."
    )
    POLICY_PROD_REL_2TIER: str = (
        "* **Production Release:** `{prod_branch}` only accepts promotion PRs from "
        "`{base_branch}` after milestone criteria verification. Direct pushes to both branches are blocked."
    )
    POLICY_TASK_DEV_1TIER: str = (
        "* **Task Development:** Task branches branch from and merge directly into "
        "`{prod_branch}` via approved Pull Requests."
    )
    POLICY_PROD_REL_1TIER: str = (
        "* **Production Release:** Direct pushes to `{prod_branch}` are blocked."
    )


class TimeFormatter:
    TZ = timezone(timedelta(hours=Config.TIMEZONE_OFFSET_HOURS))

    @classmethod
    def _parse(cls, iso_str: str) -> Optional[datetime]:
        try:
            return datetime.fromisoformat(iso_str.replace("Z", "+00:00")).astimezone(cls.TZ)
        except Exception:
            return None

    @classmethod
    def to_vn_full_time(cls, iso_str: Optional[str]) -> str:
        if not iso_str or iso_str in ("Not merged", "Chưa merge", "N/A"):
            return iso_str or "Not merged"
        dt = cls._parse(iso_str)
        return dt.strftime(f"%Y-%m-%d - %H:%M:%S (GMT+{Config.TIMEZONE_OFFSET_HOURS})") if dt else iso_str

    @classmethod
    def to_event_time(cls, iso_str: Optional[str], with_date: bool = True) -> str:
        if not iso_str:
            return "N/A"
        dt = cls._parse(iso_str)
        return dt.strftime("%Y-%m-%d %H:%M" if with_date else "%H:%M") if dt else iso_str


class MarkdownFormatter:
    @staticmethod
    def blockquote(text: Optional[str]) -> str:
        if not text:
            return ""
        return "\n".join(f"> {line}" if line else ">" for line in text.strip().splitlines())

    @staticmethod
    def truncate(text: Optional[str], max_len: int) -> str:
        if not text:
            return ""
        return text if len(text) <= max_len else text[: max_len - 3] + "..."


class GitHubClient:
    def __init__(self, repo: Optional[str] = None):
        self.repo = repo

    def call_api(self, endpoint: str) -> List[Dict[str, Any]]:
        resolved = endpoint
        if self.repo:
            resolved = resolved.replace(":owner/:repo", self.repo)
            if not resolved.startswith("repos/"):
                resolved = f"repos/{self.repo}/{resolved.lstrip('/')}"

        result = subprocess.run(
            ["gh", "api", "--paginate", resolved],
            capture_output=True,
            text=True,
            encoding="utf-8",
        )
        out = result.stdout.strip()
        if result.returncode != 0 or not out:
            return []

        try:
            data = json.loads(out)
            return data if isinstance(data, list) else [data]
        except json.JSONDecodeError:
            items: List[Dict[str, Any]] = []
            decoder = json.JSONDecoder()
            idx = 0
            while idx < len(out):
                sub = out[idx:].lstrip()
                if not sub:
                    break
                idx += len(out[idx:]) - len(sub)
                try:
                    obj, end_idx = decoder.raw_decode(out[idx:])
                    items.extend(obj if isinstance(obj, list) else [obj])
                    idx += end_idx
                except json.JSONDecodeError:
                    break
            return items

    def get_repo_info(self) -> Dict[str, Any]:
        res = self.call_api(f"repos/{self.repo}" if self.repo else "repos/:owner/:repo")
        return res[0] if res else {}

    def get_pull_request(self, pr_num: int) -> Optional[Dict[str, Any]]:
        res = self.call_api(f"repos/:owner/:repo/pulls/{pr_num}")
        return res[0] if res else None

    def get_all_pull_requests(self) -> List[Dict[str, Any]]:
        return self.call_api("repos/:owner/:repo/pulls?state=all&per_page=100")

    def get_commits(self, pr_num: int) -> List[Dict[str, Any]]:
        return self.call_api(f"repos/:owner/:repo/pulls/{pr_num}/commits")

    def get_inline_comments(self, pr_num: int) -> List[Dict[str, Any]]:
        return self.call_api(f"repos/:owner/:repo/pulls/{pr_num}/comments")

    def get_issue_comments(self, pr_num: int) -> List[Dict[str, Any]]:
        return self.call_api(f"repos/:owner/:repo/issues/{pr_num}/comments")

    def get_reviews(self, pr_num: int) -> List[Dict[str, Any]]:
        return self.call_api(f"repos/:owner/:repo/pulls/{pr_num}/reviews")


class GitRepository:
    @staticmethod
    def run_cmd(args: List[str]) -> str:
        try:
            res = subprocess.run(["git", *args], capture_output=True, text=True, encoding="utf-8")
            return res.stdout.strip() if res.returncode == 0 else ""
        except Exception:
            return ""

    def get_current_remote_url(self) -> str:
        return self.run_cmd(["config", "--get", "remote.origin.url"])

    def is_local_repository_match(self, repo: Optional[str]) -> bool:
        if not repo:
            return True
        remote_url = self.get_current_remote_url()
        return bool(remote_url and repo in remote_url)

    def fetch_origin(self) -> None:
        self.run_cmd(["fetch", "origin", "--tags", "--quiet"])

    def _ref_exists(self, ref: str) -> bool:
        return bool(self.run_cmd(["rev-parse", "--verify", ref]))

    def _branch_exists(self, name: str) -> bool:
        return self._ref_exists(name) or self._ref_exists(f"origin/{name}")

    def resolve_latest_ref(self, branch: str) -> str:
        local_ok = self._ref_exists(branch)
        remote_ref = f"origin/{branch}"
        remote_ok = self._ref_exists(remote_ref)
        if local_ok and remote_ok:
            return remote_ref if self.check_is_ancestor(branch, remote_ref) else branch
        return remote_ref if remote_ok else branch

    def get_production_branch(self) -> str:
        ref = self.run_cmd(["symbolic-ref", "refs/remotes/origin/HEAD"])
        if ref:
            return ref.split("/")[-1]
        for b in Config.PROD_BRANCH_CANDIDATES:
            if self._branch_exists(b):
                return b
        return "main"

    def get_base_branch(self, prs: List[Dict[str, Any]], prod_branch: str) -> str:
        non_prod_bases = [
            p["base"]["ref"]
            for p in prs
            if isinstance(p.get("base"), dict) and p["base"].get("ref") and p["base"]["ref"] != prod_branch
        ]
        if non_prod_bases:
            return max(set(non_prod_bases), key=non_prod_bases.count)
        for p in prs:
            head_ref = (p.get("head") or {}).get("ref")
            base_ref = (p.get("base") or {}).get("ref")
            if base_ref == prod_branch and head_ref in Config.BASE_BRANCH_CANDIDATES:
                return head_ref
        for b in Config.BASE_BRANCH_CANDIDATES:
            if self._branch_exists(b):
                return b
        return prod_branch

    def get_commit_short(self, rev: str) -> str:
        return self.run_cmd(["rev-parse", "--short", rev])

    def get_commit_label(self, rev: str) -> str:
        tag = self.run_cmd(["describe", "--tags", "--exact-match", rev])
        if tag:
            return tag
        subj = self.run_cmd(["log", "-1", "--format=%s", rev])
        return MarkdownFormatter.truncate(subj, Config.MAX_COMMIT_LABEL_LEN) if subj else ""

    def check_is_ancestor(self, ancestor: str, rev: str) -> bool:
        try:
            return subprocess.run(
                ["git", "merge-base", "--is-ancestor", ancestor, rev],
                capture_output=True,
            ).returncode == 0
        except Exception:
            return False

    def get_merge_base(self, rev1: str, rev2: str) -> str:
        return self.run_cmd(["merge-base", rev1, rev2])

    def get_first_parent_overview(self, base_branch: str) -> str:
        return self.run_cmd([
            "log", "--graph", "--date=format:%Y-%m-%d %H:%M",
            "--pretty=format:%h %ad | %s%d", "--first-parent", base_branch,
        ])

    def get_full_graph(self, prod_ref: str, base_ref: str) -> str:
        targets = [prod_ref, base_ref] if prod_ref != base_ref else [prod_ref]
        cmd = ["log", "--graph", "--date=format:%Y-%m-%d %H:%M", "--pretty=format:%h %ad | %s%d"]
        return self.run_cmd(cmd + targets)


class ReportHeaderSection:
    @classmethod
    def format_scope(cls, prs: List[Dict[str, Any]], is_all: bool = False) -> str:
        if not prs:
            return "No Pull Requests selected"
        pr_nums = sorted(p["number"] for p in prs)
        if len(pr_nums) == 1:
            return f"All Pull Requests (#{pr_nums[0]})" if is_all else f"Pull Request #{pr_nums[0]}"
        is_consecutive = pr_nums[-1] - pr_nums[0] + 1 == len(pr_nums)
        range_str = f"#{pr_nums[0]}–#{pr_nums[-1]}" if is_consecutive else ", ".join(f"#{n}" for n in pr_nums)
        return f"All Pull Requests ({range_str})" if is_all else f"Pull Requests {range_str}"

    @classmethod
    def render(cls, repo_full_name: str, prs: List[Dict[str, Any]], is_all: bool = False) -> str:
        repo_clean = repo_full_name.strip()
        repo_short = repo_clean.split("/")[-1]
        scope_str = cls.format_scope(prs, is_all=is_all)
        objective_target = f"for all {scope_str[4:]}" if scope_str.startswith("All ") else f"for {scope_str}"

        return "\n".join([
            f"# Git Log & Conversation Pull Requests - {repo_short}\n",
            f"> **Repository:** [{repo_clean}](https://github.com/{repo_clean})  ",
            f"> **Target Scope:** {scope_str}  ",
            f"> **Objective:** Comprehensive compilation of **Git Log (Commits)** and full **Conversation (Discussions, Comments, Code Review feedback, Approvals)** {objective_target}.  ",
            "> Generated automatically by `scripts/export_pr_log.py` script available in the repository.  ",
            "> Script code and Markdown file created by [@shelterin2006](https://github.com/shelterin2006).\n",
            "---",
        ])


class QuickMenuSection:
    @classmethod
    def render(cls, prs: List[Dict[str, Any]]) -> str:
        pr_nav = " · ".join(f"[`PR #{p['number']}`](#pr-{p['number']})" for p in prs) or "*None*"
        return "\n".join([
            '<a id="menu"></a>',
            "### Quick Menu\n",
            "- **Sections:** [PR Logs](#pr-logs) · [Branching Model (BM)](#bm) · [PR Audit Table (PRAT)](#prat) · [Commit History (VCH)](#vch)",
            f"- **Jump to PR:** {pr_nav}\n",
            "---",
        ])


class PRTimelineSection:
    REVIEW_LABELS = {
        "APPROVED": ("Approved", "`APPROVED`"),
        "CHANGES_REQUESTED": ("Changes Requested", "`CHANGES_REQUESTED`"),
        "DISMISSED": ("Dismissed", "`DISMISSED`"),
    }

    def __init__(self, gh_client: GitHubClient, with_date: bool = True):
        self.gh_client = gh_client
        self.with_date = with_date

    def collect_events(self, pr: Dict[str, Any]) -> List[Dict[str, Any]]:
        pr_num = pr["number"]
        creator = (pr.get("user") or {}).get("login", "unknown")
        events: List[Dict[str, Any]] = []

        for c in self.gh_client.get_commits(pr_num):
            sha = c.get("sha", "")[:7]
            info = c.get("commit", {})
            author = info.get("author", {}).get("name") or (c.get("author") or {}).get("login") or "N/A"
            raw_time = info.get("author", {}).get("date") or info.get("committer", {}).get("date") or ""
            msg = (info.get("message") or "").strip().splitlines()[0] if info.get("message") else ""
            t_str = TimeFormatter.to_event_time(raw_time, with_date=self.with_date)
            events.append({"raw_time": raw_time, "text": f"[{t_str} - Commit] `{sha}` {msg} ({author})"})

        for ic in self.gh_client.get_inline_comments(pr_num):
            reviewer = (ic.get("user") or {}).get("login", "unknown")
            file_path = ic.get("path", "")
            line = ic.get("line") or ic.get("original_line")
            body = (ic.get("body") or "").replace("\r\n", "\n").strip()
            raw_time = ic.get("created_at", "")
            t_str = TimeFormatter.to_event_time(raw_time, with_date=self.with_date)

            if ic.get("in_reply_to_id"):
                header = f"[{t_str} - Reply] @{reviewer}:"
            elif file_path and line:
                header = f"[{t_str} - Review] @{reviewer} on file {file_path} (line {line}):"
            else:
                header = f"[{t_str} - Review] @{reviewer}:"

            quoted = MarkdownFormatter.blockquote(body)
            events.append({"raw_time": raw_time, "text": f"{header}\n{quoted}" if quoted else header})

        for c in self.gh_client.get_issue_comments(pr_num):
            commenter = (c.get("user") or {}).get("login", "unknown")
            body = (c.get("body") or "").replace("\r\n", "\n").strip()
            raw_time = c.get("created_at", "")
            t_str = TimeFormatter.to_event_time(raw_time, with_date=self.with_date)
            action = "Reply" if commenter == creator else "Review"
            header = f"[{t_str} - {action}] @{commenter}:"
            quoted = MarkdownFormatter.blockquote(body)
            events.append({"raw_time": raw_time, "text": f"{header}\n{quoted}" if quoted else header})

        reviews = self.gh_client.get_reviews(pr_num)
        pr["reviews"] = reviews
        for r in reviews:
            reviewer = (r.get("user") or {}).get("login", "unknown")
            raw_time = r.get("submitted_at") or r.get("created_at", "")
            state = r.get("state", "COMMENTED")
            body = (r.get("body") or "").replace("\r\n", "\n").strip()
            if state == "COMMENTED" and not body:
                continue

            t_str = TimeFormatter.to_event_time(raw_time, with_date=self.with_date)
            quoted = MarkdownFormatter.blockquote(body)
            if state in self.REVIEW_LABELS:
                label, badge = self.REVIEW_LABELS[state]
                header = f"[{t_str} - {label}] @{reviewer}: {badge}"
                skip_body = state == "APPROVED" and body == "Approved without additional comments"
                block = header if (not quoted or skip_body) else f"{header}\n{quoted}"
            else:
                header = f"[{t_str} - Review] @{reviewer}:"
                block = f"{header}\n{quoted}" if quoted else header

            events.append({"raw_time": raw_time, "text": block})

        events.sort(key=lambda x: x["raw_time"] or "")
        return events

    def render(self, pr: Dict[str, Any]) -> str:
        pr_num = pr["number"]
        creator = (pr.get("user") or {}).get("login", "unknown")
        created_at = TimeFormatter.to_vn_full_time(pr.get("created_at"))
        merged_at = TimeFormatter.to_vn_full_time(pr.get("merged_at")) if pr.get("merged_at") else "Not merged"
        base_ref = (pr.get("base") or {}).get("ref") or "staging"
        state = pr.get("state", "UNKNOWN").lower()

        if pr.get("merged_at"):
            status_label = f"Closed (Merged into {base_ref})"
        elif state == "closed":
            status_label = "Closed (Unmerged)"
        else:
            status_label = "Open"

        label_names = [
            lb["name"] for lb in (pr.get("labels") or [])
            if isinstance(lb, dict) and lb.get("name")
        ]
        labels_str = ", ".join(f"`{n}`" for n in label_names) if label_names else "*None*"

        lines = [
            f'<a id="pr-{pr_num}"></a>\n',
            f"### PR #{pr_num}: {pr['title']}\n",
            f"- **Author:** @{creator}",
            f"- **Created:** {created_at} | **Merged:** {merged_at}",
            f"- **Status:** `{status_label}`",
            f"- **Labels / Tags:** {labels_str}\n",
            "#### Code Review Timeline:\n",
        ]

        events = self.collect_events(pr)
        if not events:
            lines.append("*No review, discussion, or commit records found for this pull request.*\n")
        else:
            lines.extend(ev["text"] + "\n" for ev in events)

        lines.extend(["[↑ Back to Menu](#menu)\n", "---\n"])
        return "\n".join(lines)


class BranchingDiagramSection:
    @classmethod
    def render_overview_text(cls, base_branch: str, prod_branch: str) -> str:
        if base_branch != prod_branch:
            return "\n".join([
                Config.POLICY_TASK_DEV_2TIER.format(base_branch=base_branch),
                Config.POLICY_PROD_REL_2TIER.format(base_branch=base_branch, prod_branch=prod_branch),
            ])
        return "\n".join([
            Config.POLICY_TASK_DEV_1TIER.format(prod_branch=prod_branch),
            Config.POLICY_PROD_REL_1TIER.format(prod_branch=prod_branch),
        ])

    @classmethod
    def render_ascii_graph(
        cls,
        prs: List[Dict[str, Any]],
        prod_branch: str,
        base_branch: str,
        is_merged: bool,
        mb_sha: str,
        prod_head_sha: str,
        prod_head_label: str = "",
        mb_label: str = "",
    ) -> str:
        p1, p2, p3 = Config.DIAGRAM_P1, Config.DIAGRAM_P2, Config.DIAGRAM_P3

        if base_branch != prod_branch:
            pipes = " " * p1 + "│" + " " * (p2 - p1 - 1) + "│" + " " * (p3 - p2 - 1) + "│"
            col1 = f"{MarkdownFormatter.truncate(prod_branch, Config.MAX_BRANCH_NAME_LEN)} (Production)"
            col2 = f"{MarkdownFormatter.truncate(base_branch, Config.MAX_BRANCH_NAME_LEN)} (Integration)"
            root_label = f" [{MarkdownFormatter.truncate(mb_label or prod_head_label, 15)}]" if (mb_label or prod_head_label) else ""

            lines = [
                f"{col1:<32}{col2:<32}feature/* (Task Branches)",
                pipes,
                (" " * p1 + f"* {mb_sha}{root_label}").ljust(p2) + "│" + " " * (p3 - p2 - 1) + "│",
                pipes,
                (" " * p1 + "├" + "─" * (p2 - p1 - 2) + f">│ (Branch {base_branch})").ljust(p3) + "│",
            ]

            rendered_promotion = False
            for pr in prs:
                num = pr["number"]
                head_ref = (pr.get("head") or {}).get("ref") or f"task/pr-{num}"
                pr_base = (pr.get("base") or {}).get("ref") or base_branch
                m_sha = (pr.get("merge_commit_sha") or "")[:7]
                if pr.get("merged_at"):
                    merge_label = f"Merge PR #{num} ({m_sha})" if m_sha else f"Merge PR #{num}"
                elif pr.get("state") == "open":
                    merge_label = f"PR #{num} (Open / In Review)"
                else:
                    merge_label = f"PR #{num} (Closed)"

                if head_ref == base_branch and pr_base == prod_branch:
                    lines.append(pipes)
                    if pr.get("merged_at"):
                        rendered_promotion = True
                        lines.append(" " * p1 + "* <" + "─" * (p2 - p1 - 3) + "┘" + " " * (p3 - p2 - 1) + "│")
                        lines.append((" " * p1 + f"│ {merge_label}").ljust(p2) + "│" + " " * (p3 - p2 - 1) + "│")
                        promote_note = f"(Promote {MarkdownFormatter.truncate(base_branch, 10)} -> {MarkdownFormatter.truncate(prod_branch, 10)})"
                        lines.append((" " * p1 + f"│ {promote_note}").ljust(p2) + "│" + " " * (p3 - p2 - 1) + "│")
                    else:
                        lines.append(" " * p1 + "│ <" + "·" * (p2 - p1 - 3) + "┘" + " " * (p3 - p2 - 1) + "│")
                        lines.append((" " * p1 + f"│ {merge_label}").ljust(p2) + "│" + " " * (p3 - p2 - 1) + "│")
                    continue

                if pr_base == prod_branch:
                    lines.extend([
                        pipes,
                        " " * p1 + "│ ──┐" + " " * (p2 - p1 - 5) + "│" + " " * (p3 - p2 - 1) + "│",
                        " " * p1 + "│   └" + "─" * (p3 - p1 - 7) + f"> * {head_ref}",
                        " " * p1 + "* <" + "─" * (p3 - p1 - 3) + "┘",
                        (" " * p1 + f"│ {merge_label}").ljust(p2) + "│" + " " * (p3 - p2 - 1) + "│",
                    ])
                    continue

                prefix = " " * p1 + "│" + " " * (p2 - p1 - 1)
                lines.extend([
                    pipes,
                    prefix + "│ ──┐" + " " * (p3 - p2 - 5) + "│",
                    prefix + "│   └" + "─" * (p3 - p2 - 7) + f"> * {head_ref}",
                    prefix + "* <" + "─" * (p3 - p2 - 3) + "┘",
                    prefix + f"│ {merge_label}",
                ])

            lines.append(pipes)
            if is_merged and not rendered_promotion:
                label_str = MarkdownFormatter.truncate(prod_head_label or "Release", 15)
                lines.extend([
                    " " * p1 + "│ <" + "─" * (p2 - p1 - 3) + f"┘ (Promote to {MarkdownFormatter.truncate(prod_branch, 12)})",
                    (" " * p1 + f"* {prod_head_sha} [{label_str}]").ljust(p2) + "│" + " " * (p3 - p2 - 1) + "│",
                    pipes,
                ])
            lines.append(" " * p1 + "v" + " " * (p2 - p1 - 1) + "v" + " " * (p3 - p2 - 1) + "v")
            return "\n".join(lines)

        col_w = Config.DIAGRAM_COL_W
        col1 = f"{MarkdownFormatter.truncate(prod_branch, Config.MAX_BRANCH_NAME_LEN)} (Production)"
        pipes = " " * p1 + "│" + " " * (col_w - p1 - 1) + "│"
        lines = [
            f"{col1:<48}feature/* (Task Branches)",
            pipes,
            (" " * p1 + f"* {prod_head_sha}").ljust(col_w) + "│",
        ]

        for pr in prs:
            num = pr["number"]
            head_ref = (pr.get("head") or {}).get("ref") or f"task/pr-{num}"
            m_sha = (pr.get("merge_commit_sha") or "")[:7]
            merge_label = f"Merge PR #{num} ({m_sha})" if pr.get("merged_at") and m_sha else f"PR #{num}"
            lines.extend([
                pipes,
                " " * p1 + "│ ──┐" + " " * (col_w - p1 - 5) + "│",
                " " * p1 + "│   └" + "─" * (col_w - p1 - 7) + f"> * {head_ref}",
                " " * p1 + "* <" + "─" * (col_w - p1 - 4) + "┘",
                " " * p1 + f"│ {merge_label}",
            ])

        lines.extend([
            pipes,
            (" " * p1 + f"* ({prod_branch} HEAD)").ljust(col_w) + "│",
            " " * p1 + "v" + " " * (col_w - p1 - 1) + "v",
            f"({prod_branch}: {prod_head_sha})".ljust(col_w) + "(Merged & Closed)",
        ])
        return "\n".join(lines)


class PRAuditTableSection:
    @staticmethod
    def render(prs: List[Dict[str, Any]]) -> str:
        lines = [
            "| PR ID | Source Branch (`Head`) | Target Branch (`Base`) | Key Deliverables / Summary | Reviewer / Status |",
            "| :---: | :--- | :---: | :--- | :--- |",
        ]
        for pr in prs:
            num = pr["number"]
            head = (pr.get("head") or {}).get("ref") or f"task/pr-{num}"
            base = (pr.get("base") or {}).get("ref") or "staging"
            summary = pr.get("title", f"PR #{num}").strip().replace("|", "\\|")
            approvers = [
                r["user"]["login"]
                for r in (pr.get("reviews") or [])
                if r.get("state") == "APPROVED" and (r.get("user") or {}).get("login")
            ]
            if approvers:
                reviewer_status = f"@{approvers[-1]} (**Approved**)"
            elif pr.get("merged_at"):
                reviewer_status = "Approved"
            else:
                reviewer_status = pr.get("state", "Open").capitalize()
            lines.append(f"| **#{num}** | `{head}` | `{base}` | {summary} | {reviewer_status} |")
        return "\n".join(lines)


class CommitHistorySection:
    @staticmethod
    def render(full_graph: str) -> str:
        return f"```text\n{full_graph.strip()}\n```" if full_graph.strip() else ""


class ProjectAuditReportEngine:
    def __init__(self, repo: Optional[str] = None, with_date: bool = True):
        self.repo = repo
        self.with_date = with_date
        self.gh_client = GitHubClient(repo=repo)
        self.git_repo = GitRepository()

    def get_resolved_repo_name(self) -> str:
        if self.repo:
            return self.repo.strip()
        match = re.search(r"github\.com[:/]([^/]+/[^/.]+?)(?:\.git)?$", self.git_repo.get_current_remote_url())
        if match:
            return match.group(1)
        try:
            full_name = self.gh_client.get_repo_info().get("full_name")
            if full_name:
                return full_name
        except Exception:
            pass
        return Config.DEFAULT_FALLBACK_REPO

    def _resolve_prs_to_process(
        self,
        selected_prs: Any,
        prefetched_prs: Optional[List[Dict[str, Any]]] = None,
    ) -> List[Dict[str, Any]]:
        if prefetched_prs is None:
            repo_msg = f" for {self.repo}" if self.repo else ""
            print(f"Fetching Pull Requests list{repo_msg}...")
            all_prs = self.gh_client.get_all_pull_requests()
        else:
            all_prs = prefetched_prs

        all_sorted = sorted(all_prs, key=lambda p: p["number"])

        if selected_prs is None or selected_prs == -1:
            return all_sorted
        if selected_prs in ("latest", ["latest"]):
            return all_sorted[-1:] if all_sorted else []
        if isinstance(selected_prs, str) and selected_prs.startswith(("last", "recent")):
            m = re.match(r"^(?:last|recent)\s*(\d+)$", selected_prs.lower())
            return all_sorted[-(int(m.group(1)) if m else 1):]

        pr_map = {p["number"]: p for p in all_sorted}
        result: List[Dict[str, Any]] = []
        for num in selected_prs:
            if not isinstance(num, int):
                continue
            pr = pr_map.get(num) or self.gh_client.get_pull_request(num)
            if pr:
                result.append(pr)
            else:
                print(f"Warning: PR #{num} not found.")
        return result

    def _resolve_branch_metadata(self, prs: List[Dict[str, Any]]) -> Tuple[str, str, bool, str, str, str, str, str, str]:
        if self.git_repo.is_local_repository_match(self.repo):
            self.git_repo.fetch_origin()
            prod_branch = self.git_repo.get_production_branch()
            base_branch = self.git_repo.get_base_branch(prs, prod_branch)
            prod_ref = self.git_repo.resolve_latest_ref(prod_branch)
            base_ref = self.git_repo.resolve_latest_ref(base_branch)
            prod_head_sha = self.git_repo.get_commit_short(prod_ref) or "HEAD"
            prod_head_label = self.git_repo.get_commit_label(prod_ref)
            is_merged = self.git_repo.check_is_ancestor(base_ref, prod_ref)
            if is_merged and self.git_repo.get_commit_short(f"{prod_ref}^2"):
                mb = self.git_repo.get_merge_base(f"{prod_ref}^1", base_ref)
            else:
                mb = self.git_repo.get_merge_base(prod_ref, base_ref)
            mb_sha = self.git_repo.get_commit_short(mb) if mb else prod_head_sha
            mb_label = self.git_repo.get_commit_label(mb) if mb else prod_head_label
            merge_overview = self.git_repo.get_first_parent_overview(base_ref)
            full_graph = self.git_repo.get_full_graph(prod_ref, base_ref)
        else:
            prod_branch = self.gh_client.get_repo_info().get("default_branch", "main")
            non_prod_bases = [
                p["base"]["ref"] for p in prs
                if isinstance(p.get("base"), dict) and p["base"].get("ref") and p["base"]["ref"] != prod_branch
            ]
            base_branch = max(set(non_prod_bases), key=non_prod_bases.count) if non_prod_bases else prod_branch
            prod_head_label = ""
            mb_label = ""
            merge_overview = ""
            is_merged = base_branch == prod_branch or any(
                (p.get("head") or {}).get("ref") == base_branch
                and (p.get("base") or {}).get("ref") == prod_branch
                and p.get("merged_at")
                for p in prs
            )
            mb_sha = prs[0].get("base", {}).get("sha", "")[:7] if prs else "main"
            prod_head_sha = prs[-1].get("base", {}).get("sha", "")[:7] if prs else "HEAD"
            full_graph = "\n".join(
                f"*   {(p.get('merge_commit_sha') or '')[:7]} "
                f"{TimeFormatter.to_event_time(p.get('merged_at') or p.get('created_at'), with_date=self.with_date)} "
                f"| Merge pull request #{p['number']} from {(p.get('head') or {}).get('ref', 'feature')}"
                for p in prs
            )

        return prod_branch, base_branch, is_merged, mb_sha, mb_label, prod_head_sha, prod_head_label, full_graph, merge_overview

    def generate(
        self,
        selected_prs: Any,
        output_filename: str = Config.DEFAULT_OUTPUT_FILENAME,
        prefetched_prs: Optional[List[Dict[str, Any]]] = None,
    ) -> None:
        prs = self._resolve_prs_to_process(selected_prs, prefetched_prs=prefetched_prs)
        if not prs:
            print("No matching Pull Requests to export.")
            return

        is_all_prs = selected_prs in (None, -1)
        resolved_repo = self.get_resolved_repo_name()
        prod_branch, base_branch, is_merged, mb_sha, mb_label, prod_head_sha, prod_head_label, full_graph, merge_overview = (
            self._resolve_branch_metadata(prs)
        )
        timeline = PRTimelineSection(self.gh_client, with_date=self.with_date)

        with open(output_filename, "w", encoding="utf-8") as f:
            f.write(ReportHeaderSection.render(resolved_repo, prs, is_all=is_all_prs) + "\n\n")
            f.write(QuickMenuSection.render(prs) + "\n\n")

            f.write('<a id="pr-logs"></a>\n## Pull Request Logs & Review Timelines (PR Logs)\n\n')
            for pr in prs:
                print(f"Exporting PR #{pr['number']}: {pr.get('title', '')}...")
                f.write(timeline.render(pr) + "\n")

            f.write('<a id="bm"></a>\n## Branching Model (BM)\n\n')
            f.write(BranchingDiagramSection.render_overview_text(base_branch, prod_branch) + "\n\n")
            f.write("```text\n")
            f.write(BranchingDiagramSection.render_ascii_graph(
                prs, prod_branch, base_branch, is_merged, mb_sha, prod_head_sha, prod_head_label, mb_label
            ))
            f.write("\n```\n\n[↑ Back to Menu](#menu)\n\n---\n\n")

            f.write('<a id="prat"></a>\n## Pull Request Audit Table (PRAT)\n\n')
            f.write(PRAuditTableSection.render(prs) + "\n\n[↑ Back to Menu](#menu)\n\n---\n\n")

            f.write('<a id="vch"></a>\n## Verified Commit History (VCH)\n\n')
            commit_tree = CommitHistorySection.render(full_graph)
            if commit_tree:
                f.write(commit_tree + "\n\n[↑ Back to Menu](#menu)\n\n")

        print(f"Export completed: {output_filename}")
        if merge_overview:
            print(f"\n--- {base_branch.capitalize()} Merge Overview ---")
            print(merge_overview)
            print("------------------------------\n")


class CLIApp:
    @classmethod
    def parse_pr_numbers(cls, raw_input: str, available_prs: Optional[List[int]] = None) -> Any:
        raw_input = raw_input.strip()
        lower = raw_input.lower()
        if not raw_input or lower in ("-1", "all", "*", "a"):
            return -1
        if lower in ("latest", "last"):
            return [max(available_prs)] if available_prs else "latest"

        last_match = re.match(r"^(?:last|recent)\s*(\d+)$", lower)
        if last_match:
            count = int(last_match.group(1))
            return sorted(available_prs)[-count:] if available_prs else f"last {count}"

        range_match = re.match(r"^#?(\d+)\s*(?:-|–|\.\.|to)\s*#?(\d+)$", lower)
        if range_match:
            start, end = sorted((int(range_match.group(1)), int(range_match.group(2))))
            return list(range(start, end + 1))

        numbers: List[int] = []
        for token in re.split(r"[\s,]+", raw_input):
            token = token.strip().lstrip("#")
            sub = re.match(r"^(\d+)(?:-|–|\.\.)(\d+)$", token)
            if sub:
                s, e = sorted((int(sub.group(1)), int(sub.group(2))))
                numbers.extend(range(s, e + 1))
            elif token.isdigit():
                numbers.append(int(token))

        return sorted(set(numbers)) if numbers else -1

    @classmethod
    def main(cls) -> None:
        args = sys.argv[1:]
        if "-h" in args or "--help" in args:
            print((__doc__ or "").strip())
            return

        with_date = True
        repo: Optional[str] = None
        output_filename = Config.DEFAULT_OUTPUT_FILENAME
        remaining: List[str] = []

        i = 0
        while i < len(args):
            arg = args[i]
            if arg == "--time-only":
                with_date = False
            elif arg in ("--with-date", "--date"):
                with_date = True
            elif arg == "--repo" and i + 1 < len(args):
                i += 1
                repo = args[i]
                if output_filename == Config.DEFAULT_OUTPUT_FILENAME:
                    output_filename = f"PROJECT_AUDIT_LOG_{repo.replace('/', '_')}.md"
            elif arg == "-o" and i + 1 < len(args):
                i += 1
                output_filename = args[i]
            else:
                remaining.append(arg)
            i += 1

        engine = ProjectAuditReportEngine(repo=repo, with_date=with_date)
        resolved_repo = engine.get_resolved_repo_name()
        prefetched_prs: Optional[List[Dict[str, Any]]] = None
        avail_nums: Optional[List[int]] = None

        if not remaining:
            print("\n" + "=" * 65)
            print(f"  🔍 Scanning Pull Requests in [{resolved_repo}]...")
            print("=" * 65)
            prefetched_prs = engine.gh_client.get_all_pull_requests()
            if prefetched_prs:
                print("Available Pull Requests:")
                for p in sorted(prefetched_prs, key=lambda x: x["number"]):
                    title = MarkdownFormatter.truncate(p.get("title", ""), Config.MAX_CLI_TITLE_LEN)
                    state_label = "MERGED" if p.get("merged_at") else p.get("state", "OPEN").upper()
                    print(f"  • #{p['number']:<3} | [{state_label:<6}] {title}")
                print("-" * 65)
                avail_nums = [p["number"] for p in prefetched_prs]
            else:
                print("No Pull Requests detected or network unavailable.\n")

            try:
                raw_input = input("Select PRs [Press ENTER for ALL, or '1-3', 'latest', '1, 3']: ")
            except (KeyboardInterrupt, EOFError):
                print("\nExport cancelled.")
                return
        else:
            raw_input = " ".join(remaining)

        selection = cls.parse_pr_numbers(raw_input, available_prs=avail_nums)
        engine.generate(selected_prs=selection, output_filename=output_filename, prefetched_prs=prefetched_prs)


if __name__ == "__main__":
    CLIApp.main()
