"""Prints the errors of each instance, by file, from the output of the HL7 validator: show.py <output.json>."""
import json, os, sys

rows = []
for e in json.load(open(sys.argv[1]))["entry"]:
    r = e["resource"]
    name = next(os.path.basename(x["valueString"]) for x in r["extension"] if "file" in x["url"])[:-5]
    errors = [(i.get("expression") or ["?"])[0] + ": " + i["details"]["text"] for i in r["issue"] if i["severity"] in ("error", "fatal")]
    rows.append(name + " => " + (" | ".join(x for x in errors if "Example URLs" not in x) or "none"))
print("\n".join(sorted(rows)))
