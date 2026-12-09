# RSS de la puerta de mhd: ¿retención por Bundle? (04-12-2026)

La puerta dio 269 MiB tras cargar y 402 MiB al terminar (tope 300), con una curva creciente. Sonda propia (`main.go`,
`heap.go`; `validator.New(WithVersion("4.0.1"), WithPackage("ihe.iti.mhd", "4.2.5"))`, como el harness), sobre el mismo
corpus de 1366 Bundles, `main` `1494228`, macOS. Cada medición hace `runtime.GC()` y `debug.FreeOSMemory()`.

## Resultado

- **Sin retención por Bundle.** El heap vivo (`HeapInuse`) sube de 170 a 174–177 MiB con los primeros Bundles (cachés
  que se llenan una vez) y queda fijo durante tres pasadas por el corpus: +~500 objetos en 4 000 validaciones
  (`three-passes.txt`).
- **El salto del RSS es margen del GC, no datos vivos.** Con `GOGC=100` el heap llega a ~2× lo vivo antes de cada
  recolección; macOS no descuenta enseguida del RSS las páginas devueltas. El RSS medido depende de cuándo se mida: en
  la misma corrida baja solo de 350 a 275 MiB sin que cambie lo vivo.

| Corrida (1 pasada) | tras cargar | n=100 | n=500 | final |
|---|---|---|---|---|
| por defecto | 251 | 350 | 352 | 277 |
| `GODEBUG=madvdontneed=1` | 251 | 333 | 336 | 273 |
| `GOGC=50` | 252 | 276 | 256 | 258 |
| por defecto, guardando los issues como el harness | 252 | 343 | 339 | 285 |

- **La pendiente de la curva de la puerta es del harness:** guarda los issues y las duraciones de cada Bundle
  (`res.Issues`, `res.Durs` en `tests/validatorgate/main.go`). Reproducido aquí: el heap vivo pasa de 177 a 186 MiB al
  final.

## Lo que sí es de gofhir

Lo vivo tras cargar R4 core + ihe.iti.mhd 4.2.5: ~170 MiB. Con `GOGC=100` eso da un techo de RSS de ~2×. Para bajar del
tope: limitar el heap en el servicio (`GOMEMLIMIT`/`GOGC`, configuración de quien lo embebe) o reducir lo que la carga
deja vivo (incremento aparte, a medir con un perfil de heap).
