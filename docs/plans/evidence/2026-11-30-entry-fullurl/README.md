# La entry sin `fullUrl` de la puerta de mhd (30-11-2026)

La nota del punto de reanudación del 24-11 decía «una entrada sin `fullUrl` que gofhir acepta» (mhd, grupos 03 y 08).
El triage muestra que es la diferencia deliberada de la #163 (`docs/plans/2026-10-14-reference-walk.md`, «Entries
without fullUrl»: «HL7 reports transaction and batch entries»), y no un defecto de gofhir.

## Lo que dice la especificación (R4 y R5)

- **Sin `fullUrl` en un `POST`.** bundle.html#bundle-unique: «Except for transactions and batches, each entry in a
  Bundle must have a fullUrl», y «For transactions and batches, entries MAY not have fullURLs when the
  entry.request.method = POST». R5 lo formaliza como `bdl-15`, que gofhir aplica también en R4 y R4B por errata.
- **Referencia absoluta.** bundle.html#references: se resuelve buscando la entry cuyo `fullUrl` coincide. No depende
  del `fullUrl` de la entry que contiene la referencia.

## Lo que hace HL7 7.0.4

`InstanceValidator.java:6175-6179`, al resolver cualquier referencia que no empieza con `#` desde una entry sin
`fullUrl`, da `Bundle_BUNDLE_Entry_NoFullUrl`. Solo exime a `batch-response` y `transaction-response`, no a una
`transaction` ni a un `POST`. En mhd, el error cae dentro de la comprobación del perfil del slice (`conformsTo`), así
que la entry además no calza: `Validation_VAL_Profile_NotSlice`.

## Medición (`cases/`, `hl7-4.0.1.json`; `-ig ihe.iti.mhd#4.2.5 -tx n/a -no-http-access`)

| Caso | Errores de HL7 |
|---|---|
| `a-as-is` (mhd 03: `transaction`, `POST` sin `fullUrl`, `subject` absoluto) | `Bundle_BUNDLE_Entry_NoFullUrl` y `NotSlice` en `Bundle.entry[1]` |
| `b-subject-identifier` (el mismo, con el `subject` solo por `identifier`) | ninguno |

Sin la referencia absoluta desaparecen los dos: el `fullUrl` ausente no es lo que HL7 objeta, sino resolver una
referencia desde esa entry.

## En gofhir

- `TestBundleFullURL` suma `b_transaction_abs` y `b_batch_abs`: un `POST` sin `fullUrl` con una referencia absoluta,
  sin issues.
- Mutación en una copia: con la regla de HL7 (toda referencia no local desde una entry sin `fullUrl`, en cualquier
  tipo de Bundle) fallan los dos casos nuevos, y también los de `transaction`, `batch` y `transaction-response` que
  ya existían.

## Borrador D, validador de HL7 (`hapifhir/org.hl7.fhir.core`)

Lo publica el usuario, después de buscar duplicados.

**Título:** `Bundle_BUNDLE_Entry_NoFullUrl` on a transaction POST entry that resolves an absolute reference

**Problema:** `InstanceValidator` (7.0.4, around line 6175) reports `Bundle_BUNDLE_Entry_NoFullUrl` while it resolves
any non-local reference from a Bundle entry that has no `fullUrl`. Only `batch-response` and `transaction-response`
are exempt.

**Por qué es un error:**
- The specification allows a transaction or batch POST entry to omit `fullUrl` (bundle.html#bundle-unique; R5 `bdl-15`).
- An absolute reference resolves by matching another entry's `fullUrl`, so it does not depend on the referring
  entry's own `fullUrl` (bundle.html#references).

**Consecuencia:** inside a profile-based slice check (`conformsTo`), the error makes the entry match no slice, so the
validator also reports `Validation_VAL_Profile_NotSlice`. This happens in IHE MHD ProvideBundle.

**Reproducción:** `cases/a-as-is.json` gives both errors. `cases/b-subject-identifier.json` gives neither; it is the
same Bundle with the absolute reference replaced by an identifier.

**Propuesta:** apply the same exemption as `BUNDLE_BUNDLE_ENTRY_FULLURL_REQUIRED` (`transaction`, `batch` and their
responses), and do not require the referring entry's `fullUrl` for an absolute reference.
