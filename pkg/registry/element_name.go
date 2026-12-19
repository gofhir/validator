package registry

import "strings"

// IsElementName dice si una clave JSON puede ser el nombre de un elemento: no vacío y sin punto, que
// separa los segmentos de ElementDefinition.path (json.html: el nombre de la propiedad es el del
// elemento). Con "_" delante (la clave sombra de un primitivo, json.html#primitive) la regla vale para
// el nombre sin el "_". Que el nombre lleve "[x]" no lo decide este guard, sino el llamante con el
// elemento hallado: en JSON un choice se escribe con su tipo (formats.html#choice).
func IsElementName(key string) bool {
	name := strings.TrimPrefix(key, "_")
	return name != "" && !strings.Contains(name, ".")
}

// MatchesExactly dice si una clave JSON nombra exactamente a ed, el elemento hallado por su ruta: la
// clave es un nombre de elemento y ed no es un choice (su ruta no termina en "[x]", cuya propiedad
// JSON lleva el tipo). Una clave como "contact.name" o "value[x]" coincide con la ruta de un elemento
// sin nombrarlo.
func MatchesExactly(key string, ed *ElementDefinition) bool {
	return ed != nil && IsElementName(key) && !strings.HasSuffix(ed.Path, "[x]")
}
