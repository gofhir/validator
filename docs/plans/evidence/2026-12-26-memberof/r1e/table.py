import json,re,os,sys
E=sys.argv[1]
cols=['cc','coding','code','novs','cc-onetwo','coding-onetwo']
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
out=["# memberOf probe, round 1e (#205): r1's 15 instances re-measured with `.empty()` twins, plus two fixtures. HL7 7.0.10 vs gofhir\n","Cell = `HL7 / gofhir`, from the pair `X` and `X.empty()`: X passes and X.empty() fails -> true; X fails and X.empty() passes -> empty; both fail -> false. `*` = difference.\n","Columns: cc = `memberOf(whole)` on the CodeableConcept; coding = `coding.first().memberOf(whole)`; code = `coding.code.first().memberOf(whole)`; novs = non-existent value set; cc-onetwo / coding-onetwo = `vs-onetwo` (two includes, only the first lists `active`). f1 = code+display without version vs whole; f2 = code+version.\n"]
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
