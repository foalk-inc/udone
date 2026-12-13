"""Compares two Rust implementations of Tailwind, ironframe and wind, with the
official Tailwind executable: class by class, on a whole page, and in speed.

Run by .github/workflows/eval-tailwind-rust.yml, which builds the tools and
passes their paths in the environment. Writes report.md and details/ to OUT.
"""

import json
import re
import os
import shutil
import statistics
import subprocess
import sys
import time
from pathlib import Path

HERE = Path(__file__).parent
OUT = Path(os.environ["OUT"])
WORK = OUT / "work"
TWPKG = Path(os.environ["TWPKG"])  # the tailwindcss npm package, unpacked
LCSS = os.environ["LCSS"]  # a directory with lightningcss installed
WASMTIME = os.environ.get("WASMTIME", "wasmtime")
RUNS = int(os.environ.get("RUNS", "5"))


def native(path):
    return [path] if path and Path(path).exists() else None


def wasm(path):
    return [WASMTIME, "run", "--dir=.", path] if path and Path(path).exists() else None


# Each tool reads input.css in the case's directory, scans src/ for classes
# and writes CSS to stdout.
TOOLS = {
    "tailwind": (native(os.environ.get("TAILWIND")), lambda glob: ["--input", "input.css"]),
    "ironframe": (native(os.environ.get("IRONFRAME")), lambda glob: ["build", "--input-css", "input.css", glob]),
    "wind": (native(os.environ.get("WIND")), lambda glob: ["-i", "input.css", "src"]),
    "ironframe.wasm": (wasm(os.environ.get("IRONFRAME_WASM")), lambda glob: ["build", "--input-css", "input.css", glob]),
    "wind.wasm": (wasm(os.environ.get("WIND_WASM")), lambda glob: ["-i", "input.css", "src"]),
}

# How a sheet asks for Tailwind: through the package's names, which the
# official executable has built in, or through copies of the package's files.
ENTRIES = {
    "pkg-utilities": '@import "tailwindcss/theme.css" layer(theme);\n@import "tailwindcss/utilities.css" layer(utilities);\n',
    "local-utilities": '@import "./tw/theme.css" layer(theme);\n@import "./tw/utilities.css" layer(utilities);\n',
    "pkg-full": '@import "tailwindcss";\n',
    "local-full": (
        "@layer theme, base, components, utilities;\n"
        '@import "./tw/theme.css" layer(theme);\n@import "./tw/preflight.css" layer(base);\n'
        '@import "./tw/utilities.css" layer(utilities);\n'
    ),
}


def make_case(name, entry, files):
    case = WORK / name
    if case.exists():
        shutil.rmtree(case)
    (case / "src").mkdir(parents=True)
    (case / "tw").mkdir()
    for f in ("theme.css", "preflight.css", "utilities.css"):
        shutil.copy(TWPKG / f, case / "tw" / f)
    (case / "input.css").write_text(ENTRIES[entry])
    for rel, content in files.items():
        p = case / "src" / rel
        p.parent.mkdir(parents=True, exist_ok=True)
        p.write_text(content)
    return case


def run(tool, case, glob="src/**/*.html", timeout=120):
    prefix, args = TOOLS[tool]
    start = time.perf_counter()
    try:
        r = subprocess.run(prefix + args(glob), cwd=case, capture_output=True, timeout=timeout)
    except subprocess.TimeoutExpired:
        return False, b"", b"timed out", timeout
    took = time.perf_counter() - start
    return r.returncode == 0, r.stdout, r.stderr, took


def minify(files, pretty=False):
    """Writes a .min (or .pretty) file next to each, by lightningcss."""
    script = (
        "const {transform}=require('lightningcss');const fs=require('fs');"
        "for(const f of JSON.parse(fs.readFileSync(0,'utf8'))){let code;"
        f"try{{code=transform({{filename:f,code:fs.readFileSync(f),minify:{'false' if pretty else 'true'},errorRecovery:true}}).code}}"
        "catch(e){code=Buffer.from('/* lightningcss: '+e.message+' */')}"
        f"fs.writeFileSync(f+'{'.pretty' if pretty else '.min'}',code)}}"
    )
    subprocess.run(["node", "-e", script], input=json.dumps([str(f) for f in files]).encode(), cwd=LCSS, check=True)


# The licence comment each tool puts first says nothing about the CSS.
LICENCE = re.compile(r"/\*!.*?\*/\s*", re.S)


def read(path, suffix):
    return LICENCE.sub("", Path(str(path) + suffix).read_text(errors="replace"))


def available():
    return [t for t, (prefix, _) in TOOLS.items() if prefix]


def probe(lines):
    """Finds, for each tool, which way of asking for Tailwind it understands."""
    lines.append("## 1. Which entry each tool understands\n")
    lines.append("A page with `flex bg-red-500 hover:underline`. ✓ means the output has a `.bg-red-500` rule.\n")
    lines.append("| tool | " + " | ".join(ENTRIES) + " |")
    lines.append("|---|" + "---|" * len(ENTRIES))
    chosen = {}
    notes = []
    for tool in available():
        cells = []
        for entry in ENTRIES:
            case = make_case(f"probe-{tool}-{entry}", entry, {"index.html": '<div class="flex bg-red-500 hover:underline"></div>'})
            ok, out, err, _ = run(tool, case)
            css = out.decode(errors="replace")
            good = ok and ".bg-red-500" in css
            if not ok:
                cells.append("error")
                notes.append(f"- {tool} / {entry}: `{err.decode(errors='replace').strip()[:300]}`")
            elif good:
                cells.append("✓")
            else:
                cells.append("no rule")
            kind = entry.split("-")[1]
            if good and kind not in chosen.get(tool, {}):
                chosen.setdefault(tool, {})[kind] = entry
        lines.append(f"| {tool} | " + " | ".join(cells) + " |")
    lines.append("")
    lines.extend(notes)
    lines.append("")
    return chosen


def per_class(lines, chosen):
    classes, category = [], ""
    for line in (HERE / "classes.txt").read_text().splitlines():
        if line.startswith("# ") and not line.startswith("# One"):
            category = line[2:]
        elif line and not line.startswith("#"):
            classes.append((category, line))
    tools = [t for t in available() if not t.endswith(".wasm") and "utilities" in chosen.get(t, {})]
    outputs = {}  # (tool, index or "empty") -> path
    for tool in tools:
        entry = chosen[tool]["utilities"]
        for i, (cat, cls) in enumerate([("", None)] + classes):
            key = "empty" if cls is None else i - 1
            html = "<div></div>" if cls is None else f'<div class="{cls}"></div>'
            case = make_case(f"class-{tool}-{key}", entry, {"index.html": html})
            ok, out, err, _ = run(tool, case)
            path = case / "out.css"
            path.write_bytes(out if ok else b"")
            outputs[(tool, key)] = (path, ok, err)
    minify([p for p, _, _ in outputs.values()])

    def text(tool, key):
        path, ok, err = outputs[(tool, key)]
        return ok, read(path, ".min"), err

    lines.append("## 2. Class by class, against the official Tailwind 4.3.5\n")
    lines.append("Each class alone, with the theme and utilities only (no preflight); both outputs minified by lightningcss before comparing.\n")
    details = ["# Classes that differ\n"]
    _, tw_empty, _ = text("tailwind", "empty")
    rivals = [t for t in tools if t != "tailwind"]
    counts = {t: {} for t in rivals}
    skipped = []
    for i, (cat, cls) in enumerate(classes):
        ok, tw, _ = text("tailwind", i)
        if not ok or tw == tw_empty:
            skipped.append(cls)
            continue
        for tool in rivals:
            ok, got, err = text(tool, i)
            _, empty, _ = text(tool, "empty")
            if not ok:
                verdict = "error"
            elif got == tw:
                verdict = "same"
            elif got == empty:
                verdict = "missing"
            else:
                verdict = "differs"
            c = counts[tool].setdefault(cat, {"same": 0, "differs": 0, "missing": 0, "error": 0})
            c[verdict] += 1
            if verdict != "same":
                details.append(f"## {tool}: `{cls}` ({verdict})\n")
                details.append("official:\n```css\n" + tw[:600] + "\n```\n")
                details.append(f"{tool}:\n```css\n" + (got[:600] if ok else err.decode(errors="replace")[:600]) + "\n```\n")
    for tool in rivals:
        total = {"same": 0, "differs": 0, "missing": 0, "error": 0}
        lines.append(f"### {tool}\n")
        lines.append("| category | same | differs | missing | error |")
        lines.append("|---|---|---|---|---|")
        for cat, c in counts[tool].items():
            for k in total:
                total[k] += c[k]
            lines.append(f"| {cat} | {c['same']} | {c['differs']} | {c['missing']} | {c['error']} |")
        n = sum(total.values())
        lines.append(f"| **all** | **{total['same']}** ({100 * total['same'] / max(n, 1):.0f}%) | {total['differs']} | {total['missing']} | {total['error']} |")
        lines.append("")
    for tool in TOOLS:
        if tool not in tools and not tool.endswith(".wasm") and TOOLS[tool][0]:
            lines.append(f"{tool}: not compared, as no entry with the theme and utilities worked for it.\n")
    if skipped:
        lines.append(f"Left out, as the official Tailwind made no rule of them: {', '.join(f'`{c}`' for c in skipped)}\n")
    (OUT / "details").mkdir(exist_ok=True)
    (OUT / "details" / "classes.md").write_text("\n".join(details))
    return classes


def whole_page(lines, chosen, classes):
    lines.append("## 3. A whole page, preflight and default theme included\n")
    html = "\n".join(f'<div class="{cls}"></div>' for _, cls in classes)
    paths = {}
    for tool in [t for t in available() if not t.endswith(".wasm")]:
        entry = chosen.get(tool, {}).get("full")
        if not entry:
            lines.append(f"- {tool}: no full entry worked for it")
            continue
        case = make_case(f"page-{tool}", entry, {"index.html": html})
        ok, out, err, _ = run(tool, case)
        if not ok:
            lines.append(f"- {tool}: failed: `{err.decode(errors='replace').strip()[:300]}`")
            continue
        paths[tool] = case / "out.css"
        paths[tool].write_bytes(out)
    minify(paths.values())
    minify(paths.values(), pretty=True)
    import difflib

    official = read(paths["tailwind"], ".pretty").splitlines()
    for tool, path in paths.items():
        if tool == "tailwind":
            continue
        mine = read(path, ".pretty").splitlines()
        same = read(path, ".min") == read(paths["tailwind"], ".min")
        diff = list(difflib.unified_diff(official, mine, "tailwind", tool, lineterm="", n=2))
        changed = sum(1 for d in diff if d[:1] in "+-" and d[:3] not in ("+++", "---"))
        lines.append(f"- {tool} ({chosen[tool]['full']}): {'identical' if same else f'{changed} lines differ of {len(official)}'}; {len(Path(str(path) + '.min').read_bytes()) // 1024} KB minified, official {len(Path(str(paths['tailwind']) + '.min').read_bytes()) // 1024} KB")
        (OUT / "details" / f"page-{tool}.diff").write_text("\n".join(diff))
    lines.append("")


def large_app():
    utils = ["p", "m", "px", "py", "mt", "mb", "gap", "w", "h", "text", "bg", "border", "rounded", "shadow"]
    colors = ["red", "blue", "green", "slate", "amber", "violet"]
    files = {}
    for i in range(3000):
        rows = []
        for j in range(20):
            k = i * 20 + j
            kind = ["bg", "text", "border"][k % 3]
            rows.append(
                f'export const C{j} = () => <div class="{utils[k % len(utils)]}-{k % 12} {kind}-{colors[k % len(colors)]}-{(k % 9 + 1) * 100} '
                f'hover:{utils[(k + 3) % len(utils)]}-{k % 8} md:flex">{k}</div>;'
            )
        files[f"c/C{i}.tsx"] = "\n".join(rows) + "\n"
    return files


def speed(lines, chosen):
    lines.append(f"## 4. Speed: one build of a 3000-file app, median of {RUNS}\n")
    lines.append("| tool | median | runs | output vs official |")
    lines.append("|---|---|---|---|")
    files = large_app()
    outs = {}
    for tool in available():
        base = tool.removesuffix(".wasm")
        entry = chosen.get(base, {}).get("full")
        if not entry:
            lines.append(f"| {tool} | — | no entry worked | |")
            continue
        case = make_case(f"large-{tool}", entry, files)
        times, last = [], None
        for _ in range(RUNS):
            ok, out, err, took = run(tool, case, glob="src/**/*.tsx", timeout=600)
            if not ok:
                last = err
                break
            times.append(took)
            (case / "out.css").write_bytes(out)
        if not times:
            lines.append(f"| {tool} | failed | `{last.decode(errors='replace').strip()[:200]}` | |")
            continue
        outs[tool] = case / "out.css"
        lines.append(f"| {tool} | {statistics.median(times) * 1000:.0f} ms | {' '.join(f'{t * 1000:.0f}' for t in times)} | @@{tool}@@ |")
    minify(outs.values())
    official = read(outs["tailwind"], ".min") if "tailwind" in outs else ""
    text = "\n".join(lines)
    for tool, path in outs.items():
        got = read(path, ".min")
        verdict = "—" if tool == "tailwind" else ("identical" if got == official else f"differs ({len(got) // 1024} KB vs {len(official) // 1024} KB)")
        text = text.replace(f"@@{tool}@@", verdict)
    lines[:] = text.split("\n")
    lines.append("")


def library(lines):
    harness = os.environ.get("WIND_HARNESS")
    lines.append("## 5. wind as a library, in one process\n")
    if not harness or not Path(harness).exists():
        lines.append("The harness did not build; see the job log.\n")
        return
    case = WORK / "large-wind"
    r = subprocess.run([harness, str(case / "src"), str(TWPKG / "theme.css")], capture_output=True, timeout=600)
    lines.append("Scan the app once, parse the sheet once, then generate the CSS 20 times (a rebuild without scanning).\n")
    lines.append("```\n" + (r.stdout.decode() + r.stderr.decode()).strip()[:2000] + "\n```\n")


def sizes(lines):
    lines.append("## 6. Sizes\n")
    for name in ("TAILWIND", "IRONFRAME", "WIND", "IRONFRAME_WASM", "WIND_WASM"):
        p = os.environ.get(name)
        size = f"{Path(p).stat().st_size / 1e6:.1f} MB" if p and Path(p).exists() else "not built"
        lines.append(f"- {name.lower().replace('_', '.')}: {size}")
    lines.append("")


def main():
    WORK.mkdir(parents=True, exist_ok=True)
    lines = ["# Tailwind in Rust: ironframe and wind against the official Tailwind\n"]
    lines.append(os.environ.get("VERSIONS", "") + "\n")
    chosen = probe(lines)
    print(json.dumps(chosen), file=sys.stderr)
    classes = per_class(lines, chosen)
    whole_page(lines, chosen, classes)
    speed(lines, chosen)
    library(lines)
    sizes(lines)
    (OUT / "report.md").write_text("\n".join(lines))


if __name__ == "__main__":
    main()
