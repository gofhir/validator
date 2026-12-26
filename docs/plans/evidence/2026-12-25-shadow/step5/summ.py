import json, sys
base = sys.argv[1]
for v in ("4.0.1", "4.3.0", "5.0.0"):
    d = json.load(open(f"{base}/{v}.out.json"))
    ents = d.get("entry", [d]) if d.get("resourceType") == "Bundle" else [d]
    for e in ents:
        oo = e.get("resource", e)
        print("==", v, [x.get("valueString") for x in oo.get("extension", []) if str(x.get("valueString","")).endswith(".json")])
        for i in oo.get("issue", []):
            if i["severity"] == "information":
                continue
            txt = i.get("details", {}).get("text") or i.get("diagnostics", "")
            if "dom-6" in txt or "Best Practice" in txt:
                continue
            print("  ", i["severity"], (i.get("expression") or ["?"])[0], "|", txt[:120])
