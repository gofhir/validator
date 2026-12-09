# Lista los recursos (package/*.json con resourceType en la raiz) y cuenta UTF-8 invalido y \ud/\uD.
import json, os, sys, glob
home = os.path.expanduser('~/.fhir/packages')
out = sys.argv[1]
for ver, pkg in (('r4','hl7.fhir.r4.examples#4.0.1'),('r4b','hl7.fhir.r4b.examples#4.3.0'),('r5','hl7.fhir.r5.examples#5.0.0')):
    files = sorted(glob.glob(os.path.join(home, pkg, 'package', '*.json')))
    res = []; inv = []; esc = []; nonres = 0; big = 0
    for f in files:
        b = open(f,'rb').read()
        try: b.decode('utf-8')
        except UnicodeDecodeError: inv.append(f)
        try:
            d = json.loads(b.decode('utf-8','replace'))
        except Exception:
            nonres += 1; continue
        if not (isinstance(d, dict) and isinstance(d.get('resourceType'), str)):
            nonres += 1; continue
        res.append(f)
        if b'\\ud' in b or b'\\uD' in b: esc.append(f)
    open(f'{out}/list-{ver}.txt','w').write('\n'.join(res)+'\n')
    print(f'{ver}: json_files={len(files)} resources={len(res)} non_resources={nonres} invalid_utf8={len(inv)} with_\\\\ud={len(esc)}', *esc[:5])
