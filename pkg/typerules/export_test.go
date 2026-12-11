package typerules

// SetObserve es la costura que usan los tests para contar las aplicaciones de una regla por valor: f se llama
// por cada una, con el tipo y el valor. Un f nil la limpia.
func (v *Validator) SetObserve(f func(typeCode string, value map[string]any)) {
	v.observe = f
}
