#!/usr/bin/env python3
"""Scan the repo for markdown files, read frontmatter, and generate INDEX.md.

Usage: python scripts/index.py
Standard library only.
"""

import os
import re
import sys
from collections import Counter
from datetime import date
from pathlib import Path

ROOT = Path(__file__).resolve().parent.parent

SKIP_DIRS = {".git", "node_modules", "__pycache__", ".venv", "venv", "templates", "prompts"}
SKIP_FILES = {"INDEX.md", "README.md", "WORKFLOW.md"}

STATUS_LABELS = {
    "draft": "Draft",
    "verified": "Verified",
    "needs-review": "Needs Review",
}


def parse_frontmatter(text: str) -> dict:
    """Extract YAML frontmatter keys without external dependencies.

    Only reads top-level scalar/list keys of the form `key: value`.
    Sufficient for the templates in this repo.
    """
    if not text.startswith("---"):
        return {}
    end = text.find("\n---", 3)
    if end == -1:
        return {}
    fm_block = text[3:end]
    result: dict = {}
    for line in fm_block.splitlines():
        line = line.strip()
        if not line or line.startswith("#"):
            continue
        m = re.match(r"^([A-Za-z0-9_-]+)\s*:\s*(.*)$", line)
        if not m:
            continue
        key, value = m.group(1), m.group(2).strip()
        if value == "":
            result[key] = ""
        elif value.startswith("[") and value.endswith("]"):
            items = [v.strip().strip("'\"") for v in value[1:-1].split(",")]
            result[key] = [i for i in items if i]
        else:
            result[key] = value.strip("'\"")
    return result


def collect_entries(root: Path) -> list[tuple[Path, dict]]:
    entries: list[tuple[Path, dict]] = []
    for path in sorted(root.rglob("*.md")):
        rel = path.relative_to(root)
        parts = rel.parts
        if parts and parts[0] in SKIP_DIRS:
            continue
        if parts[-1] in SKIP_FILES:
            continue
        if len(parts) == 1:
            continue
        text = path.read_text(encoding="utf-8")
        fm = parse_frontmatter(text)
        entries.append((rel, fm))
    return entries


def group_by_folder(entries: list[tuple[Path, dict]]) -> dict[str, list[dict]]:
    groups: dict[str, list[dict]] = {}
    for rel, fm in entries:
        folder = "/".join(rel.parts[:-1])
        groups.setdefault(folder, []).append(fm)
    return groups


def render_index(groups: dict[str, list[dict]], total_status_counts: Counter) -> str:
    lines: list[str] = []
    lines.append("# INDEX")
    lines.append("")
    lines.append(f"_Generated: {date.today().isoformat()} by `scripts/index.py` — do not edit by hand._")
    lines.append("")

    total = sum(total_status_counts.values())
    lines.append("## Entries by status")
    lines.append("")
    lines.append("| Status | Count |")
    lines.append("|--------|-------|")
    for label in STATUS_LABELS.values():
        key = [k for k, v in STATUS_LABELS.items() if v == label][0]
        lines.append(f"| {label} | {total_status_counts.get(key, 0)} |")
    lines.append(f"| **Total** | **{total}** |")
    lines.append("")

    for folder in sorted(groups):
        entries = groups[folder]
        lines.append(f"## `{folder}/`")
        lines.append("")
        lines.append("| Title | Type | Status | Confidence | Tags |")
        lines.append("|-------|------|--------|------------|------|")
        for fm in entries:
            title = fm.get("title", "(untitled)")
            ftype = fm.get("type", "?")
            status = fm.get("status", "draft")
            confidence = fm.get("confidence", "?")
            tags_raw = fm.get("tags", [])
            if isinstance(tags_raw, list):
                tags = ", ".join(tags_raw) if tags_raw else ""
            else:
                tags = str(tags_raw) if tags_raw else ""
            lines.append(f"| {title} | {ftype} | {status} | {confidence} | {tags} |")
        lines.append("")

    return "\n".join(lines) + "\n"


def main() -> int:
    entries = collect_entries(ROOT)
    groups = group_by_folder(entries)
    total_status_counts: Counter = Counter()
    for _, fm in entries:
        total_status_counts[fm.get("status", "draft")] += 1
    index_md = render_index(groups, total_status_counts)
    out = ROOT / "INDEX.md"
    out.write_text(index_md, encoding="utf-8")
    print(f"Wrote {out} ({sum(len(v) for v in groups.values())} entries)")
    return 0


if __name__ == "__main__":
    sys.exit(main())