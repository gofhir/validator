#!/usr/bin/env python3
"""Every error of published definitions, before and after ADR-018 (#315), as multisets.

    go build -tags basepackages -o <dir>/after ./internal/tools/corpusrun     # here
    go build -tags basepackages -o <dir>/before ./internal/tools/corpusrun    # at the commit before this change
    python3 -I baseline.py [--sample N] --before <dir>/before --a <dir>/after-A [--ab <dir>/after] [configuration ...]

A row is (file, message ID, whole diagnostics, every path), all errors, uncut. The rows after increment A, and after A and B, are
predicted from the rows before and from the contexts the definitions publish, and compared with what each binary gives.
Only two changes are predicted: rows that go, and ", Element" at the end of the names of a DomainResource root. It
fails (exit 1) if a row differs, if a validation fails or gives an issue of code `exception`, or if an input has no
line in the output, which corpusrun writes whole or not at all. The packages are read from the package cache.
--sample N takes every Nth file of the examples.
"""
import argparse
import collections
import glob
import json
import os
import re
import subprocess
import sys
import tempfile

CACHE = os.path.expanduser("~/.fhir/packages/")
CORE = "http://hl7.org/fhir/StructureDefinition/"
R4_CORE_ONLY = "hl7.fhir.r4.core#4.0.1,hl7.terminology.r4#7.0.1"
# name: (FHIR version, examples, arguments, the packages whose extension definitions are validated with)
CONFIGURATIONS = {
    "r4b": ("4.3.0", "hl7.fhir.r4b.examples#4.3.0", [], ["hl7.fhir.r4b.core#4.3.0"]),
    "r4": ("4.0.1", "hl7.fhir.r4.examples#4.0.1", [], ["hl7.fhir.r4.core#4.0.1", "hl7.fhir.uv.extensions.r4#5.2.0"]),
    "r4-coreonly": ("4.0.1", "hl7.fhir.r4.examples#4.0.1", ["-base-package", R4_CORE_ONLY],
                    ["hl7.fhir.r4.core#4.0.1"]),
    "r4-tools": ("4.0.1", "hl7.fhir.r4.examples#4.0.1", ["-package", "hl7.fhir.uv.tools.r4#1.3.1"],
                 ["hl7.fhir.r4.core#4.0.1", "hl7.fhir.uv.extensions.r4#5.2.0"]),
    "r5": ("5.0.0", "hl7.fhir.r5.examples#5.0.0", [], ["hl7.fhir.uv.extensions.r5#5.2.0"]),
}
# url -> (the context R4 and R4B publish, the contexts ADR-004 adds, the releases it adds them in)
ERRATA = {CORE + "structuredefinition-fhir-type": ("ElementDefinition.type.code", {"ElementDefinition.type"},
                                                  ("4.0", "4.3")),
          CORE + "structuredefinition-normative-version": ("StructureDefinition",
                                                           {"CanonicalResource", "ElementDefinition"}, ("4.0", "4.3")),
          CORE + "elementdefinition-bindingName": ("ElementDefinition.binding",
                                                   {"OperationDefinition.parameter.binding"}, ("4.3",))}
NOT_ALLOWED = re.compile(r"Extension '([^']+)' is not allowed in context '([^']*)'")


def additions(sd, version):
    """The contexts increment B adds to a definition: ADR-004 adds them for R4 and R4B (bindingName's for R4B alone),
    only to a definition that publishes exactly the defective context, with nothing but its type and expression."""
    release = (sd.get("fhirVersion") or version).rsplit(".", 1)[0]
    published, added, releases = ERRATA.get(sd["url"], ("", set(), ()))
    return added if release in releases and sd.get("context") == [{"type": "element", "expression": published}] else set()


def tables(chosen, version, with_b):
    """From the definition chosen for each url: the element contexts it publishes, and those B adds to it."""
    contexts = {url: {c["expression"] for c in sd.get("context") or [] if c["type"] == "element"}
                for url, sd in chosen.items()}
    return contexts, {url: additions(sd, version) for url, sd in chosen.items()} if with_b else {}


def complete(records, files):
    """Every file has its lines: exactly one marker, a line with the file alone, if it has no issue, and none if it
    has."""
    markers, issues = collections.Counter(), collections.Counter()
    for record in records:
        (markers if set(record) == {"file"} else issues)[record["file"]] += 1
    wrong = sorted(f for f in set(files) | set(markers) | set(issues)
                   if f not in files or markers[f] != (0 if issues[f] else 1))
    if wrong:
        sys.exit(f"not completed: {wrong[:5]}")


def run(binary, version, args, files):
    """The error rows. Every input has its lines, and none is a failure or an exception."""
    rows, records = collections.Counter(), []
    with tempfile.TemporaryDirectory() as tmp:
        for start in range(0, len(files), 1500):
            out = os.path.join(tmp, f"{start}.jsonl")
            process = subprocess.run([binary, "-version", version, *args, "-out", out, *files[start:start + 1500]],
                                     capture_output=True, text=True)
            if process.returncode != 0:
                sys.exit(f"exit {process.returncode}\n{process.stderr[-800:]}")
            with open(out, encoding="utf-8") as f:
                for line in f:
                    issue = json.loads(line)
                    if "failure" in issue or issue.get("code") == "exception":
                        sys.exit(f"{issue['file']}: {issue.get('failure') or issue['diagnostics']}")
                    records.append(issue)
                    if issue.get("severity") in ("error", "fatal"):
                        rows[os.path.basename(issue["file"]), issue.get("messageId", ""), issue["diagnostics"],
                             tuple(issue.get("expression") or [])] += 1
    complete(records, set(files))
    return rows


def after(diagnostics, contexts, added):
    """What a context error of before the change is after it: None if it goes."""
    m = NOT_ALLOWED.match(diagnostics)
    if not m:
        return diagnostics
    url, names = m[1], m[2].split(", ")
    if "DomainResource" in names:  # only a DomainResource's root has it among its names
        names.append("Element")
        diagnostics = diagnostics.replace(m[2], ", ".join(names))
        if "Element" in contexts.get(url, ()):
            return None
    if added.get(url, set()) & set(names):
        return None
    return diagnostics


def predict(rows, contexts, added):
    out = collections.Counter()
    for (name, message_id, diagnostics, paths), count in rows.items():
        text = after(diagnostics, contexts, added)
        if text is not None:
            out[name, message_id, text, paths] += count
    return out


def context_rows(rows):
    return collections.Counter({k: n for k, n in rows.items() if NOT_ALLOWED.match(k[2])})


def files_of(rows):
    return len({k[0] for k in rows})


def main():
    parser = argparse.ArgumentParser()
    parser.add_argument("--before", required=True)
    parser.add_argument("--a", required=True, help="the binary with increment A")
    parser.add_argument("--ab", help="the binary with increments A and B")
    parser.add_argument("--sample", type=int, default=1)
    parser.add_argument("configurations", nargs="*", default=list(CONFIGURATIONS))
    options = parser.parse_args()
    different = 0
    for name in options.configurations:
        version, examples, args, definitions = CONFIGURATIONS[name]
        chosen = {}  # of the editions, the later package's: the one the registry prefers here
        for package in definitions:
            for file in glob.glob(CACHE + package + "/package/StructureDefinition-*.json"):
                with open(file, encoding="utf-8-sig") as f:
                    sd = json.load(f)
                if sd.get("type") == "Extension":
                    chosen[sd["url"]] = sd
        files = sorted(glob.glob(CACHE + examples + "/package/[A-Z]*.json"))[::options.sample]
        if not files or not chosen:
            sys.exit(f"{name}: no files or no definitions in the package cache")
        before = run(options.before, version, args, files)
        print(f"{name}: files {len(files)}, error rows {sum(before.values())}; context rows (files) before "
              f"{sum(context_rows(before).values())} ({files_of(context_rows(before))})")
        increments = [("A", options.a, False)] + ([("A+B", options.ab, True)] if options.ab else [])
        for increment, binary, with_b in increments:
            got, want = run(binary, version, args, files), predict(before, *tables(chosen, version, with_b))
            more, less = got - want, want - got
            different += bool(more or less)
            verdict = "equal to the prediction" if not more and not less else \
                f"DIFFERENT: +{sum(more.values())} {list(more)[:3]} -{sum(less.values())} {list(less)[:3]}"
            left = collections.Counter()
            for key, count in context_rows(got).items():
                left[NOT_ALLOWED.match(key[2])[1].split("/")[-1]] += count
            print(f"   {increment}: {verdict} | context rows (files) {sum(context_rows(got).values())} "
                  f"({files_of(context_rows(got))}) | rows removed {sum(before.values()) - sum(got.values())} | files "
                  f"with any error {files_of(before)} -> {files_of(got)} | left {dict(left)}", flush=True)
    print(f"completed {len(options.configurations)} configurations; different: {different}")
    sys.exit(1 if different else 0)


if __name__ == "__main__":
    main()
