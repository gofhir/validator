// Package jsonsource revisa en la fuente de un JSON lo que encoding/json no deja ver. Duplicates encuentra los nombres
// repetidos de un objeto (json.html: «Property names SHALL be unique») y Blank deja la entrada sin ellos, quedándose
// con el primer valor. Planes: docs/plans/2026-11-30-duplicate-json-keys.md y docs/plans/2026-12-01-invalid-utf8.md.
package jsonsource

import (
	"bytes"
	"hash/maphash"
	"math"
	"sync"
	"unicode"
	"unicode/utf16"
	"unicode/utf8"
)

// resourceTypeName es el nombre que da el tipo del recurso (ADR-005).
const resourceTypeName = "resourceType"

// Duplicate es un nombre repetido en un objeto.
type Duplicate struct {
	// Name es el nombre desescapado.
	Name string
	// Expression es la ruta, escrita como la fuente, del objeto que contiene el nombre.
	Expression string
	// Object es el offset del '{' del objeto que lo contiene.
	Object int
	// Members son los rangos [desde, hasta) de cada aparición repetida: desde la coma anterior hasta el
	// final de su valor.
	Members [][2]int
}

// Hasta este número de nombres por objeto se busca en forma lineal; con más, con un índice por hash.
const linearMax = 16

// span es un nombre de la fuente: sus bytes crudos [a, b), si necesita desescapar, su hash (solo en objetos
// anchos) y el índice del Duplicate del nombre, o -1. Un nombre con escapes se desescapa una sola vez, en
// scanner.names[ca:cb]: compararlo de nuevo con cada nombre siguiente costaría su largo por cada uno (code
// review, ronda 2).
type span struct {
	a, b   int
	ca, cb int
	h      int
	dup    int
	esc    bool
}

// frame es un objeto o arreglo abierto.
type frame struct {
	isObj     bool
	expectKey bool
	rtKey     bool // el nombre actual es el primer resourceType de la raíz
	kesc      bool // el nombre actual tiene escapes
	keysStart int  // inicio de sus nombres en scanner.keys
	open      int  // offset de '{' o '['
	comma     int  // offset de la última coma
	idx       int  // índice del ítem actual (arreglo)
	ka, kb    int  // nombre actual (objeto)
	tabBase   int  // inicio de sus tablas en scanner.tab, o -1
	tabOff    int  // tabla vigente
	tabCap    int  // tamaño de la tabla vigente (potencia de 2), 0 si el objeto no es ancho
	tabN      int
	node      int // nodo (índice+1 en scanner.nodes) de su miembro actual, 0 si aún no se creó
	idKey     int // pasada de Identify: el miembro de identidad actual de la raíz (idRT, idID, idURL), o 0
}

// node es un tramo de una ruta: un nombre (a, b crudos; kind 1 si tiene escapes) o un índice (a, kind 2), con su
// tramo anterior (parent, índice+1 en scanner.nodes; 0 es la raíz). Los Duplicate de un mismo ancestro comparten
// sus nodos, así el costo es lineal en la entrada aunque estén anidados muy hondo (code review, ronda 3).
type node struct {
	a, b   int
	parent int
	kind   int8
}

type scanner struct {
	src   []byte
	keys  []span
	stack []frame
	tab   []int
	nodes []node
	paths []int  // por Duplicate, el nodo (índice+1 en nodes) de su objeto; 0 si es la raíz
	ord   []int  // de trabajo: los nodos de una ruta, de la hoja a la raíz
	sc2   []byte // de trabajo: la expresión que se arma
	dups  []Duplicate
	sc1   []byte // desescape de trabajo
	names []byte // los nombres con escapes, desescapados (span.ca, span.cb)

	suppressAt int // profundidad del objeto cuyo miembro repetido se está leyendo, o -1
	pending    int // Duplicate al que pertenece ese miembro
	pendStart  int

	strs bool        // pasada de Strings: no busca duplicados, solo mantiene la ruta
	bad  []badRecord // los strings con defecto, en el orden de la fuente

	rtDone   bool // ya se vio el primer resourceType de la raíz
	haveRT   bool // y su valor es un string
	rtA, rtB int
	rtEsc    bool

	ident bool // pasada de Identify: ver identify.go
	id    identState
}

// badRecord es un string con defecto, a medio armar: la expresión y el valor se escriben al terminar, cuando ya se
// conoce la raíz.
type badRecord struct {
	defect Defect
	isName bool
	a, b   int // contenido crudo, sin comillas
	node   int // nodo (índice+1 en nodes) de su ruta; 0 es la raíz
}

var pool = sync.Pool{New: func() any { return new(scanner) }}

func getScanner() *scanner {
	s, ok := pool.Get().(*scanner)
	if !ok {
		s = new(scanner)
	}
	return s
}

// Duplicates devuelve los nombres repetidos de src, que es JSON válido, en el orden de la fuente. Sin duplicados
// devuelve nil y no asigna memoria (con el pool caliente).
func Duplicates(src []byte) []Duplicate {
	s := getScanner()
	s.scan(src, false)
	dups := s.finish()
	s.release()
	pool.Put(s)
	return dups
}

func (s *scanner) release() {
	s.src, s.dups = nil, nil
	s.bad = s.bad[:0]
	if cap(s.bad) > 1<<12 {
		s.bad = nil
	}
	s.keys, s.stack, s.tab = s.keys[:0], s.stack[:0], s.tab[:0]
	s.nodes, s.paths, s.ord, s.sc2 = s.nodes[:0], s.paths[:0], s.ord[:0], s.sc2[:0]
	s.names = s.names[:0]
	// No se retiene lo que creció por un solo documento enorme.
	if cap(s.names) > 1<<16 {
		s.names = nil
	}
	if cap(s.keys) > 1<<16 {
		s.keys = nil
	}
	if cap(s.tab) > 1<<18 {
		s.tab = nil
	}
	if cap(s.stack) > 1<<12 {
		s.stack = nil
	}
	if cap(s.nodes) > 1<<16 {
		s.nodes = nil
	}
	if cap(s.paths) > 1<<12 {
		s.paths = nil
	}
	if cap(s.ord) > 1<<12 {
		s.ord = nil
	}
	if cap(s.sc1) > 1<<16 {
		s.sc1 = nil
	}
	if cap(s.sc2) > 1<<16 {
		s.sc2 = nil
	}
}

func isSpace(c byte) bool { return c == ' ' || c == '\n' || c == '\r' || c == '\t' }

func (s *scanner) scan(src []byte, strs bool) { s.run(src, strs, false) }

// run es la pasada: strs es la de Strings (rutas, sin duplicados) e ident la de Identify (sin rutas ni expresiones).
func (s *scanner) run(src []byte, strs, ident bool) {
	s.src, s.strs, s.ident = src, strs, ident
	s.id = identState{}
	s.suppressAt, s.pending = -1, -1
	s.haveRT, s.rtDone = false, false
	for i := 0; i < len(src); {
		switch c := src[i]; c {
		case '{':
			s.identNonString()
			s.stack = append(s.stack, frame{isObj: true, expectKey: true, keysStart: (len(s.keys)), open: (i), tabBase: -1})
			i++
		case '[':
			s.identNonString()
			s.stack = append(s.stack, frame{open: (i), tabBase: -1})
			i++
		case '}', ']':
			if c == '}' && s.suppressAt == len(s.stack) {
				s.endMember(i)
			}
			if top := len(s.stack) - 1; top >= 0 {
				if f := &s.stack[top]; f.isObj {
					s.keys = s.keys[:f.keysStart]
					if f.tabBase >= 0 {
						s.tab = s.tab[:f.tabBase]
					}
				}
				s.stack = s.stack[:top]
			}
			i++
		case ',':
			if s.suppressAt == len(s.stack) {
				s.endMember(i)
			}
			if top := len(s.stack) - 1; top >= 0 {
				if f := &s.stack[top]; f.isObj {
					f.expectKey, f.comma = true, (i)
				} else {
					f.idx++
					f.node = 0
				}
			}
			i++
		case '"':
			i = s.str(i)
		default:
			s.identByte(c)
			i++
		}
	}
}

// str lee el string que empieza en i, que es un nombre o un valor, y devuelve el offset que sigue.
func (s *scanner) str(i int) int {
	src := s.src
	j := i + 1
	escaped, high := false, false
	for ; j < len(src) && src[j] != '"'; j++ {
		if src[j] == '\\' {
			escaped = true
			j++
		} else if src[j] >= utf8.RuneSelf {
			high = true
		}
	}
	if j >= len(src) {
		return len(src)
	}
	if s.strs {
		s.strStrings(i, j, escaped, high)
		return j + 1
	}
	top := len(s.stack) - 1
	if top < 0 || !s.stack[top].isObj {
		return j + 1
	}
	f := &s.stack[top]
	if !f.expectKey {
		s.value(f, i, j, escaped, high)
		return j + 1
	}
	f.expectKey, f.rtKey = false, false
	if s.suppressAt >= 0 && len(s.stack) > s.suppressAt {
		return j + 1 // dentro de un valor que se va a quitar
	}
	k := span{a: (i + 1), b: (j), dup: -1, esc: escaped || (high && !utf8.Valid(src[i+1:j]))}
	f.ka, f.kb, f.kesc, f.node = k.a, k.b, k.esc, 0
	s.addKey(f, k)
	return j + 1
}

// value lee el string [i, j] que es el valor de un miembro del objeto f: en la pasada de Identify, el de un miembro
// de identidad de la raíz; en las otras, solo importa el del primer resourceType de la raíz.
func (s *scanner) value(f *frame, i, j int, escaped, high bool) {
	if s.ident {
		if len(s.stack) == 1 && f.idKey != 0 {
			s.identString(f.idKey, i+1, j, escaped || (high && !utf8.Valid(s.src[i+1:j])))
		}
		return
	}
	if f.rtKey {
		f.rtKey = false
		s.haveRT, s.rtA, s.rtB = true, i+1, j
		s.rtEsc = escaped || (high && !utf8.Valid(s.src[i+1:j]))
	}
}

// canon es el nombre como lo decodifica encoding/json: los bytes crudos o, si tiene escapes, desescapados
// en buf.
func (s *scanner) canon(k *span) []byte {
	if !k.esc {
		return s.src[k.a:k.b]
	}
	return s.names[k.ca:k.cb]
}

// seed es aleatoria por proceso: con un hash fijo (FNV), una entrada puede traer miles de nombres que caen en
// la misma posición de la tabla y volver cuadrática la búsqueda (code review, ronda 1, hallazgo 1).
var seed = maphash.MakeSeed()

func hash(b []byte) int {
	return int(maphash.Bytes(seed, b) & math.MaxInt32) // cabe en un int de 32 bits
}

// addKey registra el nombre k en el objeto f, o, si ya estaba, el miembro repetido.
func (s *scanner) addKey(f *frame, k span) {
	if k.esc {
		k.ca = len(s.names)
		s.names = unquote(s.names, s.src[k.a:k.b])
		k.cb = len(s.names)
	}
	nk := s.canon(&k)
	if s.ident && len(s.stack) == 1 {
		f.idKey = identCode(nk)
	}
	found := (-1)
	var h int
	if f.tabCap > 0 {
		h = hash(nk)
		mask := f.tabCap - 1
		for p := h & mask; ; p = (p + 1) & mask {
			e := s.tab[f.tabOff+p]
			if e == 0 {
				break
			}
			if o := &s.keys[e-1]; o.h == h && bytes.Equal(s.canon(o), nk) {
				found = e - 1
				break
			}
		}
	} else {
		for x := f.keysStart; x < (len(s.keys)); x++ {
			o := &s.keys[x]
			if bytes.Equal(s.canon(o), nk) { // compara primero los largos
				found = x
				break
			}
		}
	}
	if found >= 0 {
		s.repeated(f, found)
		return
	}
	// El primer resourceType de la raíz: su valor, si es un string, da el nombre del recurso.
	if len(s.stack) == 1 && !s.rtDone && string(nk) == resourceTypeName {
		f.rtKey, s.rtDone = true, true
	}
	k.h = h
	s.keys = append(s.keys, k)
	idx := (len(s.keys) - 1)
	switch {
	case f.tabCap > 0:
		if (f.tabN+1)*2 > f.tabCap {
			s.growTab(f) // los incluye a todos
		} else {
			s.place(f, idx)
		}
	case len(s.keys)-f.keysStart > linearMax:
		for x := f.keysStart; x < (len(s.keys)); x++ {
			o := &s.keys[x]
			o.h = hash(s.canon(o))
		}
		s.growTab(f)
	}
}

func (s *scanner) place(f *frame, idx int) {
	mask := f.tabCap - 1
	p := s.keys[idx].h & mask
	for s.tab[f.tabOff+p] != 0 {
		p = (p + 1) & mask
	}
	s.tab[f.tabOff+p] = idx + 1
	f.tabN++
}

// growTab arma una tabla del doble de tamaño (o la primera) con todos los nombres del objeto. La tabla vieja
// queda abajo, hasta que el objeto se cierra.
func (s *scanner) growTab(f *frame) {
	size := f.tabCap * 2
	if size == 0 {
		size = 4 * linearMax
	}
	f.tabOff = (len(s.tab))
	if f.tabBase < 0 {
		f.tabBase = f.tabOff
	}
	s.tab = append(s.tab, make([]int, size)...)
	f.tabCap, f.tabN = size, 0
	for x := f.keysStart; x < (len(s.keys)); x++ {
		s.place(f, x)
	}
}

// repeated registra una aparición repetida del nombre que está en keys[found].
func (s *scanner) repeated(f *frame, found int) {
	o := &s.keys[found]
	if s.ident {
		// Identify solo necesita el primer nombre repetido: ni rutas ni miembros a quitar, y el valor se lee como
		// cualquier otro (un miembro de identidad repetido puede traer un valor que no es string).
		if !s.id.hasDup {
			s.id.hasDup, s.id.dup = true, string(s.canon(o))
		}
		return
	}
	if o.dup < 0 {
		o.dup = (len(s.dups))
		s.dups = append(s.dups, Duplicate{Name: string(s.canon(o)), Object: f.open})
		// Los ancestros son stack[0:len-1].
		s.paths = append(s.paths, s.pathTo(len(s.stack)-1))
	}
	s.suppressAt, s.pending, s.pendStart = len(s.stack), o.dup, f.comma
}

// pathTo devuelve el nodo del miembro vigente de stack[depth-1], que es la ruta de stack[0:depth] (0 si depth es 0).
// Los frames con nodo vigente son un prefijo de la pila (el miembro de un frame solo cambia cuando los más hondos ya
// se cerraron): se sube hasta el más hondo con nodo y se crean los que faltan hacia arriba, cada uno con el de abajo
// como parent (code review, ronda 3).
func (s *scanner) pathTo(depth int) int {
	x := depth - 1
	for x >= 0 && s.stack[x].node == 0 {
		x--
	}
	parent := 0
	if x >= 0 {
		parent = s.stack[x].node
	}
	for x++; x < depth; x++ {
		g := &s.stack[x]
		n := node{parent: parent}
		switch {
		case !g.isObj:
			n.a, n.kind = g.idx, 2
		case g.kesc:
			n.a, n.b, n.kind = g.ka, g.kb, 1
		default:
			n.a, n.b = g.ka, g.kb
		}
		s.nodes = append(s.nodes, n)
		parent = len(s.nodes)
		g.node = parent
	}
	return parent
}

// endMember cierra el miembro repetido en curso: su valor termina antes del espacio que precede a at.
func (s *scanner) endMember(at int) {
	e := at
	for e > 0 && isSpace(s.src[e-1]) {
		e--
	}
	d := &s.dups[s.pending]
	d.Members = append(d.Members, [2]int{s.pendStart, e})
	s.suppressAt, s.pending = -1, -1
}

// finish arma las expresiones y devuelve los duplicados.
func (s *scanner) finish() []Duplicate {
	if len(s.dups) == 0 {
		return nil
	}
	root := s.rootName()
	for i := range s.dups {
		s.dups[i].Expression = s.expression(root, s.paths[i])
	}
	return s.dups
}

// rootName es el valor, desescapado, del primer resourceType de la raíz, o nil si no es un string.
func (s *scanner) rootName() []byte {
	if !s.haveRT {
		return nil
	}
	return unquoteIf(nil, s.src[s.rtA:s.rtB], s.rtEsc)
}

// expression escribe la ruta del nodo n (0 es la raíz) bajo la raíz root. De la hoja a la raíz, y se escribe hacia
// adelante en un buffer reusado: sin crecimientos de más.
func (s *scanner) expression(root []byte, n int) string {
	s.ord = s.ord[:0]
	for ; n != 0; n = s.nodes[n-1].parent {
		s.ord = append(s.ord, n-1)
	}
	e := s.sc2[:0]
	if len(root) > 0 {
		e = appendIdentifier(e, root) // la raíz también va delimitada si no es un identificador simple
	}
	for k := len(s.ord) - 1; k >= 0; k-- {
		g := &s.nodes[s.ord[k]]
		if g.kind == 2 {
			e = appendInt(append(e, '['), g.a)
			e = append(e, ']')
			continue
		}
		name := unquoteIf(s.sc1[:0], s.src[g.a:g.b], g.kind == 1)
		s.sc1 = name[:0]
		// json.html: «_x» lleva el id y las extension del primitivo «x».
		if len(name) > 1 && name[0] == '_' {
			name = name[1:]
		}
		if len(e) > 0 {
			e = append(e, '.')
		}
		e = appendIdentifier(e, name)
	}
	s.sc2 = e[:0]
	return string(e)
}

func unquoteIf(dst, raw []byte, esc bool) []byte {
	if !esc {
		return append(dst, raw...)
	}
	return unquote(dst, raw)
}

func appendInt(b []byte, n int) []byte {
	if n >= 10 {
		b = appendInt(b, n/10)
	}
	return append(b, byte('0'+n%10))
}

// appendIdentifier escribe name como identificador de FHIRPath: tal cual si es simple ([A-Za-z_][A-Za-z0-9_]*),
// y si no, delimitado con comillas invertidas (FHIRPath, «Identifiers»).
func appendIdentifier(b, name []byte) []byte {
	simple := len(name) > 0
	for i, c := range name {
		if c != '_' && (c < 'a' || c > 'z') && (c < 'A' || c > 'Z') && (i == 0 || c < '0' || c > '9') {
			simple = false
			break
		}
	}
	if simple {
		return append(b, name...)
	}
	const hex = "0123456789abcdef"
	b = append(b, '`')
	for _, c := range name {
		switch {
		case c == '`' || c == '\\':
			b = append(b, '\\', c)
		case c < 0x20:
			b = append(b, '\\', 'u', '0', '0', hex[c>>4], hex[c&15])
		default:
			b = append(b, c)
		}
	}
	return append(b, '`')
}

// unquote desescapa el contenido de un string JSON como encoding/json: un sustituto suelto o un byte que no
// es UTF-8 válido se lee como U+FFFD.
func unquote(dst, s []byte) []byte {
	for r := 0; r < len(s); {
		c := s[r]
		switch {
		case c == '\\' && r+1 < len(s):
			r++
			switch s[r] {
			case 'b':
				dst, r = append(dst, '\b'), r+1
			case 'f':
				dst, r = append(dst, '\f'), r+1
			case 'n':
				dst, r = append(dst, '\n'), r+1
			case 'r':
				dst, r = append(dst, '\r'), r+1
			case 't':
				dst, r = append(dst, '\t'), r+1
			case 'u':
				rr := hex4(s[r+1:])
				r += 5
				if utf16.IsSurrogate(rr) {
					if len(s)-r >= 6 && s[r] == '\\' && s[r+1] == 'u' {
						if dec := utf16.DecodeRune(rr, hex4(s[r+2:])); dec != unicode.ReplacementChar {
							r += 6
							dst = utf8.AppendRune(dst, dec)
							continue
						}
					}
					rr = unicode.ReplacementChar
				}
				dst = utf8.AppendRune(dst, rr)
			default: // '"', '\\' y '/'
				dst, r = append(dst, s[r]), r+1
			}
		case c < utf8.RuneSelf:
			dst, r = append(dst, c), r+1
		default:
			rr, size := utf8.DecodeRune(s[r:])
			r += size
			dst = utf8.AppendRune(dst, rr)
		}
	}
	return dst
}

// hex4 lee 4 dígitos hexadecimales; la entrada es JSON válido, así que están.
func hex4(s []byte) rune {
	var r rune
	for i := 0; i < 4 && i < len(s); i++ {
		c := s[i]
		switch {
		case c >= '0' && c <= '9':
			c -= '0'
		case c >= 'a' && c <= 'f':
			c = c - 'a' + 10
		case c >= 'A' && c <= 'F':
			c = c - 'A' + 10
		}
		r = r<<4 | rune(c)
	}
	return r
}

// Blank devuelve una copia de src, del mismo largo, con los rangos de dups reemplazados por espacios, salvo
// los saltos de línea.
func Blank(src []byte, dups []Duplicate) []byte {
	out := append([]byte(nil), src...)
	for _, d := range dups {
		for _, m := range d.Members {
			for i := m[0]; i < m[1] && i < len(out); i++ {
				if out[i] != '\n' {
					out[i] = ' '
				}
			}
		}
	}
	return out
}

// strStrings lee el string [i, j] de la pasada de Strings: mantiene el nombre y el índice vigentes de cada frame,
// también dentro de un miembro repetido (los duplicados no se buscan aquí), y registra sus fallas.
func (s *scanner) strStrings(i, j int, escaped, high bool) {
	src := s.src
	raw := src[i+1 : j]
	badBytes := high && !utf8.Valid(raw)
	top := len(s.stack) - 1
	if top < 0 {
		return // un string suelto no es un recurso
	}
	f := &s.stack[top]
	isName := f.isObj && f.expectKey
	s.trackKey(f, isName, i, j, escaped || badBytes)
	lone := escaped && loneSurrogate(raw)
	if !badBytes && !lone {
		return
	}
	// Un nombre va en la ruta del objeto que lo contiene; un valor, en la de su elemento. El valor del propio
	// resourceType de la raíz es la raíz.
	depth := top + 1
	switch {
	case isName:
		depth = top
	case top == 0 && f.isObj && s.haveRT && s.rtA == i+1:
		depth = 0
	}
	n := s.pathTo(depth)
	rec := badRecord{isName: isName, a: i + 1, b: j, node: n}
	if badBytes {
		rec.defect = InvalidUTF8
		s.bad = append(s.bad, rec)
	}
	if lone {
		rec.defect = LoneSurrogate
		s.bad = append(s.bad, rec)
	}
}

// trackKey actualiza el nombre vigente de f (si el string es un nombre) o toma el valor del primer resourceType de la
// raíz (si es un valor).
func (s *scanner) trackKey(f *frame, isName bool, i, j int, esc bool) {
	switch {
	case isName:
		f.expectKey, f.rtKey = false, false
		f.ka, f.kb, f.kesc, f.node = i+1, j, esc, 0
		if len(s.stack) == 1 && !s.rtDone && s.isResourceType(s.src[i+1:j], esc) {
			f.rtKey, s.rtDone = true, true
		}
	case f.isObj && f.rtKey:
		f.rtKey = false
		s.haveRT, s.rtA, s.rtB = true, i+1, j
		s.rtEsc = esc
	}
}

// isResourceType dice si el nombre crudo es resourceType, una vez desescapado.
func (s *scanner) isResourceType(raw []byte, esc bool) bool {
	if !esc {
		return string(raw) == resourceTypeName
	}
	name := unquote(s.sc1[:0], raw)
	s.sc1 = name[:0]
	return string(name) == resourceTypeName
}

// loneSurrogate dice si el contenido crudo de un string tiene un escape \uD800-\uDFFF que no forma un par alto+bajo.
// Las barras se cuentan de a pares: en \\ud800 la segunda barra no abre un escape.
func loneSurrogate(raw []byte) bool {
	for k := 0; k < len(raw); {
		if raw[k] != '\\' {
			k++
			continue
		}
		if k+1 >= len(raw) || raw[k+1] != 'u' {
			k += 2
			continue
		}
		r := hex4(raw[k+2:])
		k += 6
		switch {
		case r >= 0xD800 && r < 0xDC00:
			if len(raw)-k >= 6 && raw[k] == '\\' && raw[k+1] == 'u' {
				if lo := hex4(raw[k+2:]); lo >= 0xDC00 && lo < 0xE000 {
					k += 6
					continue
				}
			}
			return true
		case r >= 0xDC00 && r < 0xE000:
			return true
		}
	}
	return false
}

// finishStrings arma los resultados de la pasada de Strings. Sin resourceType de la raíz (o vacío) no hay nada.
func (s *scanner) finishStrings() []BadString {
	if len(s.bad) == 0 || !s.haveRT {
		return nil
	}
	root := s.rootName()
	if len(root) == 0 {
		return nil
	}
	out := make([]BadString, 0, len(s.bad))
	for _, b := range s.bad {
		out = append(out, BadString{
			Defect:     b.defect,
			IsName:     b.isName,
			Value:      string(unquote(nil, s.src[b.a:b.b])),
			Expression: s.expression(root, b.node),
			Offset:     b.a - 1,
		})
	}
	return out
}
