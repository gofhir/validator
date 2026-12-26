import sys,json,glob,os,collections
E,S=sys.argv[1],sys.argv[2]
def hl7(path):
    out=collections.defaultdict(list);ver=case=None
    for line in open(path):
        line=line.rstrip('\n')
        if line.startswith('====='): ver=line.split()[1];continue
        if line.startswith('== '): case=line[3:];continue
        p=[x.strip() for x in line.split('|')]
        if len(p)<5: continue
        out[(ver,case)].append(p)
    return out
def kind(sev,diag,mid=''):
    if 'ele-1' in diag or '#ele-1' in mid: return 'ele-1'
    if 'Primitive_ValueExt' in mid or 'must have a value or must have child extensions' in diag or 'primitive' in diag.lower() and 'value or' in diag: return 'prim-valueext'
    return None
for d in ['probes','probes-r1','probes-r2']:
    H=hl7(f'{E}/{d}/summary-hl7.txt')
    for v in ['4.0.1','4.3.0','5.0.0']:
        G=collections.defaultdict(list)
        for r in json.load(open(f'{S}/go-{v}-{d}_in.json')):
            c=os.path.basename(r['resource'])
            G[c]=[(kind(i['severity'],i.get('diagnostics','')),(i.get('expression') or [''])[0]) for i in r.get('issues',[])]
        cases=sorted(set(c for (vv,c) in H if vv==v)|set(G))
        for c in cases:
            h=sorted((kind(p[0],p[4],p[2]),p[3]) for p in H.get((v,c),[]) if kind(p[0],p[4],p[2]))
            g=sorted(x for x in G.get(c,[]) if x[0])
            if h!=g: print(v,d,c,'\n   HL7 ',h,'\n   gofhir',g)
