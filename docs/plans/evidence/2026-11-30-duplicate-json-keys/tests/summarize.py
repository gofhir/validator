"""Resume las salidas de HL7 7.0.4 (probes/hl7-<v>.json y plan-r1/hl7-<v>.json) en
pkg/validator/testdata/duplicate_keys/expected.json: por caso y versión, los errores (error y fatal) como
{kind, expression}. Tipos: duplicate:<nombre>, binding, format, card-min:<encontrados>, constraint:<clave>,
contained-unresolved, unknown, null, shape y other:<id o texto> (se guarda, no se compara).
Uso: python3 summarize.py [<evidence-dir> [<testdata-dir>]]"""
import json, os, re, sys

here = os.path.dirname(os.path.abspath(__file__))
ev = sys.argv[1] if len(sys.argv) > 1 else os.path.dirname(here)
td = sys.argv[2] if len(sys.argv) > 2 else os.path.normpath(os.path.join(ev, "../../../../pkg/validator/testdata/duplicate_keys"))
DUP = re.compile(r"The JSON property '(.*)' is a duplicate and will be ignored$", re.S)
CARD = re.compile(r"^([^:]+): minimum required = \d+, but only found (\d+)")


def noidx(s):
    return re.sub(r"\[\d+\]", "", s)


def classify(mid, text, expr):
    m = DUP.search(text)
    if m:
        return "duplicate:" + m.group(1), expr
    if "Unrecognized property" in text:
        return "unknown", expr
    if "must be a simple value, not a Null" in text:
        return "null", expr
    if "must be an Array, not a" in text:
        return "shape", expr
    if mid.startswith("Terminology_TX_NoValid"):
        return "binding", expr
    if re.match(r"Type_Specific_Checks_DT_.*_Valid", mid, re.I) or "Boolean values must be" in text:
        return "format", expr
    if mid == "Validation_VAL_Profile_Minimum":
        m = CARD.match(text)
        if m:
            return "card-min:" + m.group(2), noidx(m.group(1))
    if "#" in mid:
        return "constraint:" + mid.split("#", 1)[1], expr
    if mid == "CONTAINED_ORPHAN_DOM3":
        return "constraint:dom-3", re.sub(r"\.contained\[\d+\]$", "", expr)
    if mid == "Reference_REF_CantResolve" and "reference '#" in text:
        return "contained-unresolved", expr
    return "other:" + (mid or text[:60]), expr


out = {}
for sub in ("probes", "plan-r1"):
    for v in ("4.0.1", "4.3.0", "5.0.0"):
        for e in json.load(open(os.path.join(ev, sub, f"hl7-{v}.json")))["entry"]:
            oo = e["resource"]
            src = next(x["valueString"] for x in oo.get("extension", []) if x["url"].endswith("operationoutcome-file"))
            case = os.path.basename(src).removesuffix(".json")
            got = []
            for i in oo.get("issue", []):
                if i["severity"] not in ("error", "fatal"):
                    continue
                mid = next((x["valueCode"] for x in i.get("extension", []) if x["url"].endswith("operationoutcome-message-id")), "")
                text = i.get("details", {}).get("text", "")
                expr = re.sub(r"/\*.*?\*/", "", (i.get("expression") or i.get("location") or [""])[0])
                kind, expr = classify(mid, text, expr)
                got.append({"kind": kind, "expression": expr})
            got.sort(key=lambda x: (x["kind"], x["expression"]))
            out.setdefault(case, {})[v] = got
os.makedirs(td, exist_ok=True)
with open(os.path.join(td, "expected.json"), "w") as f:
    json.dump(out, f, indent=1, sort_keys=True)
    f.write("\n")
print(len(out), "cases;", sum(len(x) for c in out.values() for x in c.values()), "issues")
