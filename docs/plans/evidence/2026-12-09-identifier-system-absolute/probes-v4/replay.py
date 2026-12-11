#!/usr/bin/env python3
"""Review-only minimal phase. No production changes; run from repository root."""
import json, os, pathlib, subprocess, tempfile
root=pathlib.Path.cwd()
out=pathlib.Path(tempfile.mkdtemp(prefix="validator-v4-",dir="/private/tmp"))
phase = '// Review-only minimal rule, to isolate the v4 guard from traversal design.\nfunc v4ReviewPhase(data map[string]any, sd *registry.StructureDefinition, vs *valueScope, result *issue.Result) {\n if vs != nil && (vs.at != nil || vs.profileOnly) { return }\n var walk func(any, string, bool)\n walk = func(x any, path string, identifier bool) {\n  switch m := x.(type) {\n  case map[string]any:\n   if identifier { if s, ok := m["system"].(string); ok && !strings.HasPrefix(s,"urn:") && !strings.HasPrefix(s,"http:") && !strings.HasPrefix(s,"https:") {\n    result.Issues = append(result.Issues, issue.Issue{Severity:issue.SeverityError, Code:issue.CodeCodeInvalid, MessageID:"V4_REVIEW_RULE", Expression:[]string{path}})\n   } }\n   for k,v := range m { walk(v,path+"."+k,k=="identifier" || k=="valueIdentifier") }\n  case []any:\n   for _,v := range m { walk(v,path,identifier) }\n  }\n }\n walk(data,sd.Type,sd.Type=="Identifier")\n}\n'
test = 'func TestV4ReviewGuard(t *testing.T) {\n base := "../../docs/plans/evidence/2026-12-09-identifier-system-absolute/probes-r2/"\n files, _ := filepath.Glob(base+"ig-4.0.1/*.json")\n var defs [][]byte\n for _, f := range files { b,e := os.ReadFile(f); if e!=nil {t.Fatal(e)}; defs=append(defs,b) }\n v,e := New(WithVersion("4.0.1"),WithNoTerminology(),WithConformanceResources(defs)); if e!=nil {t.Fatal(e)}\n for _,name := range []string{"profile-discriminator-local","profile-discriminator-absolute","reference-layers"} {\n  b,e := os.ReadFile(base+"in/"+name+".json"); if e!=nil {t.Fatal(e)}\n  r,e := v.Validate(context.Background(),b); if e!=nil {t.Fatal(e)}\n  for _,i := range r.Issues { t.Logf("%s: %s %v",name,i.MessageID,i.Expression) }\n }\n}\n'

source=(root/"pkg/validator/validator.go").read_text()
tests=(root/"pkg/validator/slicematch_test.go").read_text().replace('"encoding/json"','"encoding/json"\n"context"\n"path/filepath"')+"\n"+test
(out/"tests.go").write_text(tests)
env=dict(os.environ,GOFLAGS="-mod=mod",GOPROXY="off",GOTMPDIR=str(out),GOCACHE="/private/tmp/v4-review-cache")
for mode in ["baseline","v4","fixed"]:
 replacements={str(root/"pkg/validator/slicematch_test.go"):str(out/"tests.go")}
 if mode!="baseline":
  added=phase
  if mode=="fixed":
   added=added.replace("vs.at != nil || vs.profileOnly","sd.Kind != registry.KindResource || vs.profileOnly")
  changed=source.replace("v.ucumPhase(ctx, data, sd, result, profileOnly)","v.ucumPhase(ctx, data, sd, result, profileOnly)\n v4ReviewPhase(data, sd, vs, result)")+"\n"+added
  (out/"validator.go").write_text(changed)
  replacements[str(root/"pkg/validator/validator.go")]=str(out/"validator.go")
 overlay=out/"overlay.json"
 overlay.write_text(json.dumps({"Replace":replacements}))
 print("MODE:",mode,flush=True)
 subprocess.run(["go","test","-overlay",str(overlay),"./pkg/validator","-run","^TestV4ReviewGuard$","-count=1","-v"],env=env,check=True)
