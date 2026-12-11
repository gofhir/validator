# main vs branch dumps: per version the different files, the lines only in main (<) and only in the branch (>).
import sys, collections
S, E = sys.argv[1], sys.argv[2]
def load(p):
    d={}; cur=None
    for l in open(p,encoding='utf-8'):
        l=l.rstrip('\n')
        if l.startswith('## '): cur=l[3:]; d[cur]=[]
        else: d[cur].append(l)
    return d
RULE='TYPE_IDENTIFIER_SYSTEM_NOT_ABSOLUTE'
out=open(E+'/diff-files.txt','w'); cnt=open(E+'/counts.txt','w')
for v in ('r4','r4b','r5'):
    a,b=load(f'{S}/dumps/main-{v}.txt'),load(f'{S}/dumps/branch-{v}.txt')
    diff=[k for k in a if a[k]!=b.get(k)]
    onlym=collections.Counter(); onlyb=collections.Counter(); rule_files=[]; other_added=0
    for k in sorted(diff):
        out.write(f'## {v} {k}\n')
        sm,sb=sorted(set(a[k])-set(b[k])),sorted(set(b[k])-set(a[k]))
        for l in sm: out.write('< '+l+'\n'); onlym[l.split('|')[2]]+=1
        for l in sb:
            out.write('> '+l+'\n'); onlyb[l.split('|')[2]]+=1
        if any(RULE in l for l in b[k]) : rule_files.append(k)
    nrule=sum(1 for x in b.values() for l in x if RULE in l)
    cnt.write(f"{v} files={len(a)} different_files={len(diff)} rule_issues_branch={nrule} rule_issues_main={sum(1 for x in a.values() for l in x if RULE in l)} files_with_rule={len(rule_files)} only_main={dict(onlym)} only_branch={dict(onlyb)}\n")
    open(f'{E}/rule-files-{v}.txt','w').write('\n'.join(rule_files)+'\n')
cnt.close(); print(open(E+'/counts.txt').read())
