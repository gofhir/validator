#!/usr/bin/env python3
"""Check that what `make compare-baseline BASE=origin/main` finds different is what increment A of #303 predicts.

    python3 -I same.py <work directory> [expected-corpus.jsonl [corpus.json [FHIR package cache]]]

The work directory is the one of the report that hl7diff names ("report: <work>/same-report.md"): by default
gofhir-hl7diff/<hash of the checkout> under the user cache directory. It holds that report and, for each group,
<group>/same-base.jsonl and <group>/same-head.jsonl.

expected-corpus.jsonl gives, by group and file of the corpus, each finding the increment adds (message ID, path and
count). It was taken from the plan's rules applied to the files of the corpus, as the scan of published data was, and
not from a run of this library.

The target fails when a group does not run, but also when the outputs differ, as they should here; so the run is
checked first: the report names every group of the manifest and no other, none failed, it is not older than the
outputs, and each output is whole JSON lines, has no failure record and has the files and lines that the report counts,
the same files on both sides. Then each pair is compared as multisets of lines: every added line has to be one of the
list, an error of code invalid, every one of the list has to be there, and no line may disappear. Exits 1 otherwise.
"""
import collections
import json
import pathlib
import re
import sys

HERE = pathlib.Path(__file__).resolve().parent
REPOSITORY = HERE.parents[3]
SUMMARY = re.compile(r"^(?:## )?(\S+): (?:identical|\d+ lines differ) \((\d+) files, (\d+)", re.M)


def read(path, problems):
    """The lines of an output, each with its record; None if it is not a whole one."""
    if not path.is_file():
        problems.append(f"no {path.name}")
        return None
    data = path.read_bytes()
    if not data.endswith(b"\n"):
        problems.append(f"{path.name} is empty or its last line is cut")
        return None
    lines = []
    for number, line in enumerate(data[:-1].split(b"\n"), 1):
        try:
            record = json.loads(line)
            record["file"]
        except (ValueError, KeyError, TypeError):
            problems.append(f"{path.name}: line {number} is no record")
            return None
        if "failure" in record:
            problems.append(f"{path.name}: {record['file']} was not validated: {record['failure']}")
        lines.append((line, record))
    return lines


def main():
    if not 2 <= len(sys.argv) <= 5:
        sys.exit(__doc__)
    work = pathlib.Path(sys.argv[1])
    listed = pathlib.Path(sys.argv[2]) if len(sys.argv) > 2 else HERE / "expected-corpus.jsonl"
    manifest = pathlib.Path(sys.argv[3]) if len(sys.argv) > 3 else REPOSITORY / "testdata/m12-slice-scoping/corpus.json"
    packages = pathlib.Path(sys.argv[4]) if len(sys.argv) > 4 else pathlib.Path.home() / ".fhir/packages"
    groups = [g["name"] for g in json.loads(manifest.read_text())["groups"]]

    want = collections.defaultdict(collections.Counter)  # (group, file as an output names it) -> findings added
    for line in listed.read_text().splitlines():
        row = json.loads(line)
        # A file of the repository is named by its path in it, one of a package by its full path.
        file = row["file"] if row["file"].startswith("testdata/") else str(packages / row["file"])
        want[row["group"], file]["added", "error", "invalid", row["messageId"], (row["path"],)] += row["count"]
    failures = [f"{g}: predicted, but not a group of the manifest" for g in sorted({g for g, _ in want}) if g not in groups]

    report = work / "same-report.md"
    if not report.is_file():
        sys.exit(f"no {report}: FAIL")
    text = report.read_text()
    counted = {name: (int(files), int(lines)) for name, files, lines in SUMMARY.findall(text)}
    failed = re.findall(r"^## (\S+): FAILED TO RUN", text, re.M)
    failures += [f"{name}: failed to run" for name in failed]
    failures += [f"{name}: in the report, but not a group of the manifest"
                 for name in sorted((set(counted) | set(failed)) - set(groups))]

    total = 0
    for group in groups:
        problems = []
        base = read(work / group / "same-base.jsonl", problems)
        head = read(work / group / "same-head.jsonl", problems)
        if group not in counted:
            problems.append("the report has no count of it")
        if base is None or head is None or group not in counted:
            failures += [f"{group}: {p}" for p in problems]
            continue
        if any((work / group / f"same-{side}.jsonl").stat().st_mtime > report.stat().st_mtime for side in ("base", "head")):
            problems.append("an output is newer than the report")
        files = {r["file"] for _, r in base}
        if files != {r["file"] for _, r in head}:
            problems.append("the base and the head do not have the same files")
        n, lines = counted[group]
        if (len(files), len(base)) != (n, lines):
            problems.append(f"{len(files)} files and {len(base)} base lines, the report counts {n} and {lines}")
        failures += [f"{group}: {p}" for p in problems]

        before = collections.Counter(line for line, _ in base)
        after = collections.Counter(line for line, _ in head)
        got = collections.defaultdict(collections.Counter)
        for side, difference in (("added", after - before), ("removed", before - after)):
            for line, count in difference.items():
                r = json.loads(line)
                got[r["file"]][side, r.get("severity", ""), r.get("code", ""), r.get("messageId", ""),
                               tuple(r.get("expression") or [])] += count
        for file in sorted(set(got) | {f for g, f in want if g == group}):
            expected = want.get((group, file), collections.Counter())
            total += sum(got[file].values())
            for what, difference in (("not predicted", got[file] - expected), ("predicted, not found", expected - got[file])):
                failures += [f"{group}: {file}: {what}: {count} x {k}" for k, count in sorted(difference.items())]
    for failure in failures:
        print(failure)
    print(f"{len(groups)} groups, {total} lines added or removed, "
          f"{sum(sum(c.values()) for c in want.values())} predicted: {'FAIL' if failures else 'ok'}")
    sys.exit(1 if failures else 0)


if __name__ == "__main__":
    main()
