package constraint

import (
	"context"
	"errors"

	"github.com/gofhir/validator/v2/pkg/terminology"
)

// fhirpathTermService adapta terminology.Registry a la interfaz eval.TerminologyService que el motor de
// fhirpath necesita para evaluar memberOf().
type fhirpathTermService struct {
	termRegistry *terminology.Registry
}

// errUndetermined indica que la pertenencia no se puede decidir aquí; fhirpath lo convierte en vacío.
var errUndetermined = errors.New("memberOf: membership cannot be determined")

// MemberOf decide si un code, un Coding o un CodeableConcept pertenece al value set. El parámetro code es un
// map[string]any cuya forma depende de la entrada de FHIRPath:
//   - code suelto: {"code": "male"}
//   - Coding: {"system": "http://...", "code": "male", "version": "...", "display": "..."}
//   - CodeableConcept: {"coding": [{"system": "...", "code": "..."}], "text": "..."}
//
// Un resultado indeterminado (value set que no resuelve, código que no se puede decidir sin su
// sistema) se devuelve como error: fhirpath lo convierte en vacío, como el validador de HL7.
func (ts *fhirpathTermService) MemberOf(ctx context.Context, code any, vsURL string) (bool, error) {
	codeMap, ok := code.(map[string]any)
	if !ok {
		return ts.noLookup(ctx, vsURL)
	}

	// Un mapa con "coding" es un CodeableConcept.
	if codings, hasCoding := codeMap["coding"]; hasCoding {
		return ts.memberOfCodeableConcept(ctx, codings, vsURL)
	}

	// Un mapa con version o display es un Coding; {"code": x} solo es ambiguo (se resuelve por el code).
	_, hasVersion := codeMap["version"]
	_, hasDisplay := codeMap["display"]
	return ts.memberOfCoding(ctx, codeMap, vsURL, hasVersion || hasDisplay)
}

// noLookup responde por una entrada que nunca llega a una consulta (sin code que preguntar): si el value
// set no resuelve, la pertenencia es indeterminada (error); si resuelve, false.
func (ts *fhirpathTermService) noLookup(ctx context.Context, vsURL string) (bool, error) {
	if !ts.termRegistry.ResolvesValueSet(ctx, vsURL) {
		return false, errUndetermined
	}
	return false, nil
}

// memberOfCoding decide la pertenencia de un Coding (o de un code suelto). Solo si inCoding, que dice que el
// mapa es un Coding y no un code ambiguo, un code sin system se infiere. Un value set que nadie resuelve lo
// decide la consulta misma (Unresolved, error).
func (ts *fhirpathTermService) memberOfCoding(ctx context.Context, coding map[string]any, vsURL string, inCoding bool) (bool, error) {
	system, _ := coding["system"].(string)
	code, _ := coding["code"].(string)
	version, _ := coding["version"].(string)
	if code == "" {
		return ts.noLookup(ctx, vsURL)
	}
	if system == "" && inCoding {
		return ts.memberInferred(ctx, vsURL, code, version)
	}
	return ts.member(ctx, vsURL, system, code, version, version)
}

// member resuelve code, de system, contra el value set: Valid es true, Invalid false, y Unresolved
// (un código que no se puede decidir sin su sistema) un error.
// La version es la que se reenvía a la Authority (la del Coding, o la inferida del include); own es la
// versión propia del Coding, la única que usa la evaluación local para no seleccionarlo en una cláusula
// que fija otra edición cargada (gofhir/validator#248): la inferida no es la propia.
func (ts *fhirpathTermService) member(ctx context.Context, vsURL, system, code, version, own string) (bool, error) {
	res, err := ts.termRegistry.ResolveCodeInValueSet(terminology.WithStrictMembership(ctx), system, code, vsURL,
		terminology.LookupOptions{SystemVersion: version, CodingVersion: own})
	if err != nil {
		return false, errUndetermined
	}
	return resolutionAnswer(res.Resolution)
}

// resolutionAnswer traduce un resultado a la respuesta de memberOf: Valid true, Invalid false y
// Unresolved un error (vacío en fhirpath).
func resolutionAnswer(res terminology.Resolution) (bool, error) {
	switch res {
	case terminology.Valid:
		return true, nil
	case terminology.Invalid:
		return false, nil
	default:
		return false, errUndetermined
	}
}

// memberInferred decide un Coding con code y sin system. Infiere el system solo si el compose del value
// set tiene exactamente un include de primer nivel, con system, que lista el code en concept[] y no
// tiene filter ni valueSet; el candidato es ese system, resuelto contra el value set completo, así que
// las exclusiones valen. Un include con version "*" no se infiere (r4). La version del include y la del
// Coding deben coincidir; se reenvía la del Coding, o si no la trae, la del include. Un value set no cargado aquí
// tiene un compose desconocido: es indeterminado (error). En cualquier otro caso no es miembro.
func (ts *fhirpathTermService) memberInferred(ctx context.Context, vsURL, code, version string) (bool, error) {
	vs := ts.termRegistry.GetValueSet(vsURL)
	if vs == nil {
		return false, errUndetermined
	}
	if len(vs.Compose.Include) != 1 {
		return false, nil
	}
	inc := vs.Compose.Include[0]
	if inc.System == "" || len(inc.Filter) > 0 || len(inc.ValueSet) > 0 {
		return false, nil
	}
	// Un include con version "*" no se infiere: HL7 7.0.10 da false a un Coding sin system contra un include
	// "*" con exclude (evidencia r4, vs-star-excl1), así que la version "*" no fija un system candidato.
	iv := inc.Version
	if iv == "*" {
		return false, nil
	}
	if iv != "" && version != "" && version != iv {
		return false, nil
	}
	own := version
	if version == "" {
		version = iv
	}
	for _, c := range inc.Concept {
		if c.Code == code {
			return ts.member(ctx, vsURL, inc.System, code, version, own)
		}
	}
	return false, nil
}

// memberOfCodeableConcept: si algún coding es miembro, true; si no, y alguno es indeterminado, un
// error; si no, false. Los codings llegan como []map[string]any (fhirpath) o []any.
func (ts *fhirpathTermService) memberOfCodeableConcept(ctx context.Context, codings any, vsURL string) (bool, error) {
	var list []map[string]any
	switch v := codings.(type) {
	case []map[string]any:
		list = v
	case []any:
		for _, item := range v {
			if m, ok := item.(map[string]any); ok {
				list = append(list, m)
			}
		}
	default:
		return ts.noLookup(ctx, vsURL)
	}
	if len(list) == 0 {
		return ts.noLookup(ctx, vsURL)
	}

	undetermined := false
	for _, coding := range list {
		ok, err := ts.memberOfCoding(ctx, coding, vsURL, true)
		if ok {
			return true, nil
		}
		if err != nil {
			undetermined = true
		}
	}
	if undetermined {
		return false, errUndetermined
	}
	return false, nil
}
