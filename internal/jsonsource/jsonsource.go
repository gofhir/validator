// Package jsonsource encuentra los nombres repetidos de un objeto JSON (json.html: «Property names SHALL be
// unique») y deja la entrada sin ellos, quedándose con el primer valor. Plan: docs/plans/2026-11-30-duplicate-json-keys.md.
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

	rtDone   bool // ya se vio el primer resourceType de la raíz
	haveRT   bool // y su valor es un string
	rtA, rtB int
	rtEsc    bool
}

var pool = sync.Pool{New: func() any { return new(scanner) }}

// Duplicates devuelve los nombres repetidos de src, que es JSON válido, en el orden de la fuente. Sin duplicados
// devuelve nil y no asigna memoria (con el pool caliente).
func Duplicates(src []byte) []Duplicate {
	s, ok := pool.Get().(*scanner)
	if !ok {
		s = new(scanner)
	}
	s.scan(src)
	dups := s.finish()
	s.release()
	pool.Put(s)
	return dups
}

func (s *scanner) release() {
	s.src, s.dups = nil, nil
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

func (s *scanner) scan(src []byte) {
	s.src = src
	s.suppressAt, s.pending = -1, -1
	s.haveRT, s.rtDone = false, false
	for i := 0; i < len(src); {
		switch c := src[i]; c {
		case '{':
			s.stack = append(s.stack, frame{isObj: true, expectKey: true, keysStart: (len(s.keys)), open: (i), tabBase: -1})
			i++
		case '[':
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
	top := len(s.stack) - 1
	if top < 0 || !s.stack[top].isObj {
		return j + 1
	}
	f := &s.stack[top]
	if !f.expectKey {
		// Valor: solo importa el del primer resourceType de la raíz.
		if f.rtKey {
			f.rtKey = false
			s.haveRT, s.rtA, s.rtB = true, (i + 1), (j)
			s.rtEsc = escaped || (high && !utf8.Valid(src[i+1:j]))
		}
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
	if len(s.stack) == 1 && !s.rtDone && string(nk) == "resourceType" {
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
	if o.dup < 0 {
		o.dup = (len(s.dups))
		s.dups = append(s.dups, Duplicate{Name: string(s.canon(o)), Object: f.open})
		// Los ancestros son stack[0:len-1]. Los frames con nodo vigente son un prefijo de la pila (el miembro de
		// un frame solo cambia cuando los más hondos ya se cerraron): se sube hasta el más hondo con nodo y se
		// crean los que faltan hacia arriba, cada uno con el de abajo como parent (code review, ronda 3).
		x := len(s.stack) - 2
		for x >= 0 && s.stack[x].node == 0 {
			x--
		}
		parent := 0
		if x >= 0 {
			parent = s.stack[x].node
		}
		for x++; x < len(s.stack)-1; x++ {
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
		s.paths = append(s.paths, parent)
	}
	s.suppressAt, s.pending, s.pendStart = len(s.stack), o.dup, f.comma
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
	var root []byte
	if s.haveRT {
		root = unquoteIf(nil, s.src[s.rtA:s.rtB], s.rtEsc)
	}
	for i := range s.dups {
		// De la hoja a la raíz, y se escribe hacia adelante en un buffer reusado: sin crecimientos de más.
		s.ord = s.ord[:0]
		for n := s.paths[i]; n != 0; n = s.nodes[n-1].parent {
			s.ord = append(s.ord, n-1)
		}
		e := s.sc2[:0]
		e = append(e, root...)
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
		s.dups[i].Expression = string(e)
	}
	return s.dups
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
