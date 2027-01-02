package validator

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/gofhir/validator/v2/pkg/issue"
	"github.com/gofhir/validator/v2/pkg/registry"
	"github.com/gofhir/validator/v2/pkg/typerules"
)

// Plan docs/plans/2027-01-01-system-uris-and-codesystem.md (#303, increment A), ADR-015. "An absolute URI" is the
// definition of ValueSet.compose.include.system and expansion.contains.system, and of the canonical url of a resource
// (R4, R4B, R5). The expected findings of testdata/system_uris/probes.jsonl are written by hand from section 3 of the
// plan, never from this library.

var suVersions = []string{"4.0.1", "4.3.0", "5.0.0"}

// suLabels are the families of the probes' findings that are implemented.
var suLabels = map[issue.DiagnosticID]string{
	issue.DiagValueSetSystemNotAbsolute: "ABS-SYS",
	issue.DiagCanonicalURLNotAbsolute:   "ABS-URL",
}

// suFindings validates body and returns the findings of this increment as "label severity code path", sorted.
func suFindings(t testing.TB, res *issue.Result) []string {
	t.Helper()
	got := []string{}
	for _, is := range res.Issues {
		if label, ok := suLabels[issue.DiagnosticID(is.MessageID)]; ok {
			got = append(got, fmt.Sprintf("%s %s %s %s", label, is.Severity, is.Code, strings.Join(is.Expression, ",")))
		}
	}
	slices.Sort(got)
	return got
}

func suValidate(t testing.TB, v *Validator, body []byte, opts ...ValidateOption) *issue.Result {
	t.Helper()
	res, err := v.Validate(checkedCtx(t), body, opts...)
	if err != nil {
		t.Fatal(err)
	}
	return res
}

func suSys(path string) string { return "ABS-SYS error invalid " + path }

func suURL(path string) string { return "ABS-URL error invalid " + path + ".url" }

type suProbe struct {
	Name     string                 `json:"name"`
	Want     map[string][][4]string `json:"want"`
	Resource json.RawMessage        `json:"resource"`
}

// suProbes reads the probes and fails on an expectation that could pass in silence: a name given twice, a version
// without its list of findings, or a probe that HL7's stored results do not have, and the other way round.
func suProbes(t testing.TB) []suProbe {
	t.Helper()
	var out []suProbe
	names := map[string]bool{}
	suLines(t, filepath.Join("testdata", "system_uris", "probes.jsonl"), func(line []byte) {
		var p suProbe
		if err := json.Unmarshal(line, &p); err != nil {
			t.Fatal(err)
		}
		if names[p.Name] {
			t.Fatalf("two probes named %s", p.Name)
		}
		names[p.Name] = true
		for _, version := range suVersions {
			if p.Want[version] == nil {
				t.Fatalf("%s: no list of findings for %s", p.Name, version)
			}
		}
		out = append(out, p)
	})
	if len(out) != 358 {
		t.Fatalf("%d probes, want 358", len(out))
	}
	compared := map[string]map[string]bool{}
	suLines(t, filepath.Join("..", "..", "docs", "plans", "evidence", "2027-01-01-system-uris-and-codesystem", "hl7.jsonl"),
		func(line []byte) {
			var h struct{ Version, Name string }
			if err := json.Unmarshal(line, &h); err != nil {
				t.Fatal(err)
			}
			if compared[h.Version] == nil {
				compared[h.Version] = map[string]bool{}
			}
			if compared[h.Version][h.Name] || !names[h.Name] {
				t.Fatalf("HL7 %s: %s is there twice or is no probe", h.Version, h.Name)
			}
			compared[h.Version][h.Name] = true
		})
	for _, version := range suVersions {
		if len(compared[version]) != len(names) {
			t.Fatalf("HL7 %s: %d probes, want %d", version, len(compared[version]), len(names))
		}
	}
	return out
}

func suLines(t testing.TB, path string, each func([]byte)) {
	t.Helper()
	f, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	lines := bufio.NewScanner(f)
	lines.Buffer(nil, 1<<20)
	for lines.Scan() {
		each(lines.Bytes())
	}
	if err := lines.Err(); err != nil {
		t.Fatal(err)
	}
}

func suProbeNamed(t testing.TB, probes []suProbe, name string) []byte {
	t.Helper()
	for _, p := range probes {
		if p.Name == name {
			return p.Resource
		}
	}
	t.Fatalf("no probe %s", name)
	return nil
}

// Every probe, in every version: the findings of this increment, no more and no less.
func TestSystemURIProbes(t *testing.T) {
	probes := suProbes(t)
	for _, version := range suVersions {
		t.Run(version, func(t *testing.T) {
			v := crValidator(t, version)
			for _, p := range probes {
				want := []string{}
				for _, f := range p.Want[version] {
					if strings.HasPrefix(f[0], "ABS-") {
						want = append(want, strings.Join(f[:], " "))
					}
				}
				slices.Sort(want)
				res := suValidate(t, v, p.Resource)
				if got := suFindings(t, res); !slices.Equal(got, want) {
					t.Errorf("%s: got %q, want %q%s", p.Name, got, want, bjDump(res))
				}
			}
		})
	}
}

// The control of the reported files: a contained code system named by its url, and "#c1" only in the extension of
// include._system. Without the extension, R4 and R4B report dom-3 (the contained resource is not referenced).
func TestSystemURIContainedControl(t *testing.T) {
	probes := suProbes(t)
	for _, version := range suVersions {
		t.Run(version, func(t *testing.T) {
			v := crValidator(t, version)
			errorsOf := func(name string) []string {
				var out []string
				for _, is := range suValidate(t, v, suProbeNamed(t, probes, name)).Issues {
					if is.Severity == issue.SeverityError {
						out = append(out, is.MessageID+" "+is.Diagnostics)
					}
				}
				return out
			}
			if version == "5.0.0" {
				// R5's ValueSet has no dom-3, and the extension of the probe is not defined there.
				if got := errorsOf("g-noext"); len(got) != 0 {
					t.Errorf("g-noext: %q, want no error", got)
				}
				return
			}
			if got := errorsOf("g-good"); len(got) != 0 {
				t.Errorf("g-good: %q, want no error", got)
			}
			if got := errorsOf("g-noext"); len(got) != 1 || !strings.Contains(got[0], "dom-3") {
				t.Errorf("g-noext: %q, want dom-3 only", got)
			}
		})
	}
}

func TestSystemURIMessages(t *testing.T) {
	v := crValidator(t, "4.0.1")
	messages := func(body string) []string {
		var out []string
		for _, is := range suValidate(t, v, []byte(body)).Issues {
			if _, ok := suLabels[issue.DiagnosticID(is.MessageID)]; ok {
				out = append(out, is.Diagnostics)
			}
		}
		return out
	}
	body := `{"resourceType":"ValueSet","status":"active","url":"ValueSet/a","compose":{"include":[{"system":"CodeSystem/c1"},{"system":"#c1"}]}}`
	want := []string{
		"the url 'ValueSet/a' is not an absolute URI",
		"the system 'CodeSystem/c1' is not an absolute URI",
		"the system '#c1' is not an absolute URI; a contained code system is named by its url",
	}
	got := messages(body)
	slices.Sort(got)
	slices.Sort(want)
	if !slices.Equal(got, want) {
		t.Errorf("got %q, want %q", got, want)
	}
}

// Include, exclude and nested contains, of a resource at any depth: in a Bundle in a Bundle, contained and in
// Parameters. An empty url is a relative reference too, and an object written where an array goes is its item 0.
func TestSystemURIPositions(t *testing.T) {
	const vs = `{"resourceType":"ValueSet","id":"a","status":"active","url":"a","compose":{"include":[{"system":"http://a"},{"system":"b"}],"exclude":[{"system":"c"}]},"expansion":{"timestamp":"2027-01-01T00:00:00Z","contains":[{"system":"http://a","code":"1","contains":[{"code":"2","system":"http://a","contains":[{"system":"d","code":"3"}]}]}]}}`
	found := func(at string) []string {
		return []string{
			suSys(at + ".compose.exclude[0]"), suSys(at + ".compose.include[1]"),
			suSys(at + ".expansion.contains[0].contains[0].contains[0]"), suURL(at),
		}
	}
	for _, version := range suVersions {
		t.Run(version, func(t *testing.T) {
			v := crValidator(t, version)
			check := func(name, body string, want []string) {
				t.Helper()
				slices.Sort(want)
				res := suValidate(t, v, []byte(body))
				if got := suFindings(t, res); !slices.Equal(got, want) {
					t.Errorf("%s: got %q, want %q%s", name, got, want, bjDump(res))
				}
			}
			check("root", vs, found("ValueSet"))
			check("bundle in bundle", `{"resourceType":"Bundle","type":"collection","entry":[{"fullUrl":"urn:uuid:0c3151bd-1cbf-4d64-b04d-cd9187a4c6e0","resource":{"resourceType":"Bundle","type":"collection","entry":[{"fullUrl":"urn:uuid:1c3151bd-1cbf-4d64-b04d-cd9187a4c6e0","resource":`+vs+`}]}}]}`,
				found("Bundle.entry[0].resource.entry[0].resource"))
			check("contained in parameters", `{"resourceType":"Parameters","parameter":[{"name":"a","part":[{"name":"b","resource":{"resourceType":"Questionnaire","status":"active","url":"http://q","contained":[`+vs+`]}}]}]}`,
				found("Parameters.parameter[0].part[0].resource.contained[0]"))
			check("siblings", `{"resourceType":"ValueSet","status":"active","expansion":{"timestamp":"2027-01-01T00:00:00Z","contains":[{"system":"a","code":"1"},{"system":"b","code":"2"}]}}`,
				[]string{suSys("ValueSet.expansion.contains[0]"), suSys("ValueSet.expansion.contains[1]")})
			check("empty url", `{"resourceType":"ValueSet","status":"active","url":""}`, []string{suURL("ValueSet")})
			check("single for many", `{"resourceType":"ValueSet","status":"active","compose":{"include":{"system":"#c1"}}}`,
				[]string{suSys("ValueSet.compose.include[0]")})
			check("not a string", `{"resourceType":"ValueSet","status":"active","url":{"a":"b"},"compose":{"include":[{"system":["a"]},null,"x"]}}`, []string{})
		})
	}
}

// A number written where the url goes is reported as such and read as its text, which is no absolute URI (ADR-006).
func TestSystemURIWrongJSONType(t *testing.T) {
	for _, version := range suVersions {
		t.Run(version, func(t *testing.T) {
			res := suValidate(t, crValidator(t, version), []byte(`{"resourceType":"ValueSet","status":"active","url":1}`))
			var got []string
			for _, is := range res.Issues {
				if is.Severity == issue.SeverityError {
					got = append(got, is.MessageID+" "+strings.Join(is.Expression, ","))
				}
			}
			slices.Sort(got)
			want := []string{"CANONICAL_URL_NOT_ABSOLUTE ValueSet.url", "TYPE_WRONG_JSON_TYPE ValueSet.url"}
			if !slices.Equal(got, want) {
				t.Errorf("got %q, want %q%s", got, want, bjDump(res))
			}
		})
	}
}

// Of the resources that have a url, those whose url is not canonical nor, in the text of their definition, an
// identifier: a network address.
var suNetworkAddresses = []string{"Device", "DeviceDefinition"}

// A3 over every resource of each version: a relative url is an error where the type has a url that is canonical.
func TestSystemURIEveryResourceWithURL(t *testing.T) {
	// The resources with a root url, by version, counted in the core packages.
	withURL := map[string]int{"4.0.1": 31, "4.3.0": 32, "5.0.0": 38}
	for _, version := range suVersions {
		t.Run(version, func(t *testing.T) {
			v := crValidator(t, version)
			n := 0
			for _, name := range v.registry.AllTypes() {
				sd := v.registry.GetByType(name)
				if sd == nil || sd.Kind != registry.KindResource || sd.Abstract || sd.Tree().ByID(name+".url") == nil {
					continue
				}
				n++
				want := []string{suURL(name)}
				if slices.Contains(suNetworkAddresses, name) {
					want = []string{}
				}
				res := suValidate(t, v, []byte(`{"resourceType":"`+name+`","url":"x"}`))
				if got := suFindings(t, res); !slices.Equal(got, want) {
					t.Errorf("%s: got %q, want %q", name, got, want)
				}
			}
			if n != withURL[version] {
				t.Errorf("%d resources with a url, want %d", n, withURL[version])
			}
			// A type without a url element has no url to judge.
			for _, body := range []string{`{"resourceType":"Patient","url":"x"}`, `{"resourceType":"Observation","url":"x"}`} {
				if got := suFindings(t, suValidate(t, v, []byte(body))); len(got) != 0 {
					t.Errorf("%s: got %q, want none", body, got)
				}
			}
		})
	}
}

// The rules of a resource run once for it in a validation, whatever the number of profiles: each invocation
// adds its issues to the result, before dropReported could hide a copy.
func TestSystemURIOncePerResource(t *testing.T) {
	v := crValidator(t, "4.0.1")
	body := []byte(`{"resourceType":"Bundle","type":"collection","entry":[{"resource":{"resourceType":"ValueSet","url":"a","contained":[{"resourceType":"ValueSet","url":"b"}]}}]}`)
	var data map[string]any
	if err := json.Unmarshal(body, &data); err != nil {
		t.Fatal(err)
	}
	core := v.registry.GetByType("Bundle")
	ctx := withExtensionScope(checkedCtx(t))
	result := issue.NewResult()
	for range 3 {
		v.typeRulesPhase(ctx, data, core, nil, result, false)
	}
	want := []string{suURL("Bundle.entry[0].resource"), suURL("Bundle.entry[0].resource.contained[0]")}
	slices.Sort(want)
	if got := suFindings(t, result); !slices.Equal(got, want) {
		t.Errorf("three walks: got %q, want %q", got, want)
	}
	// A conformance check has its own scope, so its walk judges the resources again; one of the profile alone does
	// not run the rules.
	again := issue.NewResult()
	v.typeRulesPhase(withExtensionScope(ctx), data, core, &valueScope{}, again, false)
	if got := suFindings(t, again); !slices.Equal(got, want) {
		t.Errorf("conformance check: got %q, want %q", got, want)
	}
	// The context of a check may come from a walk that does not judge them: the check says so for its own.
	inherited := issue.NewResult()
	v.typeRulesPhase(typerules.WithResourceRules(withExtensionScope(ctx), false), data, core, &valueScope{}, inherited, false)
	if got := suFindings(t, inherited); !slices.Equal(got, want) {
		t.Errorf("check reached from a walk that does not judge: got %q, want %q", got, want)
	}
	skipped := issue.NewResult()
	v.typeRulesPhase(withExtensionScope(ctx), data, core, &valueScope{profileOnly: true}, skipped, true)
	if got := suFindings(t, skipped); len(got) != 0 {
		t.Errorf("profile alone: got %q, want none", got)
	}
}

// Three profiles, declared and requested: one issue each.
func TestSystemURIThreeProfiles(t *testing.T) {
	names := []string{"a", "b", "c"}
	defs := make([][]byte, 0, len(names))
	urls := make([]string, 0, len(names))
	for _, n := range names {
		url := "http://example.org/fhir/StructureDefinition/vs-" + n
		urls = append(urls, url)
		defs = append(defs, []byte(`{"resourceType":"StructureDefinition","fhirVersion":"4.0.1","url":"`+url+`","name":"P`+n+`","status":"draft","kind":"resource","abstract":false,"type":"ValueSet","baseDefinition":"http://hl7.org/fhir/StructureDefinition/ValueSet","derivation":"constraint","differential":{"element":[{"id":"ValueSet.title","path":"ValueSet.title","max":"1"}]}}`))
	}
	v := crValidator(t, "4.0.1", defs...)
	res := suValidate(t, v, []byte(`{"resourceType":"ValueSet","status":"active","url":"a","meta":{"profile":["`+urls[0]+`","`+urls[1]+`"]},"compose":{"include":[{"system":"b"}]}}`), ValidateWithProfile(urls[2]))
	want := []string{suSys("ValueSet.compose.include[0]"), suURL("ValueSet")}
	if got := suFindings(t, res); !slices.Equal(got, want) {
		t.Errorf("got %q, want %q%s", got, want, bjDump(res))
	}
}

// A slice decided by a profile: the check of conformance judges the entry's resource in full, so one with a system
// that is not absolute does not match, and the validation that reports still reports it once.
func TestSystemURIInSliceByProfile(t *testing.T) {
	const inner, outer = "http://example.org/fhir/StructureDefinition/su-inner", "http://example.org/fhir/StructureDefinition/su-outer"
	for _, version := range suVersions {
		t.Run(version, func(t *testing.T) {
			sd := func(url, name, typ, elements string) []byte {
				return []byte(`{"resourceType":"StructureDefinition","fhirVersion":"` + version + `","url":"` + url + `","name":"` + name + `","status":"draft","kind":"resource","abstract":false,"type":"` + typ + `","baseDefinition":"http://hl7.org/fhir/StructureDefinition/` + typ + `","derivation":"constraint","differential":{"element":[` + elements + `]}}`)
			}
			v := crValidator(t, version,
				sd(inner, "SUInner", "ValueSet", `{"id":"ValueSet.status","path":"ValueSet.status","min":1}`),
				sd(outer, "SUOuter", "Bundle", `{"id":"Bundle.entry","path":"Bundle.entry","slicing":{"discriminator":[{"type":"profile","path":"resource"}],"rules":"closed"}},{"id":"Bundle.entry:vs","path":"Bundle.entry","sliceName":"vs","min":1},{"id":"Bundle.entry:vs.resource","path":"Bundle.entry.resource","min":1,"type":[{"code":"ValueSet","profile":["`+inner+`"]}]}`))
			for _, c := range []struct {
				system  string
				want    []string
				noMatch int
			}{
				{"http://a", []string{}, 0},
				{"#c1", []string{suSys("Bundle.entry[0].resource.compose.include[0]")}, 1},
			} {
				body := `{"resourceType":"Bundle","type":"collection","entry":[{"fullUrl":"urn:uuid:0c3151bd-1cbf-4d64-b04d-cd9187a4c6e0","resource":{"resourceType":"ValueSet","status":"active","compose":{"include":[{"system":"` + c.system + `"}]}}}]}`
				res := suValidate(t, v, []byte(body), ValidateWithProfile(outer))
				if got := suFindings(t, res); !slices.Equal(got, c.want) {
					t.Errorf("%s: got %q, want %q%s", c.system, got, c.want, bjDump(res))
				}
				if got := isaCount(res, issue.DiagSlicingNoMatch); got != c.noMatch {
					t.Errorf("%s: %d SLICING_NO_MATCH, want %d%s", c.system, got, c.noMatch, bjDump(res))
				}
			}
		})
	}
}

// The new IDs are in the catalog with the severity and code of HL7, and families.json pairs them with HL7's.
func TestSystemURIDiagnostics(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join("..", "..", "internal", "tools", "hl7diff", "families.json"))
	if err != nil {
		t.Fatal(err)
	}
	var doc struct {
		Families []struct {
			Rule   string   `json:"rule"`
			Gofhir []string `json:"gofhir"`
			HL7    []string `json:"hl7"`
		} `json:"families"`
	}
	if err := json.NewDecoder(bytes.NewReader(raw)).Decode(&doc); err != nil {
		t.Fatal(err)
	}
	for id, hl7 := range map[issue.DiagnosticID][]string{
		issue.DiagValueSetSystemNotAbsolute: {"VALUESET_INCLUDE_SYSTEM_ABSOLUTE", "VALUESET_INCLUDE_SYSTEM_ABSOLUTE_FRAG"},
		issue.DiagCanonicalURLNotAbsolute:   {"TYPE_SPECIFIC_CHECKS_CANONICAL_ABSOLUTE", "TYPE_SPECIFIC_CHECKS_CANONICAL_CONTAINED"},
	} {
		tmpl, ok := issue.GetDiagnosticTemplate(id)
		if !ok || tmpl.Severity != issue.SeverityError || tmpl.Code != issue.CodeInvalid {
			t.Errorf("%s: severity %q, code %q; want error, invalid", id, tmpl.Severity, tmpl.Code)
		}
		paired := false
		for _, f := range doc.Families {
			if slices.Contains(f.Gofhir, string(id)) {
				paired = f.Rule == "equal" && slices.Equal(f.HL7, hl7)
			}
		}
		if !paired {
			t.Errorf("%s is not paired with %v at the equal location", id, hl7)
		}
	}
}
