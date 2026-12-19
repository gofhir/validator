package registry

import "testing"

// Plan docs/plans/2026-12-18-unknown-key-resolver.md (v4 = §6.1), paso 5: la prueba del guard compartido
// IsElementName(key string) bool. No compila hasta que se implementa.
//
// Una clave JSON es el nombre de un elemento si no tiene punto (ElementDefinition.path separa los segmentos con un
// punto; json.html: el nombre de la propiedad es el del elemento). `value[x]` nombra un choice, no una propiedad
// JSON (formats.html#choice: el nombre lleva el tipo, `valueString`); eso lo decide el llamante con el elemento
// hallado (su ruta termina en `[x]`), no el guard. Con `_` delante (clave sombra) la regla vale para el nombre sin
// el `_`.
func TestIsElementName(t *testing.T) {
	for _, tc := range []struct {
		key  string
		want bool
	}{
		{"active", true},
		{"valueString", true},
		{"resourceType", true},
		{"_active", true},
		{"_valueString", true},
		{"contact", true},
		// Con punto: no es un nombre.
		{"contact.name", false},
		{"Patient.active", false},
		{"telecom.value", false},
		{"_contact.name", false},
		{"_contact.gender", false},
		{"a.", false},
		{".a", false},
		{".", false},
		// Un nombre vacío no es un nombre.
		{"", false},
		{"_", false},
		// `[x]` es de un choice: el guard no lo rechaza por sí solo (lo hace el llamante con la ruta del elemento),
		// pero la clave sigue sin punto.
		{"value[x]", true},
		{"_value[x]", true},
		// Otros caracteres no son un punto.
		{"`active`", true},
		{"a b", true},
	} {
		if got := IsElementName(tc.key); got != tc.want {
			t.Errorf("IsElementName(%q) = %v, want %v", tc.key, got, tc.want)
		}
	}
}
