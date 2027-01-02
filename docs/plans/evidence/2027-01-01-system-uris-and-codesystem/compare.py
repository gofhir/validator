# compare.py <gofhir-validator binary> <work dir>: increment A against HL7 7.0.11 (-tx n/a), as multisets of
# (family, severity, code, path), on the 358 probes of pkg/validator/testdata/system_uris/probes.jsonl in R4, R4B and R5.
#
# hl7.jsonl holds HL7's findings of the families of #303 and #302. Of the library, only the findings of increment A are
# counted (the csd-4 that R5's core definition already gives belongs to increment C). The differences must be exactly
# those of expected-differences-A.json, written before the code from the plan's rules, and every one in an absolute-URI
# family needs a reason below. Exits 1 otherwise.
import collections, json, os, re, subprocess, sys

HERE = os.path.dirname(os.path.abspath(__file__))
REPO = os.path.join(HERE, '..', '..', '..', '..')
VERSIONS = ['4.0.1', '4.3.0', '5.0.0']
SCHEME = re.compile(r'[A-Za-z][A-Za-z0-9+.\-]*:')
OURS = [('ABS-SYS', re.compile(r"^the system '.*' is not an absolute URI")), ('ABS-URL', re.compile(r"^the url '.*' is not an absolute URI"))]


def at(resource, path):
    for name, index in re.findall(r'\.(\w+)(?:\[(\d+)\])?', path):
        resource = resource.get(name) if isinstance(resource, dict) else None
        if index and isinstance(resource, list):
            resource = resource[int(index)]
    return resource


def value(resource, path):
    x = at(resource, path)
    return (x.get('system', '') if isinstance(x, dict) else x) or ''


def reason(side, label, path, resource):
    if label == 'ABS-CANON':
        if SCHEME.match(value(resource, path)):
            return 'RFC 3986 3.1: it has a scheme, which HL7 does not recognise (`URN:`), on a `canonical`'
        return 'own issue: relative `canonical`'
    if label not in ('ABS-SYS', 'ABS-URL'):
        return 'another increment, or not asked (plan, sections 2.2 and 3.5)'
    text = value(resource, path)
    if side == 'HL7':
        return 'RFC 3986 3.1: it has a scheme' if SCHEME.match(text) else None
    if '.contains[' in path:
        return '"An absolute URI": HL7 does not check `contains.system`'
    if path in ('Contract.url', 'Composition.url', 'ResearchStudy.url'):
        return 'canonical identifier: HL7 does not check it'
    if ':' in text and '_' in text.split(':')[0]:
        return 'RFC 3986 3.1: no `_` in a scheme'
    return None


def library(binary, work, probes, version):
    files = []
    for name, probe in sorted(probes.items()):
        files.append(os.path.join(work, name + '.json'))
        with open(files[-1], 'w') as f:
            json.dump(probe['resource'], f)
    out = subprocess.run([binary, '-version', version, '-tx', 'n/a', '-output', 'json', *files], capture_output=True, text=True).stdout
    results = json.loads(out[out.index('[\n'):])
    if len(results) != len(files):
        sys.exit(f'{len(results)} results for {len(files)} files')
    found = {}
    for result in results:
        c = collections.Counter()
        for i in result.get('issues') or []:
            # A validation that failed is reported as an issue of this code: it is not "no finding".
            if i['code'] == 'exception':
                sys.exit(f"{version}: {result['resource']} was not validated: {i['diagnostics']}")
            for label, text in OURS:
                if text.match(i['diagnostics']):
                    c[label, i['severity'], i['code'], i['expression'][0]] += 1
        found[os.path.basename(result['resource'])[:-5]] = c
    return found


def inputs():
    """The probes and HL7's findings of them, which must name the same set: a missing or a repeated one fails."""
    with open(os.path.join(REPO, 'pkg/validator/testdata/system_uris/probes.jsonl')) as f:
        lines = [json.loads(line) for line in f]
    probes = {p['name']: p for p in lines}
    if len(probes) != 358 or len(lines) != len(probes):
        sys.exit(f'{len(lines)} probes, {len(probes)} names, want 358 of each')
    for name, p in probes.items():
        if any(not isinstance(p['want'].get(v), list) for v in VERSIONS):
            sys.exit(f'{name}: a version has no list of findings')
    with open(os.path.join(HERE, 'hl7.jsonl')) as f:
        lines = [json.loads(line) for line in f]
    hl7 = {(h['version'], h['name']): collections.Counter({tuple(x[:4]): x[4] for x in h['findings']}) for h in lines}
    if len(lines) != len(hl7) or set(hl7) != {(v, n) for v in VERSIONS for n in probes}:
        sys.exit('hl7.jsonl does not hold each probe once in each version')
    with open(os.path.join(HERE, 'expected-differences-A.json')) as f:
        unknown = {k.split('|')[2] for k in json.load(f)} - set(probes)
    if unknown:
        sys.exit(f'expected differences of no probe: {sorted(unknown)}')
    return probes, hl7


def main():
    binary, work = sys.argv[1], sys.argv[2]
    os.makedirs(work, exist_ok=True)
    probes, hl7 = inputs()
    counts, table, bad, both = collections.Counter(), collections.defaultdict(lambda: collections.defaultdict(set)), 0, 0
    for version in VERSIONS:
        found = library(binary, work, probes, version)
        for name, probe in probes.items():
            a, b = found[name], hl7[version, name]
            both += sum((a & b).values())
            for side, diff in (('HL7', b - a), ('library', a - b)):
                for f, k in diff.items():
                    counts['|'.join((version, 'HL7' if side == 'HL7' else 'plan', name, *f))] += k
                    r = reason(side, f[0], f[3], probe['resource'])
                    if r is None:
                        bad += 1
                        print('UNEXPLAINED', version, name, side, f, file=sys.stderr)
                    if f[0].startswith('ABS-'):
                        table[side, r, f[0] + ' ' + f[1]][version].add(name)
    with open(os.path.join(HERE, 'expected-differences-A.json')) as f:
        expected = collections.Counter(json.load(f))
    for key in sorted((expected - counts) + (counts - expected)):
        bad += 1
        print('differs from expected-differences-A.json', key, 'expected', expected[key], 'got', counts[key], file=sys.stderr)
    print(f'Probes: {len(probes)} in each of {len(VERSIONS)} versions; findings in both: {both}; differences: {sum(counts.values())}')
    print('\n| Only in | Reason | Finding | R4 / R4B / R5 | Probes |\n|---|---|---|---|---|')
    for (side, r, label), x in sorted(table.items()):
        names = sorted(set().union(*x.values()))
        print(f'| {side} | {r} | {label} | {" / ".join(str(len(x[v])) for v in VERSIONS)} | {", ".join(names)} |')
    sys.exit(bad > 0)


main()
