"""Prints the errors of an HL7 validator output, by instance. usage: show.py <out.json>"""
import json, sys
d = json.load(open(sys.argv[1]))
for e in ([x["resource"] for x in d["entry"]] if d["resourceType"] == "Bundle" else [d]):
    name = next((x["valueString"].split("/")[-1] for x in e.get("extension", []) if x["url"].endswith("operationoutcome-file")), "?")
    print("--", name.removesuffix(".json"))
    for i in e["issue"]:
        if i["severity"] in ("error", "fatal"):
            print("   ", i.get("expression"), i["details"]["text"][:260])
