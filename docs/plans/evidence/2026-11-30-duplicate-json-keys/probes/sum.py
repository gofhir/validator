import json, sys, os
S = sys.argv[1]
res = {}
for v in ("4.0.1", "4.3.0", "5.0.0"):
    for e in json.load(open(os.path.join(S, v, "hl7.json")))["entry"]:
        oo = e["resource"]; f = [x["valueString"] for x in oo.get("extension", []) if x["url"].endswith("file")][0]
        n = os.path.basename(f)[:-5]
        iss = []
        for i in oo.get("issue", []):
            if i["severity"] in ("error", "fatal"):
                mid = [x["valueCode"] for x in i.get("extension", []) if x["url"].endswith("message-id")]
                iss.append(f'{(i.get("expression") or [""])[0]} | {mid[0] if mid else ""} | {i["details"]["text"][:90]}')
        res.setdefault(n, {})[v] = iss
for n in sorted(res):
    vs = res[n]
    same = vs.get("4.0.1") == vs.get("4.3.0") == vs.get("5.0.0")
    print("==", n, "(igual en las 3)" if same else "")
    for v in (("4.0.1",) if same else ("4.0.1", "4.3.0", "5.0.0")):
        for i in vs.get(v, []): print("  ", "" if same else v, i)
