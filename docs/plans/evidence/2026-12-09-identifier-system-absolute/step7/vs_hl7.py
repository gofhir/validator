# gofhir (branch) vs HL7 7.0.8: the rule's presence and path per file, over sampled examples (kind=sample) and the
# same files with Identifier systems replaced by edge values (kind=perturbed). Mismatches are listed in full.
import json, os, re, sys, collections
S, E = sys.argv[1], sys.argv[2]
HL7ID='Type_Specific_Checks_DT_Identifier_System'; GID='TYPE_IDENTIFIER_SYSTEM_NOT_ABSOLUTE'
def norm(e):
    e=re.sub(r'/\*[^*]*\*/','',e)            # resource/*Patient/p*/ -> resource
    return e.replace('.value.ofType(Identifier)','.valueIdentifier').replace('value.ofType(Identifier)','valueIdentifier')
def hl7(path):
    d=json.load(open(path,encoding='utf-8')); out={}
    for e in d.get('entry',[]):
        oo=e['resource']; f=None
        for x in oo.get('extension',[]):
            if x['url'].endswith('operationoutcome-file'): f=x.get('valueString')
        f=os.path.basename(f or '?'); got=[]
        for i in oo.get('issue',[]):
            mid=next((x.get('valueCode') for x in i.get('extension',[]) if x['url'].endswith('operationoutcome-message-id')),'')
            if mid==HL7ID: got+= [norm(x) for x in (i.get('expression') or [''])]
        out[f]=sorted(got)
    return out
def gofhir(path):
    d={}; cur=None
    for l in open(path,encoding='utf-8'):
        l=l.rstrip('\n')
        if l.startswith('## '): cur=l[3:]; d[cur]=[]
        else:
            p=l.split('|')
            if len(p)>=4 and p[2]==GID: d[cur]+=p[3].split(',')
    return {k:sorted(v) for k,v in d.items()}
lines=[]; mism=[]; tot=collections.Counter()
for kind in ('sample','perturbed'):
    for v in ('r4','r4b','r5'):
        h=hl7(f'{S}/hl7-{kind}-{v}.json'); g=gofhir(f'{S}/dumps/g-{kind}-{v}.txt')
        files=sorted(g)
        nh=sum(1 for f in files if h.get(f)); ng=sum(1 for f in files if g[f])
        same=sum(1 for f in files if f in h and h[f]==g[f]); missing=[f for f in files if f not in h]
        bad=[f for f in files if f in h and h[f]!=g[f]]
        lines.append(f'{kind} {v} files={len(files)} hl7_output_for={len(files)-len(missing)} files_with_rule_hl7={nh} files_with_rule_gofhir={ng} identical_paths={same} mismatches={len(bad)} no_hl7_output={len(missing)} rule_issues_hl7={sum(len(h.get(f,[])) for f in files)} rule_issues_gofhir={sum(len(g[f]) for f in files)}')
        tot[kind]+=len(files)
        for f in bad: mism.append(f'{kind} {v} {f}\n   HL7   {h[f]}\n   gofhir {g[f]}')
        for f in missing: mism.append(f'{kind} {v} {f}\n   NO HL7 OUTPUT')
lines.append('checked_total '+' '.join(f'{k}={n}' for k,n in tot.items()))
open(E+'/vs-hl7.txt','w').write('\n'.join(lines)+'\n'); open(E+'/vs-hl7-mismatches.txt','w').write('\n'.join(mism)+'\n')
print('\n'.join(lines)); print(len(mism),'mismatch entries')
