package main

import (
	"testing"

	"github.com/gofhir/validator/v2/pkg/registry"
)

// Plan docs/plans/2026-12-20-choice-variant-selection.md (v4, §2, §9.5, §10.2, §10.5, §11.1), paso 5.
//
// El validador informa un STRUCTURE_CHOICE_MUTUAL_EXCLUSION por cada clave literal descartada de un choice (valueString y
// _valueString son dos), en la expresión del padre escrito y con el texto
//
//	'<descartada>' is not read: only one variant of choice type '<base>[x]' is allowed, and '<queda>' is the one read
//
// HL7 informa «Unrecognized property '<clave>'» por cada una, en el padre (docs/plans/evidence/2026-12-20-choice-variant-selection/
// manifest/summary-hl7.txt). El gate empareja cada descarte con la propiedad de HL7 de la MISMA clave literal y del mismo
// dueño: una clave hermana, o el dueño de al lado, no se excusan entre sí.

const cdFile = "p/x.json"

// cdGo es un descarte de gofhir: el dueño escrito (con índices), la clave descartada y la variante que queda.
func cdGo(owner, key, kept string) GoIssue {
	return GoIssue{File: cdFile, Severity: "error", MessageID: "STRUCTURE_CHOICE_MUTUAL_EXCLUSION",
		Expression:  []string{owner},
		Diagnostics: "'" + key + "' is not read: only one variant of choice type 'value[x]' is allowed, and '" + kept + "' is the one read"}
}

func cdRun(gs ...GoIssue) GoRun {
	return GoRun{Covered: map[string]bool{cdFile: true}, Errors: map[string][]GoIssue{cdFile: gs}}
}

func cdHL7Run(hs ...HL7Issue) HL7Run {
	return HL7Run{Covered: map[string]bool{cdFile: true}, Errors: map[string][]HL7Issue{cdFile: hs}}
}

// Cada descarte se empareja con la propiedad de HL7 de su clave literal, en el mismo objeto, en cualquier orden.
func TestChoiceDiscardPairsByLiteralKey(t *testing.T) {
	fam := ukFamilies(t)
	const owner = "Observation.component[0]"
	// three-variants.json: queda valueString; HL7 descarta valuePeriod y valueBoolean (summary-hl7.txt)
	gos := []GoIssue{cdGo(owner, "valuePeriod", "valueString"), cdGo(owner, "valueBoolean", "valueString")}
	hls := []HL7Issue{ukHL7(owner, "valueBoolean"), ukHL7(owner, "valuePeriod")}
	un := Assign(fam, gos, hls)
	if len(un.Paired) != 2 || len(un.GoFHIR) != 0 || len(un.HL7) != 0 {
		t.Errorf("three variants: paired %d, unexplained gofhir %d, HL7 %d; want 2, 0, 0", len(un.Paired), len(un.GoFHIR), len(un.HL7))
	}
	// una sola de las dos descartadas: la otra de HL7 queda sin pareja (con el diagnóstico agregado quedaba emparejada con
	// cualquiera de las claves de su lista)
	un = Assign(fam, gos[:1], hls)
	if len(un.Paired) != 1 || len(un.HL7) != 1 || un.HL7[0].Text != "Unrecognized property 'valueBoolean'" {
		t.Errorf("one discard of two: paired %d, unexplained HL7 %v; want 1 and valueBoolean", len(un.Paired), un.HL7)
	}
	// la clave de gofhir que HL7 no informa queda sin pareja
	un = Assign(fam, []GoIssue{cdGo(owner, "valueInteger", "valueString")}, []HL7Issue{ukHL7(owner, "valueBoolean")})
	if len(un.Paired) != 0 || len(un.GoFHIR) != 1 || len(un.HL7) != 1 {
		t.Errorf("another key: paired %d, unexplained gofhir %d, HL7 %d; want 0, 1, 1", len(un.Paired), len(un.GoFHIR), len(un.HL7))
	}
}

// valueString y _valueString son dos descartes y cada uno es de su clave literal (obs.json [2]: HL7 informa las dos). El
// diagnóstico agregado las trataba como una (listsVariant quitaba el «_»).
func TestChoiceDiscardShadowIsItsOwnKey(t *testing.T) {
	fam := ukFamilies(t)
	const owner = "Observation.component[2]"
	un := Assign(fam,
		[]GoIssue{cdGo(owner, "valueString", "valueQuantity"), cdGo(owner, "_valueString", "valueQuantity")},
		[]HL7Issue{ukHL7(owner, "valueString"), ukHL7(owner, "_valueString")})
	if len(un.Paired) != 2 || len(un.GoFHIR) != 0 || len(un.HL7) != 0 {
		t.Errorf("value and shadow: paired %d, unexplained gofhir %d, HL7 %d; want 2, 0, 0", len(un.Paired), len(un.GoFHIR), len(un.HL7))
	}
	// la clave sola de gofhir no explica la sombra de HL7, ni al revés
	un = Assign(fam, []GoIssue{cdGo(owner, "valueString", "valueQuantity")}, []HL7Issue{ukHL7(owner, "_valueString")})
	if len(un.Paired) != 0 {
		t.Error("a discard of valueString paired with HL7's «_valueString»")
	}
	un = Assign(fam, []GoIssue{cdGo(owner, "_valueString", "valueQuantity")}, []HL7Issue{ukHL7(owner, "valueString")})
	if len(un.Paired) != 0 {
		t.Error("a discard of _valueString paired with HL7's «valueString»")
	}
}

// El dueño: el mismo objeto escrito. No el padre, ni un hijo, ni el ítem de al lado, ni el arreglo sin índice, aunque la clave
// sea la misma (la regla "parent" de la familia los aceptaría).
func TestChoiceDiscardOwnerMustMatch(t *testing.T) {
	fam := ukFamilies(t)
	g := cdGo("Observation.component[1]", "valuePeriod", "valueString")
	for _, hlOwner := range []string{"Observation", "Observation.component", "Observation.component[0]", "Observation.component[2]", "Observation.component[1].code"} {
		if un := Assign(fam, []GoIssue{g}, []HL7Issue{ukHL7(hlOwner, "valuePeriod")}); len(un.Paired) != 0 {
			t.Errorf("a discard at component[1] paired with HL7 at %s", hlOwner)
		}
	}
	if un := Assign(fam, []GoIssue{g}, []HL7Issue{ukHL7("Observation.component[1]", "valuePeriod")}); len(un.Paired) != 1 {
		t.Errorf("same owner and key: paired %d, want 1", len(un.Paired))
	}
	// un objeto envuelto no lleva índice, en los dos lados (wrapped.json: «Observation.component»)
	w := cdGo("Observation.component", "valuePeriod", "valueString")
	if un := Assign(fam, []GoIssue{w}, []HL7Issue{ukHL7("Observation.component", "valuePeriod")}); len(un.Paired) != 1 {
		t.Errorf("wrapped object: paired %d, want 1", len(un.Paired))
	}
	if un := Assign(fam, []GoIssue{w}, []HL7Issue{ukHL7("Observation.component[0]", "valuePeriod")}); len(un.Paired) != 0 {
		t.Error("a wrapped object without index paired with an indexed HL7 owner")
	}
}

// La regla del índice de la sombra (§10.2): HL7 omite el índice del ítem de un primitivo bajo su sombra (given[1].extension[0] se
// escribe given.extension[0]) y gofhir lo escribe. Se quita solo ese índice; el de cualquier otro segmento se conserva (summary-hl7.txt,
// given-multi-distinct.json: «Patient.name[0].given.extension[0].extension[0]»).
func TestChoiceDiscardShadowIndexProjection(t *testing.T) {
	fam := ukFamilies(t)
	const hl7Owner = "Patient.name[0].given.extension[0].extension[0]"
	for _, goOwner := range []string{
		"Patient.name[0].given[0].extension[0].extension[0]",
		"Patient.name[0].given[1].extension[0].extension[0]",
	} {
		if un := Assign(fam, []GoIssue{cdGo(goOwner, "valueString", "valueBoolean")}, []HL7Issue{ukHL7(hl7Owner, "valueString")}); len(un.Paired) != 1 {
			t.Errorf("%s did not pair with HL7's %s", goOwner, hl7Owner)
		}
	}
	// el resto de los índices cuentan: otro nombre, otra extensión, otra profundidad
	g := cdGo("Patient.name[0].given[1].extension[0].extension[0]", "valueString", "valueBoolean")
	for _, other := range []string{
		"Patient.name[1].given.extension[0].extension[0]",
		"Patient.name[0].given.extension[1].extension[0]",
		"Patient.name[0].given.extension[0].extension[1]",
		"Patient.name[0].given.extension[0]",
	} {
		if un := Assign(fam, []GoIssue{g}, []HL7Issue{ukHL7(other, "valueString")}); len(un.Paired) != 0 {
			t.Errorf("a discard under name[0].given[1].extension[0].extension[0] paired with HL7's %s", other)
		}
	}
	// el índice de un elemento que no es la sombra de un primitivo no se quita: HL7 lo escribe siempre
	if un := Assign(fam,
		[]GoIssue{cdGo("Observation.component[1].extension[0]", "valueString", "valueBoolean")},
		[]HL7Issue{ukHL7("Observation.component.extension[0]", "valueString")}); len(un.Paired) != 0 {
		t.Error("the index of a non-primitive segment was dropped")
	}
}

// La identidad de gofhir incluye la clave descartada: dos descartes del mismo dueño con claves distintas no son el mismo
// error (con el diagnóstico agregado la identidad no traía clave); tampoco con otra severidad (mutación del gate: cambiar la
// severidad de un descarte).
func TestChoiceDiscardIdentityIncludesKey(t *testing.T) {
	fam := ukFamilies(t)
	a := fam.GoIdentity(cdGo("Observation.component[0]", "valuePeriod", "valueString"))
	b := fam.GoIdentity(cdGo("Observation.component[0]", "valueBoolean", "valueString"))
	s := fam.GoIdentity(cdGo("Observation.component[0]", "_valuePeriod", "valueString"))
	if a == b || a == s || b == s {
		t.Errorf("two discards of one owner share an identity:\n%q\n%q\n%q", a, b, s)
	}
	if fam.GoIdentity(cdGo("Observation.component[0]", "valuePeriod", "valueString")) != a {
		t.Error("the identity of a discard is not stable")
	}
	warn := cdGo("Observation.component[0]", "valuePeriod", "valueString")
	warn.Severity = "warning"
	if fam.GoIdentity(warn) == a {
		t.Error("the severity is not part of the identity")
	}
	// la variante que queda no es parte de la identidad: cambiarla no hace nuevo al error si la clave y el dueño son los mismos
	if fam.GoIdentity(cdGo("Observation.component[0]", "valuePeriod", "valueQuantity")) != a {
		t.Error("the kept variant is part of the identity")
	}
}

// replaces: una baja de un descarte solo la excusa otro descarte del mismo dueño y de la misma clave descartada (§10.5). Otra
// clave del mismo objeto, o la misma clave en otro objeto, no.
func TestChoiceDiscardRemovalIsNotExcusedBySibling(t *testing.T) {
	fam := ukFamilies(t)
	g := cdGo("Observation.component[0]", "valueInteger", "valueString")
	for _, tt := range []struct {
		name string
		r    GoIssue
		want bool
	}{
		{"same key and owner", cdGo("Observation.component[0]", "valueInteger", "valueString"), true},
		{"sibling key", cdGo("Observation.component[0]", "valueBoolean", "valueString"), false},
		{"the shadow of the same key", cdGo("Observation.component[0]", "_valueInteger", "valueString"), false},
		{"same key, neighbor owner", cdGo("Observation.component[1]", "valueInteger", "valueString"), false},
		{"same key, parent owner", cdGo("Observation", "valueInteger", "valueString"), false},
	} {
		if got := replaces(fam, g, tt.r); got != tt.want {
			t.Errorf("%s: replaces = %v, want %v", tt.name, got, tt.want)
		}
	}
}

// El gate completo: la base explica dos descartes con HL7; la cabeza cambia uno por el de una clave hermana. Es un error
// nuevo y una baja que HL7 sigue informando, y falla (sustitución entre hermanos, plan §10.5).
func TestChoiceDiscardCheckFailsOnSiblingSubstitution(t *testing.T) {
	fam := ukFamilies(t)
	const owner = "Observation.component[0]"
	hl7 := cdHL7Run(ukHL7(owner, "valuePeriod"), ukHL7(owner, "valueBoolean"))
	base := cdRun(cdGo(owner, "valuePeriod", "valueString"), cdGo(owner, "valueBoolean", "valueString"))

	same, err := Check(fam, base, cdRun(cdGo(owner, "valueBoolean", "valueString"), cdGo(owner, "valuePeriod", "valueString")), hl7, nil)
	if err != nil {
		t.Fatal(err)
	}
	if !same.OK() {
		t.Errorf("the same discards must pass: %+v", same.Findings)
	}
	rep, err := Check(fam, base, cdRun(cdGo(owner, "valuePeriod", "valueString"), cdGo(owner, "valueInteger", "valueString")), hl7, nil)
	if err != nil {
		t.Fatal(err)
	}
	if rep.OK() {
		t.Error("replacing the discard of valueBoolean by one of valueInteger must fail")
	}
	// perder un descarte que HL7 informa es una baja sin excusa
	rep, err = Check(fam, base, cdRun(cdGo(owner, "valuePeriod", "valueString")), hl7, nil)
	if err != nil {
		t.Fatal(err)
	}
	if rep.OK() {
		t.Error("losing the discard of valueBoolean must fail")
	}
}

// Migración del diagnóstico agregado al descarte por clave: la base trae el agregado (como en main), la cabeza trae un descarte
// por clave, y HL7 informa las dos claves. Pasa.
func TestChoiceDiscardCheckMigratesFromTheAggregate(t *testing.T) {
	fam := ukFamilies(t)
	const owner = "Observation.component[0]"
	agg := GoIssue{File: cdFile, Severity: "error", MessageID: "STRUCTURE_CHOICE_MUTUAL_EXCLUSION", Expression: []string{owner},
		Diagnostics: "Only one variant of choice type 'value[x]' is allowed, but found: valueBoolean, valuePeriod, valueString"}
	hl7 := cdHL7Run(ukHL7(owner, "valuePeriod"), ukHL7(owner, "valueBoolean"))
	full, err := Check(fam, cdRun(agg), cdRun(cdGo(owner, "valuePeriod", "valueString"), cdGo(owner, "valueBoolean", "valueString")), hl7, nil)
	if err != nil {
		t.Fatal(err)
	}
	if !full.OK() {
		t.Errorf("the migration to one discard per key must pass: %+v", full.Findings)
	}
}

// given-multi.json del manifiesto (summary-hl7.txt, sección in/given-multi.json): dos ítems de _given pierden la misma clave y
// HL7 junta los dos issues en una sola fila (Patient.name[0].given.extension[0].extension[0], sin índice de ítem). El validador
// informa los dos, en given[0] y given[1]. Las dos filas de gofhir se emparejan con la única de HL7 y no queda nada sin
// explicar en ningún lado (la tabla de TestChoiceSelection sí exige los dos descartes escritos).
func TestChoiceDiscardMergedRowOfSharedShadowItems(t *testing.T) {
	fam := ukFamilies(t)
	const hl7Owner = "Patient.name[0].given.extension[0].extension[0]"
	gos := []GoIssue{
		cdGo("Patient.name[0].given[0].extension[0].extension[0]", "valueString", "valueBoolean"),
		cdGo("Patient.name[0].given[1].extension[0].extension[0]", "valueString", "valueBoolean"),
	}
	un := Assign(fam, gos, []HL7Issue{ukHL7(hl7Owner, "valueString")})
	if len(un.GoFHIR) != 0 || len(un.HL7) != 0 {
		t.Errorf("unexplained: gofhir %d, HL7 %d; want none on either side", len(un.GoFHIR), len(un.HL7))
	}
	// con una sola fila de gofhir, la de HL7 también queda explicada
	if un := Assign(fam, gos[:1], []HL7Issue{ukHL7(hl7Owner, "valueString")}); len(un.GoFHIR) != 0 || len(un.HL7) != 0 {
		t.Errorf("one discard: unexplained gofhir %d, HL7 %d; want none", len(un.GoFHIR), len(un.HL7))
	}
	// y la fila única no explica a un descarte de otra clave
	if un := Assign(fam, append(gos[:1:1], cdGo("Patient.name[0].given[1].extension[0].extension[0]", "valueInteger", "valueBoolean")),
		[]HL7Issue{ukHL7(hl7Owner, "valueString")}); len(un.GoFHIR) != 1 {
		t.Errorf("another key: unexplained gofhir %d, want 1", len(un.GoFHIR))
	}
}

// Un descarte duplicado (el mismo dueño escrito y la misma clave dos veces) no usa la fila de HL7 del primero: HL7 junta
// solo dueños distintos que difieren en el índice de un primitivo, y gofhir no informa dos veces lo mismo (code review 21-12,
// hallazgo 2). La segunda copia es un hallazgo.
func TestChoiceDiscardDuplicateOwnerKeyIsAFinding(t *testing.T) {
	fam := ukFamilies(t)
	const hl7Owner = "Patient.name[0].given.extension[0].extension[0]"
	g0 := cdGo("Patient.name[0].given[0].extension[0].extension[0]", "valueString", "valueBoolean")
	g1 := cdGo("Patient.name[0].given[1].extension[0].extension[0]", "valueString", "valueBoolean")
	h := []HL7Issue{ukHL7(hl7Owner, "valueString")}
	if un := Assign(fam, []GoIssue{g0, g0}, h); len(un.GoFHIR) != 1 || len(un.HL7) != 0 {
		t.Errorf("duplicate (owner, key): unexplained gofhir %d, HL7 %d; want 1, 0", len(un.GoFHIR), len(un.HL7))
	}
	// cualquiera sea cuál de las filas ocupa la de HL7, el duplicado sobra: dos copias de g1 con g0, y tres con ambos órdenes
	for name, gos := range map[string][]GoIssue{
		"g0 g0 g1": {g0, g0, g1}, "g1 g0 g0": {g1, g0, g0}, "g0 g1 g1": {g0, g1, g1}, "g1 g1 g0": {g1, g1, g0},
	} {
		if un := Assign(fam, gos, h); len(un.GoFHIR) != 1 || len(un.HL7) != 0 {
			t.Errorf("%s: unexplained gofhir %d, HL7 %d; want 1, 0", name, len(un.GoFHIR), len(un.HL7))
		}
	}
	// el gate: la base informa un descarte y la cabeza lo informa dos veces; HL7 informa una fila
	hl7 := cdHL7Run(h...)
	rep, err := Check(fam, cdRun(g0), cdRun(g0, g0), hl7, nil)
	if err != nil {
		t.Fatal(err)
	}
	if rep.OK() {
		t.Error("a duplicated discard passed the gate")
	}
}

// Las expresiones de gofhir y de HL7 siguen el release de la corrida: DeviceDefinition.version es un string que repite en R4 y
// R4B (HL7 omite el índice de su sombra) y un BackboneElement en R5 (HL7 lo escribe); TestScript.profile es un Reference en
// R4 y R4B y un canonical (primitivo) en R5. Los tipos, de los core embebidos de cada versión.
func TestChoiceDiscardShadowIndexFollowsTheRunRelease(t *testing.T) {
	fam := ukFamilies(t)
	for _, tt := range []struct {
		version, goOwner, hl7Owner string
		want                       bool
	}{
		{"4.0.1", "DeviceDefinition.version[1].extension[0]", "DeviceDefinition.version.extension[0]", true},
		{"4.3.0", "DeviceDefinition.version[1].extension[0]", "DeviceDefinition.version.extension[0]", true},
		{"5.0.0", "DeviceDefinition.version[1].extension[0]", "DeviceDefinition.version.extension[0]", false},
		{"5.0.0", "DeviceDefinition.version[1].extension[0]", "DeviceDefinition.version[1].extension[0]", true},
		{"4.0.1", "TestScript.profile[1].extension[0]", "TestScript.profile.extension[0]", false},
		{"4.3.0", "TestScript.profile[1].extension[0]", "TestScript.profile.extension[0]", false},
		{"5.0.0", "TestScript.profile[1].extension[0]", "TestScript.profile.extension[0]", true},
	} {
		un := Assign(ukRelease(t, fam, tt.version), []GoIssue{cdGo(tt.goOwner, "valueString", "valueBoolean")}, []HL7Issue{ukHL7(tt.hl7Owner, "valueString")})
		if got := len(un.Paired) == 1; got != tt.want {
			t.Errorf("FHIR %s: %s against HL7's %s paired = %v, want %v", tt.version, tt.goOwner, tt.hl7Owner, got, tt.want)
		}
	}
}

// El índice de la sombra se quita también dentro de un choice tipado (Patient.extension[0].valueHumanName.given[1]) y a través
// de un recurso embebido (Bundle.entry[0].resource.name[0].given[1]); en el segundo, el tipo del recurso sale de la ubicación
// que escribe HL7 ("resource/*Patient/p1*/"), porque la expresión de gofhir no lo trae. Sin esa ubicación, no se resuelve y
// no se empareja.
func TestChoiceDiscardShadowIndexThroughTypedChoiceAndEmbeddedResource(t *testing.T) {
	fam := ukFamilies(t)
	for _, version := range []string{"4.0.1", "4.3.0", "5.0.0"} {
		f := ukRelease(t, fam, version)
		typed := Assign(f,
			[]GoIssue{cdGo("Patient.extension[0].valueHumanName.given[1].extension[0]", "valueString", "valueBoolean")},
			[]HL7Issue{ukHL7("Patient.extension[0].valueHumanName.given.extension[0]", "valueString")})
		if len(typed.Paired) != 1 {
			t.Errorf("FHIR %s: typed choice: paired %d, want 1", version, len(typed.Paired))
		}
		// el índice de un segmento que no es un primitivo se conserva, también bajo el choice tipado
		if un := Assign(f,
			[]GoIssue{cdGo("Patient.extension[0].valueHumanName.given[1].extension[0]", "valueString", "valueBoolean")},
			[]HL7Issue{ukHL7("Patient.extension.valueHumanName.given.extension[0]", "valueString")}); len(un.Paired) != 0 {
			t.Errorf("FHIR %s: typed choice: the index of extension was dropped", version)
		}
		embedded := ukHL7("Bundle.entry[0].resource.name[0].given.extension[0]", "valueString")
		embedded.Written = "Bundle.entry[0].resource/*Patient/p1*/.name[0].given.extension[0]"
		g := cdGo("Bundle.entry[0].resource.name[0].given[1].extension[0]", "valueString", "valueBoolean")
		if un := Assign(f, []GoIssue{g}, []HL7Issue{embedded}); len(un.Paired) != 1 {
			t.Errorf("FHIR %s: embedded resource: paired %d, want 1", version, len(un.Paired))
		}
		// otro tipo de recurso, otro elemento: Observation no tiene name
		other := embedded
		other.Written = "Bundle.entry[0].resource/*Observation/o1*/.name[0].given.extension[0]"
		if un := Assign(f, []GoIssue{g}, []HL7Issue{other}); len(un.Paired) != 0 {
			t.Errorf("FHIR %s: embedded Observation: paired %d, want 0", version, len(un.Paired))
		}
		// sin el tipo del recurso en lo que escribe HL7 no hay con qué resolverlo
		bare := ukHL7("Bundle.entry[0].resource.name[0].given.extension[0]", "valueString")
		if un := Assign(f, []GoIssue{g}, []HL7Issue{bare}); len(un.Paired) != 0 {
			t.Errorf("FHIR %s: embedded resource without its type: paired %d, want 0", version, len(un.Paired))
		}
	}
}

// Dos descartes de la misma clave comparten la fila de HL7 solo si sus dueños son el mismo después de quitar el índice de los
// ítems de un primitivo que HL7 omite: valueHumanName y valueAddress son elecciones distintas del mismo value[x] (HL7 no las
// junta), así que el descarte de más es un hallazgo (code review 21-12, ronda 2).
func TestChoiceDiscardSharedRowNeedsTheSameProjectedOwner(t *testing.T) {
	fam := ukFamilies(t)
	h := []HL7Issue{ukHL7("Parameters.parameter[0].value[x]", "valueString")}
	gos := []GoIssue{
		cdGo("Parameters.parameter[0].valueHumanName", "valueString", "valueBoolean"),
		cdGo("Parameters.parameter[0].valueAddress", "valueString", "valueBoolean"),
	}
	if un := Assign(fam, gos, h); len(un.GoFHIR) != 1 || len(un.HL7) != 0 {
		t.Errorf("two typed choices of one value[x]: unexplained gofhir %d, HL7 %d; want 1, 0", len(un.GoFHIR), len(un.HL7))
	}
	// el índice de un ítem que no es primitivo (parameter[0] y parameter[1]) tampoco los junta
	gos = []GoIssue{
		cdGo("Parameters.parameter[0].valueString", "valueString", "valueBoolean"),
		cdGo("Parameters.parameter[1].valueString", "valueString", "valueBoolean"),
	}
	if un := Assign(fam, gos, []HL7Issue{ukHL7("Parameters.parameter[0].valueString", "valueString")}); len(un.GoFHIR) != 1 {
		t.Errorf("two parameter items: unexplained gofhir %d, want 1", len(un.GoFHIR))
	}
}

// Un elemento con contentReference tiene los hijos del que nombra (Parameters.parameter.part es "#Parameters.parameter"): la
// sombra de given bajo un part se resuelve como bajo un parameter, en los tres releases.
func TestChoiceDiscardShadowIndexThroughContentReference(t *testing.T) {
	fam := ukFamilies(t)
	for _, version := range []string{"4.0.1", "4.3.0", "5.0.0"} {
		f := ukRelease(t, fam, version)
		un := Assign(f,
			[]GoIssue{cdGo("Parameters.parameter[0].part[0].valueHumanName.given[1].extension[0]", "valueString", "valueBoolean")},
			[]HL7Issue{ukHL7("Parameters.parameter[0].part[0].valueHumanName.given.extension[0]", "valueString")})
		if len(un.Paired) != 1 {
			t.Errorf("FHIR %s: through part's contentReference: paired %d, want 1", version, len(un.Paired))
		}
		// el índice de part, que no es un primitivo, se conserva
		if un := Assign(f,
			[]GoIssue{cdGo("Parameters.parameter[0].part[0].valueHumanName.given[1].extension[0]", "valueString", "valueBoolean")},
			[]HL7Issue{ukHL7("Parameters.parameter[0].part.valueHumanName.given.extension[0]", "valueString")}); len(un.Paired) != 0 {
			t.Errorf("FHIR %s: the index of part was dropped", version)
		}
	}
}

// ukRelease es la tabla para el release version, o falla el test.
func ukRelease(t *testing.T, fam *Families, version string) *Families {
	t.Helper()
	f, err := fam.ForRelease(version)
	if err != nil {
		t.Fatal(err)
	}
	return f
}

// Las definiciones core salen de los paquetes embebidos, no del caché de paquetes del disco: sin HOME ni caché, la sombra de
// given[1] se sigue emparejando en R4. Un release sin definiciones embebidas es un error antes de cualquier veredicto, no un
// emparejamiento que falla en silencio.
func TestForReleaseLoadsEmbeddedCoreAndFailsOnUnknownRelease(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	t.Setenv("USERPROFILE", t.TempDir())
	// La caché de registros es del proceso: otros tests ya la llenaron, quizás desde el disco. Se vacía para que la
	// carga ocurra acá, sin caché de paquetes, y se restaura al terminar.
	shadowRegistriesMu.Lock()
	saved := shadowRegistries
	shadowRegistries = map[string]*registry.Registry{}
	shadowRegistriesMu.Unlock()
	t.Cleanup(func() {
		shadowRegistriesMu.Lock()
		shadowRegistries = saved
		shadowRegistriesMu.Unlock()
	})
	fam := ukFamilies(t)
	f, err := fam.ForRelease("4.0.1")
	if err != nil {
		t.Fatal(err)
	}
	un := Assign(f, []GoIssue{cdGo("Patient.name[0].given[1].extension[0]", "valueString", "valueBoolean")},
		[]HL7Issue{ukHL7("Patient.name[0].given.extension[0]", "valueString")})
	if len(un.Paired) != 1 {
		t.Errorf("without a package cache: paired %d, want 1", len(un.Paired))
	}
	if _, err := fam.ForRelease("9.9.9"); err == nil {
		t.Error("an unknown FHIR release did not fail")
	}
}

// given[0] y _given[0] son el mismo ítem (ComparableGoLocation los normaliza): una copia escrita con la sombra no es otro
// dueño y no usa la fila de HL7 del primero (code review 21-12, ronda 3, hallazgo 1).
func TestChoiceDiscardShadowSpellingIsTheSameOwner(t *testing.T) {
	fam := ukFamilies(t)
	h := []HL7Issue{ukHL7("Patient.name[0].given.extension[0].extension[0]", "valueString")}
	g0 := cdGo("Patient.name[0].given[0].extension[0].extension[0]", "valueString", "valueBoolean")
	s0 := cdGo("Patient.name[0]._given[0].extension[0].extension[0]", "valueString", "valueBoolean")
	g1 := cdGo("Patient.name[0].given[1].extension[0].extension[0]", "valueString", "valueBoolean")
	for name, gos := range map[string][]GoIssue{"g0 s0": {g0, s0}, "s0 g0": {s0, g0}} {
		if un := Assign(fam, gos, h); len(un.GoFHIR) != 1 || len(un.HL7) != 0 {
			t.Errorf("%s: unexplained gofhir %d, HL7 %d; want 1, 0", name, len(un.GoFHIR), len(un.HL7))
		}
	}
	// dos ítems distintos siguen compartiendo la fila, también si uno se escribe con la sombra
	if un := Assign(fam, []GoIssue{g0, g1}, h); len(un.GoFHIR) != 0 {
		t.Errorf("g0 g1: unexplained gofhir %d, want 0", len(un.GoFHIR))
	}
}

// Un choice tipado de gofhir con índice (valueCodeableConcept[7]) no es el value[x] sin índice de HL7: HL7 escribe el índice de
// un elemento que repite, y el de un primitivo repetido es el único que omite (hallazgo 2).
func TestChoiceDiscardTypedChoiceIndexMustMatch(t *testing.T) {
	fam := ukFamilies(t)
	for _, version := range []string{"4.0.1", "4.3.0", "5.0.0"} {
		f := ukRelease(t, fam, version)
		g := cdGo("Parameters.parameter[0].part[0].valueCodeableConcept[7]", "valueString", "valueBoolean")
		if un := Assign(f, []GoIssue{g}, []HL7Issue{ukHL7("Parameters.parameter[0].part[0].value[x]", "valueString")}); len(un.Paired) != 0 {
			t.Errorf("FHIR %s: valueCodeableConcept[7] paired with value[x]", version)
		}
		ok := cdGo("Parameters.parameter[0].part[0].valueCodeableConcept", "valueString", "valueBoolean")
		if un := Assign(f, []GoIssue{ok}, []HL7Issue{ukHL7("Parameters.parameter[0].part[0].value[x]", "valueString")}); len(un.Paired) != 1 {
			t.Errorf("FHIR %s: the nested typed choice no longer pairs", version)
		}
	}
}

// El tipo de Patient.id es un tipo de FHIRPath en los core: el recorrido de la ruta lo lleva al tipo FHIR (hallazgo 3).
func TestChoiceDiscardShadowIndexThroughFHIRPathTypedElement(t *testing.T) {
	fam := ukFamilies(t)
	for _, version := range []string{"4.0.1", "4.3.0", "5.0.0"} {
		f := ukRelease(t, fam, version)
		g := cdGo("Patient.id.extension[0].valueHumanName.given[1].extension[0]", "valueString", "valueBoolean")
		h := ukHL7("Patient.id.extension[0].valueHumanName.given.extension[0]", "valueString")
		if un := Assign(f, []GoIssue{g}, []HL7Issue{h}); len(un.Paired) != 1 {
			t.Errorf("FHIR %s: through Patient.id: paired %d, want 1", version, len(un.Paired))
		}
	}
}
