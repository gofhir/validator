package validator

import (
	"context"
	"encoding/json"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/gofhir/validator/v2/pkg/issue"
)

// A primitive has an id and extensions, in its "_x" sibling (json.html#primitive), and a discriminator can name them:
// FHIR primitives "also have id and extensions" and FHIRPath navigates to them (fhirpath.html,
// Patient.name.given.extension). Each profile closes a slicing with one slice, so a value that is not in the slice is an
// error. The expected verdicts are those of the HL7 validator 7.0.11, the same in the three versions.

const (
	spcBase = "http://example.org/StructureDefinition/"
	spcDAR  = "http://hl7.org/fhir/StructureDefinition/data-absent-reason"
	spcExt  = "extension('" + spcDAR + "')"
)

// spcElement is the element id of a differential, with the properties of extra.
func spcElement(id string, extra map[string]any) map[string]any {
	segments := strings.Split(id, ".")
	for i, s := range segments {
		segments[i], _, _ = strings.Cut(s, ":")
	}
	e := map[string]any{"id": id, "path": strings.Join(segments, ".")}
	for k, v := range extra {
		e[k] = v
	}
	return e
}

// spcSlicing closes the slicing of path by one discriminator, with the slice "a".
func spcSlicing(path, kind, discriminator string) []map[string]any {
	return []map[string]any{
		spcElement(path, map[string]any{"slicing": map[string]any{"rules": "closed",
			"discriminator": []any{map[string]any{"type": kind, "path": discriminator}}}}),
		spcElement(path+":a", map[string]any{"sliceName": "a", "min": 0, "max": "*"}),
	}
}

// spcReason requires in the element id the extension data-absent-reason, with the value code if it is not "".
func spcReason(id, code string) []map[string]any {
	out := []map[string]any{
		spcElement(id+".extension", map[string]any{"slicing": map[string]any{"rules": "open",
			"discriminator": []any{map[string]any{"type": "value", "path": "url"}}}}),
		spcElement(id+".extension:dar", map[string]any{"sliceName": "dar", "min": 1, "max": "1",
			"type": []any{map[string]any{"code": "Extension", "profile": []any{spcDAR}}}}),
	}
	if code != "" {
		out = append(out, spcElement(id+".extension:dar.value[x]", map[string]any{"min": 1, "fixedCode": code}))
	}
	return out
}

type spcProfile struct {
	name     string
	elements []map[string]any
	// in are the names of the spcInstances that are in the slice.
	in string
	// sliced is where a value that is not in the slice is reported.
	sliced string
}

func spcProfiles() []spcProfile {
	required, prohibited := map[string]any{"min": 1}, map[string]any{"max": "0"}
	one := map[string]any{"min": 1, "fixedString": "one"}
	var out []spcProfile
	// The primitive is the sliced element, or is on the way from it to the discriminated one.
	for _, at := range []struct{ prefix, sliced, primitive, path, location string }{
		{"given", "Patient.name.given", "Patient.name.given:a", "", "Patient.name[0].given[0]"},
		{"family", "Patient.name", "Patient.name:a.family", "family.", "Patient.name[0]"},
	} {
		add := func(name, kind, path, in string, elements ...map[string]any) {
			out = append(out, spcProfile{at.prefix + "-" + name, append(spcSlicing(at.sliced, kind, at.path+path), elements...), in, at.location})
		}
		add("extension", "exists", "extension", "ext value+ext value+masked value+other value+id+ext",
			spcElement(at.primitive+".extension", required))
		add("no-extension", "exists", "extension", "value value+id value+id2", spcElement(at.primitive+".extension", prohibited))
		add("url", "exists", spcExt, "ext value+ext value+masked value+id+ext", spcReason(at.primitive, "")...)
		add("value", "value", spcExt+".value", "ext value+ext value+id+ext", spcReason(at.primitive, "unknown")...)
		add("id", "value", "id", "value+id value+id+ext", spcElement(at.primitive+".id", one))
		add("has-id", "exists", "id", "value+id value+id2 value+id+ext", spcElement(at.primitive+".id", required))
	}
	return out
}

// spcRepeated slice a name by the extensions of a primitive that repeats in it.
func spcRepeated() []spcProfile {
	slicing := func() []map[string]any { return spcSlicing("Patient.name", "exists", "given.extension") }
	return []spcProfile{
		{name: "names-extension", elements: append(slicing(), spcElement("Patient.name:a.given", map[string]any{"min": 1}),
			spcElement("Patient.name:a.given.extension", map[string]any{"min": 1}))},
		{name: "names-no-extension", elements: append(slicing(), spcElement("Patient.name:a.given.extension", map[string]any{"max": "0"}))},
	}
}

// spcMembers are slices of the names whose members have more rules on the children of the primitive, or that are decided
// by the profile of the primitive itself. Of each, errors has the instances with an error at the name, and its ID.
func spcMembers() []spcMember {
	given := func(kind, path string, more ...map[string]any) []map[string]any {
		return append(spcSlicing("Patient.name.given", kind, path), more...)
	}
	one := spcElement("Patient.name.given:a.id", map[string]any{"min": 1, "fixedString": "one"})
	extension := func(rule string, v any) map[string]any {
		return spcElement("Patient.name.given:a.extension", map[string]any{rule: v})
	}
	outside, low, high := string(issue.DiagSlicingNoMatch), string(issue.DiagSlicingCardinalityMin), string(issue.DiagSlicingCardinalityMax)
	byProfile := given("profile", "$this")
	byProfile[1]["type"] = []any{map[string]any{"code": "string", "profile": []any{"http://hl7.org/fhir/StructureDefinition/string"}}}
	// Here only the profile of the slice's type has a rule for the children.
	byType := given("value", "$this")
	byType[1]["patternString"] = "a"
	byType[1]["type"] = []any{map[string]any{"code": "string", "profile": []any{spcBase + "string-with-extension"}}}
	byOther := given("profile", "$this")
	byOther[1]["type"] = []any{map[string]any{"code": "string", "profile": []any{spcBase + "string-without-extensions"}}}
	family := func(rule map[string]any) []map[string]any {
		return append(spcSlicing("Patient.name", "value", "family.id"),
			spcElement("Patient.name:a.family.id", map[string]any{"min": 1, "fixedString": "one"}), spcElement("Patient.name:a.family.extension", rule))
	}
	value := func(rule string, v any) map[string]any {
		return spcElement("Patient.name.given:a.value", map[string]any{rule: v})
	}
	return []spcMember{
		{"member-id-needs-extension", given("value", "id", one, extension("min", 1)),
			map[string]string{"value": outside, "ext": outside, "value+ext": outside, "value+id": low}},
		{"member-id-no-extension", given("value", "id", one, extension("max", "0")),
			map[string]string{"value": outside, "ext": outside, "value+ext": outside, "value+id+ext": high, "id+ext": high}},
		{"member-extension-needs-id", given("exists", "extension", spcElement("Patient.name.given:a.id", map[string]any{"min": 1}), extension("min", 1)),
			map[string]string{"value": outside, "value+id": outside, "ext": low, "value+ext": low}},
		// The primitive is a child of the element in the slice.
		{"member-child-needs-extension", family(map[string]any{"min": 1}),
			map[string]string{"value": outside, "ext": outside, "value+ext": outside, "value+id": low}},
		{"member-child-no-extension", family(map[string]any{"max": "0"}),
			map[string]string{"value": outside, "ext": outside, "value+ext": outside, "value+id+ext": high, "id+ext": high}},
		{"member-profile", byProfile, nil},
		{"member-profile-without-extensions", byOther, map[string]string{"ext": outside, "value+ext": outside, "value+id+ext": outside, "id+ext": outside}},
		{"member-needs-value", given("value", "id", one, value("min", 1)),
			map[string]string{"value": outside, "ext": outside, "value+ext": outside, "id+ext": low}},
		{"member-prohibits-value", given("value", "id", one, value("max", "0")),
			map[string]string{"value": outside, "ext": outside, "value+ext": outside, "value+id": high, "value+id+ext": high}},
		{"member-type", byType, map[string]string{"ext": outside, "id+ext": outside, "value": low, "value+id": low}},
	}
}

type spcMember struct {
	name     string
	elements []map[string]any
	errors   map[string]string
}

// primitive is the property with the value: family where its name is what is sliced.
func (m spcMember) primitive() string {
	if strings.HasPrefix(m.name, "member-child") {
		return "family"
	}
	return "given"
}

type spcInstance struct{ name, value, sibling string }

// spcInstances are a value and its "_x" sibling.
var spcInstances = []spcInstance{
	{"value", `"a"`, ""},
	{"ext", "", `{"extension":[{"url":"` + spcDAR + `","valueCode":"unknown"}]}`},
	{"value+ext", `"a"`, `{"extension":[{"url":"` + spcDAR + `","valueCode":"unknown"}]}`},
	{"value+masked", `"a"`, `{"extension":[{"url":"` + spcDAR + `","valueCode":"masked"}]}`},
	{"value+other", `"a"`, `{"extension":[{"url":"http://example.org/e","valueString":"x"}]}`},
	{"value+id", `"a"`, `{"id":"one"}`},
	{"value+id2", `"a"`, `{"id":"two"}`},
	{"value+id+ext", `"a"`, `{"id":"one","extension":[{"url":"` + spcDAR + `","valueCode":"unknown"}]}`},
}

func spcDefinitions(t testing.TB, version string, profiles []spcProfile) [][]byte {
	t.Helper()
	out := make([][]byte, 0, len(profiles))
	for _, p := range profiles {
		raw, err := json.Marshal(map[string]any{
			"resourceType": "StructureDefinition", "url": spcBase + p.name, "name": "X", "status": "draft", "fhirVersion": version,
			"kind": "resource", "abstract": false, "type": "Patient", "derivation": "constraint",
			"baseDefinition": "http://hl7.org/fhir/StructureDefinition/Patient",
			"differential":   map[string]any{"element": append([]map[string]any{spcElement("Patient", nil)}, p.elements...)},
		})
		if err != nil {
			t.Fatal(err)
		}
		out = append(out, raw)
	}
	return out
}

// spcName is the JSON of the properties of a name with that value, and its sibling, in the primitive of the profile.
func spcName(profile, value, sibling string) string {
	property, _, _ := strings.Cut(profile, "-")
	var out []string
	for key, text := range map[string]string{property: value, "_" + property: sibling} {
		if text == "" {
			continue
		}
		if property == "given" {
			text = "[" + text + "]"
		}
		out = append(out, strconv.Quote(key)+":"+text)
	}
	return strings.Join(out, ",")
}

// spcUnmatched validates a Patient with that name against the profile, and returns where a value is in no slice.
func spcUnmatched(t testing.TB, v *Validator, profile, name string) []string {
	t.Helper()
	res, err := v.Validate(context.Background(), []byte(fmt.Sprintf(
		`{"resourceType":"Patient","meta":{"profile":[%q]},"name":[{%s}]}`, spcBase+profile, name)))
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, is := range res.Issues {
		if is.MessageID == string(issue.DiagSlicingNoMatch) {
			got = append(got, is.Expression...)
		}
	}
	return got
}

func TestSliceByTheChildrenOfAPrimitive(t *testing.T) {
	profiles := spcProfiles()
	for _, version := range []string{"4.0.1", "4.3.0", "5.0.0"} {
		t.Run(version, func(t *testing.T) {
			v := crValidator(t, version, spcDefinitions(t, version, append(spcRepeated(), profiles...))...)
			for _, p := range profiles {
				in := strings.Fields(p.in)
				for _, i := range spcInstances {
					name, want := spcName(p.name, i.value, i.sibling), ""
					if !slices.Contains(in, i.name) {
						want = p.sliced
					}
					if got := strings.Join(spcUnmatched(t, v, p.name, name), " "); got != want {
						t.Errorf("%s, %s: in no slice %q, want %q", p.name, i.name, got, want)
					}
				}
			}
			// Each item has the sibling at its position.
			second := `"given":["a","b"],"_given":[null,{"id":"one"}]`
			for profile, want := range map[string]string{"given-id": "Patient.name[0].given[0]", "given-has-id": "Patient.name[0].given[0]",
				"given-no-extension": "", "given-extension": "Patient.name[0].given[0] Patient.name[0].given[1]"} {
				if got := strings.Join(spcUnmatched(t, v, profile, second), " "); got != want {
					t.Errorf("%s, id at the second: in no slice %q, want %q", profile, got, want)
				}
			}
			reason := spcInstances[1].sibling
			for siblings, want := range map[string][2]string{
				`[null,null]`: {"Patient.name[0]", ""}, `[` + reason + `,null]`: {"", "Patient.name[0]"},
				`[null,` + reason + `]`: {"", "Patient.name[0]"}, `[` + reason + `,` + reason + `]`: {"", "Patient.name[0]"},
			} {
				for i, profile := range []string{"names-extension", "names-no-extension"} {
					if got := strings.Join(spcUnmatched(t, v, profile, `"given":["a","b"],"_given":`+siblings), " "); got != want[i] {
						t.Errorf("%s, %s: in no slice %q, want %q", profile, siblings, got, want[i])
					}
				}
			}
		})
	}
}

// spcStringProfile is a profile of string with a rule for its extensions.
func spcStringProfile(version, name, rule string) []byte {
	return []byte(fmt.Sprintf(`{"resourceType":"StructureDefinition","url":%q,"name":"S","status":"draft","fhirVersion":%q,
		"kind":"primitive-type","abstract":false,"type":"string","derivation":"constraint",
		"baseDefinition":"http://hl7.org/fhir/StructureDefinition/string","differential":{"element":[{"id":"string","path":"string"},
		{"id":"string.extension","path":"string.extension",%s}]}}`, spcBase+name, version, rule))
}

// The children of a primitive in a slice follow the slice's rules for them, once each.
func TestMembersOfASliceOfPrimitives(t *testing.T) {
	members := spcMembers()
	profiles := make([]spcProfile, len(members))
	for i, m := range members {
		profiles[i] = spcProfile{name: m.name, elements: m.elements}
	}
	for _, version := range []string{"4.0.1", "4.3.0", "5.0.0"} {
		t.Run(version, func(t *testing.T) {
			v := crValidator(t, version, append(spcDefinitions(t, version, profiles),
				spcStringProfile(version, "string-with-extension", `"min":1`), spcStringProfile(version, "string-without-extensions", `"max":"0"`))...)
			instances := append(slices.Clone(spcInstances), spcInstance{"id+ext", "", `{"id":"one","extension":[{"url":"` + spcDAR + `","valueCode":"unknown"}]}`})
			for _, m := range members {
				for _, name := range []string{"value", "ext", "value+ext", "value+id", "value+id+ext", "id+ext"} {
					i := slices.IndexFunc(instances, func(i spcInstance) bool { return i.name == name })
					res, err := v.Validate(context.Background(), []byte(fmt.Sprintf(`{"resourceType":"Patient","meta":{"profile":[%q]},"name":[{%s}]}`,
						spcBase+m.name, spcName(m.primitive(), instances[i].value, instances[i].sibling))))
					if err != nil {
						t.Fatal(err)
					}
					var got []string
					for _, is := range res.Issues {
						if is.Severity == issue.SeverityError {
							got = append(got, is.MessageID)
						}
					}
					if g := strings.Join(got, " "); g != m.errors[name] {
						t.Errorf("%s, %s: errors %q, want %q", m.name, name, g, m.errors[name])
					}
				}
			}
		})
	}
}
