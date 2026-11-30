package registry

import "testing"

// Plan docs/plans/2026-11-29-invalid-resource-2c.md §2.1: la dom-3 de R4 deja pasar un contenido huérfano sin id (la
// invariante dice que debe referirse), y repite la rama de canonical donde va la de uri; R4B la corrige. La errata va
// por la expresión, porque los snapshots de R4 publican la fuente de cuatro maneras (ronda 1, hallazgo 1). Las fuentes
// de abajo son las que publican esos paquetes (censo del caché de paquetes, plan-r1/).
func TestDom3ErratumCoversPublishedForms(t *testing.T) {
	published := ecvExpression(t, "4.0.1", "DomainResource", "dom-3")
	corrected := ecvExpression(t, "4.3.0", "DomainResource", "dom-3")
	r5 := ecvExpression(t, "5.0.0", "DomainResource", "dom-3")
	if published == corrected {
		t.Fatal("R4 and R4B publish the same dom-3: nothing to correct")
	}
	const domain = "http://hl7.org/fhir/StructureDefinition/DomainResource"
	for _, tt := range []struct {
		name, version, path, source, expression, want string
	}{
		{"DomainResource itself, no source", "4.0.1", "DomainResource", "", published, corrected},
		{"core profile, canonical source", "4.0.1", "Patient", domain, published, corrected},
		{"SDC 4.0.0, versioned source", "4.0.1", "Task", domain + "|4.0.1", published, corrected},
		{"US Core 3.0.0, short source, 4.0.0", "4.0.0", "CareTeam", "DomainResource", published, corrected},
		{"subscriptions-backport, already corrected", "4.0.1", "Subscription", domain, corrected, corrected},
		{"R4 expression one character off", "4.0.1", "Patient", domain, published + " ", published + " "},
		{"an R4B definition", "4.3.0", "Patient", domain, corrected, corrected},
		{"an R5 definition (known loss, plan §2.4)", "5.0.0", "Patient", domain, r5, r5},
	} {
		t.Run(tt.name, func(t *testing.T) {
			sd := &StructureDefinition{FHIRVersion: tt.version, Snapshot: &Snapshot{Element: []ElementDefinition{{
				ID: tt.path, Path: tt.path, Base: &ElementBase{Path: tt.path},
				Constraint: []Constraint{{Key: "dom-3", Severity: "error", Expression: tt.expression, Source: tt.source}},
			}}}}
			applyErrata(sd, "")
			if got := sd.Snapshot.Element[0].Constraint[0].Expression; got != tt.want {
				t.Errorf("dom-3 is\n%s\nwant\n%s", got, tt.want)
			}
		})
	}
}

// El core cargado en cada versión: R4 corregido, R4B y R5 como se publican.
func TestDom3ErratumOnLoadedCore(t *testing.T) {
	const core = "http://hl7.org/fhir/StructureDefinition/"
	corrected := ecvExpression(t, "4.3.0", "DomainResource", "dom-3")
	for _, tt := range []struct{ version, want string }{
		{"4.0.1", corrected},
		{"4.3.0", corrected},
		{"5.0.0", ecvExpression(t, "5.0.0", "DomainResource", "dom-3")},
	} {
		r := sharedVersion(t, tt.version)
		names := []string{"DomainResource", "Patient", "Questionnaire"}
		if tt.version == "5.0.0" {
			// R5 (y R6 6.0.0-snapshot1) publica los recursos canónicos (Questionnaire, ValueSet...) sin ninguna dom-*:
			// otra pérdida de R5, a la cola (plan §13).
			names = []string{"DomainResource", "Patient", "Observation"}
		}
		for _, name := range names {
			sd := r.GetByURL(core + name)
			if sd == nil || sd.Snapshot == nil {
				t.Fatalf("%s %s not loaded", tt.version, name)
			}
			found := false
			for _, c := range sd.Snapshot.Element[0].Constraint {
				if c.Key == "dom-3" {
					found = true
					if c.Expression != tt.want {
						t.Errorf("%s %s: dom-3 is %q", tt.version, name, c.Expression)
					}
				}
			}
			if !found {
				t.Errorf("%s %s: no dom-3", tt.version, name)
			}
		}
	}
}
