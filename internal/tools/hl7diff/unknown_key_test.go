package main

import "testing"

// Plan docs/plans/2026-12-18-unknown-key-resolver.md (v4 = §6.3), paso 5: pruebas en rojo antes del código.
//
// Gofhir informa una clave desconocida que no es nombre de elemento (con punto, o que nombra un `[x]`) en la
// expresión del padre, con la clave literal en el diagnóstico (`Unknown element 'a.gender'`); una que sí es nombre,
// en padre + clave. HL7 informa `Unrecognized property '<clave>'` en el padre. Dos desconocidas se emparejan solo si
// la clave literal es la misma y el padre dueño coincide (§6.3): un `lastSegment` de la clave, o la regla "parent" de
// la familia, dejaría emparejar claves hermanas o de objetos vecinos y ocultar una regresión.

const ukFile = "p/x.json"

func ukGo(loc, key string) GoIssue {
	return GoIssue{File: ukFile, Severity: "error", MessageID: "STRUCTURE_UNKNOWN_ELEMENT",
		Expression: []string{loc}, Diagnostics: "Unknown element '" + key + "'"}
}

func ukHL7(loc, key string) HL7Issue {
	return HL7Issue{File: ukFile, Severity: "error", Key: "structure", Code: "structure", Location: loc,
		Text: "Unrecognized property '" + key + "'"}
}

func ukFamilies(t *testing.T) *Families {
	t.Helper()
	fam, err := LoadFamilies()
	if err != nil {
		t.Fatal(err)
	}
	return fam
}

// Las hermanas `a.gender` y `b.gender` en el mismo padre se emparejan cada una con la suya, en cualquier orden.
func TestUnknownKeySiblingsPairByKey(t *testing.T) {
	fam := ukFamilies(t)
	gos := []GoIssue{ukGo("Patient", "a.gender"), ukGo("Patient", "b.gender")}
	hls := []HL7Issue{ukHL7("Patient", "b.gender"), ukHL7("Patient", "a.gender")}
	un := Assign(fam, gos, hls)
	if len(un.Paired) != 2 || len(un.GoFHIR) != 0 || len(un.HL7) != 0 {
		t.Errorf("siblings: paired %d, unexplained gofhir %d, HL7 %d; want 2, 0, 0", len(un.Paired), len(un.GoFHIR), len(un.HL7))
	}
}

// Un par cruzado no se empareja: gofhir `a.gender` y `b.gender`, HL7 `a.gender` y `c.gender`. Solo la clave igual
// se empareja; las otras dos quedan sin explicar.
func TestUnknownKeyCrossedPairDoesNotPair(t *testing.T) {
	fam := ukFamilies(t)
	un := Assign(fam,
		[]GoIssue{ukGo("Patient", "a.gender"), ukGo("Patient", "b.gender")},
		[]HL7Issue{ukHL7("Patient", "a.gender"), ukHL7("Patient", "c.gender")})
	if len(un.Paired) != 1 || un.Paired[0].Diagnostics != "Unknown element 'a.gender'" {
		t.Errorf("paired %v, want only a.gender", un.Paired)
	}
	if len(un.GoFHIR) != 1 || un.GoFHIR[0].Diagnostics != "Unknown element 'b.gender'" || len(un.HL7) != 1 || un.HL7[0].Text != "Unrecognized property 'c.gender'" {
		t.Errorf("unexplained gofhir %v, HL7 %v; want b.gender and c.gender", un.GoFHIR, un.HL7)
	}
	// La misma clave en un padre distinto tampoco.
	un = Assign(fam, []GoIssue{ukGo("Patient.contact[0]", "a.gender")}, []HL7Issue{ukHL7("Patient", "a.gender")})
	if len(un.Paired) != 0 {
		t.Error("the same key at another parent must not pair")
	}
}

// Objetos vecinos: `a.bad` en Observation.code (gofhir lo informa en el padre, Observation.code) frente a `b.code`
// en Observation (HL7): la regla "parent" los aceptaría y el último segmento de `b.code` (`code`) coincide con el de
// la ubicación de gofhir, pero ni la clave ni el padre dueño son los mismos.
func TestUnknownKeyNeighbouringObjectsDoNotPair(t *testing.T) {
	fam := ukFamilies(t)
	un := Assign(fam, []GoIssue{ukGo("Observation.code", "a.bad")}, []HL7Issue{ukHL7("Observation", "b.code")})
	if len(un.Paired) != 0 {
		t.Error("an unknown key of Observation.code paired with another key of Observation")
	}
	// La misma clave en el padre y en el hijo: el padre dueño decide, no la regla "parent".
	un = Assign(fam, []GoIssue{ukGo("Observation.code", "a.bad")}, []HL7Issue{ukHL7("Observation", "a.bad")})
	if len(un.Paired) != 0 {
		t.Error("the same key reported at the neighboring object (the parent) must not pair")
	}
	un = Assign(fam, []GoIssue{ukGo("Observation.code", "a.bad")}, []HL7Issue{ukHL7("Observation.code", "a.bad")})
	if len(un.Paired) != 1 {
		t.Errorf("same key and owner: paired %d, want 1", len(un.Paired))
	}
}

// Una clave que es nombre se informa en padre + clave: el padre dueño es la ubicación sin el último segmento.
func TestUnknownKeyNameReportedAtParentPlusKey(t *testing.T) {
	fam := ukFamilies(t)
	un := Assign(fam, []GoIssue{ukGo("Patient.`active`", "`active`")}, []HL7Issue{ukHL7("Patient", "`active`")})
	if len(un.Paired) != 1 {
		t.Errorf("a name key at parent+key: paired %d, want 1", len(un.Paired))
	}
	un = Assign(fam, []GoIssue{ukGo("Patient.`active`", "`active`")}, []HL7Issue{ukHL7("Patient.contact[0]", "`active`")})
	if len(un.Paired) != 0 {
		t.Error("the same name at another owner must not pair")
	}
	// El dueño sale de la expresión y la clave literal (§6.3): una expresión que no termina en "."+clave es el dueño
	// misma, sea cual sea la clave; la ubicación no tiene que ser padre + clave.
	un = Assign(fam, []GoIssue{ukGo("Patient", "bogus")}, []HL7Issue{ukHL7("Patient", "bogus")})
	if len(un.Paired) != 1 {
		t.Error("an expression that does not end with the key is the owner itself")
	}
}

// La clave puede traer un apóstrofo: se lee entre las comillas externas enteras, de los dos lados.
func TestUnknownKeyWithApostrophe(t *testing.T) {
	fam := ukFamilies(t)
	un := Assign(fam, []GoIssue{ukGo("Patient", "a'b.c")}, []HL7Issue{ukHL7("Patient", "a'b.c")})
	if len(un.Paired) != 1 {
		t.Errorf("a key with an apostrophe: paired %d, want 1", len(un.Paired))
	}
	// Una clave `contact[0]` informada en padre + clave se empareja con la de HL7 en el padre, no con el arreglo.
	un = Assign(fam, []GoIssue{ukGo("Patient.contact[0]", "contact[0]")}, []HL7Issue{ukHL7("Patient", "contact[0]")})
	if len(un.Paired) != 1 {
		t.Errorf("a key that looks like an index: paired %d, want 1", len(un.Paired))
	}
	// Una clave con el mismo prefijo hasta el apóstrofo no es la misma.
	un = Assign(fam, []GoIssue{ukGo("Patient", "a'b.c")}, []HL7Issue{ukHL7("Patient", "a'b.d")})
	if len(un.Paired) != 0 {
		t.Error("keys that differ after the apostrophe must not pair")
	}
	un = Assign(fam, []GoIssue{ukGo("Patient", "a'b.c")}, []HL7Issue{ukHL7("Patient", "a")})
	if len(un.Paired) != 0 {
		t.Error("the prefix before the apostrophe is not the key")
	}
}

// La identidad de gofhir incluye la clave literal: dos desconocidas en el mismo lugar con claves distintas no son el
// mismo error.
func TestUnknownKeyIdentityIncludesKey(t *testing.T) {
	fam := ukFamilies(t)
	a, b := fam.GoIdentity(ukGo("Patient", "a.gender")), fam.GoIdentity(ukGo("Patient", "b.gender"))
	if a == b {
		t.Error("two unknown keys at one location share an identity")
	}
	if fam.GoIdentity(ukGo("Patient", "a.gender")) != a {
		t.Error("the identity of an unknown key is not stable")
	}
}

// El gate de regresión: una base con `a.gender` emparejada con la de HL7, y una cabeza que la reemplaza por
// `b.gender`, tiene que fallar (una desconocida nueva y otra que HL7 informa y gofhir ya no).
func TestUnknownKeyCheckFailsWhenKeyIsReplaced(t *testing.T) {
	fam := ukFamilies(t)
	cov := map[string]bool{ukFile: true}
	run := func(gs ...GoIssue) GoRun { return GoRun{Covered: cov, Errors: map[string][]GoIssue{ukFile: gs}} }
	x := HL7Run{Covered: cov, Errors: map[string][]HL7Issue{ukFile: {ukHL7("Patient", "a.gender")}}}

	same, err := Check(fam, run(ukGo("Patient", "a.gender")), run(ukGo("Patient", "a.gender")), x, nil)
	if err != nil {
		t.Fatal(err)
	}
	if !same.OK() {
		t.Error("the same paired key must pass")
	}
	rep, err := Check(fam, run(ukGo("Patient", "a.gender")), run(ukGo("Patient", "b.gender")), x, nil)
	if err != nil {
		t.Fatal(err)
	}
	if rep.OK() {
		t.Error("replacing a.gender with b.gender must fail")
	}
}

// Una desconocida nueva no excusa la baja de otra con distinta clave: la base informa `a.gender` y `b.gender` (formato
// viejo, padre + clave), HL7 ambas en Patient. La cabeza que informa solo `a.gender` en Patient pierde `b.gender`; la
// que migra las dos al padre es la migración completa y pasa.
func TestUnknownKeyCheckPartialMigration(t *testing.T) {
	fam := ukFamilies(t)
	cov := map[string]bool{ukFile: true}
	run := func(gs ...GoIssue) GoRun { return GoRun{Covered: cov, Errors: map[string][]GoIssue{ukFile: gs}} }
	x := HL7Run{Covered: cov, Errors: map[string][]HL7Issue{ukFile: {ukHL7("Patient", "a.gender"), ukHL7("Patient", "b.gender")}}}
	base := run(ukGo("Patient.a.gender", "a.gender"), ukGo("Patient.b.gender", "b.gender"))

	rep, err := Check(fam, base, run(ukGo("Patient", "a.gender")), x, nil)
	if err != nil {
		t.Fatal(err)
	}
	lost := false
	for _, f := range rep.Findings {
		lost = lost || (f.Kind == "unverified removal" && f.Go != nil && f.Go.Diagnostics == "Unknown element 'b.gender'")
	}
	if !lost {
		t.Errorf("the lost b.gender is not reported: %+v", rep.Findings)
	}
	// La misma clave en dos objetos: la que queda en Patient no excusa la baja de la de Patient.contact[0].
	xs := HL7Run{Covered: cov, Errors: map[string][]HL7Issue{ukFile: {ukHL7("Patient", "x.y"), ukHL7("Patient.contact[0]", "x.y")}}}
	sameKey := run(ukGo("Patient.x.y", "x.y"), ukGo("Patient.contact[0].x.y", "x.y"))
	rep, err = Check(fam, sameKey, run(ukGo("Patient", "x.y")), xs, nil)
	if err != nil {
		t.Fatal(err)
	}
	lost = false
	for _, f := range rep.Findings {
		lost = lost || (f.Kind == "unverified removal" && f.Go != nil && f.Go.Location() == "Patient.contact[0].x.y")
	}
	if !lost {
		t.Errorf("the lost x.y of another owner is not reported: %+v", rep.Findings)
	}
	full, err := Check(fam, base, run(ukGo("Patient", "a.gender"), ukGo("Patient", "b.gender")), x, nil)
	if err != nil {
		t.Fatal(err)
	}
	if !full.OK() {
		t.Errorf("the full migration to the parent must pass: %+v", full.Findings)
	}
}

// La clave de HL7 se compara literal: sin recortar espacios, vacía y con saltos de línea.
func TestUnknownKeyLiteralComparison(t *testing.T) {
	fam := ukFamilies(t)
	cases := []struct {
		name         string
		goKey, hlKey string
		goLoc        string
		want         int
	}{
		{"spaces are not trimmed", "a.b", " a.b ", "Patient", 0},
		{"spaces equal on both sides", " a.b ", " a.b ", "Patient", 1},
		{"empty key pairs with empty", "", "", "Patient.", 1},
		{"empty key does not pair with another", "a.b", "", "Patient", 0},
		{"empty HL7 key does not match anything", "x", "", "Patient.x", 0},
		{"multiline key pairs with itself", "a.\nb", "a.\nb", "Patient", 1},
		{"multiline key does not pair with its first line", "a.b", "a.b\nc", "Patient", 0},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			un := Assign(fam, []GoIssue{ukGo(c.goLoc, c.goKey)}, []HL7Issue{ukHL7("Patient", c.hlKey)})
			if len(un.Paired) != c.want {
				t.Errorf("paired %d, want %d", len(un.Paired), c.want)
			}
		})
	}
	// GoIdentity también conserva la clave tal cual.
	if fam.GoIdentity(ukGo("Patient", "a.b")) == fam.GoIdentity(ukGo("Patient", "a.b ")) {
		t.Error("identities of keys that differ by a space are equal")
	}
}

// El dueño sale de la expresión y la clave literal; se compara antes de las reglas de ubicación genéricas.
func TestUnknownKeyOwnerFromExpressionAndKey(t *testing.T) {
	fam := ukFamilies(t)
	cases := []struct {
		name, goLoc, key, hlLoc string
		want                    int
	}{
		{"bracket key not a choice path, reported at parent+key", "Patient.bogus[x]", "bogus[x]", "Patient", 1},
		{"key that looks like an index", "Patient.foo[0]", "foo[0]", "Patient", 1},
		{"owner is the expression when it does not end with the key", "Patient", "contact.name", "Patient", 1},
		{"parent+key does not pair with the child location", "Patient.bogus[x]", "bogus[x]", "Patient.bogus[x]", 0},
		{"dotted key at the parent does not pair with a child", "Patient", "a.b", "Patient.contact[0]", 0},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			un := Assign(fam, []GoIssue{ukGo(c.goLoc, c.key)}, []HL7Issue{ukHL7(c.hlLoc, c.key)})
			if len(un.Paired) != c.want {
				t.Errorf("paired %d, want %d", len(un.Paired), c.want)
			}
		})
	}
}

// Una exclusión mutua se empareja solo con una variante que lista, en el mismo objeto: no cae a la comparación del
// último segmento (un conflicto en Observation.code no explica «Unrecognized property 'code'» en Observation).
func TestUnknownKeyMutualExclusionDoesNotFallThrough(t *testing.T) {
	fam := ukFamilies(t)
	conflict := func(loc string) GoIssue {
		return GoIssue{File: ukFile, Severity: "error", MessageID: "STRUCTURE_CHOICE_MUTUAL_EXCLUSION",
			Expression:  []string{loc},
			Diagnostics: "Only one variant of choice type 'value[x]' is allowed, but found: valueCode, valueString"}
	}
	un := Assign(fam, []GoIssue{conflict("Observation.code")}, []HL7Issue{ukHL7("Observation", "code")})
	if len(un.Paired) != 0 {
		t.Error("a conflict at Observation.code paired with 'code' at Observation")
	}
	un = Assign(fam, []GoIssue{conflict("Observation")}, []HL7Issue{ukHL7("Observation", "valueString")})
	if len(un.Paired) != 1 {
		t.Errorf("listed variant at the same object: paired %d, want 1", len(un.Paired))
	}
	un = Assign(fam, []GoIssue{conflict("Observation")}, []HL7Issue{ukHL7("Observation.component[0]", "valueString")})
	if len(un.Paired) != 0 {
		t.Error("a listed variant at another object must not pair")
	}
}
