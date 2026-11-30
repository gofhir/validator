# Censo de contenidos en los ejemplos: por contenido, si tiene id y cómo se lo refiere.
import json, sys, glob, re, collections
def strings(x, out, skip_text=True, key=None):
    if isinstance(x, dict):
        for k, v in x.items():
            if k == "contained": continue
            if k == "text" and isinstance(v, dict) and "div" in v: continue
            strings(v, out, key=k)
    elif isinstance(x, list):
        for y in x: strings(y, out, key=key)
    elif isinstance(x, str): out.append((key, x))
def narr(x, out):
    if isinstance(x, dict):
        for k, v in x.items():
            if k == "contained": continue
            if k == "text" and isinstance(v, dict) and isinstance(v.get("div"), str):
                out += re.findall(r'(?:href|src)="#([^"]*)"', v["div"])
            else: narr(v, out)
    elif isinstance(x, list):
        for y in x: narr(y, out)
def resources(x):
    if isinstance(x, dict):
        if "contained" in x and isinstance(x["contained"], list): yield x
        for k, v in x.items():
            if k != "contained": yield from resources(v)
    elif isinstance(x, list):
        for y in x: yield from resources(y)
for pkg in sys.argv[1:]:
    c = collections.Counter()
    for f in glob.glob(pkg + "/package/*.json"):
        try: d = json.load(open(f))
        except Exception: continue
        if not isinstance(d, dict) or "resourceType" not in d: continue
        for r in resources(d):
            base = []; strings(r, base); bn = []; narr(r, bn)
            cs = [y for y in r["contained"] if isinstance(y, dict)]
            crefs = []
            for y in cs:
                s = []; strings(y, s); n2 = []; narr(y, n2); crefs.append((s, n2))
            for i, y in enumerate(cs):
                c["contained"] += 1
                cid = y.get("id")
                if cid is None: c["no-id"] += 1
                refs_container = any(v == "#" for _, v in crefs[i][0])
                in_base = cid is not None and any(v == "#" + cid for _, v in base)
                in_sib = cid is not None and any(v == "#" + cid for j, (s, _) in enumerate(crefs) if j != i for _, v in s)
                in_narr = cid is not None and (cid in bn or any(cid in n for j, (_, n) in enumerate(crefs) if j != i))
                if cid is None and refs_container: c["no-id, refers to container"] += 1
                if cid is None and not refs_container: c["no-id, orphan"] += 1
                if cid is not None and not (in_base or in_sib or refs_container):
                    c["id, narrative only" if in_narr else "id, orphan"] += 1
                    if not in_narr and c["id, orphan"] <= 3: c["ex:" + f.split("/")[-1] + "#" + cid] += 1
                if in_sib and not in_base: c["id, only from sibling"] += 1
    print(pkg.split("/")[-1], dict(c))
