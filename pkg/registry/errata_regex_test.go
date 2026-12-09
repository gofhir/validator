package registry

import (
	"encoding/json"
	"regexp"
	"testing"
)

const (
	decimalURL       = "http://hl7.org/fhir/StructureDefinition/decimal"
	decimalR5Defect  = `-?(0|[1-9][0-9]{0,17})(\.[0-9]{1,17})?([eE][+-]?[0-9]{1,9}})?`
	decimalR5Correct = `-?(0|[1-9][0-9]{0,17})(\.[0-9]{1,17})?([eE][+-]?[0-9]{1,9})?`
	decimalR4Regex   = `-?(0|[1-9][0-9]*)(\.[0-9]+)?([eE][+-]?[0-9]+)?`
)

// decimalRegex lee la regex de decimal.value del struct y del raw de la definición cargada.
func decimalRegex(t *testing.T, version string) (structRegex, rawRegex string) {
	t.Helper()
	sd := sharedVersion(t, version).GetByURL(decimalURL)
	if sd == nil || sd.Snapshot == nil {
		t.Fatal("decimal not loaded")
	}
	for _, e := range sd.Snapshot.Element {
		if e.Path != "decimal.value" {
			continue
		}
		for _, ty := range e.Type {
			for _, x := range ty.Extension {
				if x.URL == regexExtension {
					structRegex = x.ValueString
				}
			}
		}
		var raw struct {
			Type []struct {
				Extension []struct {
					URL         string `json:"url"`
					ValueString string `json:"valueString"`
				} `json:"extension"`
			} `json:"type"`
		}
		if err := json.Unmarshal(e.raw, &raw); err != nil {
			t.Fatal(err)
		}
		for _, ty := range raw.Type {
			for _, x := range ty.Extension {
				if x.URL == regexExtension {
					rawRegex = x.ValueString
				}
			}
		}
		return structRegex, rawRegex
	}
	t.Fatal("no decimal.value")
	return "", ""
}

// R5 publica la regex de decimal con una } de más; se corrige en el struct y en el raw. R4 y R4B quedan como se publican.
func TestDecimalRegexErratum(t *testing.T) {
	for version, want := range map[string]string{"5.0.0": decimalR5Correct, "4.0.1": decimalR4Regex, "4.3.0": decimalR4Regex} {
		s, raw := decimalRegex(t, version)
		if s != want || raw != want {
			t.Errorf("%s: struct %q, raw %q, want %q", version, s, raw, want)
		}
	}
}

// Solo se corrige lo publicado exactamente defectuoso.
func TestDecimalRegexErratumLeavesOtherValues(t *testing.T) {
	mk := func(version, v string) *StructureDefinition {
		raw := `{"id":"decimal.value","path":"decimal.value","type":[{"code":"http://hl7.org/fhirpath/System.Decimal","extension":[{"url":"` + regexExtension + `","valueString":` + string(jsonText(v)) + `}]}]}`
		return &StructureDefinition{FHIRVersion: version, Snapshot: &Snapshot{Element: []ElementDefinition{{
			ID: "decimal.value", Path: "decimal.value", raw: json.RawMessage(raw),
			Type: []Type{{Code: "x", Extension: []Extension{{URL: regexExtension, ValueString: v}}}},
		}}}}
	}
	for _, tt := range []struct{ name, version, published, want string }{
		{"defect in R5", "5.0.0", decimalR5Defect, decimalR5Correct},
		{"another value in R5", "5.0.0", decimalR5Defect + "x", decimalR5Defect + "x"},
		{"defect in R4", "4.0.1", decimalR5Defect, decimalR5Defect},
		{"defect in R4B", "4.3.0", decimalR5Defect, decimalR5Defect},
	} {
		sd := mk(tt.version, tt.published)
		applyErrata(sd, "")
		e := sd.Snapshot.Element[0]
		if got := e.Type[0].Extension[0].ValueString; got != tt.want {
			t.Errorf("%s: struct %q, want %q", tt.name, got, tt.want)
		}
		var raw struct {
			Type []struct {
				Extension []struct{ ValueString string } `json:"extension"`
			} `json:"type"`
		}
		if err := json.Unmarshal(e.raw, &raw); err != nil {
			t.Fatal(err)
		}
		if got := raw.Type[0].Extension[0].ValueString; got != tt.want {
			t.Errorf("%s: raw %q, want %q", tt.name, got, tt.want)
		}
	}
}

func jsonText(v any) []byte {
	b, _ := json.Marshal(v)
	return b
}

// La regex corregida, anclada como la compila primitive.FormatRegex, acepta y rechaza lo que json.html y datatypes.html
// dicen de un decimal: sin + inicial ni ceros a la izquierda.
func TestDecimalRegexCorrectedMatches(t *testing.T) {
	s, _ := decimalRegex(t, "5.0.0")
	re := regexp.MustCompile("^(?:" + s + ")$")
	for _, ok := range []string{"1e2", "1.5E-3", "-0.5", "0", "1.50", "100"} {
		if !re.MatchString(ok) {
			t.Errorf("%q rejected", ok)
		}
	}
	for _, bad := range []string{"1e", "+1", "01", "1.", ".5", "1e+"} {
		if re.MatchString(bad) {
			t.Errorf("%q accepted", bad)
		}
	}
}

func TestRegexErrataHaveSources(t *testing.T) {
	for _, er := range regexErrata {
		if er.source == "" || er.fhirVersion == "" || er.path == "" || er.published == er.corrected {
			t.Errorf("incomplete erratum %+v", er)
		}
	}
}
