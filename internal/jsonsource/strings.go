package jsonsource

import (
	"bytes"
	"unicode/utf8"
)

// Plan: docs/plans/2026-12-01-invalid-utf8.md (v3), §2.1 a §2.3.

// Defect es el defecto de un string de la fuente.
type Defect int8

// Las fallas posibles de un string.
const (
	InvalidUTF8   Defect = iota + 1 // bytes que no son UTF-8 (RFC 3629 §3)
	LoneSurrogate                   // escape \uD800–\uDFFF que no forma un par
)

// BadString es un string de la fuente con un defecto.
type BadString struct {
	Defect     Defect
	IsName     bool   // es un nombre de propiedad
	Value      string // decodificado como encoding/json (U+FFFD por cada secuencia mala)
	Expression string // ruta del elemento (valor) o del objeto que contiene el nombre
	Offset     int    // offset de la comilla de apertura
}

// Strings devuelve los strings con defecto de src, en el orden de la fuente.
//
// Contrato:
//   - src es JSON válido (json.Valid).
//   - Los resultados van en el orden de Offset; para un mismo string, InvalidUTF8 antes que LoneSurrogate. Hay una
//     entrada por (string, defecto).
//   - Revisa la fuente ORIGINAL, incluidos los miembros repetidos (#221), y mantiene la ruta vigente dentro de
//     ellos.
//   - Las rutas siguen las reglas de Duplicates: la raíz es el valor, desescapado, del primer resourceType de la
//     raíz; `_x` se escribe x; el índice de un arreglo es [i], como en la fuente; un nombre que no es
//     identificador simple va delimitado con comillas invertidas (appendIdentifier). La propia raíz también va
//     delimitada si no es un identificador simple (esto cambia también Duplicates).
//   - No devuelve nada si el resourceType de la raíz falta, no es un string o es "".
//   - Un defecto en el valor del propio resourceType de la raíz tiene por Expression la raíz.
//   - Surrogate suelto: un escape \u en D800–DFFF que no forma un par alto+bajo, contando la paridad de las
//     barras. UTF-8 inválido: RFC 3629 §3, con la semántica de utf8.Valid.
func Strings(src []byte) []BadString {
	// Camino rápido: sin bytes malos ni un posible escape de surrogate no hay nada que buscar. El filtro puede dar
	// falsos positivos (`"\\ud800"` es texto) pero no perder un escape real, que contiene la subcadena.
	if utf8.Valid(src) && !bytes.Contains(src, escLower) && !bytes.Contains(src, escUpper) {
		return nil
	}
	return scanStrings(src)
}

var escLower, escUpper = []byte(`\ud`), []byte(`\uD`)

// scanStrings es la pasada completa, sin camino rápido.
func scanStrings(src []byte) []BadString {
	s := getScanner()
	s.scan(src, true)
	out := s.finishStrings()
	s.release()
	pool.Put(s)
	return out
}
