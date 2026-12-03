package jsonsource

// Identity es lo que un paquete necesita saber de un recurso para guardarlo: su identidad y si es legible.
type Identity struct {
	// ResourceType, ID y URL son los valores, desescapados, de los miembros resourceType, id y url de la raíz
	// (nombres comparados exactos, desescapados: json.html, «Property names are case-sensitive»). Con un miembro
	// repetido, el primero que es un string.
	ResourceType, ID, URL string
	// HasDuplicate dice si algún objeto repite un nombre (json.html: «Property names SHALL be unique») y
	// Duplicate es el primero, en el orden de la fuente (puede ser "").
	HasDuplicate bool
	Duplicate    string
	// BadMember es el primer miembro de identidad de la raíz, en el orden de la fuente, cuyo valor no es un string
	// (json.html: «properties never have null values»), o "".
	BadMember string
}

// Los miembros de identidad de la raíz.
const (
	idRT = iota + 1
	idID
	idURL
)

const urlName = "url"

var identNames = [...]string{idRT: resourceTypeName, idID: "id", idURL: urlName}

// identState es lo que la pasada de Identify va reuniendo; scan lo reinicia entero.
type identState struct {
	hasDup           bool
	dup              string
	bad              string
	seen             [4]bool
	rt, id, urlValue string
}

// identCode dice qué miembro de identidad es el nombre name, o 0.
func identCode(name []byte) int {
	switch string(name) {
	case resourceTypeName:
		return idRT
	case "id":
		return idID
	case urlName:
		return idURL
	}
	return 0
}

// identString guarda el valor string [a, b) del miembro de identidad key de la raíz, si es el primero.
func (s *scanner) identString(key, a, b int, esc bool) {
	if s.id.seen[key] {
		return
	}
	s.id.seen[key] = true
	v := string(unquoteIf(nil, s.src[a:b], esc))
	switch key {
	case idRT:
		s.id.rt = v
	case idID:
		s.id.id = v
	default:
		s.id.urlValue = v
	}
}

// identNonString anota que el valor que empieza en la posición actual no es un string; solo cuenta si es el de un
// miembro de identidad de la raíz.
func (s *scanner) identNonString() {
	if !s.ident || len(s.stack) != 1 {
		return
	}
	f := &s.stack[0]
	if f.isObj && !f.expectKey && f.idKey != 0 && s.id.bad == "" {
		s.id.bad = identNames[f.idKey]
	}
}

// identByte es identNonString para un byte que no abre ni cierra nada ni es un string: espacio y ':' no son valor;
// un número, true, false o null sí.
func (s *scanner) identByte(c byte) {
	if s.ident && c != ':' && !isSpace(c) {
		s.identNonString()
	}
}

// Identify lee src, que es JSON válido cuyo primer valor es un objeto, en una sola pasada del mismo escáner de
// Duplicates, sin armar rutas: el primer nombre repetido a cualquier profundidad y la identidad de la raíz.
func Identify(src []byte) Identity {
	s := getScanner()
	s.run(src, false, true)
	id := Identity{
		ResourceType: s.id.rt, ID: s.id.id, URL: s.id.urlValue,
		HasDuplicate: s.id.hasDup, Duplicate: s.id.dup, BadMember: s.id.bad,
	}
	s.release()
	pool.Put(s)
	return id
}
