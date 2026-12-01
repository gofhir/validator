package dupbench

// dupKeys2: un solo buffer de claves (rangos sobre src) y una pila de inicios; los objetos se apilan como el índice
// donde empiezan sus claves en el buffer, y un arreglo como -1.
type span struct{ a, b int32 }

type scanner2 struct {
	keys  []span
	stack []int32
}

func (s *scanner2) dupKeys(src []byte) bool {
	s.keys, s.stack = s.keys[:0], s.stack[:0]
	n := len(src)
	expectKey := false
	for i := 0; i < n; {
		switch src[i] {
		case '{':
			s.stack = append(s.stack, int32(len(s.keys)))
			expectKey = true
			i++
		case '[':
			s.stack = append(s.stack, -1)
			expectKey = false
			i++
		case '}':
			start := s.stack[len(s.stack)-1]
			s.keys = s.keys[:start]
			s.stack = s.stack[:len(s.stack)-1]
			expectKey = false
			i++
		case ']':
			s.stack = s.stack[:len(s.stack)-1]
			expectKey = false
			i++
		case ',':
			expectKey = len(s.stack) > 0 && s.stack[len(s.stack)-1] >= 0
			i++
		case '"':
			j := i + 1
			for src[j] != '"' {
				if src[j] == '\\' {
					j++
				}
				j++
			}
			if expectKey {
				k := src[i+1 : j]
				start := s.stack[len(s.stack)-1]
				for _, p := range s.keys[start:] {
					if int(p.b-p.a) == len(k) && string(src[p.a:p.b]) == string(k) {
						return true
					}
				}
				s.keys = append(s.keys, span{int32(i + 1), int32(j)})
				expectKey = false
			}
			i = j + 1
		default:
			i++
		}
	}
	return false
}
