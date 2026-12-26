import json,re,os,sys
E=sys.argv[1]
VS=['cond','allergy','obs','nonex']
cols=[f'{t}-{k}' for t in ('cc','cd') for k in VS]
def parse(path,hl7):
    res={}
    if hl7:
        for e in json.load(open(path))['entry']:
            oo=e['resource'];f=[x['valueString'] for x in oo['extension'] if x['url'].endswith('operationoutcome-file')][0]
            n=os.path.basename(f)[:-5];s=res.setdefault(n,(set(),[]))
            for i in oo['issue']:
                t=i['details']['text'];m=re.search(r'Constraint failed: (mo-[a-z0-9-]+):',t)
                if m: s[0].add(m.group(1))
                elif not any(x in t for x in('dom-6','should have a performer','effective[x]')): s[1].append(f"{i['severity']}: {t}")
    else:
        for r in json.load(open(path)):
            n=os.path.basename(r['resource'])[:-5];s=res.setdefault(n,(set(),[]))
            for i in r['issues']:
                t=i['diagnostics'];m=re.search(r'Constraint failed: (mo-[a-z0-9-]+):',t)
                if m: s[0].add(m.group(1))
                elif not any(x in t for x in('dom-6','performer','effective[x]','Validating against')): s[1].append(f"{i['severity']}: {t}")
    return res
def val(fails,c):
    x=f'mo-{c}' not in fails; e=f'mo-{c}-e' not in fails
    if x and not e: return 'true'
    if x and e: return 'empty'   # X passes and X.empty() passes: X is empty and the engine takes empty as pass
    return 'empty' if e else 'false'
out=["# memberOf probe, round 3 (#205): known-not-enumerable vs unknown system vs unresolved VS. HL7 7.0.10 (-tx n/a) vs gofhir (-tx n/a)\n","Cell = `HL7 / gofhir`, derived from `X` and `X.empty()` (X passes, X.empty() fails -> true; X fails, X.empty() passes -> empty; both fail -> false; both pass -> `empty`). `*` = difference.\n","VS: cond = core `condition-code` (SNOMED: is-a 404684003 filter + concept 160245001); allergy = core `allergyintolerance-clinical`; obs = core `observation-codes` (all LOINC); nonex = `http://example.org/fhir/ValueSet/does-not-exist`. cc = memberOf on the CodeableConcept; cd = `coding.first().memberOf`. Instances: i1 SNOMED 38341003; i2 LOINC 8867-4; i3 example.org/other|x; i4 CC [SNOMED 38341003, allergy active]; i5 CC [example.org x, allergy active]; i6 SNOMED 73211009 (the gofhir unit test case); i7 SNOMED 160245001 (enumerated in condition-code).\n"]
tot={}
for v in ['r4','r4b','r5']:
    h=parse(f'{E}/{v}/hl7-raw.json',True);g=parse(f'{E}/{v}/gofhir-raw.json',False)
    out.append(f"\n## {v.upper()}\n\n| instance | "+" | ".join(cols)+" | diffs |\n|---|"+"---|"*(len(cols)+1))
    nd=0
    for n in sorted(h):
        row=[];d=0
        for c in cols:
            a=val(h[n][0],c);b=val(g[n][0],c)
            if a!=b: d+=1;row.append(f"{a}/{b} *")
            else: row.append(a if a==b else f"{a}/{b}")
        nd+=d;out.append(f"| {n} | "+" | ".join(row)+f" | {d} |")
    tot[v]=nd
    out.append(f"\nDifferences {v}: {nd} cells. (Cells without `*` are the same in both.)\n")
    out.append(f"\n### Other messages ({v})\n\n| instance | HL7 | gofhir |\n|---|---|---|")
    for n in sorted(h):
        a=' ; '.join(sorted(set(h[n][1])));b=' ; '.join(sorted(set(g[n][1])))
        out.append(f"| {n} | {a or '-'} | {b or '-'} |")
open(f'{E}/table.md','w').write("\n".join(out).replace(os.path.abspath(E),'.')+"\n")
print(tot)
