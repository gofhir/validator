# Mutations

One at a time, with `go test -overlay`, running only the tests of `pkg/extension`, `pkg/validator` or `pkg/registry`
that should kill each one.

## Increment A

| Mutation | Killed by |
|---|---|
| `Element` names every resource | `TestElementContextOnResources` (on `Resource` only) |
| no check of the definition's kind | `TestElementNamesResourcesOnly` |
| `Element` for elements only, not a resource's root | `TestElementContextOnResources` |
| `GetByType` at the resource's root | `TestElementContextWithRivalDefinitions` |
| `GetByType` for a held resource | `TestElementContextsWithWhateverLoadsFirst` |
| `GetByType` for the interfaces at a root | `TestElementContextsWithWhateverLoadsFirst` |
| `GetByType` for the ancestors at a root | `TestElementContextWithTheDefinitionSelected` |
| the definition is the first profile | `TestElementContextWithRivalDefinitions` |
| the definition is the first profile's base | `TestElementContextOnResources` (a Bundle entry) |
| `Data.Definition` ignored | `TestElementContextWithTheDefinitionGiven` |
| the validator gives no definition | `TestElementContextWithTheDefinitionSelected` |
| `baseDefinition` compared as text | `TestElementContextOnResources` (a pinned base) |
| no cycle guard | `TestAncestorsOfABaseCycle` |
| context invariants skipped at a root | `TestElementContextOnResources` (invariant that does not hold) |
| the snapshot read without its lock, at a root and for a datatype value | `TestElementContextWhileTheSnapshotIsGenerated` with `-race` |

## Increment B

Run with `-run 'ContextErrata|ErrataCrossVersionAgainstSource|EveryErratum'` on `pkg/registry` and `pkg/validator`.

| Mutation | Killed by |
|---|---|
| each of the seven added entries removed, one at a time | `TestContextErrataOfTheReleaseUse` or `TestContextErrataOnlyOnThePublishedDefinition` |
| the contexts compared with the extended list | `TestContextErrataOfTheReleaseUse` (normative-version on an element) |
| no check of qualified contexts | `TestContextErrataOnlyOnThePublishedDefinition` |
| the release ignored | `TestContextErrataOfTheReleaseUse` (bindingName, R4) |
| only the number of contexts compared | `TestContextErrataOnlyOnThePublishedDefinition` |
| the context's type not compared | `TestContextErrataOnlyOnThePublishedDefinition` |
| the url not compared | `TestContextErrataOnlyOnThePublishedDefinition` |
