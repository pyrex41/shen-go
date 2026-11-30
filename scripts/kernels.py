"""The supported kernels, read from kl/kernelversion.go, and the naming rules
for the files generated for each of them."""

import os
from pathlib import Path
import re
import sys

ROOT = Path(__file__).resolve().parents[1]
SUPPORTED = re.findall(
    r'"([0-9.]+)"',
    re.search(r"SupportedKernels = \[\]string\{([^}]*)\}", (ROOT / "kl/kernelversion.go").read_text()).group(1),
)
DEFAULT = SUPPORTED[0]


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
        expr = " && ".join(f"!shen{v}" for v in SUPPORTED[1:])
    else:
        expr = f"shen{version}"
    return f"//go:build {expr}\n\n" if expr else ""
