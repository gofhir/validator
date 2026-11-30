"""Resume las salidas de HL7 7.0.4 (<work>/<v>/hl7.json) en <testdata>/expected.json: por caso y versión, los
errores (error y fatal) con su tipo y su expresión. Tipos (plan §4):
- constraint:<clave>, de una invariante (el message-id de HL7 es la URL de su definición, #clave);
- resource-type y empty-object, del objeto roto (incremento 2a);
- not-slice: Validation_VAL_Profile_NotSlice;
- card-min:<n> y card-max:<n>, en el elemento o el slice que nombra el texto, sin índices, con lo que se encontró
  (Validation_VAL_Profile_Minimum y _Maximum: «Patient.contained: max allowed = 0, but found 1»);
- slice-min: Validation_VAL_Profile_Minimum_SLICE, en el slice que nombra el texto;
- duplicate-id: RESOURCE_DUPLICATE_CONTAINED_ID;
- orphan: CONTAINED_ORPHAN_DOM3, en contained[i] (el test lo empareja por contenedor con dom-3);
- res-id-missing: Resource_RES_ID_Missing (el test no lo compara: decisión del usuario, plan §1);
- contained-unresolved: Reference_REF_CantResolve de una referencia que empieza con '#';
- other:<id>, todo lo demás, que se guarda para la evidencia y que el test no compara.
Uso: summarize.py <work> <testdata>"""
import json, os, re, sys
work, td = sys.argv[1], sys.argv[2]
RT = ("has the wrong JSON type", "Unable to find resourceType property", "does not appear to be a FHIR resource")
KIND = {"Validation_VAL_Profile_NotSlice": "not-slice", "RESOURCE_DUPLICATE_CONTAINED_ID": "duplicate-id",
        "CONTAINED_ORPHAN_DOM3": "orphan", "Resource_RES_ID_Missing": "res-id-missing"}
CARD = re.compile(r"^(\S+?): (?:max allowed = \d+|minimum required = \d+), but (?:only )?found (\d+)")
SLICE = re.compile(r"^Slice '([^']+)'")
noidx = lambda p: re.sub(r"\[\d+\]", "", p)
out = {}
for v in ("4.0.1", "4.3.0", "5.0.0"):
    for e in json.load(open(os.path.join(work, v, "hl7.json")))["entry"]:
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
            if "#" in mid:
                kind = "constraint:" + mid.split("#", 1)[1]
            elif mid in KIND:
                kind = KIND[mid]
            elif mid in ("Validation_VAL_Profile_Minimum", "Validation_VAL_Profile_Maximum") and CARD.match(text):
                m = CARD.match(text)
                kind = ("card-min:" if mid.endswith("Minimum") else "card-max:") + m.group(2); expr = noidx(m.group(1))
            elif mid == "Validation_VAL_Profile_Minimum_SLICE" and SLICE.match(text):
                kind = "slice-min"; expr = noidx(SLICE.match(text).group(1))
            elif mid == "Reference_REF_CantResolve" and "reference '#" in text:
                kind = "contained-unresolved"
            elif any(t in text for t in RT):
                kind = "resource-type"
            elif "Object must have some content" in text:
                kind = "empty-object"
            else:
                kind = "other:" + (mid or text[:60])
            got.append({"kind": kind, "expression": expr})
        got.sort(key=lambda x: (x["kind"], x["expression"]))
        out.setdefault(case, {})[v] = got
with open(os.path.join(td, "expected.json"), "w") as f:
    json.dump(out, f, indent=1, sort_keys=True); f.write("\n")
print(len(out), "cases;", sum(len(x) for c in out.values() for x in c.values()), "issues")
