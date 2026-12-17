"""Stage a verified candidate inside an isolated Bifrost checkout."""
import os
import re
import shutil
from pathlib import Path

from kernels import DEFAULT, PINS, ROOT, VERSIONS, constraint, eligible


def contents(tree):
    return {p.relative_to(tree): p.read_bytes() for p in tree.rglob("*") if p.is_file()}


def compiled_modules(tree):
    # The CLI compiles the launcher. Other extensions load separately.
    return {p.name for p in (tree / "klambda").glob("*.kl")
            if not p.name.startswith("extension-") or p.name == "extension-launcher.kl"}


def main():
    version = os.environ["SHEN_KERNEL"]
    source = Path(os.environ["BIFROST_KERNEL"])
    digest = os.environ["BIFROST_SHA256"]
    counts = os.environ.get("SHEN_SUITE_COUNTS", "").split()
    if not eligible(version) or (source / "VERSION").read_text().strip() != version:
        raise SystemExit("expected matching kernel >= 43.4")
    if not re.fullmatch("[0-9a-f]{64}", digest):
        raise SystemExit("missing archive digest")
    if len(counts) != 2 or not all(re.fullmatch("[1-9][0-9]*", n) for n in counts):
        raise SystemExit("set SHEN_SUITE_COUNTS to reviewed kernel and extension totals")
    key = version.replace(".", "")
    if version in VERSIONS:
        pins = [line.split() for line in PINS.read_text().splitlines()
                if line.split()[0] == version]
        if pins != [[version, digest, *counts]]:
            raise SystemExit("installed release pin or suite counts differ")
        for folder in ("klambda", "sources", "tests", "extensions"):
            if contents(ROOT / "kernel" / version / folder) != contents(source / folder):
                raise SystemExit(f"installed {folder} differs from release")
        return
    if key in [v.replace(".", "") for v in VERSIONS]:
        raise SystemExit("existing kernel or ambiguous generated suffix")
    baseline = ROOT / "kernel" / DEFAULT
    if contents(source / "lib/stlib") != contents(baseline / "lib/stlib"):
        raise SystemExit("StLib changed, review the overlay and install order")
    if compiled_modules(source) != compiled_modules(baseline):
        raise SystemExit("kernel module inventory changed, review compiled/script.kl")

    dest = ROOT / "kernel" / version
    shutil.copytree(source, dest, ignore=lambda path, names: {"lib", ".sha256"} if Path(path) == source else set())
    with PINS.open("a") as out:
        print(version, digest, *counts, sep="\t", file=out)
    old = constraint(DEFAULT)
    VERSIONS.append(version)
    new = constraint(DEFAULT)
    cmd = ROOT / "cmd/shen"
    shutil.copytree(cmd / f"stlib{DEFAULT}", cmd / f"stlib{version}")
    kl = ROOT / "kl"
    for folder in [cmd, cmd / "stlibcompiled", kl]:
        for path in folder.glob("*.go"):
            text = path.read_text()
            if text.startswith(old):
                path.write_text(new + text[len(old):])
    registry = kl / "kernelversion.go"
    entries = ", ".join(f'"{v}"' for v in VERSIONS)
    registry.write_text(re.sub(r"var SupportedKernels = .*", "var SupportedKernels = []string{" + entries + "}", registry.read_text()))
    for folder, stem in [(cmd, "stlib"), (kl, "kernelversion")]:
        template = folder / f"{stem}_k{DEFAULT.replace('.', '')}.go"
        text = template.read_text()
        if not text.startswith(new):
            raise SystemExit(f"unexpected selector in {template}")
        body = text[len(new):]
        if stem == "stlib":
            body = body.replace(DEFAULT, version)
        else:
            body = body.replace(f'"{DEFAULT}"', f'"{version}"')
        (folder / f"{stem}_k{key}.go").write_text(constraint(version) + body)
    embed = cmd / "stlibcompiled/embed.go"
    (embed.parent / f"embed_k{key}.go").write_text(
        constraint(version) + embed.read_text()[len(new):].replace("macros.shen", f"macros_k{key}.shen"))


if __name__ == "__main__":
    main()
