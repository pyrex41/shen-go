"""Discover pinned and installed kernels, default first."""
import os
from pathlib import Path
import re
import sys

ROOT = Path(__file__).resolve().parents[1]
PINS = ROOT / "kernel/pins.tsv"


def eligible(version):
    return bool(re.fullmatch(r"[1-9][0-9]*\.(0|[1-9][0-9]*)", version)) and tuple(map(int, version.split("."))) >= (43, 4)


def installed(version):
    tree = ROOT / "kernel" / version
    return (eligible(version) and (tree / "VERSION").is_file()
            and (tree / "VERSION").read_text().strip() == version
            and (tree / "klambda/init.kl").is_file())


VERSIONS = [row.split()[0] for row in PINS.read_text().splitlines()]
SUPPORTED = [v for v in VERSIONS if installed(v)]
DEFAULT = VERSIONS[0]


if __name__ == "__main__":
    print(*SUPPORTED)


def selected():
    version = os.environ.get("SHEN_KERNEL") or DEFAULT
    if version not in SUPPORTED:
        sys.exit(f"unknown kernel SHEN_KERNEL={version!r} (supported: {', '.join(SUPPORTED)})")
    return version


def suffix(version):
    """File name suffix of a generated Go file: none for the default kernel."""
    return "" if version == DEFAULT else "_k" + version.replace(".", "")


def constraint(version):
    """The build constraint that heads a generated Go file."""
    if version == DEFAULT:
        expr = " && ".join(f"!shen{v}" for v in VERSIONS[1:])
    else:
        expr = f"shen{version}"
    return f"//go:build {expr}\n\n" if expr else ""
