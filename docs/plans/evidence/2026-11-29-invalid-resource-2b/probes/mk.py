import json, os, sys
out = sys.argv[1]; U = "urn:uuid:11111111-1111-4111-8111-11111111111"
ORG = lambda **k: dict({"resourceType": "Organization", "name": "O"}, **k)
pat = lambda **k: dict({"resourceType": "Patient", "id": "p1", "name": [{"family": "X"}]}, **k)
bun = lambda e: {"resourceType": "Bundle", "id": "b1", "type": "collection", "entry": e}
C = {
 # contenidos válidos: la línea base de dom-3 y del id
 "v-orphan": pat(contained=[ORG(id="c1")]),
 "v-noid": pat(contained=[ORG()]),
 "v-noid-ref": pat(contained=[ORG()], managingOrganization={"reference": "#"}),
 "v-ref": pat(contained=[ORG(id="c1")], managingOrganization={"reference": "#c1"}),
 "v-two-one-orphan": pat(contained=[ORG(id="c1"), ORG(id="c2")], managingOrganization={"reference": "#c1"}),
 # contenido roto huérfano y referido (dom-3 y RES_ID de HL7)
 "x-orphan-num": pat(contained=[{"resourceType": 5, "id": "c1"}]),
 "x-ref-num": pat(contained=[{"resourceType": 5, "id": "c1"}], managingOrganization={"reference": "#c1"}),
 "x-and-valid": pat(contained=[{"resourceType": 5, "id": "c1"}, ORG(id="c2")], managingOrganization={"reference": "#c2"}),
 # destinos rotos en un Bundle
 "t-org-num": bun([{"fullUrl": U+"0", "resource": {"resourceType": 5, "id": "c1"}}, {"fullUrl": U+"1", "resource": pat(managingOrganization={"reference": U+"0"})}]),
 "t-any-num": bun([{"fullUrl": U+"0", "resource": {"resourceType": 5, "id": "c1"}}, {"fullUrl": U+"1", "resource": {"resourceType": "List", "id": "l1", "status": "current", "mode": "working", "entry": [{"item": {"reference": U+"0"}}]}}]),
 "t-rel-num": bun([{"fullUrl": "http://example.org/fhir/Organization/c1", "resource": {"resourceType": 5, "id": "c1"}}, {"fullUrl": "http://example.org/fhir/Patient/p1", "resource": pat(managingOrganization={"reference": "Organization/c1"})}]),
 "t-noresource": bun([{"fullUrl": U+"0"}, {"fullUrl": U+"1", "resource": pat(managingOrganization={"reference": U+"0"})}]),
 "t-org-missing": bun([{"fullUrl": U+"0", "resource": {"id": "c1"}}, {"fullUrl": U+"1", "resource": pat(managingOrganization={"reference": U+"0"})}]),
 "t-org-unknown": bun([{"fullUrl": U+"0", "resource": {"resourceType": "Foo", "id": "c1"}}, {"fullUrl": U+"1", "resource": pat(managingOrganization={"reference": U+"0"})}]),
}
for v in ("4.0.1", "4.3.0", "5.0.0"):
    d = os.path.join(out, v, "cases"); os.makedirs(d, exist_ok=True)
    for n, c in C.items(): json.dump(c, open(os.path.join(d, n + ".json"), "w"), indent=1)
print(len(C))
