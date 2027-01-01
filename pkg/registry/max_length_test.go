package registry

import (
	"encoding/json"
	"testing"
)

// ElementDefinition.maxLength is an integer (elementdefinition.html); anything else, or a number that no text could
// satisfy, is no limit and does not make the definition fail to load.
func TestGetMaxLength(t *testing.T) {
	for _, tt := range []struct {
		name, property string
		want           int
		ok             bool
	}{
		{"absent", "", 0, false},
		{"a number", `,"maxLength":3`, 3, true},
		{"large", `,"maxLength":1048576`, 1048576, true},
		{"with an escaped name", `,"max\u004cength":3`, 3, true},
		{"beside a fixed value", `,"maxLength":3,"fixedString":"a"`, 3, true},
		{"a string", `,"maxLength":"3"`, 0, false},
		{"a fraction", `,"maxLength":3.5`, 0, false},
		{"zero", `,"maxLength":0`, 0, false},
		{"negative", `,"maxLength":-1`, 0, false},
		{"null", `,"maxLength":null`, 0, false},
	} {
		t.Run(tt.name, func(t *testing.T) {
			element := `{"id":"x.value","path":"x.value"` + tt.property + `}`
			var s Snapshot
			var d Differential
			for _, into := range []any{&s, &d} {
				if err := json.Unmarshal([]byte(`{"element":[`+element+`]}`), into); err != nil {
					t.Fatal(err)
				}
			}
			var set ElementDefinition
			set.SetRaw(json.RawMessage(element))
			for from, ed := range map[string]*ElementDefinition{"snapshot": &s.Element[0], "differential": &d.Element[0], "SetRaw": &set} {
				if got, ok := ed.GetMaxLength(); got != tt.want || ok != tt.ok {
					t.Errorf("%s: GetMaxLength() = %d, %v; want %d, %v", from, got, ok, tt.want, tt.ok)
				}
			}
		})
	}
}

// fixed[x] and pattern[x] are kept in the same place as maxLength, now for a differential too.
func TestMaxLengthBesideFixedAndPattern(t *testing.T) {
	const element = `{"path":"x.value","maxLength":3,"fixedCode":"A","patternString":"B"}`
	var s Snapshot
	var d Differential
	for _, into := range []any{&s, &d} {
		if err := json.Unmarshal([]byte(`{"element":[`+element+`]}`), into); err != nil {
			t.Fatal(err)
		}
	}
	for from, ed := range map[string]*ElementDefinition{"snapshot": &s.Element[0], "differential": &d.Element[0]} {
		if v, typ, ok := ed.GetFixed(); string(v) != `"A"` || typ != "Code" || !ok {
			t.Errorf("%s: GetFixed() = %s, %q, %v", from, v, typ, ok)
		}
		if v, typ, ok := ed.GetPattern(); string(v) != `"B"` || typ != "String" || !ok {
			t.Errorf("%s: GetPattern() = %s, %q, %v", from, v, typ, ok)
		}
		if n, ok := ed.GetMaxLength(); n != 3 || !ok {
			t.Errorf("%s: GetMaxLength() = %d, %v", from, n, ok)
		}
	}
}

// It runs for every text, so a loaded definition answers without decoding its JSON again.
func TestGetMaxLengthOfALoadedElementDoesNotAllocate(t *testing.T) {
	var d Differential
	if err := json.Unmarshal([]byte(`{"element":[{"path":"x.value","maxLength":3},{"path":"x.id"}]}`), &d); err != nil {
		t.Fatal(err)
	}
	if n := testing.AllocsPerRun(100, func() {
		d.Element[0].GetMaxLength()
		d.Element[1].GetMaxLength()
	}); n != 0 {
		t.Errorf("%v allocations", n)
	}
}
