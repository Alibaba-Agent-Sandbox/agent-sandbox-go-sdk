"""Read-only checks for the maintained Go SDK documentation.

Standard library only. Does not import the SDK, regenerate files or contact a
backend. Like the Python SDK's scripts/check_docs.py, it validates local links
and anchors and the argument tables in the resource guides.
"""

from __future__ import annotations

import os
from pathlib import Path
import re
import sys
from urllib.parse import unquote, urlsplit


ROOT = Path(__file__).resolve().parents[1]
AREAS = ("docs", "examples", "contracts", ".agents")
SKIP_DIRS = {"__pycache__", ".git", ".venv", "node_modules", "assets"}
PUBLIC_ENTRIES = {Path("README.md"), Path("README.en.md"), Path("CONTRIBUTING.md"), Path("examples/README.md")}
GITHUB_SOURCE_PATH = re.compile(
    r"/(?i:Alibaba-Agent-Sandbox/agent-sandbox-go-sdk)/(?:blob|tree)/([^/]+)(?:/(.*))?"
)


def walk_files(directory: Path, suffix: str):
    if not directory.exists():
        return
    for parent, children, filenames in os.walk(directory):
        children[:] = sorted(name for name in children if name not in SKIP_DIRS)
        for name in sorted(filenames):
            if name.endswith(suffix):
                yield Path(parent) / name


def markdown_files():
    paths = list(ROOT.glob("*.md"))
    for area in AREAS:
        paths.extend(walk_files(ROOT / area, ".md"))
    return sorted(set(paths))


def without_fences(content: str):
    inside = None
    for line in content.splitlines():
        fence = re.match(r"^\s*(`{3,}|~{3,})", line)
        if fence:
            marker = fence.group(1)[0]
            if inside is None:
                inside = marker
            elif marker == inside:
                inside = None
            continue
        if inside is None:
            yield line


def anchors(path: Path):
    seen = {}
    result = set()
    for line in without_fences(path.read_text(encoding="utf-8")):
        heading = re.match(r"^#{1,6}\s+(.+?)(?:\s+#+)?$", line)
        if heading:
            text = re.sub(r"<[^>]*>", "", heading.group(1)).strip().lower()
            slug = re.sub(r"[^\w\s-]", "", text).replace(" ", "-")
            count = seen.get(slug, 0)
            seen[slug] = count + 1
            result.add(slug if count == 0 else f"{slug}-{count}")
        result.update(re.findall(r'\bid=["\']([^"\']+)["\']', line))
    return result


def main():
    failures = []
    files = markdown_files()
    link_count = 0
    heading_cache = {}
    for path in files:
        origin = path.relative_to(ROOT)
        public_page = origin in PUBLIC_ENTRIES or origin.parts[0] == "docs"
        content = "\n".join(without_fences(path.read_text(encoding="utf-8")))
        if origin.parent == Path("docs"):
            for table in re.findall(r"^\| 入参 \|[^\n]*(?:\n\|[^\n]*)*", content, re.MULTILINE):
                rows = table.splitlines()
                if rows[0] != "| 入参 | Go 类型 | 填写条件 | 含义和取值 |":
                    failures.append(f"{origin}: expected a required/optional column in {rows[0]}")
                for row in rows[2:]:
                    cells = [cell.strip() for cell in row.strip("|").split("|")]
                    if len(cells) != 4 or cells[2] not in {
                        "必填", "非必填", "普通模板非必填，Layer 模板必填", "仅适用于 Layer 模板，非必填",
                        "仅适用于 普通模板，非必填", "仅适用于 普通模板，必填",
                    }:
                        failures.append(f"{origin}: invalid argument row: {row}")
        for raw in re.findall(r"\[[^\]\n]*\]\(([^)\n]+)\)", content):
            destination = raw.strip()
            if destination.startswith("<"):
                destination = destination[1:].split(">", 1)[0]
            else:
                destination = destination.split(' "', 1)[0]
            parts = urlsplit(destination)
            fragment = unquote(parts.fragment)
            if parts.scheme or parts.netloc:
                if not public_page or parts.hostname != "github.com":
                    continue
                source = GITHUB_SOURCE_PATH.fullmatch(unquote(parts.path))
                if not source:
                    continue
                ref, repo_path = source.groups()
                if ref != "0.0.1":
                    continue
                target = (ROOT / (repo_path or "")).resolve()
                if fragment and target.is_dir():
                    target = (target / "README.md").resolve()
                    if fragment == "readme":
                        fragment = ""
            else:
                target = (path.parent / unquote(parts.path)).resolve() if parts.path else path
            link_count += 1
            if not target.is_relative_to(ROOT):
                failures.append(f"{origin}: local link escapes project: {destination}")
            elif not target.exists():
                failures.append(f"{origin}: missing link target: {destination}")
            elif fragment and target.suffix == ".md":
                if target not in heading_cache:
                    heading_cache[target] = anchors(target)
                if fragment not in heading_cache[target]:
                    failures.append(f"{origin}: missing anchor: {destination}")
    print(f"Markdown: {len(files)} files, {link_count} local links/anchors")
    for failure in failures:
        print(f"FAIL: {failure}", file=sys.stderr)
    print("PASS: documentation checks" if not failures else f"FAIL: {len(failures)} checks")
    return 1 if failures else 0


if __name__ == "__main__":
    raise SystemExit(main())
