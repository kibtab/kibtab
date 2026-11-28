#!/usr/bin/env python3
"""Check that the Apache License 2.0 covers each file that Kibtab wrote.

The script reads three sources.

* `LICENSE` holds the text of the Apache License 2.0.
* `docs/licence.md` names the licence and its scope.
* A file that Kibtab wrote carries no licence marker for another licence.

A vendored folder keeps its own licence. The script allows a marker in a
folder that holds a `LICENSE` file of its own.

Usage:

    python3 scripts/licence-check.py
"""

import re
import sys
from pathlib import Path

ROOT = Path(__file__).resolve().parent.parent
LICENSE = "LICENSE"
GUIDE = "docs/licence.md"

# Each phrase that the text of the Apache License 2.0 must hold.
LICENSE_MARKERS = (
    "Apache License",
    "Version 2.0, January 2004",
    "TERMS AND CONDITIONS FOR USE, REPRODUCTION, AND DISTRIBUTION",
)

# Each table row that the licence guide must hold.
GUIDE_ROWS = (
    "| Licence | Apache License 2.0 |",
    "| Scope | Every file that Kibtab wrote |",
)

# The marker that a source file uses to name its own licence. The marker
# sits at the start of a comment line, so the text of this file never
# matches it.
MARKER = re.compile(r"^\s*(?://|#|/\*|\*|--|<!--)?\s*"
                    r"SPDX-License-Identifier:\s*(\S+)")
APACHE = "Apache-2.0"

# A folder with no part in this check.
SKIP_DIRS = {
    ".git",
    ".venv",
    "__pycache__",
    "node_modules",
    "dist",
    "bin",
    "_build",
}

# The text of a file that holds no code, in bytes. A larger file is a
# binary and the check skips it.
MAX_BYTES = 1 << 20


def read_text(path):
    """Return the text of a file, or None for a binary file."""
    data = path.read_bytes()
    if len(data) > MAX_BYTES or b"\0" in data[:8192]:
        return None
    return data.decode("utf-8", errors="replace")


def walk_files():
    """Yield each file of the repository that this check reads."""
    for path in sorted(ROOT.rglob("*")):
        if not path.is_file():
            continue
        parts = path.relative_to(ROOT).parts
        if any(part in SKIP_DIRS for part in parts[:-1]):
            continue
        yield path


def vendored_licence(path):
    """Return the LICENSE file of the folder of path, when one exists."""
    for folder in path.relative_to(ROOT).parents:
        if folder.name == "":
            continue
        licence = ROOT / folder / "LICENSE"
        if licence.is_file() and folder != Path("."):
            return licence
    return None


def main():
    problems = 0

    text = read_text(ROOT / LICENSE) or ""
    for marker in LICENSE_MARKERS:
        if marker not in text:
            print(f"{LICENSE}: no phrase {marker!r}")
            problems += 1

    guide = read_text(ROOT / GUIDE) or ""
    for row in GUIDE_ROWS:
        if row not in guide:
            print(f"{GUIDE}: no row {row!r}")
            problems += 1

    files = 0
    markers = 0
    excepted = 0
    for path in walk_files():
        body = read_text(path)
        if body is None:
            continue
        files += 1
        for line in body.splitlines():
            match = MARKER.match(line)
            if not match:
                continue
            markers += 1
            name = match.group(1)
            if name == APACHE:
                continue
            licence = vendored_licence(path)
            if licence is not None:
                excepted += 1
                continue
            print(f"{path.relative_to(ROOT)}: licence {name!r} has no LICENSE "
                  "in its folder")
            problems += 1

    print(f"checked {files} file(s), {markers} licence marker(s), "
          f"{excepted} vendored file(s), {problems} problem(s)")
    return 1 if problems else 0


if __name__ == "__main__":
    sys.exit(main())
