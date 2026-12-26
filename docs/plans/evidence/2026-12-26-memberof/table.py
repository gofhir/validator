import json,re,os,sys
E=sys.argv[1]
keys=['mo-cc','mo-coding','mo-code','mo-novs']
out=["# memberOf probe (#205): HL7 7.0.10 vs gofhir (main a19b5d99)\n","Value set: `http://hl7.org/fhir/ValueSet/allergyintolerance-clinical` (present in the embedded R4 4.0.1, R4B 4.3.0 and R5 5.0.0 cores; includes the whole CodeSystem `http://terminology.hl7.org/CodeSystem/allergyintolerance-clinical`). Cell = `HL7/gofhir`, P=constraint passes, F=constraint fails, `*` = difference.\n","Keys: mo-cc = `memberOf(vs)` on the CodeableConcept; mo-coding = `coding.first().memberOf(vs)`; mo-code = `coding.code.first().memberOf(vs)`; mo-novs = `memberOf(<non-existent VS>)`.\n"]
summary={}
for v in ['r4','r4b','r5']:
    h=json.load(open(f'{E}/{v}/hl7-raw.json'))
    hl={};hother={}
    for e in h['entry']:
        oo=e['resource'];f=[x['valueString'] for x in oo['extension'] if x['url'].endswith('operationoutcome-file')][0]
        n=os.path.basename(f)[:-5]
        hl[n]=set();hother[n]=[]
        for i in oo['issue']:
            t=i['details']['text']
            m=re.search(r'Constraint failed: (mo-[a-z]+):',t)
            if m: hl[n].add(m.group(1))
            elif 'dom-6' in t or 'should have a performer' in t or 'effective[x]' in t: pass
            else: hother[n].append(f"{i['severity']}: {t} @ {','.join(i.get('expression',[]))}")
    g=json.load(open(f'{E}/{v}/gofhir-raw.json'));go={};gother={}
    for r in g:
        n=os.path.basename(r['resource'])[:-5];go[n]=set();gother[n]=[]
        for i in r['issues']:
            m=re.search(r'Constraint failed: (mo-[a-z]+):',i['diagnostics'])
            if m: go[n].add(m.group(1))
            elif 'dom-6' in i['diagnostics'] or 'performer' in i['diagnostics'] or 'effective[x]' in i['diagnostics']: pass
            else: gother[n].append(f"{i['severity']}: {i['diagnostics']} @ {','.join(i.get('expression',[]))}")
    out.append(f"\n## {v.upper()}\n\n| instance | "+" | ".join(keys)+" | diffs |\n|---|"+"---|"*(len(keys)+1))
    nd=0;diffs=[]
    for n in sorted(hl):
        row=[];d=0
        for k in keys:
            a='F' if k in hl[n] else 'P';b='F' if k in go[n] else 'P'
            if a!=b: d+=1;row.append(f"{a}/{b} *");diffs.append((n,k,a,b))
            else: row.append(f"{a}/{b}")
        nd+=d
        out.append(f"| {n} | "+" | ".join(row)+f" | {d} |")
    summary[v]=diffs
    out.append(f"\nDifferences {v}: {nd} cells in {len(set(d[0] for d in diffs))} instances.\n")
    out.append(f"\n### Other messages ({v})\n\n| instance | HL7 | gofhir |\n|---|---|---|")
    for n in sorted(hl):
        a=' ; '.join(sorted(set(hother[n])));b=' ; '.join(sorted(set(gother[n])))
        out.append(f"| {n} | {a or '-'} | {b or '-'} |")
open(f'{E}/table.md','w').write("\n".join(out)+"\n")
for v,d in summary.items(): print(v,len(d),[(x[0],x[1],x[2]+'/'+x[3]) for x in d])
