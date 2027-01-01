package registry

import (
	"encoding/json"
	"testing"
)

// Plan docs/plans/2027-01-01-string-control-characters.md (#323), ADR-012: the regex R4 and R4B publish for string
// and markdown, which rejects a form feed, is corrected with the one R5 publishes for both.

const (
	stringPublishedRegex = `[ \r\n\t\S]+`
	stringCorrectedRegex = `^[\s\S]+$`
)

// regexOf gives the regex of the element id among elements, from the parsed field and from the raw JSON.
func regexOf(t *testing.T, elements []ElementDefinition, id string) (parsed, raw string) {
	t.Helper()
	for i := range elements {
		e := &elements[i]
		if e.ID != id {
			continue
		}
		for _, ty := range e.Type {
			for _, x := range ty.Extension {
				if x.URL == regexExtension {
					parsed = x.ValueString
				}
			}
		}
		var r struct {
			Type []struct {
				Extension []struct {
					URL         string `json:"url"`
					ValueString string `json:"valueString"`
				} `json:"extension"`
			} `json:"type"`
		}
		if err := json.Unmarshal(e.raw, &r); err != nil {
			t.Fatal(err)
		}
		for _, ty := range r.Type {
			for _, x := range ty.Extension {
				if x.URL == regexExtension {
					raw = x.ValueString
				}
			}
		}
		return parsed, raw
	}
	t.Fatalf("no element %s", id)
	return "", ""
}

// publishedRegex is the regex of <name>.value as the package publishes it, in the snapshot or the differential.
func publishedRegex(t *testing.T, version, name, part string) string {
	t.Helper()
	var sd StructureDefinition
	if err := sd.read(ecvOfficialSDs(t, version)[ecvCore+name]); err != nil {
		t.Fatal(err)
	}
	elements := snapshotElements(&sd)
	if part == "differential" {
		elements = differentialElements(&sd)
	}
	parsed, _ := regexOf(t, elements, name+".value")
	return parsed
}

func TestStringRegexErrata(t *testing.T) {
	for _, version := range []string{"4.0.1", "4.3.0", "5.0.0"} {
		for _, name := range []string{"string", "markdown"} {
			for _, part := range []string{"snapshot", "differential"} {
				t.Run(version+" "+name+" "+part, func(t *testing.T) {
					published := stringPublishedRegex
					if version == "5.0.0" {
						published = stringCorrectedRegex
					}
					if got := publishedRegex(t, version, name, part); got != published {
						t.Fatalf("published %q, want %q", got, published)
					}
					sd := sharedVersion(t, version).GetByURL(ecvCore + name)
					elements := snapshotElements(sd)
					if part == "differential" {
						elements = differentialElements(sd)
					}
					parsed, raw := regexOf(t, elements, name+".value")
					if parsed != stringCorrectedRegex || raw != stringCorrectedRegex {
						t.Errorf("parsed %q, raw %q, want %q", parsed, raw, stringCorrectedRegex)
					}
				})
			}
		}
		// code and id inherit string.value too, and publish their own regex.
		for _, name := range []string{"code", "id"} {
			sd := sharedVersion(t, version).GetByURL(ecvCore + name)
			parsed, raw := regexOf(t, snapshotElements(sd), name+".value")
			if want := publishedRegex(t, version, name, "snapshot"); parsed != want || raw != want || want == stringCorrectedRegex {
				t.Errorf("%s %s: parsed %q, raw %q, want the published %q", version, name, parsed, raw, want)
			}
		}
	}
}

// A snapshot generated from a differential takes the corrected regex.
func TestStringRegexErrataInAGeneratedSnapshot(t *testing.T) {
	for _, version := range []string{"4.0.1", "4.3.0"} {
		for _, name := range []string{"string", "markdown"} {
			r := ecvRegistry(t, version)
			url := "http://example.org/StructureDefinition/my-" + name
			ecvLoad(t, r, ecvSD(url, version, "primitive-type", name, ecvCore+name, `{"id":"`+name+`","path":"`+name+`"}`))
			sd := ecvSnapshot(t, r, url)
			parsed, raw := regexOf(t, sd.Snapshot.Element, name+".value")
			if parsed != stringCorrectedRegex || raw != stringCorrectedRegex {
				t.Errorf("%s %s: parsed %q, raw %q, want %q", version, name, parsed, raw, stringCorrectedRegex)
			}
		}
	}
}

// Only the exact published text is corrected, at the element or at one that derives from it.
func TestStringRegexErrataScope(t *testing.T) {
	mk := func(version, path, base, regex string) *StructureDefinition {
		element := map[string]any{"id": path, "path": path, "type": []any{map[string]any{
			"code":      "http://hl7.org/fhirpath/System.String",
			"extension": []any{map[string]any{"url": regexExtension, "valueString": regex}},
		}}}
		if base != "" {
			element["base"] = map[string]any{"path": base}
		}
		raw := jsonText(map[string]any{"resourceType": structureDefinitionType, "fhirVersion": version,
			"snapshot": map[string]any{"element": []any{element}}})
		var sd StructureDefinition
		if err := sd.read(raw); err != nil {
			t.Fatal(err)
		}
		return &sd
	}
	const stricter = `[ \r\n\t\S]{1,10}`
	for _, tt := range []struct{ name, version, path, base, regex, want string }{
		{"by base.path alone", "4.0.1", "custom.value", "string.value", stringPublishedRegex, stringCorrectedRegex},
		{"by base.path alone, R4B", "4.3.0", "custom.value", "string.value", stringPublishedRegex, stringCorrectedRegex},
		{"4.0.0", "4.0.0", "string.value", "", stringPublishedRegex, stringCorrectedRegex},
		{"markdown without base", "4.0.1", "markdown.value", "", stringPublishedRegex, stringCorrectedRegex},
		{"markdown without base, R4B", "4.3.0", "markdown.value", "", stringPublishedRegex, stringCorrectedRegex},
		{"a stricter regex", "4.0.1", "string.value", "", stricter, stricter},
		{"a stricter regex, by base", "4.0.1", "custom.value", "string.value", stricter, stricter},
		{"another element", "4.0.1", "custom.value", "", stringPublishedRegex, stringPublishedRegex},
		{"R5", "5.0.0", "string.value", "", stringPublishedRegex, stringPublishedRegex},
		{"STU3", "3.0.2", "string.value", "", stringPublishedRegex, stringPublishedRegex},
	} {
		sd := mk(tt.version, tt.path, tt.base, tt.regex)
		applyErrata(sd, "")
		parsed, raw := regexOf(t, sd.Snapshot.Element, tt.path)
		if parsed != tt.want || raw != tt.want {
			t.Errorf("%s: parsed %q, raw %q, want %q", tt.name, parsed, raw, tt.want)
		}
	}
}

// A definition keeps the version it was corrected for: its own, or else the one validated when it was loaded.
func TestCorrectedFHIRVersion(t *testing.T) {
	for _, tt := range []struct{ declared, validated, want string }{
		{"4.0.1", "5.0.0", "4.0.1"},
		{"", "4.3.0", "4.3.0"},
		{"", "", ""},
	} {
		r := New()
		r.SetFHIRVersion(tt.validated)
		ecvLoad(t, r, ecvSD("http://example.org/StructureDefinition/t", tt.declared, "primitive-type", "t", ecvCore+"string",
			`{"id":"t","path":"t"}`))
		r.SetFHIRVersion("5.0.0")
		if got := r.CorrectedFHIRVersion(r.GetByURL("http://example.org/StructureDefinition/t")); got != tt.want {
			t.Errorf("declared %q, validated %q: %q, want %q", tt.declared, tt.validated, got, tt.want)
		}
	}
}
