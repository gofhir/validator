# Sondas del incremento 2c (contenidos válidos y rotos): mismas instancias en R4, R4B y R5.
import json, os, sys
out = sys.argv[1]; U = "urn:uuid:11111111-1111-4111-8111-11111111111"
ORG = lambda **k: dict({"resourceType": "Organization", "name": "O"}, **k)
OBS = lambda **k: dict({"resourceType": "Observation", "status": "final", "code": {"text": "x"}}, **k)
pat = lambda **k: dict({"resourceType": "Patient", "id": "p1", "name": [{"family": "X"}]}, **k)
bun = lambda e: {"resourceType": "Bundle", "id": "b1", "type": "collection", "entry": e}
div = lambda s: {"status": "generated", "div": '<div xmlns="http://www.w3.org/1999/xhtml">' + s + "</div>"}
REF = {"reference": "#c1"}
C = {
 # válidos: cómo se refiere un contenido (references.html#contained)
 "v-ref": pat(contained=[ORG(id="c1")], managingOrganization=REF),
 "v-orphan": pat(contained=[ORG(id="c1")]),
 "v-orphan-second": pat(contained=[ORG(id="c1"), ORG(id="c2")], managingOrganization=REF),
 "v-noid": pat(contained=[ORG()]),
 "v-noid-to-container": pat(contained=[OBS(subject={"reference": "#"})]),
 "v-id-to-container": pat(contained=[OBS(id="c1", subject={"reference": "#"})]),
 "v-narrative-a": pat(text=div('<a href="#c1">O</a>'), contained=[ORG(id="c1")]),
 "v-narrative-img": pat(text=div('<img src="#c1"/>'), contained=[ORG(id="c1")]),
 "v-uri": pat(implicitRules="#c1", contained=[ORG(id="c1")]),
 "v-canonical": {"resourceType": "Questionnaire", "id": "q1", "status": "draft",
   "contained": [{"resourceType": "ValueSet", "id": "c1", "status": "draft", "compose": {"include": [{"system": "http://example.org/cs", "concept": [{"code": "a"}]}]}}],
   "item": [{"linkId": "1", "type": "choice", "answerValueSet": "#c1"}]},
 "v-sibling": pat(contained=[ORG(id="c1"), ORG(id="c2", partOf=REF)], managingOrganization={"reference": "#c2"}),
 "v-sibling-chain-orphan": pat(contained=[ORG(id="c1"), ORG(id="c2", partOf=REF)]),
 "v-dup-id": pat(contained=[ORG(id="c1"), ORG(id="c1")], managingOrganization=REF),
 "v-in-entry-orphan": bun([{"fullUrl": U + "0", "resource": pat(contained=[ORG(id="c1")])}]),
 "v-in-entry-noid": bun([{"fullUrl": U + "0", "resource": pat(contained=[ORG()], managingOrganization={"reference": "#"})}]),
 # rotos (json.html#resources; incremento 2a): huérfanos, referidos y junto a uno válido
 "x-missing": pat(contained=[{"id": "c1", "name": "O"}]),
 "x-num": pat(contained=[{"resourceType": 5, "id": "c1"}]),
 "x-empty": pat(contained=[{"resourceType": "", "id": "c1"}]),
 "x-unknown": pat(contained=[{"resourceType": "Foo", "id": "c1"}]),
 "x-emptyobj": pat(contained=[{}]),
 "x-ref-missing": pat(contained=[{"id": "c1", "name": "O"}], managingOrganization=REF),
 "x-ref-num": pat(contained=[{"resourceType": 5, "id": "c1"}], managingOrganization=REF),
 "x-second": pat(contained=[ORG(id="c2"), {"resourceType": 5, "id": "c1"}], managingOrganization={"reference": "#c2"}),
 "x-narrative": pat(text=div('<a href="#c1">O</a>'), contained=[{"resourceType": 5, "id": "c1"}]),
 "x-in-entry": bun([{"fullUrl": U + "0", "resource": pat(contained=[{"resourceType": 5, "id": "c1"}])}]),
 "x-object": pat(contained={"resourceType": 5, "id": "c1"}),
}
for v in ("4.0.1", "4.3.0", "5.0.0"):
    d = os.path.join(out, v, "cases"); os.makedirs(d, exist_ok=True)
    for n, c in C.items(): json.dump(c, open(os.path.join(d, n + ".json"), "w"), indent=1)
print(len(C))
