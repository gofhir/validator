#!/usr/bin/env python3
"""Compare this library with the saved outcomes of the HL7 validator 7.0.11 (#325, ADR-013).

    go build -o <dir>/gofhir-validator ./cmd/gofhir-validator
    python3 -I compare.py <dir>/gofhir-validator

hl7.jsonl holds every issue of `validator_cli -version <v> -tx n/a` on the files of probes/. The two are compared by
probe, version, path, severity, kind and count, warnings included. The differences are the ones declared below: any
other one, or a declared one that no longer happens, fails the comparison (exit 1).
"""
import collections
import json
import pathlib
import re
import subprocess
import sys

HERE = pathlib.Path(__file__).resolve().parent
VERSIONS = ("4.0.1", "4.3.0", "5.0.0")

CONTROL = "control characters"
FORMAT = "format"
# Two more checks of a format that HL7 reports apart, each by its cause.
OID_PREFIX = "oid prefix"
URI_SPACE = "uri white space"

# The ID of each validator for the same finding.
HL7_IDS = {
    "UNICODE_XML_BAD_CHARS": CONTROL,
    "Type_Specific_Checks_DT_Code_WS": FORMAT,
    "Type_Specific_Checks_DT_Primitive_Regex_Type": FORMAT,
    "Type_Specific_Checks_DT_ID_Valid": FORMAT,
    "Type_Specific_Checks_DT_URI_WS": URI_SPACE,
    "Type_Specific_Checks_DT_OID_Start": OID_PREFIX,
    "Type_Specific_Checks_DT_Primitive_NotEmpty": FORMAT,
    "http://hl7.org/fhir/StructureDefinition/Element#ele-1": "ele-1",
}
# The output of the CLI has no message ID: the template of each diagnostic identifies it.
OWN_CONTROL = "String contains control characters, which it should not: "
OWN_FORMAT = "does not match expected format for type "
# Left out on both sides, and out of the subject: the probes' extension is not defined (HL7 also rejects its example
# url), and dom-6 asks for a narrative.
IGNORED = ("TYPE_SPECIFIC_CHECKS_DT_URL_EXAMPLE", "Extension_EXT_Unknown_NotHere", "DomainResource#dom-6")
OWN_IGNORED = ("Unknown extension 'http://example.org/ext'", "Constraint failed: dom-6:")

# Unicode White_Space.
WHITE_SPACE = [*range(0x09, 0x0e), 0x20, 0x85, 0xa0, 0x1680, *range(0x2000, 0x200b), 0x2028, 0x2029, 0x202f, 0x205f,
               0x3000]
# The white space of a text that is only that for which HL7 gives the error too.
HL7_REJECTS_ALONE = (0x85, 0xa0, 0x2007, 0x202f)


def normalized(path):
    """HL7's location as this library writes it."""
    path = re.sub(r"/\*.*?\*/", "", path)
    return re.sub(r"value\.ofType\((\w+)\)", lambda m: "value" + m[1][0].upper() + m[1][1:], path)


def hl7_findings():
    found = collections.Counter()
    for line in (HERE / "hl7.jsonl").read_text().splitlines():
        issue = json.loads(line)
        if any(issue["id"].endswith(i) for i in IGNORED):
            continue
        kind = HL7_IDS.get(issue["id"], issue["id"])
        found[issue["probe"], issue["version"], normalized(issue["path"]), issue["severity"], kind] += 1
    return found


def own_kind(issue, value):
    """The kind of a finding of this library on a probe whose value is value."""
    text = issue["diagnostics"]
    constraint = re.match(r"Constraint failed: (ele-\d+):", text)
    if constraint:
        return constraint[1]
    if OWN_FORMAT in text:
        # This library gives one format error; its cause is that of the HL7 finding it answers to.
        typ = text.rsplit(" ", 1)[1]
        if typ == "oid" and not value.startswith("urn:oid:"):
            return OID_PREFIX
        if typ in ("uri", "url", "canonical") and " " in value:  # HL7 has a check of its own for U+0020
            return URI_SPACE
        return FORMAT
    if text.startswith(OWN_CONTROL):
        return CONTROL
    return f"unexpected message: {text}"


def own_findings(binary):
    found = collections.Counter()
    probes = sorted((HERE / "probes").glob("*.json"))
    for version in VERSIONS:
        run = subprocess.run([binary, "-version", version, "-output", "json", *(p.name for p in probes)],
                             cwd=HERE / "probes", capture_output=True, text=True)
        if run.returncode not in (0, 1):  # 1: a resource is invalid
            sys.exit(f"{version}: exit {run.returncode}\n{run.stderr}")
        results = json.loads(run.stdout)
        if [r["resource"] for r in results] != [p.name for p in probes]:
            sys.exit(f"{version}: the results are not those of the probes\n{run.stderr}")
        for probe, result in zip(probes, results):
            extension = json.loads(probe.read_text())["extension"][0]
            value = next(v for k, v in extension.items() if k.startswith("value"))
            for issue in result.get("issues") or []:
                if issue["diagnostics"].startswith(OWN_IGNORED):
                    continue
                path = ",".join(issue.get("expression") or [])
                found[probe.stem, version, path, issue["severity"], own_kind(issue, value)] += 1
    return found


def declared():
    """The differences with HL7, as (only HL7's findings, only this library's)."""
    hl7, own = collections.Counter(), collections.Counter()

    def add(side, probes, versions, path, severity, kind):
        for probe in probes:
            for version in versions:
                side[probe, version, path, severity, kind] += 1

    ext = "Patient.extension[0].value"
    # A code that is only white space: HL7 gives information and no error. datatypes.html prohibits it.
    alone = [f"only-{c:04x}" for c in WHITE_SPACE if c not in HL7_REJECTS_ALONE]
    add(hl7, alone, VERSIONS, ext + "Code", "information", "Type_Specific_Checks_DT_Primitive_WS_OTHER")
    add(own, alone, VERSIONS, ext + "Code", "error", FORMAT)
    # A code that is only an information separator, which is not white space here: HL7 reports nothing.
    add(own, [f"only-{c:04x}" for c in range(0x1c, 0x20)], VERSIONS, ext + "Code", "warning", CONTROL)
    # Beside a format error HL7 also warns of control characters; here the error alone (plan, section 3).
    add(hl7, [f"{at}-{c:04x}" for at in ("in", "lead", "trail") for c in (0x0b, 0x0c)] + ["mix"], VERSIONS, ext + "Code",
        "warning", CONTROL)
    # The empty string: HL7 also reports ele-1, which this library does not for it; older than this rule.
    add(hl7, ["empty"], VERSIONS, ext + "Code", "error", "ele-1")
    add(hl7, ["empty"], ["4.3.0"], ext + "Code", "error", "ele-1")  # twice in R4B

    # Not this rule's: the other primitive types of the probes. White space beyond RE2's \s in uri, url and canonical is
    # out of scope (plan, section 3), and so are HL7's resolution of a URL and of a canonical.
    for name in ("uri", "url", "oid", "id", "canonical"):
        add(hl7, [f"{name}-{c:04x}" for c in (0x0b, 0x0c)], VERSIONS, ext + name.capitalize(), "warning", CONTROL)
    add(hl7, ["uri-000b"], VERSIONS, ext + "Uri", "error", FORMAT)
    add(hl7, ["url-000b"], VERSIONS, ext + "Url", "error", FORMAT)
    add(hl7, ["canonical-000b"], VERSIONS, ext + "Canonical", "error", FORMAT)
    # None of the OID probes starts with urn:oid:, which HL7 reports in all of them and this library's error answers to.
    # For the one with a space HL7 adds that a URI has no white space: oid-0009, with the same prefix, has it not.
    add(hl7, ["oid-0020"], VERSIONS, ext + "Oid", "error", URI_SPACE)
    for name in ("uri", "url", "oid"):
        add(hl7, [f"{name}-0020"], VERSIONS, ext + name.capitalize(), "warning", "Type_Specific_Checks_DT_URL_Resolve")
    add(hl7, [f"canonical-{c:04x}" for c in (0x09, 0x0b, 0x0c, 0x20, 0x85, 0xa0, 0x2028)], VERSIONS, ext + "Canonical",
        "information", "TYPE_SPECIFIC_CHECKS_DT_CANONICAL_RESOLVE")
    add(hl7, ["canonical-0020"], VERSIONS, ext + "Canonical", "error", "TYPE_SPECIFIC_CHECKS_CANONICAL_ABSOLUTE")
    return hl7, own


def main():
    if len(sys.argv) != 2:
        sys.exit(__doc__)
    hl7, own = hl7_findings(), own_findings(str(pathlib.Path(sys.argv[1]).resolve()))
    want_hl7, want_own = declared()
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
