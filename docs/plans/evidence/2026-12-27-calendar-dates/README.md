# Fechas: gofhir 2.4.0 contra HL7 7.0.10

- `gen.py` y `gen_offset.py` escriben `p.json`, un `Parameters` con los valores.
- Cada `p.json` se valida en 4.0, 4.3 y 5.0 con `validator_cli-7.0.10.jar -tx n/a -output hl7-<r4|r4b|r5>.json`, y con
  `gofhir-validator -version <versión> -output json -tx n/a > go-<versión>.json`.
- `cmp.py` cruza los resultados: `e` error, `w` aviso, `-` nada, en el orden R4, R4B, R5; `<<` marca una diferencia.
- `result.txt` es la salida con `gen.py`, y `result_offset.txt`, con `gen_offset.py`.
