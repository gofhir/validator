#!/usr/bin/env python3
"""Check that what `make compare-baseline BASE=<ref>` finds different is what ADR-018 predicts (#315).

    work=$(mktemp -d)
    go run ./internal/tools/hl7diff same -baseline <ref> -heavy -work "$work"; \
    python3 -I same.py [--increment A] "$work" [corpus.json [FHIR package cache]]

The first command is `make compare-baseline` with a work directory of its own: give it a new empty one, so that no
output of an earlier run is taken for this one's. The directory holds the report, corpusrun-head, built as the run
starts, and for each group <group>/same-base.jsonl and <group>/same-head.jsonl. --increment A is the commit without
the added contexts. Each extension's contexts are those of the one definition the registry chooses among the editions
a group loads.

The target fails when a group does not run, but also when the outputs differ, as they should here; so the run is
checked first: the report names every group, none failed, it is not older than the outputs, and each output is whole
JSON lines, has no failure record and no exception, has the files and lines that the report counts, and every file of
it is of this repository or of the package cache. Then the head of each group has to be, as a multiset of lines, its
base with the context errors the change allows taken out (baseline.py: after) and ", Element" at the end of the names
of a DomainResource root; a file left with no issue has its marker line. Anything else, an invariant or a slice that a
context error hid included, is reported and fails (exit 1).
"""
import collections
import importlib.util
import json
import pathlib
import re
import sys
import tarfile

HERE = pathlib.Path(__file__).resolve().parent
REPOSITORY = HERE.parents[3]
SUMMARY = re.compile(r"^(?:## )?(\S+): (?:identical|\d+ lines differ) \((\d+) files, (\d+)", re.M)
RELEASES = {"4.0.1": "r4", "4.3.0": "r4b", "5.0.0": "r5"}

sys.dont_write_bytecode = True
spec = importlib.util.spec_from_file_location("baseline", HERE / "baseline.py")
baseline = importlib.util.module_from_spec(spec)
spec.loader.exec_module(baseline)


def package_of(files):
    """A package from its files (name within package/ -> data): its manifest and its extension definitions."""
    manifest = files.get("package.json") or {}
    return {**manifest, "definitions": [d for _, d in sorted(files.items())
                                        if isinstance(d, dict) and d.get("type") == "Extension" and d.get("url")
                                        and d.get("resourceType") == "StructureDefinition"]}


def archive(path):
    files = {}
    with tarfile.open(path) as tar:
        for member in tar:
            name = member.name.removeprefix("./")
            if name.count("/") == 1 and re.fullmatch(r"package/(?!\._).*\.json", name):
                files[name.removeprefix("package/")] = json.loads(tar.extractfile(member).read().decode("utf-8-sig"))
    return package_of(files)


def cached(cache, name, version):
    folder = cache / f"{name}#{version}" / "package"
    if not folder.is_dir():
        return None
    files = [folder / "package.json", *folder.glob("StructureDefinition-*.json")]
    return package_of({f.name: json.loads(f.read_text(encoding="utf-8-sig")) for f in files})


def satisfied(versions, wanted):
    """Whether a version loaded is the one a dependency declares (1.0.x is any patch)."""
    return any(v == wanted or wanted.endswith(".x") and v.startswith(wanted[:-1]) for v in versions)


def packages_of(group, cache):
    """The packages a group loads, in load order: the embedded ones, those asked for, then their dependencies."""
    version = group.get("version") or "4.0.1"
    loaded = [archive(p) for p in sorted((REPOSITORY / "pkg/specs" / RELEASES[version]).glob("*.tgz"))]
    base = len(loaded)
    loaded += [p for p in (cached(cache, *i.split("#")) for i in group.get("igs", [])) if p]
    loaded += [archive(REPOSITORY / f) for f in group.get("packageFiles", [])]
    have = collections.defaultdict(list)
    for package in loaded:
        have[package.get("name")].append(package.get("version"))
    pending = [d for p in loaded[base:] for d in sorted((p.get("dependencies") or {}).items())]
    while pending:
        name, wanted = pending.pop(0)
        if satisfied(have[name], wanted):
            continue
        have[name].append(wanted)
        package = cached(cache, name, wanted)
        if package and str(package.get("type", "")).lower() not in ("fhir.core", "core"):
            loaded.append(package)
            pending += sorted((package.get("dependencies") or {}).items())
    return loaded


def version_key(version):
    """internal/versionorder.Less: no version, then the versions that are not semver, then semver."""
    version, _, build = version.partition("+")
    release, dash, pre = version.partition("-")
    part = lambda p: (0, int(p), p) if p.isdigit() else (1, 0, p)
    parts = lambda text: [part(p) for p in text.split(".")]
    semver = len(release.split(".")) in (2, 3) and all(p.isdigit() for p in release.split("."))
    return bool(version), semver, parts(release), not dash, parts(pre), build


def choose(packages, fhir_version):
    """url -> the definition the registry resolves it to: the publisher's rather than the R4 or R4B specification
    packages' copy, then the one for the FHIR version validated, then the latest version, then the first loaded."""
    canonical = lambda p: (p.get("url") or p.get("canonical") or "").rstrip("/")
    specification = lambda p: str(p.get("type", "")).lower() in ("fhir.core", "core", "fhir.examples", "fhir.expansions")
    publishers = [canonical(p) for p in packages if not specification(p) and canonical(p)]
    under = lambda url, base: bool(base) and url.startswith(base + "/")
    best = {}
    for package in packages:
        carrier = specification(package) and package.get("version") in ("4.0.1", "4.3.0")
        for sd in package["definitions"]:
            url = sd["url"]
            copy = carrier and not under(url, canonical(package)) and any(under(url, c) for c in publishers)
            own = sd.get("fhirVersion") or fhir_version
            rank = 2 if own == fhir_version else int(own.rsplit(".", 1)[0] == fhir_version.rsplit(".", 1)[0])
            key = (not copy, rank, version_key(sd.get("version") or ""))
            if url not in best or key > best[url][0]:
                best[url] = key, sd
    return {url: sd for url, (_, sd) in best.items()}


def stale(work):
    """What in the work directory is not of the run of its report: the run builds corpusrun-head as it starts."""
    start, report = work / "corpusrun-head", work / "same-report.md"
    if not start.is_file():
        return [f"no {start.name}: when the run started is not known"]
    since = start.stat().st_mtime
    old = [p for p in [report, *work.glob("*/same-*.jsonl")] if p.stat().st_mtime < since]
    return [f"{p.relative_to(work)} is older than the run: give it a new empty -work directory" for p in old]


def read(path, roots, problems):
    """The records of an output; None if it is not a whole one."""
    if not path.is_file():
        problems.append(f"no {path.name}")
        return None
    data = path.read_bytes()
    if not data.endswith(b"\n"):
        problems.append(f"{path.name} is empty or its last line is cut")
        return None
    records = []
    for number, line in enumerate(data[:-1].split(b"\n"), 1):
        try:
            record = json.loads(line)
            file = pathlib.Path(record["file"])
        except (ValueError, KeyError, TypeError):
            problems.append(f"{path.name}: line {number} is no record")
            return None
        if "failure" in record:
            problems.append(f"{path.name}: {record['file']} was not validated: {record['failure']}")
        if record.get("code") == "exception":
            problems.append(f"{path.name}: {record['file']}: exception: {record.get('diagnostics')}")
        whole = (file if file.is_absolute() else REPOSITORY / file).resolve()
        if not any(whole.is_relative_to(root) for root in roots):
            problems.append(f"{path.name}: {record['file']} is of another root")
        records.append(record)
    return records


def line_of(record):
    return json.dumps(record, sort_keys=True)


def predicted(records, contexts, added):
    """The head's lines, from the base's."""
    out, left, files = collections.Counter(), set(), set()
    for record in records:
        files.add(record["file"])
        if record.get("messageId") == "EXTENSION_INVALID_CONTEXT" and record.get("severity") == "error":
            text = baseline.after(record["diagnostics"], contexts, added)
            if text is None:
                continue
            record = {**record, "diagnostics": text}
        left.add(record["file"])
        out[line_of(record)] += 1
    for file in files - left:
        out[line_of({"file": file})] += 1
    return out


def main():
    arguments = sys.argv[1:]
    increment = "AB"
    if arguments[:1] == ["--increment"]:
        increment, arguments = arguments[1], arguments[2:]
    if not 1 <= len(arguments) <= 3 or increment not in ("A", "AB"):
        sys.exit(__doc__)
    work = pathlib.Path(arguments[0]).resolve()
    manifest = pathlib.Path(arguments[1]) if len(arguments) > 1 else REPOSITORY / "testdata/m12-slice-scoping/corpus.json"
    cache = (pathlib.Path(arguments[2]) if len(arguments) > 2 else pathlib.Path.home() / ".fhir/packages").resolve()
    groups = json.loads(manifest.read_text())["groups"]

    report = work / "same-report.md"
    if not report.is_file():
        sys.exit(f"no {report}: FAIL")
    text = report.read_text()
    counted = {name: (int(files), int(lines)) for name, files, lines in SUMMARY.findall(text)}
    failures = [f"{name}: failed to run" for name in re.findall(r"^## (\S+): FAILED TO RUN", text, re.M)]
    failures += stale(work)
    removed = added_lines = 0
    for group in groups:
        name, problems = group["name"], []
        base = read(work / name / "same-base.jsonl", (REPOSITORY, cache), problems)
        head = read(work / name / "same-head.jsonl", (REPOSITORY, cache), problems)
        if name not in counted:
            problems.append("the report has no count of it")
        if base is None or head is None or name not in counted:
            failures += [f"{name}: {p}" for p in problems]
            continue
        if any((work / name / f"same-{side}.jsonl").stat().st_mtime > report.stat().st_mtime for side in ("base", "head")):
            problems.append("an output is newer than the report")
        files = {r["file"] for r in base}
        if files != {r["file"] for r in head}:
            problems.append("the base and the head do not have the same files")
        n, lines = counted[name]
        if (len(files), len(base)) != (n, lines):
            problems.append(f"{len(files)} files and {len(base)} base lines, the report counts {n} and {lines}")
        failures += [f"{name}: {p}" for p in problems]

        version = group.get("version") or "4.0.1"
        chosen = choose(packages_of(group, cache), version)
        want = predicted(base, *baseline.tables(chosen, version, increment == "AB"))
        got = collections.Counter(line_of(r) for r in head)
        before = collections.Counter(line_of(r) for r in base)
        removed += sum((before - got).values())
        added_lines += sum((got - before).values())
        for what, difference in (("not predicted", got - want), ("predicted, not found", want - got)):
            failures += [f"{name}: {what}: {count} x {line}" for line, count in sorted(difference.items())]
    for failure in failures:
        print(failure)
    print(f"{len(groups)} groups, {removed} lines removed, {added_lines} added: {'FAIL' if failures else 'ok'}")
    sys.exit(1 if failures else 0)


if __name__ == "__main__":
    main()
