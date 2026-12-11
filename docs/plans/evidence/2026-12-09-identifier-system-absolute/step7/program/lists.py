# Lists the resources (package/*.json with a resourceType at the root) of the official example packages.
import json, os, sys, glob
home = os.path.expanduser('~/.fhir/packages')
out = sys.argv[1]
for ver, pkg in (('r4','hl7.fhir.r4.examples#4.0.1'),('r4b','hl7.fhir.r4b.examples#4.3.0'),('r5','hl7.fhir.r5.examples#5.0.0')):
    files = sorted(glob.glob(os.path.join(home, pkg, 'package', '*.json')))
    res = []; nonres = 0
    for f in files:
        try: d = json.loads(open(f,'rb').read().decode('utf-8','replace'))
        except Exception: nonres += 1; continue
        if not (isinstance(d, dict) and isinstance(d.get('resourceType'), str)): nonres += 1; continue
        res.append(f)
    open(f'{out}/list-{ver}.txt','w').write('\n'.join(res)+'\n')
    print(f'{ver}: json_files={len(files)} resources={len(res)} non_resources={nonres}')
