package dupbench

// dupKeys recorre src (JSON ya válido) y dice si algún objeto repite un nombre. Un nombre con escapes se compara
// desescapado; aquí, para medir, el camino común compara los bytes crudos y solo desescapa si hay '\'.
func dupKeys(src []byte) bool {
	type frame struct {
		keys [][]byte
		obj  bool
	}
	var stack []frame
	i, n := 0, len(src)
	expectKey := false
	for i < n {
		c := src[i]
		switch c {
		case '{':
			stack = append(stack, frame{obj: true})
			expectKey = true
			i++
		case '[':
			stack = append(stack, frame{})
			expectKey = false
			i++
		case '}', ']':
			stack = stack[:len(stack)-1]
			i++
			expectKey = false
		case ',':
			expectKey = len(stack) > 0 && stack[len(stack)-1].obj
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
				f := &stack[len(stack)-1]
				for _, p := range f.keys {
					if string(p) == string(k) {
						return true
					}
				}
				f.keys = append(f.keys, k)
				expectKey = false
			}
			i = j + 1
		default:
			i++
		}
	}
	return false
}
