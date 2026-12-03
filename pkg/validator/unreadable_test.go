package validator

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/gofhir/validator/v2/pkg/issue"
	"github.com/gofhir/validator/v2/pkg/logger"
)

// Los perfiles sd-* y los casos lp-* son las sondas de docs/plans/evidence/2026-12-02-loader-unreadable/probes;
// lo esperado sale de HL7 7.0.8 (probes/summary-hl7.txt), no de una corrida de gofhir:
//   - lp-plain, lp-bom y lp-bom-in-string: HL7 carga el perfil y da su error de cardinalidad (birthDate, gender,
//     telecom, «minimum required = 1»). RFC 8259 §8.1: un BOM al inicio se puede ignorar; un U+FEFF dentro de un
//     string es contenido.
//   - lp-broken, lp-dup y lp-dup-second: HL7 ignora el archivo («ignored due to error») y el perfil no se
//     encuentra («has not been checked because it could not be found»). Un nombre repetido (url) no es JSON
//     aceptable (json.html: «Property names SHALL be unique»).
//   - lp-bom-inside: DIFERENCIA DELIBERADA con HL7, que quita todo U+FEFF y carga el perfil. Un U+FEFF entre
//     tokens no es JSON válido (RFC 8259 §2, §8.1), así que gofhir no lo carga: perfil no encontrado.

var unreadableProbeFiles = []string{
	"sd-plain", "sd-bom", "sd-bom-in-string", "sd-broken", "sd-bom-inside", "sd-dup-url", "x-empty", "x-bom-only",
	"x-null", "x-array", "x-scalar", "x-obj-empty", "x-rt-null", "x-rt-number",
}

// unreadableProbePackage es un paquete .tgz con todas las sondas en package/.
func unreadableProbePackage(t *testing.T) []byte {
	t.Helper()
	var buf bytes.Buffer
	gz := gzip.NewWriter(&buf)
	tw := tar.NewWriter(gz)
	add := func(name string, data []byte) {
		if err := tw.WriteHeader(&tar.Header{Name: name, Mode: 0o600, Size: int64(len(data))}); err != nil {
			t.Fatal(err)
		}
		if _, err := tw.Write(data); err != nil {
			t.Fatal(err)
		}
	}
	add("package/package.json", []byte(`{"name":"acme.probes","version":"1.0.0","type":"IG","fhirVersions":["4.0.1"]}`))
	for _, name := range unreadableProbeFiles {
		data, err := os.ReadFile(filepath.Join("..", "loader", "testdata", "unreadable", name+".json"))
		if err != nil {
			t.Fatal(err)
		}
		add("package/"+name+".json", data)
	}
	if err := tw.Close(); err != nil {
		t.Fatal(err)
	}
	if err := gz.Close(); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

// Con las sondas cargadas, el perfil de cada caso se aplica o no como en HL7; y al construir el validador el log
// da un warning por cada archivo ilegible, con su nombre, y ninguno por los legibles.
func TestUnreadableProbesValidator(t *testing.T) {
	var logs bytes.Buffer
	previous := logger.Default()
	logger.SetDefault(logger.New(&logs, logger.LevelDebug))
	t.Cleanup(func() { logger.SetDefault(previous) })

	v, err := New(WithVersion("4.0.1"), WithPackageData(unreadableProbePackage(t)))
	if err != nil {
		t.Fatal(err)
	}

	for _, tt := range []struct {
		profile string
		// min es el elemento del perfil cuyo mínimo da error cuando el perfil se aplica; "" si no se encuentra.
		min string
	}{
		{"lp-plain", "Patient.birthDate"},
		{"lp-bom", "Patient.gender"},
		{"lp-bom-in-string", "Patient.telecom"},
		{"lp-broken", ""},
		{"lp-dup", ""},
		{"lp-dup-second", ""},
		{"lp-bom-inside", ""}, // diferencia deliberada con HL7 (ver arriba)
	} {
		t.Run(tt.profile, func(t *testing.T) {
			data, err := os.ReadFile(filepath.Join("testdata", "unreadable", tt.profile+".json"))
			if err != nil {
				t.Fatal(err)
			}
			res, err := v.Validate(checkedCtx(t), data)
			if err != nil {
				t.Fatal(err)
			}
			var cardinality []string
			notFound := false
			for _, is := range res.Issues {
				switch is.MessageID {
				case string(issue.DiagCardinalityMin):
					if is.Severity == issue.SeverityError {
						cardinality = append(cardinality, strings.Join(is.Expression, ","))
					}
				case string(issue.DiagProfileNotFound):
					notFound = true
				}
			}
			if tt.min != "" {
				if !slices.Contains(cardinality, tt.min) || notFound {
					t.Errorf("want the profile applied (error at %s, profile found): cardinality errors %v, not found %v", tt.min, cardinality, notFound)
				}
				return
			}
			if !notFound {
				t.Errorf("want the profile not found; cardinality errors %v", cardinality)
			}
			for _, c := range []string{"Patient.active", "Patient.name", "Patient.maritalStatus"} {
				if slices.Contains(cardinality, c) {
					t.Errorf("the profile of an unreadable file was applied: error at %s", c)
				}
			}
		})
	}

	unreadable := []string{
		"sd-broken", "sd-bom-inside", "sd-dup-url", "x-empty", "x-bom-only", "x-null", "x-array", "x-scalar",
		"x-obj-empty", "x-rt-null", "x-rt-number",
	}
	lines := strings.Split(logs.String(), "\n")
	for _, name := range unreadableProbeFiles {
		file := "package/" + name + ".json"
		warned := false
		for _, line := range lines {
			if strings.Contains(line, file) && strings.Contains(line, "WARN") {
				warned = true
			}
		}
		if want := slices.Contains(unreadable, name); warned != want {
			t.Errorf("a warning naming %s: %v, want %v\nlog:\n%s", file, warned, want, logs.String())
		}
	}
}

// Los perfiles lq-* y los casos son las sondas de docs/plans/evidence/2026-12-02-loader-unreadable/probes2
// (plan §13.2, §14.3); lo esperado sale de HL7 7.0.8 (probes2/summary-hl7.txt): con el perfil aplicado da
// «Patient.gender: minimum required = 1»; sin él, el perfil no se encuentra. Según
// json.html (R4 §2.6.2), «Property names are case-sensitive», «Property names SHALL be unique» y «properties
// never have null values».
var lqProbeFiles = []string{
	"lq-plain", "lq-no-id", "lq-id-case", "lq-url-case", "lq-dup-case", "lq-rt-escaped", "lq-url-escaped",
	"lq-rt-case", "lq-id-null", "lq-url-null", "lq-id-object", "lq-id-number", "lq-url-number", "lq-rt-empty",
	"lq-dup-nested", "lq-dup-escaped",
}

// lqProbePackage es un paquete .tgz con los 16 lq-* en package/.
func lqProbePackage(t *testing.T) []byte {
	t.Helper()
	var buf bytes.Buffer
	gz := gzip.NewWriter(&buf)
	tw := tar.NewWriter(gz)
	add := func(name string, data []byte) {
		if err := tw.WriteHeader(&tar.Header{Name: name, Mode: 0o600, Size: int64(len(data))}); err != nil {
			t.Fatal(err)
		}
		if _, err := tw.Write(data); err != nil {
			t.Fatal(err)
		}
	}
	add("package/package.json", []byte(`{"name":"acme.lq","version":"1.0.0","type":"IG","fhirVersions":["4.0.1"]}`))
	for _, name := range lqProbeFiles {
		data, err := os.ReadFile(filepath.Join("..", "loader", "testdata", "unreadable", name+".json"))
		if err != nil {
			t.Fatal(err)
		}
		add("package/"+name+".json", data)
	}
	if err := tw.Close(); err != nil {
		t.Fatal(err)
	}
	if err := gz.Close(); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

// lqOutcome valida el caso name y dice si el perfil se aplicó (error de cardinalidad en Patient.gender) y si no se
// encontró.
func lqOutcome(t *testing.T, v *Validator, name string) (applied, notFound bool) {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("testdata", "unreadable", name+".json"))
	if err != nil {
		t.Fatal(err)
	}
	res, err := v.Validate(checkedCtx(t), data)
	if err != nil {
		t.Fatal(err)
	}
	for _, is := range res.Issues {
		switch is.MessageID {
		case string(issue.DiagCardinalityMin):
			if is.Severity == issue.SeverityError && slices.Contains(is.Expression, "Patient.gender") {
				applied = true
			}
		case string(issue.DiagProfileNotFound):
			notFound = true
		}
	}
	return applied, notFound
}

// El perfil de cada lq-* se aplica o no como en HL7, salvo lq-id-number y lq-url-number (diferencia deliberada) y
// los dos casos de mayúsculas que pierde el registry (el test de abajo).
func TestUnreadableLQProbesValidator(t *testing.T) {
	v, err := New(WithVersion("4.0.1"), WithPackageData(lqProbePackage(t)))
	if err != nil {
		t.Fatal(err)
	}
	for _, tt := range []struct {
		profile string
		applied bool
	}{
		{"lq-plain", true},
		{"lq-no-id", true},       // HL7 lo aplica: un perfil sin id se indexa por su url
		{"lq-id-case", true},     // «ID» no es el id, pero tiene url
		{"lq-rt-escaped", true},  // el nombre desescapado es resourceType
		{"lq-url-escaped", true}, // y url
		{"lq-rt-case", false},    // «ResourceType» no es resourceType: no es un recurso
		{"lq-id-null", false},    // json.html: «properties never have null values»; HL7 lo ignora
		{"lq-url-null", false},
		{"lq-id-object", false},
		{"lq-rt-empty", false},
		{"lq-dup-nested", false}, // «Property names SHALL be unique», en un objeto anidado
		{"lq-dup-escaped", false},
		// DIFERENCIA DELIBERADA con HL7 7.0.8, que carga estos dos: id y url son strings JSON (json.html,
		// primitivos), y 5 no lo es.
		{"lq-id-number", false},
		{"lq-url-number", false},
	} {
		t.Run(tt.profile, func(t *testing.T) {
			applied, notFound := lqOutcome(t, v, tt.profile)
			if applied != tt.applied || notFound == tt.applied {
				t.Errorf("profile applied = %v, not found = %v; want applied = %v", applied, notFound, tt.applied)
			}
		})
	}
}

// Defecto aparte del registry, fuera de alcance (plan §13.2, nota; issue aparte): loadResourceUnlocked decodifica
// el StructureDefinition entero con encoding/json, que no distingue mayúsculas, así que un «URL» llena url (y el
// último gana). HL7 7.0.8 no aplica lq-url-case (no tiene url) y sí aplica lq-dup-case (su url exacto es el del
// caso); gofhir hoy hace lo contrario. Este test fija la pérdida actual para que el arreglo del registry lo
// invierta a propósito: cuando el registry distinga mayúsculas, estas expectativas cambian a las de HL7.
func TestUnreadableLQKnownRegistryCaseLoss(t *testing.T) {
	v, err := New(WithVersion("4.0.1"), WithPackageData(lqProbePackage(t)))
	if err != nil {
		t.Fatal(err)
	}
	t.Run("lq-url-case applied (HL7: not found)", func(t *testing.T) {
		if applied, notFound := lqOutcome(t, v, "lq-url-case"); !applied || notFound {
			t.Errorf("applied = %v, not found = %v: the registry reads «URL» as the url", applied, notFound)
		}
	})
	t.Run("lq-dup-case indexed by the wrong url (HL7: applied)", func(t *testing.T) {
		if applied, notFound := lqOutcome(t, v, "lq-dup-case"); applied || !notFound {
			t.Errorf("applied = %v, not found = %v: the registry indexes the profile by «URL», the last one", applied, notFound)
		}
	})
}
