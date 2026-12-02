package jsonsource

import "bytes"

// utf8BOM es la marca de orden de bytes de UTF-8.
var utf8BOM = []byte{0xEF, 0xBB, 0xBF}

// TrimBOM quita la marca de orden de bytes de UTF-8 (EF BB BF) si es lo primero de src, una sola vez y solo en el
// byte 0 (RFC 8259 §8.1: un parser puede ignorar un BOM al inicio). Devuelve un subslice de src, sin copiar ni
// modificar el arreglo del llamador. Un U+FEFF en otra posición no se toca.
func TrimBOM(src []byte) []byte { return bytes.TrimPrefix(src, utf8BOM) }
