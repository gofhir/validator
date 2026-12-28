package elementid

import "testing"

// Los ids siguen la forma de elementdefinition.html#id: elementos separados por ".", cada uno con su slice tras ":".
func TestUnderSlice(t *testing.T) {
	for id, want := range map[string]bool{
		"":                             false,
		"Patient":                      false,
		"Patient.name":                 false,
		"Patient.name:off":             false,
		"Patient.name:off/old":         false,
		"Patient.name:off.given":       true,
		"Patient.name:off/old.given":   true,
		"Patient.contact:a.name.given": true,
		"Patient.contact.name:x":       false,
		"Patient.contact:a.name:x":     true,
		"Observation.value[x]:valueRatio.numerator": true,
	} {
		if got := UnderSlice(id); got != want {
			t.Errorf("UnderSlice(%q) = %v, want %v", id, got, want)
		}
	}
}
