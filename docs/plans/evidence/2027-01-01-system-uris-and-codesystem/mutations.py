# mutations.py <work dir> [name...]: applies one fault at a time to the code of increment A through `go test -overlay`
# (the repository is not written) and runs the tests that should detect it. A fault is detected when a test fails; a
# build failure is not a detection. Exits 1 if one survives. Run it from the repository root.
import json, os, subprocess, sys

RES, TY = 'pkg/typerules/resource.go', 'pkg/typerules/typerules.go'
VA, URI = 'pkg/validator/validator.go', 'internal/uri/uri.go'
SCOPE = 'pkg/validator/extension_scope.go'
V, U, T = './pkg/validator/', './internal/uri/', './pkg/typerules/'
ALL = '^TestSystemURI'

M = [
    ('exclude forgotten', RES, '[]string{includeElement, excludeElement}', '[]string{includeElement}', V, ALL),
    ('only the root', TY, 'if r.resourceRulesWanted {', 'if r.resourceRulesWanted && !strings.Contains(fhirPath, ".") {', V, ALL),
    ('contained skipped', TY, 'if r.resourceRulesWanted {', 'if r.resourceRulesWanted && !strings.Contains(fhirPath, ".contained") {', V, ALL),
    ('fragment accepted', RES, '!ok || uri.HasScheme(system) {', '!ok || uri.HasScheme(system) || strings.HasPrefix(system, "#") {', V, ALL),
    ('fragment hint dropped', RES, 'if strings.HasPrefix(system, "#") {', 'if false && strings.HasPrefix(system, "#") {', V, 'TestSystemURIMessages'),
    ('upper case not a scheme', URI, "case 'a' <= c && c <= 'z' || 'A' <= c && c <= 'Z':", "case 'a' <= c && c <= 'z':", U, 'TestScheme'),
    ('underscore in a scheme', URI, "c == '+' || c == '-' || c == '.'", "c == '+' || c == '-' || c == '.' || c == '_'", U, 'TestScheme'),
    ('digit starts a scheme', URI, "case i > 0 && ('0'", "case i >= 0 && ('0'", U, 'TestScheme'),
    ('empty scheme', URI, 'if !ok || scheme == "" {', 'if !ok {', U, 'TestScheme'),
    ('mailto: rejected', URI, '_, _, ok := Scheme(s)\n\treturn ok', '_, rest, ok := Scheme(s)\n\treturn ok && rest != ""', V, ALL),
    ('url of any resource', RES, '(identifiedByURL[typeName] || r.v.registry.IsCanonicalResource(typeName))', 'r.v.registry.IsResourceType(typeName)', V, ALL),
    ('Contract skipped', RES, '"Contract": true, ', '', V, ALL),
    ('Composition skipped', RES, '"Composition": true, ', '', V, ALL),
    ('ResearchStudy skipped', RES, ', "ResearchStudy": true', '', V, ALL),
    ('canonical resources skipped', RES, '|| r.v.registry.IsCanonicalResource(typeName))', ')', V, ALL),
    ('url with no element judged', RES, '&&\n\t\tsd.Tree().ByID(typeName+"."+urlElement) != nil {', '{', V, ALL),
    ('contains forgotten', RES, '\t\tr.containedSystems(expansion)\n', '\t\t_ = expansion\n', V, ALL),
    ('only the first level of contains', RES, '\t\tr.containedSystems(item)\n', '', V, ALL),
    ('compose left on the path', RES, '\t\t}\n\t\tr.steps = r.steps[:len(r.steps)-1]\n\t}', '\t\t}\n\t}', V, ALL),
    ('contains item left on the path', RES, 'r.containedSystems(item)\n\t\tr.steps = r.steps[:len(r.steps)-1]\n', 'r.containedSystems(item)\n', V, ALL),
    ('single object skipped', RES, '\tcase map[string]any:\n\t\tf(0, v)\n', '', T, 'TestResourceRulesSingleObjectForAnArray'),
    ('the rules run for each profile', VA, 'typerules.WithResourceRules(ctx, firstResourceRules(ctx, data))', 'typerules.WithResourceRules(ctx, firstResourceRules(ctx, data) || true)', V, ALL),
    ('conformance check does not judge', VA, 'typerules.WithResourceRules(ctx, firstResourceRules(ctx, data))', 'typerules.WithResourceRules(ctx, firstResourceRules(ctx, data) && vs == nil)', V, ALL),
    ('a check keeps the walk that reached it', VA, 'ctx = typerules.WithResourceRules(ctx, firstResourceRules(ctx, data))', 'if !firstResourceRules(ctx, data) {\n\t\tctx = typerules.WithResourceRules(ctx, false)\n\t}', V, ALL),
    ('mark shared with the extensions', SCOPE, 'return s.ruled }', 'return s.checked }', V, ALL),
    ('IDs swapped', RES, 'issue.DiagValueSetSystemNotAbsolute', 'issue.DiagCanonicalURLNotAbsolute', V, ALL),
]


def main():
    work, only = os.path.abspath(sys.argv[1]), sys.argv[2:]
    os.makedirs(work, exist_ok=True)
    survivors = 0
    print('| Fault | Detected by | Result |\n|---|---|---|')
    for name, path, old, new, pkg, run in M:
        if only and name not in only:
            continue
        with open(path) as f:
            source = f.read()
        if source.count(old) != 1:
            sys.exit(f'{name}: {source.count(old)} places to change in {path}')
        mutated, overlay = os.path.join(work, 'mutant.go'), os.path.join(work, 'overlay.json')
        with open(mutated, 'w') as f:
            f.write(source.replace(old, new))
        with open(overlay, 'w') as f:
            json.dump({'Replace': {os.path.abspath(path): mutated}}, f)
        p = subprocess.run(['go', 'test', '-overlay', overlay, '-count=1', '-failfast', pkg, '-run', run], capture_output=True, text=True)
        failed = [line.split()[2] for line in p.stdout.splitlines() if line.startswith('--- FAIL:')]
        killed = p.returncode != 0 and bool(failed)
        survivors += not killed
        if not killed:
            print((p.stdout + p.stderr)[-1500:], file=sys.stderr)
        print(f'| {name} | {", ".join(failed) or run} | {"detected" if killed else "SURVIVED"} |', flush=True)
    sys.exit(survivors > 0)


main()
