#!/usr/bin/env python3
"""Compare this library with the saved outcomes of the HL7 validator 7.0.11 (#315, ADR-018).

    go build -o <dir>/gofhir-validator ./cmd/gofhir-validator
    python3 -I compare.py <dir>/gofhir-validator

hl7.jsonl holds, for each file and version, a completion record and every error of `validator_cli -tx n/a`:
  - "matrix": the files of probes/, each with every extension of matrix_definitions() at one position, in R4, R4B
    and R5;
  - "315": the files of probes-315/, in R4, with the definitions of probe_definitions() and hl7.fhir.cl.clcore#1.9.2,
    which has to be in the package cache.
The two are compared by file, version, path, kind of finding, extension or slice, and count. The differences are the
ones declared below: any other one, or a declared one that no longer happens, fails the comparison (exit 1). So does a
probe whose HL7 completion record or result here is missing or repeated, a record whose count of errors is not that of
the errors listed, and an issue of code `exception` here.
"""
import collections
import io
import json
import pathlib
import re
import subprocess
import sys
import tarfile
import tempfile

HERE = pathlib.Path(__file__).resolve().parent
CORE = "http://hl7.org/fhir/StructureDefinition/"
P309 = "http://example.org/p309/StructureDefinition/"
P315 = "http://example.org/p315/StructureDefinition/"
RELEASES = (("4.0.1", "r4"), ("4.3.0", "r4b"), ("5.0.0", "r5"))

CONTEXT = "context"
INVARIANT = "context invariant"

# The ID of each validator for the same finding.
HL7_KINDS = {
    "Extension_EXTP_Context_Wrong": CONTEXT,
    "Profile_EXT_Not_Here": INVARIANT,
    "Validation_VAL_Profile_NotSlice": "no slice",
    "Validation_VAL_Profile_MatchMultiple": "several slices",
    "Validation_VAL_Profile_Minimum_SLICE": "slice minimum",
    "Validation_VAL_Profile_Maximum": "slice maximum",
    "Terminology_TX_Code_ValueSet": "binding without code",
    CORE + "Patient#pat-1": "pat-1",
}
# The output of the CLI has no message ID: the template of each diagnostic identifies it.
OWN_KINDS = (
    (r"Extension '[^']+' is not allowed in context ", CONTEXT),
    (r"Extension '[^']+' is not allowed here: its context invariant ", INVARIANT),
    (r"Element does not match any defined slice ", "no slice"),
    (r"Element matches more than one slice ", "several slices"),
    (r"Minimum cardinality of '[^']+:[^']+' is ", "slice minimum"),
    (r"Maximum cardinality of '[^']+:[^']+' is ", "slice maximum"),
    (r"No code provided, and a code is required ", "binding without code"),
    (r"Constraint failed: pat-1:", "pat-1"),
)

# The matrix: name of the extension -> its contexts.
MATRIX = {
    "el-element": [("element", "Element")], "el-base": [("element", "Base")],
    "el-resource": [("element", "Resource")], "el-domainresource": [("element", "DomainResource")],
    "el-canonical": [("element", "CanonicalResource")], "el-backbone": [("element", "BackboneElement")],
    "el-datatype": [("element", "DataType")], "el-patient": [("element", "Patient")],
    "el-humanname": [("element", "HumanName")], "el-contact": [("element", "Patient.contact")],
    "el-contactname": [("element", "Patient.contact.name")], "el-pname": [("element", "Patient.name")],
    "el-given": [("element", "HumanName.given")], "el-pnamegiven": [("element", "Patient.name.given")],
    "el-birthdate": [("element", "Patient.birthDate")], "el-date": [("element", "date")],
    "el-string": [("element", "string")], "el-extension": [("element", "Extension")],
    "el-extvalue": [("element", "Extension.value[x]")],
    "x-outer": [("extension", P309 + "outer")], "x-outer-part": [("extension", P309 + "outer#part")],
    "p-birthdate": [("fhirpath", "Patient.birthDate")], "p-contactname": [("fhirpath", "Patient.contact.name")],
    "p-given": [("fhirpath", "Patient.name.given")], "p-nonroot": [("fhirpath", "descendants()")],
}


def definition(base_url, name, version, typ, base, derivation, kind, elements, **more):
    return {"resourceType": "StructureDefinition", "id": name, "url": base_url + name, "version": "1.0.0",
            "name": "P" + name.replace("-", ""), "status": "active", "fhirVersion": version, "kind": kind,
            "abstract": False, **more, "type": typ, "baseDefinition": base, "derivation": derivation,
            "differential": {"element": elements}}


def extension(base_url, name, version, contexts, **more):
    return definition(base_url, name, version, "Extension", CORE + "Extension", "constraint", "complex-type", [
        {"id": "Extension", "path": "Extension"},
        {"id": "Extension.url", "path": "Extension.url", "fixedUri": base_url + name},
        {"id": "Extension.value[x]", "path": "Extension.value[x]", "type": [{"code": "string"}]},
    ], context=[{"type": t, "expression": e} for t, e in contexts], **more)


def matrix_definitions(version):
    out = [extension(P309, name, version, contexts) for name, contexts in MATRIX.items()]
    outer = extension(P309, "outer", version, [("element", "Patient")])
    outer["differential"]["element"] = [
        {"id": "Extension", "path": "Extension"},
        {"id": "Extension.extension:part", "path": "Extension.extension", "sliceName": "part", "min": 0, "max": "*"},
        {"id": "Extension.extension:part.url", "path": "Extension.extension.url", "fixedUri": "part"},
        {"id": "Extension.extension:part.value[x]", "path": "Extension.extension.value[x]", "type": [{"code": "string"}]},
        {"id": "Extension.url", "path": "Extension.url", "fixedUri": P309 + "outer"},
    ]
    return out + [outer, extension(P309, "plain", version, [("element", "Patient")])]


def probe_definitions():
    def ext(name, contexts, invariant=None):
        more = {"contextInvariant": invariant} if invariant else {}
        return extension(P315, name, "4.0.1", [("element", c) for c in contexts], **more)

    def profile(name, element):
        return definition(P315, name, "4.0.1", "Patient", CORE + "Patient", "constraint", "resource", [
            {"id": "Patient", "path": "Patient"}, {"id": "Patient." + element, "path": "Patient." + element, "min": 1}])

    def bundle(name, rules):
        elements = [{"id": "Bundle", "path": "Bundle"}, {"id": "Bundle.entry", "path": "Bundle.entry", "slicing": {
            "discriminator": [{"type": "profile", "path": "resource"}], "rules": rules}}]
        for slice_name, of, low, high in (("a", "pa", 1, "1"), ("b", "pb", 0, "*")):
            elements.append({"id": f"Bundle.entry:{slice_name}", "path": "Bundle.entry", "sliceName": slice_name,
                             "min": low, "max": high})
            elements.append({"id": f"Bundle.entry:{slice_name}.resource", "path": "Bundle.entry.resource",
                             "type": [{"code": "Patient", "profile": [P315 + of]}]})
        return definition(P315, name, "4.0.1", "Bundle", CORE + "Bundle", "constraint", "resource", elements)

    return [ext("any", ["Element"]), ext("mixed", ["Patient.name", "Element"]),
            ext("mixedrev", ["Element", "Patient.name"]), ext("nameonly", ["Patient.name"]),
            ext("inv-ok", ["Element"], ["gender.exists()"]),
            ext("mixed-inv", ["Observation", "Element"], ["gender.exists()"]),
            profile("pa", "gender"), profile("pb", "birthDate"), bundle("closed", "closed"), bundle("open", "open")]


def package(directory, name, version, definitions):
    """The definitions as a .tgz the CLI loads."""
    files = {"package/package.json": {"name": name, "version": "1.0.0", "type": "IG", "canonical": "http://example.org",
                                      "fhirVersions": [version], "dependencies": {}}}
    files.update({f"package/StructureDefinition-{d['id']}.json": d for d in definitions})
    path = pathlib.Path(directory) / f"{name}.tgz"
    with tarfile.open(path, "w:gz") as tar:
        for file, content in files.items():
            data = json.dumps(content).encode()
            info = tarfile.TarInfo(file)
            info.size = len(data)
            tar.addfile(info, io.BytesIO(data))
    return str(path)


def normalized(path):
    """HL7's location as this library writes it; a slice's cardinality is at the list's owner, as HL7 reports it."""
    path = re.sub(r"/\*.*?\*/", "", path)
    path = re.sub(r"value\.ofType\((\w+)\)", lambda m: "value" + m[1][0].upper() + m[1][1:], path)
    return re.sub(r"\.\w+:\w+$", "", path)


def subject(kind, text):
    """The extension a context finding is about, or the slices a slicing finding names, each as often as it does."""
    if kind in (CONTEXT, INVARIANT):
        m = re.search(r"StructureDefinition/([\w-]+)", text)
    elif kind in ("slice minimum", "slice maximum"):
        m = re.search(r"\b[A-Z]\w*(?:\.\w+)+:([\w-]+)", text)
    elif kind == "several slices":
        m = re.search(r"(?:slice - |slice of '[^']+': )([\w-]+(?:, [\w-]+)*)$", text)
    else:
        return ""
    if not m:
        sys.exit(f"no extension or slice in: {text}")
    return ", ".join(sorted(m[1].split(", ")))


def expected_files():
    """Every probe in every version it is run in."""
    probes = lambda folder: [p.stem for p in (HERE / folder).glob("*.json")]
    return collections.Counter([("matrix", probe, version) for version, _ in RELEASES for probe in probes("probes")]
                               + [("315", probe, "4.0.1") for probe in probes("probes-315")])


def same_files(who, done):
    want = expected_files()
    if done != want:
        sys.exit(f"{who}: missing {sorted(want - done)}, repeated or unknown {sorted(done - want)}: FAIL")


def hl7_findings():
    found, done, counted, listed = collections.Counter(), collections.Counter(), {}, collections.Counter()
    for line in (HERE / "hl7.jsonl").read_text().splitlines():
        issue = json.loads(line)
        key = issue["group"], issue["probe"], issue["version"]
        if issue.get("done"):
            done[key] += 1
            counted[key] = issue["errors"]
            continue
        listed[key] += 1
        kind = HL7_KINDS.get(issue["id"], issue["id"])
        found[(*key, normalized(issue["path"]), kind, subject(kind, issue["text"]))] += 1
    same_files("hl7.jsonl", done)
    wrong = sorted(k for k in set(counted) | set(listed) if counted.get(k) != listed[k])
    if wrong:
        sys.exit(f"hl7.jsonl: the errors listed are not those counted: {wrong}: FAIL")
    return found


def own_findings(binary, group, folder, version, args):
    found, done = collections.Counter(), collections.Counter()
    probes = sorted((HERE / folder).glob("*.json"))
    run = subprocess.run([binary, "-version", version, "-tx", "n/a", "-output", "json", *args,
                          *(p.name for p in probes)], cwd=HERE / folder, capture_output=True, text=True)
    if run.returncode not in (0, 1):  # 1: a resource is invalid
        sys.exit(f"{version}: exit {run.returncode}\n{run.stderr}")
    results = json.loads(run.stdout)
    if [r["resource"] for r in results] != [p.name for p in probes]:
        sys.exit(f"{version}: the results are not those of the probes\n{run.stderr}")
    for probe, result in zip(probes, results):
        done[group, probe.stem, version] += 1
        issues = result.get("issues") or []
        counted = collections.Counter(i["severity"] for i in issues)
        if (counted["error"] + counted["fatal"], counted["warning"], counted["information"]) != \
                (result["errors"], result["warnings"], result["info"]):
            sys.exit(f"{version} {probe.name}: issues lost: {dict(counted)}")
        for issue in issues:
            if issue["code"] == "exception":
                sys.exit(f"{version} {probe.name}: {issue['diagnostics']}: FAIL")
            if issue["severity"] not in ("error", "fatal"):
                continue
            text = issue["diagnostics"]
            kind = next((k for pattern, k in OWN_KINDS if re.match(pattern, text)), "unexpected: " + text)
            path = ",".join(issue.get("expression") or [])
            found[group, probe.stem, version, normalized(path), kind, subject(kind, text)] += 1
    return found, done


def declared(hl7):
    """The differences with HL7, as (only HL7's findings, only this library's)."""
    only_hl7, only_own = collections.Counter(), collections.Counter()
    positions = {(probe, version, path) for group, probe, version, path, kind, _ in hl7
                 if group == "matrix" and kind == CONTEXT}
    for probe, version, path in positions:
        # HL7 allows Base on every target; R4 and R4B define no such type, so here it names none (ADR-018).
        if version != "5.0.0":
            only_own["matrix", probe, version, path, CONTEXT, "el-base"] += 1
    for version, _ in RELEASES:
        # url#code is the sub-extension here (ADR-018, B-D7); HL7 does not match it.
        only_hl7["matrix", "insub", version, "Patient.extension[0].extension[0]", CONTEXT, "x-outer-part"] = 1
    return only_hl7, only_own


def main():
    if len(sys.argv) != 2:
        sys.exit(__doc__)
    binary = str(pathlib.Path(sys.argv[1]).resolve())
    hl7 = hl7_findings()
    own, own_done = collections.Counter(), collections.Counter()
    with tempfile.TemporaryDirectory() as tmp:
        runs = [("matrix", "probes", version, ["-package-file", package(tmp, "p309-" + core, version,
                                                                          matrix_definitions(version))])
                for version, core in RELEASES]
        runs.append(("315", "probes-315", "4.0.1", ["-package-file", package(tmp, "p315", "4.0.1", probe_definitions()),
                                                    "-package", "hl7.fhir.cl.clcore#1.9.2", "-no-download"]))
        for run in runs:
            found, done = own_findings(binary, *run)
            own += found
            own_done += done
    want_hl7, want_own = declared(hl7)
    same_files("here", own_done)
    failed = False
    for name, got, want in (("only HL7", hl7 - own, want_hl7), ("only here", own - hl7, want_own)):
        for what, finding in (("not declared", got - want), ("declared but not found", want - got)):
            for key, n in sorted(finding.items()):
                failed = True
                print(f"{name}, {what}: {n} x {key}")
    print(f"HL7 findings {sum(hl7.values())}, here {sum(own.values())}, declared differences "
          f"{sum(want_hl7.values())} + {sum(want_own.values())}: {'FAIL' if failed else 'ok'}")
    sys.exit(1 if failed else 0)


if __name__ == "__main__":
    main()
