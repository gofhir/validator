#!/usr/bin/env python3
"""Check that what `make compare-baseline BASE=<ref>` finds different is what the published codes predict (#325).

    python3 -I same.py <work directory> [published-codes.jsonl [corpus.json [FHIR package cache]]]

The work directory is the one of the report that hl7diff names ("report: <work>/same-report.md"): by default
gofhir-hl7diff/<hash of the checkout> under the user cache directory. It holds that report and, for each group,
<group>/same-base.jsonl and <group>/same-head.jsonl.

The target fails when a group does not run, but also when the outputs differ, as they should here; so the run is
checked first: the report names every group, none failed, it is not older than the outputs, and each output is whole
JSON lines, has no failure record and has the files and lines that the report counts. Then each pair is compared as
multisets of lines. Every added or removed line has to be predicted by a value of the list (its compare_baseline
groups), and every predicted one has to be there; exit 1 otherwise.
"""
import collections
import json
import pathlib
import re
import sys

HERE = pathlib.Path(__file__).resolve().parent
REPOSITORY = HERE.parents[3]
SUMMARY = re.compile(r"^(?:## )?(\S+): (?:identical|\d+ lines differ) \((\d+) files, (\d+)", re.M)


def source_of(file):
    """The path of a file as an output names it."""
    return pathlib.Path(file) if pathlib.Path(file).is_absolute() else REPOSITORY / file


def location(data, path):
    """Line and column, both from 1 and counted in bytes, that pkg/location gives path: after the name of a property,
    at the item of an array."""
    text, at = data.decode("latin-1"), 0  # one character per byte
    decoder, space = json.JSONDecoder(), re.compile(r"[ \t\r\n]*")

    def skip(i):
        return space.match(text, i).end()

    at = offset = skip(0)
    for name, index in re.findall(r"\.([A-Za-z_]\w*)|\[(\d+)\]", path):
        at = skip(at) + 1  # past the { or [
        position = 0
        while True:
            at = skip(at)
            if name:
                key, end = decoder.raw_decode(text, at)
                at = skip(skip(end) + 1)  # past the colon
                found, offset = key == name, end
            else:
                found, offset = position == int(index), at
            if found:
                break
            at = skip(decoder.raw_decode(text, at)[1])
            if text[at] != ",":
                raise ValueError(f"no {path}")
            at, position = at + 1, position + 1
    before = text[:offset]
    return before.count("\n") + 1, offset - before.rfind("\n")


def key(side, severity, code, message_id, expression, diagnostics, at, source):
    return side, severity, code, message_id, tuple(expression), diagnostics, at, source


def predicted(rows, file):
    """The lines that the values of one file add and remove."""
    data = source_of(file).read_bytes()
    changes = collections.Counter()
    for row in rows:
        value, path = row["value"], row["path"]
        at = location(data, path)
        shown = value
        if len(value.encode()) > 50:
            shown = value.encode()[:47].decode(errors="ignore") + "..."
        changes[key("added", "error", "value", "TYPE_INVALID_FORMAT", [path],
                    f"Value '{shown}' does not match expected format for type code", at, "")] += 1
        # The warning of a control character is not given beside the error.
        control = ", ".join(f"U+{ord(c):04X}" for c in sorted(set(value)) if c < " " and c not in "\t\n\r")
        if control:
            changes[key("removed", "warning", "invalid", "TYPE_STRING_CONTROL_CHARACTER", [path],
                        f"String contains control characters, which it should not: {control}", at, "")] += 1
    return changes


def finding(side, record):
    at = record.get("location")
    return key(side, record.get("severity", ""), record.get("code", ""), record.get("messageId", ""),
               record.get("expression") or [], record.get("diagnostics", ""),
               (at["Line"], at["Column"]) if at else None, record.get("source", ""))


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
    codes = pathlib.Path(sys.argv[2]) if len(sys.argv) > 2 else HERE / "published-codes.jsonl"
    manifest = pathlib.Path(sys.argv[3]) if len(sys.argv) > 3 else REPOSITORY / "testdata/m12-slice-scoping/corpus.json"
    packages = pathlib.Path(sys.argv[4]) if len(sys.argv) > 4 else pathlib.Path.home() / ".fhir/packages"
    groups = [g["name"] for g in json.loads(manifest.read_text())["groups"]]

    listed = collections.defaultdict(list)  # (group, file as an output names it) -> rows of the list
    for line in codes.read_text().splitlines():
        row = json.loads(line)
        file = str(packages / row["file"]) if row["source"] == "packages" else f"{row['source']}/{row['file']}"
        for group in row["compare_baseline"]:
            listed[group, file].append(row)

    failures = [f"{g}: predicted, but not a group of the manifest" for g in sorted({g for g, _ in listed}) if g not in groups]
    report = work / "same-report.md"
    if not report.is_file():
        sys.exit(f"no {report}: FAIL")
    text = report.read_text()
    counted = {name: (int(files), int(lines)) for name, files, lines in SUMMARY.findall(text)}
    failures += [f"{name}: failed to run" for name in re.findall(r"^## (\S+): FAILED TO RUN", text, re.M)]
    total, wanted = 0, 0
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

        # Of byte-identical files only one is validated (groupFiles): the prediction is the one of the file kept.
        want = {}
        for (g, file), rows in sorted(listed.items()):
            if g != group:
                continue
            if file in files:
                want[file] = predicted(rows, file)
                continue
            data = source_of(file).read_bytes()
            twins = [f for f in files if source_of(f).is_file() and source_of(f).read_bytes() == data]
            if not any((group, f) in listed for f in twins):
                failures.append(f"{group}: {file}: predicted, not in the output, and no identical file of it is predicted")

        before = collections.Counter(line for line, _ in base)
        after = collections.Counter(line for line, _ in head)
        got = collections.defaultdict(collections.Counter)
        for side, difference in (("added", after - before), ("removed", before - after)):
            for line, count in difference.items():
                record = json.loads(line)
                got[record["file"]][finding(side, record)] += count
        for file in sorted(set(got) | set(want)):
            expected = want.get(file, collections.Counter())
            total += sum(got[file].values())
            wanted += sum(expected.values())
            for what, difference in (("not predicted", got[file] - expected), ("predicted, not found", expected - got[file])):
                failures += [f"{group}: {file}: {what}: {count} x {k}" for k, count in sorted(difference.items(), key=repr)]
    for failure in failures:
        print(failure)
    print(f"{len(groups)} groups, {total} lines added or removed, {wanted} predicted: {'FAIL' if failures else 'ok'}")
    sys.exit(1 if failures else 0)


if __name__ == "__main__":
    main()
