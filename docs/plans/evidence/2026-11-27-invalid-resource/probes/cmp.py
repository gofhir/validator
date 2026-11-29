# Compara por caso los issues error/fatal (y warnings aparte) de HL7 y de gofhir.
import json, sys, os, re
base = sys.argv[1]
def hl7(path):
    out = {}
    for e in json.load(open(path))["entry"]:
        oo = e["resource"]
        src = None
        for x in oo.get("extension", []):
            if x["url"].endswith("operationoutcome-file"): src = x["valueString"]
        name = os.path.basename(src or "?").rsplit(".", 1)[0]
        iss = []
        for i in oo.get("issue", []):
            sev = i["severity"]
            if sev in ("information",): continue
            mid = ""
            for x in i.get("extension", []):
                if x["url"].endswith("operationoutcome-message-id"): mid = x["valueCode"]
            loc = (i.get("expression") or i.get("location") or [""])[0]
            loc = re.sub(r"/\*[^*]*\*/", "", loc)
            if "dom-6" in i.get("details", {}).get("text", ""): continue
            iss.append(("E" if sev in ("error", "fatal") else "W", loc, mid, i.get("details", {}).get("text", "")[:110]))
        out[name] = sorted(iss)
    return out
def gof(d):
    out = {}
    for f in sorted(os.listdir(d)):
        if not f.endswith(".json"): continue
        n = f[:-5]
        try: r = json.load(open(os.path.join(d, f)))
        except Exception: out[n] = [("X", "", "", open(os.path.join(d, n + ".err")).read()[-200:])]; continue
        iss = []
        for i in (r[0].get("issues") or []):
            if i["severity"] == "information" or "dom-6" in i["diagnostics"]: continue
            iss.append(("E" if i["severity"] in ("error", "fatal") else "W", (i.get("expression") or [""])[0], "", i["diagnostics"][:110]))
        out[n] = sorted(iss)
    return out
h, g = hl7(os.path.join(base, "hl7.json")), gof(os.path.join(base, "gof"))
for n in sorted(h):
    print("=" * 8, n)
    for x in h[n]: print("  HL7 ", *x[:3], "|", x[3])
    for x in g.get(n, []): print("  GOF ", x[0], x[1], "|", x[3])
