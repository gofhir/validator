#!/usr/bin/env python3
"""Made-up cases for the checks of baseline.py, compare.py and same.py: python3 -I cases.py (exit 1 if one fails)."""
import importlib.util
import os
import pathlib
import sys
import tempfile

sys.dont_write_bytecode = True
HERE = pathlib.Path(__file__).resolve().parent


def load(name):
    spec = importlib.util.spec_from_file_location(name, HERE / f"{name}.py")
    module = importlib.util.module_from_spec(spec)
    spec.loader.exec_module(module)
    return module


baseline, compare, same = load("baseline"), load("compare"), load("same")
URL = baseline.CORE + "structuredefinition-standards-status"


def sd(version, *contexts, url=URL, fhir="4.0.1", **extra):
    return {"url": url, "version": version, "fhirVersion": fhir,
            "context": [{"type": t, "expression": e, **extra} for t, e in contexts]}


def refused(call, *args):
    try:
        call(*args)
    except SystemExit:
        return True
    return False


core = {"type": "fhir.core", "version": "4.0.1", "url": "http://hl7.org/fhir",
        "definitions": [sd("4.0.1", ("element", "Element"))]}
later = {"type": "IG", "version": "5.2.0", "url": "http://hl7.org/fhir/extensions",
         "definitions": [sd("5.2.0", ("element", "CanonicalResource"))]}
message = "Extension '" + URL + "' is not allowed in context 'Patient, DomainResource, Resource'"

# The one definition chosen decides, whatever another edition allows and whatever is loaded first.
for packages in ([core, later], [later, core]):
    assert baseline.after(message, *baseline.tables(same.choose(packages, "4.0.1"), "4.0.1", True)) is not None
assert baseline.after(message, *baseline.tables(same.choose([core], "4.0.1"), "4.0.1", True)) is None
# An edition for the version validated comes before a later one for another.
r5 = {**later, "definitions": [sd("5.2.0", ("element", "CanonicalResource"), fhir="5.0.0")]}
assert same.choose([core, r5], "4.0.1")[URL]["version"] == "4.0.1"
# A context is of its type: an extension context Element is not the element context.
typed = same.choose([{**core, "definitions": [sd("4.0.1", ("extension", "Element"))]}], "4.0.1")
assert baseline.after(message, *baseline.tables(typed, "4.0.1", True)) is not None
# The errata apply only where the published context is the defective one, in its releases.
name = baseline.CORE + "elementdefinition-bindingName"
published = sd("4.3.0", ("element", "ElementDefinition.binding"), url=name, fhir="4.3.0")
assert baseline.additions(published, "4.3.0") == {"OperationDefinition.parameter.binding"}
for other in (sd("1", ("fhirpath", "ElementDefinition.binding"), url=name, fhir="4.3.0"),
              sd("1", ("element", "ElementDefinition.binding"), ("element", "Patient"), url=name, fhir="4.3.0"),
              sd("1", ("element", "ElementDefinition.binding"), url=name, fhir="4.3.0", extension=[]),
              sd("1", ("element", "ElementDefinition.binding"), url=name, fhir="4.0.1"),
              sd("1", ("element", "ElementDefinition.binding"), url=name, fhir="5.0.0")):
    assert not baseline.additions(other, "4.3.0"), other

# Versions order as internal/versionorder.Less does.
order = ["", "2018-08-12", "3.0.1-ballot", "3.0.1", "4.0.1", "11.0.0"]
assert sorted(order[::-1], key=same.version_key) == order

# One marker for a clean file, none for a file with issues.
issue, marker = {"file": "f", "severity": "error"}, {"file": "f"}
for records, ok in (([marker], True), ([issue, issue], True), ([marker, marker], False), ([issue, marker], False),
                    ([], False), ([marker, {"file": "g"}], False)):
    assert refused(baseline.complete, records, {"f"}) != ok, records

# The slices named are a multiset.
hl7 = lambda names: compare.subject("several slices", "Profile p|1, Element matches more than one slice - " + names)
here = lambda names: compare.subject("several slices", "Element matches more than one slice of 'Bundle.entry': " + names)
assert hl7("a, b") == here("b, a") != here("a, a") and here("a, a") != here("a")

# An output older than the run, or a run whose start is not known, is refused.
with tempfile.TemporaryDirectory() as tmp:
    work = pathlib.Path(tmp)
    (work / "g").mkdir()
    files = [work / "g/same-base.jsonl", work / "corpusrun-head", work / "g/same-head.jsonl", work / "same-report.md"]
    for at, file in enumerate(files):
        file.write_text("")
        os.utime(file, (1000 + at, 1000 + at))
    assert len(same.stale(work)) == 1 and "same-base" in same.stale(work)[0]
    os.utime(files[0], (1002, 1002))
    assert not same.stale(work)
    files[1].unlink()
    assert same.stale(work)
print("cases: ok")
