import json,re
ps=json.load(open('p.json'))['parameter']
def go(v):
    t=open(f'go-{v}.json').read(); d=json.loads(t[t.index('{') if t.lstrip()[0]=='{' else t.index('['):]); out={}
    def w(o):
        if isinstance(o,dict):
            e=o.get('expression') or o.get('path')
            if e and (o.get('diagnostics') or o.get('message')):
                for m in re.findall(r'parameter\[(\d+)\]',str(e))[:1]: out.setdefault(int(m),[]).append((o['severity'][0],(o.get('diagnostics') or o.get('message'))[:90]))
            for x in o.values(): w(x)
        elif isinstance(o,list): [w(x) for x in o]
    w(d); return out
def hl(v):
    d=json.load(open(f'hl7-{v}.json')); out={}
    for i in d['issue']:
        for m in re.findall(r'parameter\[(\d+)\]',str(i.get('expression')))[:1]: out.setdefault(int(m),[]).append((i['severity'][0],i['details']['text'][:150]))
    return out
G=[go(v) for v in('4.0.1','4.3.0','5.0.0')]; H=[hl(v) for v in('r4','r4b','r5')]
s=lambda x:''.join(sorted(a for a,_ in x)) or '-'
for i,p in enumerate(ps):
    val=[v for k,v in p.items() if k!='name'][0]; g=[s(x.get(i,[])) for x in G]; h=[s(x.get(i,[])) for x in H]
    print(p['name'],val,'go',*g,'| hl7',*h,'' if g==h else '<<', '|'.join(sorted({m for x in H for _,m in x.get(i,[])}))[:170])
