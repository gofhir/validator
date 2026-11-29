"""Resume las salidas de HL7 7.0.4 (<work>/<v>/hl7.json) en <testdata>/expected.json: por caso y versión, los
errores (error y fatal) con su tipo y su expresión. Tipos:
- constraint:<clave>, de una invariante (el message-id de HL7 es la URL de su definición, #clave);
- not-slice, de Validation_VAL_Profile_NotSlice;
- resource-type, el error de estructura de resourceType (ausente, de otro tipo JSON o de un tipo desconocido);
- other:<id>, todo lo demás, que se guarda para la evidencia y que el test no compara (plan §4).
Uso: summarize.py <work> <testdata>"""
import json, os, re, sys
work, td = sys.argv[1], sys.argv[2]
RT = ("has the wrong JSON type", "Unable to find resourceType property", "does not appear to be a FHIR resource")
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
            if "#" in mid:
                kind = "constraint:" + mid.split("#", 1)[1]
            elif mid == "Validation_VAL_Profile_NotSlice":
                kind = "not-slice"
            elif any(t in text for t in RT):
                kind = "resource-type"
            else:
                kind = "other:" + (mid or text[:60])
            expr = re.sub(r"/\*.*?\*/", "", (i.get("expression") or i.get("location") or [""])[0])
            got.append({"kind": kind, "expression": expr})
        got.sort(key=lambda x: (x["kind"], x["expression"]))
        out.setdefault(case, {})[v] = got
with open(os.path.join(td, "expected.json"), "w") as f:
    json.dump(out, f, indent=1, sort_keys=True); f.write("\n")
print(len(out), "cases;", sum(len(x) for c in out.values() for x in c.values()), "issues")
