package validator

import (
	"context"
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"sync"
	"testing"

	"github.com/gofhir/validator/v2/internal/testfhir"
	"github.com/gofhir/validator/v2/pkg/issue"
	"github.com/gofhir/validator/v2/pkg/loader"
	"github.com/gofhir/validator/v2/pkg/terminology"
)

// Plan: docs/plans/2026-12-27-caches-by-definition.md, tests T1, T2, T5, T7 y T9. Los esperados salen de HL7 7.0.10
// (evidence/2026-12-27-caches-by-definition) o de validar lo mismo sin el perfil, contra la definición del tipo.

const (
	cdBase = "http://example.org/StructureDefinition/"
	cdCore = "http://hl7.org/fhir/StructureDefinition/"
)

var (
	cdPackagesMu sync.Mutex
	cdPackages   = map[string][]*loader.Package{}
)

// cdCoreDefinition es una copia editable de la definición core name de la versión FHIR version, de los paquetes que
// comparten los tests: cargarlos otra vez es casi todo lo que costaría bajo -race.
func cdCoreDefinition(version, name string) map[string]any {
	cdPackagesMu.Lock()
	defer cdPackagesMu.Unlock()
	if cdPackages[version] == nil {
		packages, _, _, err := testfhir.Base(version)
		if err != nil {
			panic(err)
		}
		cdPackages[version] = packages
	}
	for _, p := range cdPackages[version] {
		if raw, ok := p.Resources[cdCore+name]; ok {
			var def map[string]any
			if err := json.Unmarshal(raw, &def); err != nil {
				panic(fmt.Sprintf("%s %s: %v", version, name, err))
			}
			return def
		}
	}
	panic(fmt.Sprintf("%s has no %s", version, name))
}

func cdElements(def map[string]any) []any {
	return def["snapshot"].(map[string]any)["element"].([]any)
}

func cdElement(path, code string) map[string]any {
	return map[string]any{
		"id": path, "path": path, "short": "x", "definition": "x", "min": 0, "max": "1",
		"base": map[string]any{"path": path, "min": 0, "max": "1"}, "type": []any{map[string]any{"code": code}},
	}
}

// cdProfile es el perfil name de base con esos elements, como gen.py.
func cdProfile(name, version string, base map[string]any, elements []any) map[string]any {
	typ := base["type"].(string)
	return map[string]any{
		"resourceType": "StructureDefinition", "id": name, "url": cdBase + name, "version": "1", "name": name, "status": "active",
		"fhirVersion": version, "kind": "resource", "abstract": false, "type": typ, "baseDefinition": base["url"], "derivation": "constraint",
		"snapshot":     map[string]any{"element": elements},
		"differential": map[string]any{"element": []any{map[string]any{"id": typ, "path": typ}}},
	}
}

// cdAfter inserta more después de path y sus descendientes.
func cdAfter(elements []any, path string, more ...any) []any {
	last := -1
	for i, e := range elements {
		if p := e.(map[string]any)["path"].(string); p == path || strings.HasPrefix(p, path+".") {
			last = i
		}
	}
	return slices.Insert(slices.Clone(elements), last+1, more...)
}

func cdWithout(elements []any, path string) []any {
	return slices.DeleteFunc(slices.Clone(elements), func(e any) bool { return e.(map[string]any)["path"] == path })
}

// cdGenerated son los perfiles de gen.py, con snapshots que tienen elementos que el tipo no tiene.
func cdGenerated(version string) []map[string]any {
	patient, quest := cdCoreDefinition(version, "Patient"), cdCoreDefinition(version, "Questionnaire")
	obs, domain := cdCoreDefinition(version, "Observation"), cdCoreDefinition(version, "DomainResource")
	bundle := cdCoreDefinition(version, "Bundle")

	p := cdAfter(cdElements(patient), "Patient.birthDate", cdElement("Patient.ghost", "string"))
	p = cdAfter(p, "Patient.contact", cdElement("Patient.contact.ghost", "string"))
	p = cdAfter(p, "Patient.link", cdElement("Patient.box", "BackboneElement"), cdElement("Patient.box.a", "string"))

	// Questionnaire.item.item desplegado una vez: sus hijos son los de item, y uno que el tipo no tiene.
	q := cdElements(cdCoreDefinition(version, "Questionnaire"))
	var unfolded []any
	for _, e := range cdElements(quest) {
		m := e.(map[string]any)
		if !strings.HasPrefix(m["path"].(string), "Questionnaire.item.") {
			continue
		}
		for _, k := range []string{"id", "path"} {
			m[k] = strings.Replace(m[k].(string), "Questionnaire.item", "Questionnaire.item.item", 1)
		}
		unfolded = append(unfolded, m)
	}
	for _, e := range q {
		if m := e.(map[string]any); m["path"] == "Questionnaire.item.item" {
			delete(m, "contentReference")
			m["type"] = []any{map[string]any{"code": "BackboneElement"}}
		}
	}
	q = cdAfter(q, "Questionnaire.item.item", append(unfolded, cdElement("Questionnaire.item.item.ghost", "string"))...)

	retyped := cdElements(cdCoreDefinition(version, "Patient"))
	for _, e := range retyped {
		if m := e.(map[string]any); m["path"] == "Patient.maritalStatus" {
			m["type"] = []any{map[string]any{"code": "string"}}
		}
	}
	recursive := cdAfter(cdElements(cdCoreDefinition(version, "Questionnaire")), "Questionnaire.item", cdElement("Questionnaire.item.ghost", "string"))

	domainMin := cdElements(cdCoreDefinition(version, "DomainResource"))
	for _, e := range domainMin {
		if m := e.(map[string]any); m["path"] == "DomainResource.language" {
			m["min"] = 1
		}
	}

	// Dos perfiles, de DomainResource y de Patient, cuyos contained deben cumplir otro, y uno que divide un elemento recursivo: su slice
	// despliega los hijos del item menos prefix.
	reqLang, holder := cdElements(cdCoreDefinition(version, "Patient")), cdElements(cdCoreDefinition(version, "DomainResource"))
	patHolder := cdElements(cdCoreDefinition(version, "Patient"))
	for _, e := range reqLang {
		if m := e.(map[string]any); m["path"] == "Patient.language" {
			m["min"] = 1
		}
	}
	for _, e := range slices.Concat(holder, patHolder) {
		switch m := e.(map[string]any); m["path"] {
		case "DomainResource.contained", "Patient.contained":
			m["type"] = []any{map[string]any{"code": "Resource", "profile": []any{cdBase + "reqlang"}}}
		}
	}
	const inItem, slice = "Questionnaire.item.item", "Questionnaire.item.item:s"
	var slicePart []any
	for _, e := range cdElements(cdCoreDefinition(version, "Questionnaire")) {
		m := e.(map[string]any)
		rest, child := strings.CutPrefix(m["path"].(string), "Questionnaire.item.")
		if !child || rest == "prefix" {
			continue
		}
		m["id"], m["path"] = slice+"."+rest, inItem+"."+rest
		if rest == "linkId" {
			m["fixedString"] = "S"
		}
		slicePart = append(slicePart, m)
	}
	sliceRoot := cdElement(inItem, "BackboneElement")
	sliceRoot["id"], sliceRoot["sliceName"], sliceRoot["max"] = slice, "s", "*"
	sliced := cdElements(cdCoreDefinition(version, "Questionnaire"))
	for _, e := range sliced {
		if m := e.(map[string]any); m["path"] == inItem {
			m["slicing"] = map[string]any{"rules": "open", "discriminator": []any{map[string]any{"type": "value", "path": "linkId"}}}
		}
	}
	sliced = cdAfter(sliced, inItem, append([]any{sliceRoot}, slicePart...)...)

	return []map[string]any{
		cdProfile("reqlang", version, patient, reqLang),
		cdProfile("holder", version, domain, holder),
		cdProfile("patholder", version, patient, patHolder),
		cdProfile("sliced", version, quest, sliced),
		cdProfile("domainmin", version, domain, append(domainMin, cdElement("DomainResource.active", "boolean"))),
		cdProfile("novalue", version, obs, cdWithout(cdElements(obs), "Observation.value[x]")),
		cdProfile("recursive", version, quest, recursive),
		cdProfile("retyped", version, patient, retyped),
		cdProfile("ghost", version, patient, p),
		cdProfile("plain", version, patient, cdElements(patient)),
		cdProfile("unfold", version, quest, q),
		cdProfile("domain", version, domain, append(cdElements(domain), cdElement("DomainResource.active", "boolean"), cdElement("DomainResource.ghost", "string"))),
		cdProfile("obs", version, obs, cdAfter(cdElements(obs), "Observation.component", cdElement("Observation.ghost", "string"))),
		cdProfile("plainobs", version, obs, cdElements(obs)),
		cdProfile("bundle", version, bundle, cdAfter(cdElements(bundle), "Bundle.entry", cdElement("Bundle.entry.ghost", "string"))),
	}
}

func cdMarshal(defs ...map[string]any) [][]byte {
	out := make([][]byte, len(defs))
	for i, d := range defs {
		raw, err := json.Marshal(d)
		if err != nil {
			panic(err)
		}
		out[i] = raw
	}
	return out
}

// cdGroups son los paquetes de definiciones de cada validador: un paquete guarda un recurso por URL, así que las dos
// definiciones de una misma URL van en dos.
func cdGroups(version string) [][][]byte {
	switch version {
	case "4.0.1":
		evidence := cdCoreDefinition("4.3.0", "Evidence")
		evp := cdProfile("evp", version, evidence, cdElements(evidence))
		evp["baseDefinition"] = cdCore + "Evidence|4.3.0"
		// xtype e ytype: un perfil en la 1 y en la 2, sobre tipos distintos y solo con diferencial
		overType := func(name, v, typ string) map[string]any {
			return map[string]any{
				"resourceType": "StructureDefinition", "url": cdBase + name, "version": v, "name": "X", "status": "active",
				"fhirVersion": version, "kind": "resource", "abstract": false, "type": typ, "baseDefinition": cdCore + typ,
				"derivation": "constraint", "differential": map[string]any{"element": []any{map[string]any{"id": typ, "path": typ}}},
			}
		}
		return [][][]byte{
			cdMarshal(evidence, cdCoreDefinition("4.3.0", "ActivityDefinition"), evp),
			cdMarshal(cdGenerated(version)...),
			cdMarshal(overType("xtype", "1", "Patient"), overType("ytype", "1", "Patient")),
			cdMarshal(overType("xtype", "2", "Observation"), overType("ytype", "2", "Observation")),
		}
	case "4.3.0":
		return [][][]byte{
			cdMarshal(cdCoreDefinition("4.0.1", "Evidence"), cdCoreDefinition("4.0.1", "ActivityDefinition")),
			cdMarshal(cdGenerated(version)...),
		}
	default:
		patient := cdCoreDefinition(version, "Patient")
		without := func(v, path string) map[string]any {
			p := cdProfile("two", version, patient, cdWithout(cdElements(patient), path))
			p["version"] = v
			return p
		}
		return [][][]byte{
			cdMarshal(cdGenerated(version)...),
			cdMarshal(without("1", "Patient.gender")),
			cdMarshal(without("2", "Patient.birthDate")),
		}
	}
}

var (
	cdMu         sync.Mutex
	cdValidators = map[string]*Validator{}
)

// cdValidator reutiliza un validador por versión, sin terminología base: no es lo que se prueba y es su mayor costo.
func cdValidator(t testing.TB, version string) *Validator {
	t.Helper()
	cdMu.Lock()
	defer cdMu.Unlock()
	if v := cdValidators[version]; v != nil {
		return v
	}
	opts := []Option{WithVersion(version), WithTerminologyAuthority(&membershipAuthority{resolution: terminology.Valid})}
	for i, group := range cdGroups(version) {
		opts = append(opts, WithConformancePackage(fmt.Sprintf("test.cd%d", i), "1.0.0", group))
	}
	v, err := New(opts...)
	if err != nil {
		t.Fatal(err)
	}
	cdValidators[version] = v
	return v
}

// cdErrors son los errores de validar resource contra profiles, cada uno con su ruta, texto y posición, en orden.
func cdErrors(t testing.TB, v *Validator, resource string, profiles ...string) []string {
	t.Helper()
	opts := make([]ValidateOption, 0, len(profiles))
	for _, p := range profiles {
		opts = append(opts, ValidateWithProfile(p))
	}
	res, err := v.Validate(context.Background(), []byte(resource), opts...)
	if err != nil {
		t.Fatal(err)
	}
	out := []string{}
	for _, is := range res.Issues {
		if is.Severity != issue.SeverityError && is.Severity != issue.SeverityFatal {
			continue
		}
		at := ""
		if is.Location != nil {
			at = fmt.Sprintf(" @%d:%d", is.Location.Line, is.Location.Column)
		}
		out = append(out, strings.Join(is.Expression, ",")+": "+is.Diagnostics+at)
	}
	return out
}

// cdSummary deja de cada error la ruta y, si es un desconocido, la clave; si no, «?» y el texto. En orden.
func cdSummary(errors []string) []string {
	out := []string{}
	for _, e := range errors {
		e, _, _ = strings.Cut(e, " @")
		path, text, _ := strings.Cut(e, ": ")
		if key, ok := strings.CutPrefix(text, "Unknown element '"); ok {
			out = append(out, path+" "+strings.TrimSuffix(key, "'"))
		} else {
			out = append(out, path+" ? "+text)
		}
	}
	slices.Sort(out)
	return out
}

// cdWant compara los desconocidos y, de los demás errores, la ruta.
func cdWant(t *testing.T, got []string, want ...string) {
	t.Helper()
	summary := cdSummary(got)
	for i, s := range summary {
		if path, _, other := strings.Cut(s, " ? "); other {
			summary[i] = path + " ?"
		}
	}
	slices.Sort(want)
	if !slices.Equal(summary, want) && (len(summary) > 0 || len(want) > 0) {
		t.Errorf("errors:\n %s\nwant: %v", strings.Join(got, "\n "), want)
	}
}

// T1: las filas de la tabla del plan.
func TestCachesByDefinitionTable(t *testing.T) {
	v := cdValidator(t, "4.0.1")
	const (
		evGone = `{"resourceType":"Evidence","status":"draft","exposureBackground":{"reference":"EvidenceVariable/1"},"subtitle":"x"}`
		evNew  = `{"resourceType":"Evidence","status":"draft","exposureBackground":{"reference":"EvidenceVariable/1"},"assertion":"x"}`
	)
	evidence := cdCore + "Evidence|4.3.0"
	newIn430 := []string{"Evidence.assertion assertion", "Evidence.exposureBackground exposureBackground", "Evidence ?"}
	goneIn430 := []string{"Evidence.exposureBackground exposureBackground", "Evidence.subtitle subtitle", "Evidence ?"}
	for _, step := range []struct {
		data, profile string
		want          []string
	}{
		{evGone, evidence, goneIn430},
		{evNew, evidence, newIn430},
		{evGone, evidence, goneIn430},
		{evNew, cdBase + "evp", newIn430},
		{evGone, cdBase + "evp", goneIn430},
		{evNew, cdBase + "evp", newIn430},
	} {
		got := cdErrors(t, v, step.data, step.profile)
		// El mínimo de variableDefinition se informa en la raíz o en el elemento.
		for i := range got {
			got[i] = strings.Replace(got[i], "Evidence.variableDefinition: Minimum", "Evidence: Minimum", 1)
		}
		cdWant(t, got, step.want...)
	}

	const pat = `{"resourceType":"Patient","birthDate":"2021-13-01"}`
	const obs = `{"resourceType":"Observation","status":"final","code":{"text":"x"},"effectiveDateTime":"2021-13-01"}`
	patWant, obsWant := []string{"Patient.birthDate ?"}, []string{"Observation.effectiveDateTime ?"}
	for _, step := range []struct {
		data, profile string
		want          []string
	}{
		{pat, "xtype|1", patWant}, {obs, "xtype|2", obsWant}, {pat, "xtype|1", patWant},
		{obs, "ytype|2", obsWant}, {pat, "ytype|1", patWant}, {obs, "ytype|2", obsWant},
	} {
		cdWant(t, cdErrors(t, v, step.data, cdBase+step.profile), step.want...)
	}

	cdWant(t, cdErrors(t, v, `{"resourceType":"Patient","ghost":"x"}`, cdBase+"ghost"), "Patient.ghost ghost")
	cdWant(t, cdErrors(t, v, `{"resourceType":"Patient","meta":{"profile":["`+cdBase+`ghost"]},"ghost":"x"}`), "Patient.ghost ghost")
}

// T2: otra versión de la definición del tipo, en un validador de cada versión.
func TestCachesByDefinitionTypeVersions(t *testing.T) {
	const activity = `{"resourceType":"ActivityDefinition","status":"draft","subjectCanonical":"http://x.org/a"}`
	for version, other := range map[string]string{"4.0.1": "4.3.0", "4.3.0": "4.0.1"} {
		v := cdValidator(t, version)
		cdWant(t, cdErrors(t, v, activity, cdCore+"ActivityDefinition|"+other), "ActivityDefinition.subjectCanonical subjectCanonical")
	}
	v := cdValidator(t, "4.3.0")
	got := cdErrors(t, v, `{"resourceType":"Evidence","status":"draft","exposureBackground":{"reference":"EvidenceVariable/1"},"assertion":"x","variableDefinition":[{"variableRole":{"text":"x"},"observed":{"reference":"Group/1"}}]}`,
		cdCore+"Evidence|4.0.1")
	cdWant(t, got, "Evidence.assertion assertion", "Evidence.exposureBackground exposureBackground",
		"Evidence.variableDefinition variableDefinition")

	r5 := cdValidator(t, "5.0.0")
	const data = `{"resourceType":"Patient","gender":"male","birthDate":"2021-13-01"}`
	for _, step := range []struct{ version, unknown string }{{"1", "gender"}, {"2", "birthDate"}, {"1", "gender"}} {
		want := []string{"Patient." + step.unknown + " " + step.unknown}
		if step.unknown != "birthDate" {
			want = append(want, "Patient.birthDate ?")
		}
		cdWant(t, cdErrors(t, r5, data, cdBase+"two|"+step.version), want...)
	}
}

// T9: los casos de gen.py, con lo que HL7 responde en cada versión (hl7-r4.txt, hl7-r4b.txt, hl7-r5.txt).
// Pedido explícitamente, un perfil también dice a qué perfil se ajusta lo que contiene el recurso.
func TestCachesByDefinitionHeldUnderAnExplicitProfile(t *testing.T) {
	for _, version := range []string{"4.0.1", "4.3.0", "5.0.0"} {
		v := cdValidator(t, version)
		for contained, want := range map[string][]string{
			`"active":true`:   {"Patient.contained[0].language ?"},
			`"language":"en"`: nil,
		} {
			data := `{"resourceType":"Patient","contained":[{"resourceType":"Patient","id":"p",` + contained + `}],"link":[{"other":{"reference":"#p"},"type":"seealso"}]}`
			t.Run(version+"/"+contained, func(t *testing.T) { cdWant(t, cdErrors(t, v, data, cdBase+"patholder"), want...) })
		}
	}
}

func TestCachesByDefinitionElementsTheTypeLacks(t *testing.T) {
	const (
		ext  = `{"extension":[{"url":"http://hl7.org/fhir/StructureDefinition/data-absent-reason","valueCode":"unknown"}]}`
		obs  = `"status":"final","code":{"text":"x"}`
		leaf = `"linkId":"9","text":"x","type":"string"`

		linked = `"link":[{"other":{"reference":"#p"},"type":"seealso"}]`
	)
	res := func(typ, profile, more string) string {
		return `{"resourceType":"` + typ + `","meta":{"profile":["` + cdBase + profile + `"]},` + more + `}`
	}
	item := func(id, more string) string {
		return `{"linkId":"` + id + `","text":"x","type":"group","item":[` + more + `]}`
	}
	two := func(a, b string) string {
		return `{"resourceType":"Patient","meta":{"profile":["` + cdBase + a + `","` + cdBase + b + `"]},"ghost":"x"}`
	}
	quest := func(items string) string {
		return res("Questionnaire", "unfold", `"status":"draft","item":[`+items+`]`)
	}
	cases := []struct {
		name, data string
		want       []string
	}{
		{"root", res("Patient", "ghost", `"ghost":"x"`), []string{"Patient.ghost ghost"}},
		{"nested", res("Patient", "ghost", `"contact":[{"name":{"text":"x"},"ghost":"x"}]`), []string{"Patient.contact[0].ghost ghost"}},
		{"shadow-root", res("Patient", "ghost", `"_ghost":`+ext), []string{"Patient._ghost _ghost"}},
		{"shadow-nested", res("Patient", "ghost", `"contact":[{"name":{"text":"x"},"_ghost":`+ext+`}]`), []string{"Patient.contact[0]._ghost _ghost"}},
		{"shadow-both", res("Patient", "ghost", `"ghost":"x","_ghost":`+ext), []string{"Patient._ghost _ghost", "Patient.ghost ghost"}},
		{"complex", res("Patient", "ghost", `"box":{"a":"x","b":"y"}`), []string{"Patient.box box"}},
		{"two-profiles", two("ghost", "plain"), []string{"Patient.ghost ghost"}},
		{"two-profiles-back", two("plain", "ghost"), []string{"Patient.ghost ghost"}},
		{"dropped-shadow", res("Patient", "ghost", `"birthDate":"2020-01-01","_birthDate":[{"x":"y"}]`), []string{"Patient.birthDate ?"}},
		{"bundle", `{"resourceType":"Bundle","type":"collection","entry":[{"fullUrl":"http://example.org/Patient/1","resource":` +
			res("Patient", "ghost", `"id":"1","ghost":"x"`) + `}]}`, []string{"Bundle.entry[0].resource.ghost ghost"}},
		{"contained", `{"resourceType":"Observation",` + obs + `,"subject":{"reference":"#p"},"contained":[` +
			res("Patient", "ghost", `"id":"p","ghost":"x"`) + `]}`, []string{"Observation.contained[0].ghost ghost"}},
		{"unfold-ok", quest(item("1", item("2", item("3", `{`+leaf+`}`)))), nil},
		{"unfold-ghost", quest(item("1", `{`+leaf+`,"ghost":"x"}`)), []string{"Questionnaire.item[0].item[0].ghost ghost"}},
		{"unfold-ghost-deep", quest(item("1", item("2", `{`+leaf+`,"ghost":"x"}`))), []string{"Questionnaire.item[0].item[0].item[0].ghost ghost"}},
		// Un perfil de DomainResource es de otro tipo: no se aplica (StructureDefinition.type; perfiles de otro tipo, §2).
		// HL7 sí lo aplica, y marca como desconocidos los elementos propios de Patient.
		{"domain", res("Patient", "domain", `"active":true`), []string{"Patient.meta.profile[0] ?"}},
		{"domain-own", res("Patient", "domain", `"active":true,"gender":"male","contact":[{"name":{"text":"x"}}]`),
			[]string{"Patient.meta.profile[0] ?"}},
		{"domain-ghost", res("Patient", "domain", `"ghost":"x"`), []string{"Patient.ghost ghost", "Patient.meta.profile[0] ?"}},
		{"domain-id", res("Patient", `domain","`+cdBase+`ghost`, `"id":"a b"`), []string{"Patient.id ?", "Patient.meta.profile[0] ?"}},
		{"domain-min", res("Patient", "domainmin", `"active":true`), []string{"Patient.meta.profile[0] ?"}},
		{"domain-contained", res("Patient", "holder", `"contained":[{"resourceType":"Patient","id":"p","active":true}],`+linked),
			[]string{"Patient.meta.profile[0] ?"}},
		{"contained-by-profile", res("Patient", "patholder", `"contained":[{"resourceType":"Patient","id":"p","active":true}],`+linked),
			[]string{"Patient.contained[0].language ?"}},
		{"contained-by-profile-ok", res("Patient", "patholder", `"contained":[{"resourceType":"Patient","id":"p","language":"en"}],`+linked), nil},
		{"sliced-other", res("Questionnaire", "sliced", `"status":"draft","item":[`+item("1", `{`+leaf+`,"prefix":"a"}`)+`]`), nil},
		{"sliced-other-ghost", res("Questionnaire", "sliced", `"status":"draft","item":[`+item("1", `{`+leaf+`,"ghost":"x"}`)+`]`),
			[]string{"Questionnaire.item[0].item[0].ghost ghost"}},
		{"sliced-in", res("Questionnaire", "sliced", `"status":"draft","item":[`+item("1", `{"linkId":"S","text":"x","type":"string"}`)+`]`), nil},
		{"domain-two", two("domain", "ghost"), []string{"Patient.ghost ghost", "Patient.meta.profile[0] ?"}},
		{"domain-two-back", two("ghost", "domain"), []string{"Patient.ghost ghost", "Patient.meta.profile[1] ?"}},
		{"choice-literal", res("Observation", "obs", obs+`,"value[x]":"x"`), []string{"Observation value[x]"}},
		{"choice-omitted", res("Observation", "novalue", obs+`,"value[x]":"x"`), []string{"Observation value[x]"}},
		{"choice-omitted-two", res("Observation", `novalue","`+cdBase+`obs`, obs+`,"value[x]":"x"`), []string{"Observation value[x]"}},
		{"recursive", res("Questionnaire", "recursive", `"status":"draft","item":[`+item("1", `{`+leaf+`,"ghost":"x"}`)+`]`),
			[]string{"Questionnaire.item[0].item[0].ghost ghost"}},
		{"retyped-shadow", res("Patient", "retyped", `"_maritalStatus":`+ext), []string{"Patient._maritalStatus _maritalStatus"}},
		{"obs-ok", res("Observation", "obs", obs+`,"valueString":"x","component":[{"code":{"text":"x"},"valueString":"y"}]`), nil},
	}
	for _, version := range crVersions {
		v := cdValidator(t, version)
		for _, c := range cases {
			t.Run(version+"/"+c.name, func(t *testing.T) { cdWant(t, cdErrors(t, v, c.data), c.want...) })
		}
		t.Run(version+"/unfold-choice", func(t *testing.T) {
			got := cdSummary(cdErrors(t, v, quest(item("1", `{`+leaf+`,"enableWhen":[{"question":"9","operator":"=","answer[x]":"x"}]}`))))
			got = slices.DeleteFunc(got, func(s string) bool { return strings.Contains(s, " ? ") })
			if want := []string{"Questionnaire.item[0].item[0].enableWhen[0] answer[x]"}; !slices.Equal(got, want) {
				t.Errorf("unknown %v, want %v", got, want)
			}
		})
	}
}

// T7: con elementos que solo tiene el perfil, los errores son los mismos, en orden y con su posición, que sin él.
func TestCachesByDefinitionSameErrorsAsTheType(t *testing.T) {
	v := cdValidator(t, "4.0.1")
	const obs = `"resourceType":"Observation","status":"final","code":{"text":"x"}`
	patients := []string{cdBase + "ghost", cdBase + "plain"}
	observations := []string{cdBase + "obs", cdBase + "plainobs"}
	cases := []struct {
		name, data string
		profiles   []string
	}{
		{"literal choice", `{` + obs + `,"value[x]":"x","ghost":"y"}`, observations},
		{"dotted key", `{"resourceType":"Patient","contact.ghost":"x","ghost":"y","contact":[{"name":{"text":"x"},"ghost":"z"}]}`, patients},
		{"competing variants", `{` + obs + `,"valueString":"a","valueBoolean":true,"ghost":"y"}`, observations},
		{"renumbered entries", `{"resourceType":"Bundle","type":"collection","entry":["bad",{"ghost":"x","fullUrl":"urn:uuid:8f7a0c1e-0000-4000-8000-000000000001","resource":{"resourceType":"Patient","ghost":"y"}}]}`,
			[]string{cdBase + "bundle"}},
		{"contained", `{` + obs + `,"ghost":"x","subject":{"reference":"#p"},"contained":[{"resourceType":"Patient","id":"p","ghost":"y"}]}`, observations},
		{"misshapen shadow", `{"resourceType":"Patient","birthDate":"2020-01-01","_birthDate":[{"x":"y"}],"ghost":"x"}`, patients},
		{"misshapen item shadow", `{"resourceType":"Patient","name":[{"given":["a"],"_given":{"x":1}}],"ghost":"x"}`, patients},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			want := cdErrors(t, v, c.data)
			if len(want) == 0 {
				t.Fatal("the case has no error against the type")
			}
			reversed := slices.Clone(c.profiles)
			slices.Reverse(reversed)
			for _, profiles := range [][]string{c.profiles[:1], c.profiles, reversed} {
				if got := cdErrors(t, v, c.data, profiles...); !slices.Equal(got, want) {
					t.Errorf("%v:\n %s\nwant (type):\n %s", profiles, strings.Join(got, "\n "), strings.Join(want, "\n "))
				}
			}
		})
	}
}
