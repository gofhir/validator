# Mutation runner: every mutation is ONE replacement applied in a COPY of the worktree (never in the worktree).
# Usage: mutations.py <copy> <worktree> <out dir> [ids...]
import subprocess, sys, os, shutil, difflib, time
COPY, WT, OUT = sys.argv[1:4]
ONLY = sys.argv[4:]
TY = 'pkg/typerules/typerules.go'; VA = 'pkg/validator/validator.go'; DG = 'pkg/issue/diagnostics.go'; FJ = 'internal/tools/hl7diff/families.json'
M = [
 ('M01-no-urn-prefix', TY, 'var absolutePrefixes = [...]string{"urn:", "http:", "https:"}', 'var absolutePrefixes = [...]string{"http:", "https:"}'),
 ('M02-case-insensitive', TY, 'strings.HasPrefix(text, p)', 'strings.HasPrefix(strings.ToLower(text), p)'),
 ('M03-trim-before-compare', TY, 'strings.HasPrefix(text, p)', 'strings.HasPrefix(strings.TrimSpace(text), p)'),
 ('M04-substring-not-prefix', TY, 'strings.HasPrefix(text, p)', 'strings.Contains(text, p)'),
 ('M05-no-descent-into-identifier', TY, '\t\t\t\tr.check(cv, child)\n', '\t\t\t\tr.check(cv, child)\n\t\t\t\tif ruleOf(cv.TypeCode) != nil {\n\t\t\t\t\tcontinue\n\t\t\t\t}\n'),
 ('M06-skip-contained-and-entries', TY, 'if rc.FHIRPath != resourceType {', 'if false {'),
 ('M07-report-at-system', TY, 'elementvalues.ItemPath(child, cv, r.path()))', 'elementvalues.ItemPath(child, cv, r.path())+"."+rule.Property)'),
 ('M08-families-without-entry', FJ, '''    {
      "name": "identifier-system-absolute",
      "rule": "equal",
      "gofhir": [
        "TYPE_IDENTIFIER_SYSTEM_NOT_ABSOLUTE"
      ],
      "hl7": [
        "Type_Specific_Checks_DT_Identifier_System"
      ]
    },
''', ''),
 ('M09-catalogue-severity-warning', DG, '\t\tSeverity: SeverityError,\n\t\tCode:     CodeCodeInvalid,\n\t\tTemplate: "Identifier.system must be an absolute reference, not a local reference",', '\t\tSeverity: SeverityWarning,\n\t\tCode:     CodeCodeInvalid,\n\t\tTemplate: "Identifier.system must be an absolute reference, not a local reference",'),
 ('M10-rule-applied-to-starting-value', TY, '\tr := &run{v: v, result: result}\n', '\tr := &run{v: v, result: result}\n\tr.check(elementvalues.Value{TypeCode: sd.Type, Value: data}, nil)\n'),
 ('M11-phase-skipped-in-conformance', VA, '\tif v.typeRules == nil || skip {', '\tif v.typeRules == nil || skip || vs != nil {'),
 ('M12-phase-runs-when-profileOnly', VA, '\tif v.typeRules == nil || skip {', '\tif v.typeRules == nil {'),
 ('M13-reporting-run-uses-requested-profile', VA, '\tif vs == nil {\n\t\tif rt, _ := data[resourceTypeKey].(string); rt != "" {\n\t\t\tif core := v.registry.GetByType(rt); core != nil {\n\t\t\t\tsd = core\n\t\t\t}\n\t\t}\n\t}\n', ''),
 ('M14-no-seen-set', TY, 'if !r.seen.add(reflect.ValueOf(m).Pointer()) {', 'if !r.seen.add(reflect.ValueOf(m).Pointer()) && false {'),
 ('M15-skip-primitive-extensions', TY, '\t\t\t\t\tif m = cv.Ext; m == nil {', '\t\t\t\t\tif m = cv.Ext; m == nil || true {'),
 ('M16-nonstring-system-as-empty', TY, '\tif text, ok := m[rule.Property].(string); ok && rule.Violated(text) {', '\tif val, present := m[rule.Property]; present && rule.Violated(func() string { s, _ := val.(string); return s }()) {'),
 ('M21-holdsResource-never-set', TY, '\t\t\t\t\tr.holdsResource = true\n', ''),
 ('M22-single-for-many-not-item-zero', TY, '\t\treturn 0\n', '\t\treturn -1\n'),
 ('M23-array-index-dropped', TY, '\t\treturn cv.Index\n', '\t\treturn -1\n'),
 ('M25-bare-skip-ignores-sibling', TY, '_, hasSibling := inst["_"+name]', '_, hasSibling := inst["_"+name]\n\thasSibling = false'),
 ('M26-seen-set-forgets-inline', TY, '\tfor _, k := range s.few[:s.n] {', '\tfor _, k := range s.few[:0] {'),
 ('M24-exact-type-match-loosened', TY, 'if rules[i].Type == typeCode {', 'if strings.HasPrefix(typeCode, rules[i].Type[:3]) {'),
 ('M18-no-fresh-across-layers', TY, '\tc, ok := done.Fresh(inst, c)\n\tif !ok {\n\t\treturn\n\t}\n', ''),
 ('M19-no-dropReported', VA, '\t\tresult.Issues = dropReported(result.Issues, from, reported, nested)', '\t\t_, _, _, _ = from, reported, nested, dropReported'),
 ('M20-families-hl7-id-wrong', FJ, '"Type_Specific_Checks_DT_Identifier_System"', '"Type_Specific_Checks_DT_Identifier_Systemx"'),
]
TESTS = os.environ.get('MUT_TESTS', 'IdentifierSystemAbsolute|TypeRules|RuleJudges')
os.makedirs(OUT, exist_ok=True)
res = open(OUT + '/result.txt', 'a')
for mid, path, old, new in M:
    if ONLY and not any(mid.startswith(o) for o in ONLY): continue
    src = open(f'{WT}/{path}').read()
    if src.count(old) != 1:
        res.write(f'{mid}: PATCH-DOES-NOT-APPLY (occurrences={src.count(old)})\n'); res.flush(); continue
    mut = src.replace(old, new)
    open(f'{COPY}/{path}', 'w').write(mut)
    open(f'{OUT}/{mid}.patch', 'w').writelines(difflib.unified_diff(src.splitlines(True), mut.splitlines(True), f'a/{path}', f'b/{path}'))
    t0 = time.time()
    p = subprocess.run(['go', 'test', '-count=1', '-failfast', '-run', TESTS, './pkg/typerules', './pkg/validator', './internal/tools/hl7diff'], cwd=COPY, capture_output=True, text=True)
    log = p.stdout + p.stderr
    open(f'{OUT}/{mid}.log', 'w').write(log)
    first = next((l.strip() for l in log.splitlines() if l.lstrip().startswith('--- FAIL')), '')
    if p.returncode == 0: verdict = 'SURVIVED (targeted tests)'
    elif 'build failed' in log or '[setup failed]' in log: verdict = 'BUILD-FAILED'
    else: verdict = 'KILLED'
    res.write(f'{mid}: {verdict} in {time.time()-t0:.0f}s {first}\n'); res.flush()
    shutil.copy(f'{WT}/{path}', f'{COPY}/{path}')
