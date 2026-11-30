#!/usr/bin/env python3
"""Regenerate cmd/shen's Go modules from the KLambda of the kernel named by
SHEN_KERNEL (default: the newest), by running compiled/script.kl."""

import os
import subprocess
import tempfile
from pathlib import Path

from kernels import DEFAULT, ROOT, constraint, selected, suffix


def main():
    kernel = selected()
    script = (ROOT / "compiled/script.kl").read_text().replace(f"../kernel/{DEFAULT}/", f"../kernel/{kernel}/")
    outputs = []
    for line in script.splitlines():
        if "(bc->go Cg " in line:
            name = line.split('"../cmd/shen/')[1].split(".go")[0]
            script = script.replace(f'"../cmd/shen/{name}.go"', f'"../cmd/shen/{name}{suffix(kernel)}.go"')
            outputs.append(ROOT / f"cmd/shen/{name}{suffix(kernel)}.go")
    if not outputs:
        raise SystemExit("compiled/script.kl names no outputs")
    with tempfile.TemporaryDirectory(prefix="shen-go-kernel-gen-") as tmp:
        binary = Path(tmp) / "kl"
        subprocess.run(
            ["go", "build", f"-tags=shen{kernel}", "-o", str(binary), "./cmd/kl"], cwd=ROOT, check=True, timeout=600
        )
        for out in outputs:
            out.unlink(missing_ok=True)
        result = subprocess.run(
            [str(binary)], cwd=ROOT / "compiled", input=script, text=True, capture_output=True, timeout=600,
            env={**os.environ, "SHEN_KERNEL": kernel},
        )
    for tmp_file in (ROOT / "compiled").glob("*.tmp"):
        tmp_file.unlink()
    missing = [str(out) for out in outputs if not out.exists()]
    if result.returncode or missing:
        raise SystemExit(f"generation failed, missing {missing}:\n{result.stdout[-4000:]}\n{result.stderr[-4000:]}")
    for out in outputs:
        out.write_text(constraint(kernel) + out.read_text())
    print(f"generated {len(outputs)} modules for ShenOSKernel {kernel}")


if __name__ == "__main__":
    main()
