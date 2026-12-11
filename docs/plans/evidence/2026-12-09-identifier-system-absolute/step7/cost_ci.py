# 95% CI of the branch/main ratio of ns/op and allocs/op per workload: percentile bootstrap (10000 draws, seed 1) of the
# ratio of means. The gate fails when the upper bound is above 1.01 for any workload (an inconclusive result is a failure).
import re, sys, random, statistics, collections
def load(p):
    d=collections.defaultdict(lambda: collections.defaultdict(list))
    for l in open(p):
        m=re.match(r'BenchmarkValidate/(\S+?)-\d+\s+\d+\s+([\d.]+) ns/op\s+[\d.]+ B/op\s+([\d.]+) allocs/op',l)
        if m: d[m.group(1)]['ns'].append(float(m.group(2))); d[m.group(1)]['allocs'].append(float(m.group(3)))
    return d
a,b=load(sys.argv[1]),load(sys.argv[2]); rnd=random.Random(1); fail=False
print('workload | metric | n | main mean | branch mean | ratio | 95% CI of the ratio | gate (upper <= 1.01)')
for w in a:
    for k in ('ns','allocs'):
        x,y=a[w][k],b[w][k]; rs=[]
        for _ in range(10000):
            xs=[rnd.choice(x) for _ in x]; ys=[rnd.choice(y) for _ in y]
            rs.append(statistics.fmean(ys)/statistics.fmean(xs))
        rs.sort(); lo,hi=rs[250],rs[9749]; ok=hi<=1.01
        if not ok: fail=True
        print(f'{w} | {k} | {len(x)}/{len(y)} | {statistics.fmean(x):.1f} | {statistics.fmean(y):.1f} | {statistics.fmean(y)/statistics.fmean(x):.4f} | [{lo:.4f}, {hi:.4f}] | {"PASS" if ok else "FAIL"}')
print('GATE', 'FAIL' if fail else 'PASS')
