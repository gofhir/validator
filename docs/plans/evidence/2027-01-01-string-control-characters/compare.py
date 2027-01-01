#!/usr/bin/env python3
"""Compare this library with the saved outcomes of the HL7 validator 7.0.11 (#323, ADR-012).

    go build -o <dir>/gofhir-validator ./cmd/gofhir-validator
    python3 -I compare.py <dir>/gofhir-validator

hl7.jsonl holds every issue of `validator_cli -version <v> -tx n/a` on the files of probes/. The two are compared by
probe, version, path, severity, ID and count, warnings included, and the characters this library names with those the
probe has. The differences are the ones declared below: any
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

# The ID of each validator for the same finding.
HL7_IDS = {
    "UNICODE_XML_BAD_CHARS": CONTROL,
    "Type_Specific_Checks_DT_Primitive_Regex_Type": FORMAT,
    "Type_Specific_Checks_DT_ID_Valid": FORMAT,
    "Type_Specific_Checks_DT_URI_WS": FORMAT,
    "Type_Specific_Checks_DT_Code_WS": FORMAT,
}
# The output of the CLI has no message ID: the template of each diagnostic identifies it.
OWN_CONTROL = {
    "warning": "String contains control characters, which it should not: ",
    "error": "Markdown contains control characters, which it SHALL NOT: ",
}
OWN_FORMAT = "does not match expected format for type "
# Left out on both sides, and out of the subject: the probes' extension is not defined (HL7 also rejects its example
# url), and dom-6 asks for a narrative.
IGNORED = ("TYPE_SPECIFIC_CHECKS_DT_URL_EXAMPLE", "Extension_EXT_Unknown_NotHere", "DomainResource#dom-6")
OWN_IGNORED = ("Unknown extension 'http://example.org/ext'", "Constraint failed: dom-6:")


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


def control_characters(resource, path):
    """What a message about the text at path, as this library writes it, should name."""
    value = resource
    for name, index in re.findall(r"\.(\w+)(?:\[(\d+)\])?", path):
        value = value[name][int(index)] if index else value[name]
    return ", ".join(f"U+{ord(c):04X}" for c in sorted(set(value)) if c < " " and c not in "\t\n\r")


def own_kind(probe, issue, path):
    text = issue["diagnostics"]
    constraint = re.match(r"Constraint failed: (txt-\d+):", text)
    if constraint:
        return constraint[1]
    if OWN_FORMAT in text:
        return FORMAT
    message = OWN_CONTROL.get(issue["severity"])
    if message and text.startswith(message) and text == message + control_characters(json.loads(probe.read_text()), path):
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
            for issue in result.get("issues") or []:
                if issue["diagnostics"].startswith(OWN_IGNORED):
                    continue
                path = ",".join(issue.get("expression") or [])
                found[probe.stem, version, path, issue["severity"], own_kind(probe, issue, path)] += 1
    return found


def declared():
    """The differences with HL7, as (only HL7's findings, only this library's)."""
    hl7, own = collections.Counter(), collections.Counter()
    r4 = VERSIONS[:2]
    ext = "Patient.extension[0].value"

    def add(side, probes, versions, path, severity, kind):
        for probe in probes:
            for version in versions:
                side[probe, version, path, severity, kind] += 1

    bad = ("00", "01", "08", "0b", "0c", "1f")  # the reported characters among the probes

    # The markdown of R4 and R4B SHALL NOT have them: an error here, a warning in HL7.
    md = [f"md-{c}" for c in bad]
    for probes, path in ((md, ext + "Markdown"), (["md-annotation"], "Basic.extension[0].valueAnnotation.text")):
        add(hl7, probes, r4, path, "warning", CONTROL)
        add(own, probes, r4, path, "error", CONTROL)
    # uri and xhtml do not derive from string: not judged here. U+000B in a uri passes RE2's \S here.
    add(hl7, [f"uri-{c}" for c in bad], VERSIONS, ext + "Uri", "warning", CONTROL)
    add(hl7, ["uri-0b"], VERSIONS, ext + "Uri", "error", FORMAT)
    add(hl7, ["div"], VERSIONS, "Patient.text.div", "warning", CONTROL)
    # A text that is only a form feed: HL7 gives information about white space and no warning.
    add(hl7, ["str-only-0c"], VERSIONS, "Patient.name[0].text", "information", "Type_Specific_Checks_DT_Primitive_WS_OTHER")
    add(own, ["str-only-0c"], VERSIONS, "Patient.name[0].text", "warning", CONTROL)
    # Beside a format error HL7 also warns; here a value of the wrong format gets that error alone.
    add(hl7, ["code-0c"], ["5.0.0"], ext + "Code", "warning", CONTROL)
    add(hl7, ["elem-id"], VERSIONS[1:], "Patient.name[0].id", "warning", CONTROL)
    # HL7 rejects white space in a code that the published regex admits: the known false acceptance of #325.
    add(hl7, ["code-09", "code-0a", "code-0c", "code-0d"], r4, ext + "Code", "error", FORMAT)
    add(hl7, ["code-0b", "code-85", "code-2028"], VERSIONS, ext + "Code", "error", FORMAT)
    # The extensions of a primitive are not visited yet (#199).
    add(hl7, ["str-shadow"], VERSIONS, "Patient.birthDate.extension[0].valueString", "warning", CONTROL)
    # Not this rule's: a narrative with such a character, which is not well-formed XML, fails txt-1 and txt-2 here, as
    # it did before it.
    for version in VERSIONS:
        for key in ("txt-1", "txt-2"):
            own["div", version, "Patient.text.div", "error", key] += 1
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
