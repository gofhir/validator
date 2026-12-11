Run python3 probes-proposed-v4/replay.py from the repository root.
The overlay injects only a minimal Identifier rule and the literal v4 guard.
It isolates conformance decisions, not diagnostic paths or the proposed complete traversal.
baseline: no slicing failure for profile-discriminator-local.
v4: SLICING_NO_MATCH and SLICING_CARDINALITY_MIN for that fixture.
fixed: neither slicing failure, using definition kind to distinguish conformance subjects.
reference-layers still has PROFILE_MULTIPLE_MATCHES and one rule issue after addition.
Other existing diagnostics are outside this comparison.

The three copied r2 input files use profiles in the existing probes-r2/ig-<version>.
New extension-discriminator-{local,absolute}.json and ig-4.0.1/ are proposed
HL7 probes, not measured. Adapt fhirVersion for R4B/R5. Compare slice decisions
between the two inputs to test a non-Identifier datatype discriminator containing
an Identifier. No HL7 run was performed.
