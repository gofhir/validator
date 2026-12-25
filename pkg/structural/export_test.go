package structural

// SetEncodeTwinForTest cambia la codificación del gemelo exacto de edits.apply (encodeTwin) para los tests de paquetes que usan
// Normalize a través del validador (validator_rollback_test.go, paquete structural_test). Devuelve la función que la restaura.
func SetEncodeTwinForTest(f func(map[string]any) ([]byte, error)) (restore func()) {
	old := encodeTwin
	encodeTwin = f
	return func() { encodeTwin = old }
}
