#!/usr/bin/env python3
# https://github.com/SenzdettaCore/blsys

import os
import re
import sys
from pathlib import Path

MODULE_DECL_RE = re.compile(r'\bmodule\s+"([^"]+)"')

def rel(path: Path, root: Path) -> str:
    return path.relative_to(root).as_posix()

def extract_hcl_module_name(hcl_file: Path) -> str | None:
    content = hcl_file.read_text(encoding="utf-8")
    match = MODULE_DECL_RE.search(content)
    return match.group(1) if match else None

def validate_module_help(root_project: Path) -> bool:
    module_dir = root_project / "module"
    help_root = module_dir / "core" / "help" / "msghelp"

    if not module_dir.is_dir():
        print(
            f"\x1b[1;31m[!] \x1b[0mFolder: \x1b[0;32mmodule \x1b[0mnot found in \x1b[0;32m{rel(module_dir, root_project)}\x1b[0m",
            file=sys.stderr,
        )
        return False

    if not help_root.is_dir():
        print(
            f"\x1b[1;31m[!] \x1b[0mFolder: \x1b[0;32mmsghelp \x1b[0mnot found in \x1b[0;32m{rel(help_root, root_project)}\x1b[0m",
            file=sys.stderr,
        )
        return False

    missing_pairs: list[tuple[Path, Path]] = []
    name_mismatches: list[tuple[Path, Path, str, str]] = []

    code_categories = {
        p.name for p in module_dir.iterdir()
        if p.is_dir()
    }

    help_categories = {
        p.name for p in help_root.iterdir()
        if p.is_dir()
    }

    for cat in sorted(code_categories - help_categories):
        missing_pairs.append((
            module_dir / cat,
            help_root / cat,
        ))

    for cat in sorted(help_categories - code_categories):
        missing_pairs.append((
            help_root / cat,
            module_dir / cat,
        ))

    for cat in sorted(code_categories & help_categories):
        cat_code_dir = module_dir / cat
        cat_help_dir = help_root / cat

        code_items = {
            p.name for p in cat_code_dir.iterdir()
            if p.is_dir()
        }

        help_items = {
            p.stem for p in cat_help_dir.iterdir()
            if p.is_file() and p.suffix == ".hcl"
        }

        for item in sorted(code_items - help_items):
            missing_pairs.append((
                cat_code_dir / item,
                cat_help_dir / f"{item}.hcl",
            ))

        for item in sorted(help_items - code_items):
            missing_pairs.append((
                cat_help_dir / f"{item}.hcl",
                cat_code_dir / item,
            ))

        for item in sorted(code_items & help_items):
            code_path = cat_code_dir / item
            hcl_path = cat_help_dir / f"{item}.hcl"

            expected_name = f"{cat}/{item}"
            actual_name = extract_hcl_module_name(hcl_path)

            if actual_name != expected_name:
                name_mismatches.append((
                    code_path,
                    hcl_path,
                    actual_name or "<none>",
                    expected_name,
                ))

    if missing_pairs or name_mismatches:
        print(
            f"\x1b[1;31m[!] \x1b[0mIncongruity found!",
            file=sys.stderr,
        )

        for found_path, missing_path in missing_pairs:
            print(
                f"\x1b[1;90m- \x1b[0mFound: \x1b[0;32m{rel(found_path, root_project)}\x1b[0m",
                file=sys.stderr,
            )

            print(
                f"\x1b[1;90m- \x1b[0mMissing: \x1b[0;32m{rel(missing_path, root_project)}\x1b[0m",
                file=sys.stderr,
            )

            print(file=sys.stderr)

        for code_path, hcl_path, actual_name, expected_name in name_mismatches:
            print(
                f"\x1b[1;90m- \x1b[0mFound: \x1b[0;32m{rel(code_path, root_project)}\x1b[0m",
                file=sys.stderr,
            )

            print(
                f"\x1b[1;90m- \x1b[0mFound: \x1b[0;32m{rel(hcl_path, root_project)}\x1b[0m",
                file=sys.stderr,
            )

            print(
                f"\x1b[1;90m- \x1b[0mInconsistent hcl module name: \x1b[0;35mmodule \x1b[0m\"\x1b[0;33m{actual_name}\x1b[0m\"",
                file=sys.stderr,
            )

            print(
                f"  \x1b[1;90m└── \x1b[0mExpected: \x1b[0;35mmodule \x1b[0m\"\x1b[0;33m{expected_name}\x1b[0m\"",
                file=sys.stderr,
            )

            print(file=sys.stderr)
        return False

    print(
        f"\x1b[0;32m[+] \x1b[0mAll modules and .hcl help files are in sync.",
    )
    return True

if __name__ == "__main__":
    raw_root = os.environ.get("__root_project__")
    if not raw_root:
        print(
            f"\x1b[1;31m[!] \x1b[0mVariable: \x1b[0;32m__root_project__ \x1b[0mis not set or empty!",
            file=sys.stderr,
        )
        sys.exit(1)

    root = Path(raw_root).resolve()
    if not root.is_dir():
        print(
            f"\x1b[1;31m[!] \x1b[0mPath from variable: \x1b[0;32m__root_project__ \x1b[0mis not a valid directory \x1b[1;90m(\x1b[0;32m{root}\x1b[1;90m)\x1b[0m",
            file=sys.stderr,
        )
        sys.exit(1)

    if not validate_module_help(root):
        sys.exit(1)

# Copyright (c) 2026 Senzdetta