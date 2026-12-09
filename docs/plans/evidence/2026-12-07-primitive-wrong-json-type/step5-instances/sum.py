"""Resume las salidas de HL7 (hl7-<versión>.json): por caso, severidad, expresión, línea:columna y texto."""
import json, sys, glob, os
for f in sorted(glob.glob(os.path.join(sys.argv[1], "hl7-*.json"))):
    print("==", os.path.basename(f))
    for e in json.load(open(f))["entry"]:
        oo = e["resource"]
        src = next((x["valueString"] for x in oo.get("extension", []) if x["url"].endswith("operationoutcome-file")), "?")
        print("  ", os.path.basename(src))
        for i in oo.get("issue", []):
            if i["severity"] == "information":
                continue
            ext = {x["url"].rsplit("-", 1)[-1]: x.get("valueInteger") for x in i.get("extension", [])}
            loc = f'{ext.get("line", "")}:{ext.get("col", "")}'
            expr = (i.get("expression") or [""])[0]
            print(f'     {i["severity"]} | {expr} | {loc} | {i.get("details", {}).get("text", i.get("diagnostics", ""))[:110]!r}')
