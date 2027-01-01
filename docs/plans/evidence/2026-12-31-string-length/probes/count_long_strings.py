# Longest string of the official examples and of the installed guides, in code points and UTF-16 units,
# and every value over 1048576. usage: count_long_strings.py (reads the FHIR package cache)
import json, glob, os
root = os.path.expanduser('~/.fhir/packages'); N = 1048576
tot = files = 0; over = []; top = []
def walk(x, p, f):
    global tot
    if isinstance(x, dict):
        for k, v in x.items(): walk(v, f'{p}.{k}', f)
    elif isinstance(x, list):
        for v in x: walk(v, p, f)
    elif isinstance(x, str):
        tot += 1
        if len(x) > 200000: top.append((len(x), len(x.encode('utf-16-le')) // 2, p, f))
for pkg in sorted(os.listdir(root)):
    for f in glob.glob(f'{root}/{pkg}/package/**/*.json', recursive=True):
        if os.path.basename(f) in ('package.json', '.index.json', '.derived-index.json', '.schema.json') or '/other/' in f: continue
        try: d = json.load(open(f, encoding='utf-8-sig'))
        except Exception: continue
        if not isinstance(d, dict) or 'resourceType' not in d: continue
        files += 1; walk(d, d['resourceType'], pkg + '/' + os.path.basename(f))
print(files, 'resources', tot, 'texts;', sum(t[1] > N for t in top), 'over', N)
import collections
c = collections.Counter((t[2], t[0] > N) for t in top)
for (p, o), n in c.most_common(): print('over' if o else '200k-1M', p, n)
for t in sorted(t for t in top if t[0] > N and '.examples#' in t[3]): print(*t)
