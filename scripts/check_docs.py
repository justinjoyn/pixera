"""Check Pixera's documentation using only the Python standard library."""
import argparse
import os
from pathlib import Path
import re
import subprocess
from urllib.parse import unquote

ROOT = Path(__file__).resolve().parents[1]
os.chdir(ROOT)
REQUIRED = """README.md AGENTS.md CONTRIBUTING.md SECURITY.md CHANGELOG.md LICENSE
docs/README.md docs/VISION.md docs/ROADMAP.md docs/ARCHITECTURE.md
docs/features/sync.md docs/features/metadata.md docs/features/deduplication.md
docs/features/reconciliation.md docs/decisions/README.md
docs/research/google-photos-integration.md docs/guides/installation.md
docs/guides/configuration.md docs/guides/development.md""".split()
errors = []


def lines(path):
    fence = None
    for number, line in enumerate(path.read_text(encoding="utf8").splitlines(), 1):
        marker = re.match(r"^ {0,3}(`{3,}|~{3,})", line)
        if marker:
            if not fence:
                fence = marker[1]
            elif marker[1].startswith(fence):
                fence = None
        elif not fence:
            yield number, line


def anchors(path):
    result = set()
    for _, line in lines(path):
        if re.match(r"^#{1,6}\s+", line):
            slug = re.sub(r"[^\w -]", "", line.lstrip("# ").strip().lower())
            result.add(slug.replace(" ", "-"))
    return result


def check_structure():
    for name in REQUIRED:
        if not Path(name).is_file() or not Path(name).read_text().strip():
            errors.append(f"Missing or empty document {name}")
    pending = [Path("README.md")]
    seen = set()
    while pending:
        path = pending.pop()
        if path in seen or not path.is_file():
            continue
        seen.add(path)
        for number, line in lines(path):
            for link in re.findall(r"\[[^\]]*\]\(([^)]*)\)", line):
                if re.match(r"^[a-zA-Z][\w+.-]*:", link):
                    continue
                name, _, fragment = link.partition("#")
                target = (path.parent / unquote(name)).resolve() if name else path.resolve()
                if not target.is_relative_to(ROOT) or not target.is_file():
                    errors.append(f"{path}:{number} broken local link {link}")
                    continue
                target = target.relative_to(ROOT)
                if target.suffix == ".md":
                    pending.append(target)
                    if fragment and unquote(fragment) not in anchors(target):
                        errors.append(f"{path}:{number} unknown heading {link}")
    pages = set(Path("docs").rglob("*.md")) | set(Path(".").glob("*.md"))
    for path in sorted(pages - seen):
        errors.append(f"Unreachable from README.md: {path}")
    index = Path("docs/decisions/README.md")
    registered = index.read_text() if index.is_file() else ""
    ids = set()
    for path in sorted(index.parent.glob("*.md")):
        if path == index:
            continue
        body = path.read_text()
        key = path.name[:4]
        if not re.fullmatch(r"\d{4}-[a-z0-9]+(?:-[a-z0-9]+)*\.md", path.name) or key in ids:
            errors.append(f"Invalid or duplicate ADR number: {path}")
        ids.add(key)
        if f"]({path.name})" not in registered:
            errors.append(f"Unindexed ADR: {path}")
        if not re.search(r"^Status: (Proposed|Accepted|Rejected|Superseded)$", body, re.M):
            errors.append(f"Invalid ADR status: {path}")
        if not re.search(r"^Date: \d{4}-\d{2}-\d{2}$", body, re.M):
            errors.append(f"Missing ADR date: {path}")
        for section in ("Context", "Decision", "Alternatives considered", "Consequences"):
            if f"## {section}" not in body.splitlines():
                errors.append(f"{path} missing section {section}")


def git(*args):
    return subprocess.check_output(["git", *args], text=True)


def check_impact(base):
    if not re.fullmatch(r"[a-f0-9]{40,64}", base):
        raise SystemExit("Supply a full base commit SHA")
    changed = git("diff", "--no-renames", "--name-only", "-z", base, "HEAD").split("\0")
    app = any(
        (p.endswith((".go", ".sql")) and not p.endswith("_test.go"))
        or p.startswith(("config/", "deploy/", "migrations/"))
        or Path(p).name.startswith(("Dockerfile", "compose.", "docker-compose.", "config.example"))
        for p in changed
    )
    updated = any(
        (p in ("README.md", "CHANGELOG.md") or (p.startswith("docs/") and p.endswith(".md")))
        and Path(p).is_file() for p in changed
    )
    if not app or updated:
        return
    message = (os.environ.get("PR_DESCRIPTION", "") if os.getenv("GITHUB_EVENT_NAME") == "pull_request"
               else git("log", "-1", "--format=%B"))
    if not re.search(r"^Docs-Impact: none [—-] \S[^\r\n]*", message, re.M):
        errors.append("Update affected docs or explain Docs-Impact per CONTRIBUTING.md.")


if __name__ == "__main__":
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--base")
    args = parser.parse_args()
    check_structure()
    if args.base:
        check_impact(args.base)
    if errors:
        raise SystemExit("\n".join(errors))
    print("Documentation checks passed.")
