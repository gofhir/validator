package validator

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/gofhir/validator/v2/pkg/issue"
)

// An entry must have a fullUrl but in a transaction, a batch, their responses, and where its request
// is a POST (bundle.html#bundle-unique; R5's bdl-15, which R4 carries as an erratum), whichever
// Bundle it is in: the innermost Bundle's type decides. A relative reference made in an entry that
// must have one and has none, in its resource, its contained resources or an extension, has no
// base. The verdicts are the HL7 validator's, but for B-D35 (bdl-15 on the Bundle, HL7 on each
// entry) and B-D36, and where HL7 reports what the specification allows (transaction and batch
// entries, history POST entries).
func TestBundleFullURL(t *testing.T) {
	v, err := New(WithVersion("4.0.1"), WithConformanceResources(definitions(t, "acme.refwalk")))
	if err != nil {
		t.Fatal(err)
	}
	for _, tt := range []struct {
		probe string
		want  []string // "<diagnostic> @ <location>", for bdl-15 and references without a base
	}{
		// Entries that must have a fullUrl.
		{"b_collection_none", []string{"bdl-15 @ Bundle"}},
		{"b_collection_rel", []string{
			"REFERENCE_RELATIVE_NO_FULLURL @ Bundle.entry[0].resource.subject",
			"bdl-15 @ Bundle",
		}},
		{"b_collection_abs", []string{"bdl-15 @ Bundle"}},
		{"b_document_rel", []string{
			"REFERENCE_RELATIVE_NO_FULLURL @ Bundle.entry[1].resource.subject",
			"bdl-15 @ Bundle",
		}},
		{"b_searchset_rel", []string{
			"REFERENCE_RELATIVE_NO_FULLURL @ Bundle.entry[0].resource.subject",
			"bdl-15 @ Bundle",
		}},
		{"b1_searchset_outcome_nofullurl", []string{"bdl-15 @ Bundle"}},
		// Transactions, batches, their responses, POST entries: none required.
		{"b_transaction_rel", nil},
		{"b4_transaction_post_rel", nil},
		{"b_batch_rel", nil},
		// Una referencia absoluta desde un POST sin fullUrl: se resuelve buscando el fullUrl que nombra, no desde el de su
		// entry (bundle.html#references). HL7 7.0.4 da Bundle_BUNDLE_Entry_NoFullUrl, y en un slice por perfil también
		// NotSlice (puerta de mhd, grupos 03 y 08; docs/plans/evidence/2026-11-30-entry-fullurl/).
		{"b_transaction_abs", nil},
		{"b_batch_abs", nil},
		{"b_transaction-response_rel", nil},
		{"b_history_none", nil},
		// A history PUT entry.
		{"b9_history_put_nofullurl", []string{
			"REFERENCE_RELATIVE_NO_FULLURL @ Bundle.entry[0].resource.subject",
			"bdl-15 @ Bundle",
		}},
		// The innermost Bundle's type decides (B-D36: HL7 reports no reference in b5).
		{"b5_nested_collection_in_transaction", []string{
			"REFERENCE_RELATIVE_NO_FULLURL @ Bundle.entry[0].resource.entry[0].resource.subject",
			"bdl-15 @ Bundle.entry[0].resource",
		}},
		{"b6_nested_transaction_in_collection", nil},
		{"b7_parameters_bundle_nofullurl", []string{
			"REFERENCE_RELATIVE_NO_FULLURL @ Parameters.parameter[0].resource.entry[0].resource.subject",
			"bdl-15 @ Parameters.parameter[0].resource",
		}},
		{"b8_contained_bundle_nofullurl", []string{
			"REFERENCE_RELATIVE_NO_FULLURL @ Patient.contained[0].entry[0].resource.subject",
			"bdl-15 @ Patient.contained[0]",
		}},
		// The Bundle's own elements are in no entry; a contained resource and an extension in one are.
		{"e01_root_bundle_signature_rel", nil},
		{"e04_contained_in_entry_nofullurl_rel", []string{
			"REFERENCE_RELATIVE_NO_FULLURL @ Bundle.entry[0].resource.contained[0].performer[0]",
			"bdl-15 @ Bundle",
		}},
		{"d04_ext_rel_no_fullurl", []string{
			"REFERENCE_RELATIVE_NO_FULLURL @ Bundle.entry[0].resource.extension[0].valueReference",
			"bdl-15 @ Bundle",
		}},
	} {
		t.Run(tt.probe, func(t *testing.T) {
			data, err := os.ReadFile(filepath.Join("..", "..", "testdata", "m12-slice-scoping", "probes", "fu_"+tt.probe+".json"))
			if err != nil {
				t.Fatal(err)
			}
			res, err := v.Validate(checkedCtx(t), data)
			if err != nil {
				t.Fatal(err)
			}
			var got []string
			for _, is := range res.Issues {
				if strings.Contains(is.Diagnostics, "bdl-15") || is.MessageID == "REFERENCE_RELATIVE_NO_FULLURL" {
					id := is.MessageID
					if id == "CONSTRAINT_FAILED" {
						id = "bdl-15"
					}
					got = append(got, id+" @ "+strings.Join(is.Expression, ","))
				}
			}
			slices.Sort(got)
			if !slices.Equal(got, tt.want) {
				t.Errorf("got %q, want %q", got, tt.want)
			}
		})
	}
}

// Plan docs/plans/2026-12-31-bundle-fullurl.md (#297), ADR-010.
//
// The file testdata/bundle_fullurl/cases.jsonl holds, for each probe of the plan and each of the two files of the report, what
// the HL7 validator 7.0.11 gave for it about the fullUrl (`-tx n/a`): message ids and where. The expected values are those,
// changed only by fuDifferences, each with its reason. None comes from running this library. The probe that makes HL7 crash
// (a-ext-only) is in TestBundleFullURLOutOfHL7sReach.

const (
	fuAbsolute = "BUNDLE_FULLURL_NOT_ABSOLUTE"
	fuMismatch = "BUNDLE_FULLURL_ID_MISMATCH"
	fuNoID     = "BUNDLE_FULLURL_NO_ID"
)

var fuFromHL7 = map[string]string{
	"BUNDLE_ENTRY_URL_ABSOLUTE":         fuAbsolute,
	"BUNDLE_ENTRY_URL_MATCHES_TYPE_ID":  fuMismatch,
	"BUNDLE_ENTRY_URL_MATCHES_NO_ID":    fuNoID,
	"Bundle_BUNDLE_Entry_MismatchIdUrl": fuMismatch,
}

func fuCases(t testing.TB) []abCase {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join("testdata", "bundle_fullurl", "cases.jsonl"))
	if err != nil {
		t.Fatal(err)
	}
	lines := bytes.Split(bytes.TrimSpace(raw), []byte("\n"))
	out := make([]abCase, 0, len(lines))
	for _, line := range lines {
		var c abCase
		if err := json.Unmarshal(line, &c); err != nil {
			t.Fatal(err)
		}
		out = append(out, c)
	}
	return out
}

// fuIssues are the issues of res about a fullUrl, as "ID path", sorted; their severity and code are asserted here: HL7's
// invalid for the new ids, and the value the mismatch had.
func fuIssues(t testing.TB, res *issue.Result) []string {
	t.Helper()
	out := make([]string, 0, len(res.Issues))
	for _, is := range res.Issues {
		code := issue.CodeInvalid
		switch is.MessageID {
		case fuMismatch:
			code = issue.CodeValue
		case fuAbsolute, fuNoID:
		default:
			continue
		}
		if is.Severity != issue.SeverityError || is.Code != code {
			t.Errorf("%s has severity %q and code %q; want error, %s", is.MessageID, is.Severity, is.Code, code)
		}
		out = append(out, is.MessageID+" "+strings.Join(is.Expression, ","))
	}
	slices.Sort(out)
	return out
}

// fuDifference is a difference with HL7 that the standard decides: in each of its cases, the issue of HL7 at Bundle.entry[0]
// that is not given (drop) and the one given that HL7 does not give (add).
type fuDifference struct {
	why       string
	drop, add string
	cases     []string
}

var fuDifferences = []fuDifference{
	{why: "RFC 3986 §3.1: a scheme has letters, digits, + - . in any case", drop: fuAbsolute, cases: []string{
		"a-rel-host-port-dots", "a-scheme-hyphen", "a-scheme-plus", "a-scheme-dot", "a-windows", "a-uuid-URN", "a-uuid-URNlower",
		"a-oid-URN", "a-upper-HTTP-ok", "a-upper-HTTP-nonrest", "a-upper-FTP", "a-upper-mixed-custom",
	}},
	{why: "RFC 3986 §3.1: a scheme is case-insensitive, so the URL is RESTful", drop: fuAbsolute, add: fuMismatch, cases: []string{
		"a-upper-HTTP-otherid", "a-upper-Https-otherid",
	}},
	{why: "RFC 3986 §3.1: a scheme has no _", add: fuAbsolute, cases: []string{"a-scheme-underscore"}},
	{why: "the host is not a type", drop: fuMismatch, cases: []string{"a-rest-hosttype"}},
	{why: "the published regex is an example: any base", add: fuMismatch, cases: []string{
		"a-rest-base-tilde", "a-rest-base-ipv6", "a-rest-base-user",
	}},
	{why: "http.html: the query is ignored", add: fuMismatch, cases: []string{"a-nonrest-query"}},
	{why: "the id is the right one; bdl-8 speaks of the version", drop: fuMismatch, cases: []string{"a-hist-ok"}},
	{why: "spaces are of the format of uri", drop: fuAbsolute, cases: []string{"a-space-inside", "a-space-nonrest"}},
	{why: "http.html: a create has no id", drop: fuNoID, cases: []string{"b-noid-post-rest"}},
	{why: "the missing type is reported alone", drop: fuNoID, cases: []string{"b-notype"}},
	{why: "the resource of a PATCH is the patch", drop: fuNoID, cases: []string{
		"e-patch-transaction-parameters", "e-patch-batch-parameters", "e-patch-transaction-binary", "e-patch-batch-binary",
	}},
	{why: "the resource of a PATCH is the patch", drop: fuMismatch, cases: []string{
		"e-patch-transaction-parameters-id", "e-patch-batch-parameters-id", "e-patch-transaction-binary-sameid",
		"e-patch-batch-binary-sameid",
	}},
	{why: "http.html: a conditional update has no id", drop: fuNoID, cases: []string{
		"e-put-conditional-noid", "e-put-dot", "e-put-slash", "e-put-abs",
	}},
	{why: "RFC 3986 §2.3: an encoded unreserved character is the character", add: fuMismatch, cases: []string{"e-pct-other", "e-pct-type"}},
	{why: "no sentence asks a canonical url to differ from a fullUrl (plan §3.2)", drop: fuMismatch, cases: []string{"b-canonical-same"}},
}

// fuWant is what HL7 gave for c, changed by the differences; used records the ones applied.
func fuWant(t testing.TB, c abCase, used map[string]bool) []string {
	t.Helper()
	want := []string{}
	for _, m := range c.HL7 {
		id, path, _ := strings.Cut(m, " ")
		ours, ok := fuFromHL7[id]
		if !ok {
			t.Fatalf("message id %s has no counterpart", id)
		}
		want = append(want, ours+" "+path)
	}
	const at = " Bundle.entry[0]"
	for i, d := range fuDifferences {
		if !slices.Contains(d.cases, c.Name) {
			continue
		}
		used[fmt.Sprint(i, c.Name)] = true
		if d.drop != "" {
			i := slices.Index(want, d.drop+at)
			if i < 0 {
				t.Fatalf("%s: %q is no difference, HL7 does not give it", c.Name, d.drop)
			}
			want = slices.Delete(want, i, i+1)
		}
		if d.add != "" {
			if slices.Contains(want, d.add+at) {
				t.Fatalf("%s: %q is no difference, HL7 gives it", c.Name, d.add)
			}
			want = append(want, d.add+at)
		}
	}
	slices.Sort(want)
	return want
}

func TestBundleFullURLAgainstHL7(t *testing.T) {
	cases := fuCases(t)
	used := map[string]bool{}
	for _, version := range abVersions {
		v := crValidator(t, version)
		for _, c := range cases {
			if !slices.Contains(c.Versions, version) {
				continue
			}
			want := fuWant(t, c, used)
			t.Run(version+"/"+c.Name, func(t *testing.T) {
				res := abRun(t, v, c.Body)
				if got := fuIssues(t, res); !slices.Equal(got, want) {
					t.Errorf("\n got: %q\nwant: %q\n%s", got, want, bjDump(res))
				}
			})
		}
	}
	for i, d := range fuDifferences {
		for _, name := range d.cases {
			if !used[fmt.Sprint(i, name)] {
				t.Errorf("the difference %q names a case that does not exist: %s", d.why, name)
			}
		}
	}
}

// Metamorphic: the case of the scheme and the order of the keys do not change the result, and a Bundle wrapped in another one
// only moves its paths. The three changes at once, against the expected value of the case: one validation for each.
func TestBundleFullURLMetamorphic(t *testing.T) {
	cases := fuCases(t)
	upper := strings.NewReplacer(`"fullUrl":"http://`, `"fullUrl":"HTTP://`, `"fullUrl":"https://`, `"fullUrl":"HttpS://`)
	for _, version := range abVersions {
		v := crValidator(t, version)
		for _, c := range cases {
			if !slices.Contains(c.Versions, version) {
				continue
			}
			t.Run(version+"/"+c.Name, func(t *testing.T) {
				var tree map[string]any
				dec := json.NewDecoder(strings.NewReader(upper.Replace(string(c.Body))))
				dec.UseNumber()
				if err := dec.Decode(&tree); err != nil {
					t.Fatal(err)
				}
				body, err := json.Marshal(tree) // the keys in order
				if err != nil {
					t.Fatal(err)
				}
				want := fuWant(t, c, map[string]bool{})
				if tree["resourceType"] == "Bundle" {
					body = []byte(`{"resourceType":"Bundle","type":"collection","entry":[{"fullUrl":"urn:uuid:0c3151bd-1cbf-4d64-b04d-cd9187a4c6e0","resource":` +
						string(body) + `}]}`)
					for i := range want {
						want[i] = strings.Replace(want[i], " Bundle.", " Bundle.entry[0].resource.", 1)
					}
				}
				if got := fuIssues(t, abRun(t, v, body)); !slices.Equal(got, want) {
					t.Errorf("\n got: %q\nwant: %q", got, want)
				}
			})
		}
	}
}

func fuFile(t testing.TB, name string) []byte {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join("testdata", "bundle_fullurl", name+".json"))
	if err != nil {
		t.Fatal(err)
	}
	return raw
}

func fuProfiled(t testing.TB, version string) *Validator {
	t.Helper()
	names := []string{"sd-inner", "sd-outer"}
	defs := make([][]byte, 0, len(names))
	for _, name := range names {
		defs = append(defs, bytes.Replace(fuFile(t, name), []byte(`{`), []byte(`{"fhirVersion":"`+version+`",`), 1))
	}
	return crValidator(t, version, defs...)
}

const (
	fuInner = "http://example.org/fhir/StructureDefinition/inner"
	fuOuter = "http://example.org/fhir/StructureDefinition/outer"
	fuCore  = "http://hl7.org/fhir/StructureDefinition/Bundle"
)

// A slice decided by a profile (HL7 7.0.11, in R4): the errors of the nested Bundle make it not match, but for none.
func TestBundleFullURLInSliceByProfile(t *testing.T) {
	const at = " Bundle.entry[0].resource.entry[0]"
	for _, version := range abVersions {
		v := fuProfiled(t, version)
		for _, c := range []struct {
			name string
			want []string
		}{
			{"i-ok", []string{}},
			{"i-nonrest", []string{}},
			{"i-otherid", []string{fuMismatch + at}},
			{"i-rel", []string{fuAbsolute + at}},
		} {
			t.Run(version+"/"+c.name, func(t *testing.T) {
				res, err := v.Validate(checkedCtx(t), fuFile(t, c.name), ValidateWithProfile(fuOuter))
				if err != nil {
					t.Fatal(err)
				}
				if got := fuIssues(t, res); !slices.Equal(got, c.want) {
					t.Errorf("got %q, want %q\n%s", got, c.want, bjDump(res))
				}
				failed := len(c.want)
				if got := isaCount(res, issue.DiagSlicingNoMatch); got != failed {
					t.Errorf("%d SLICING_NO_MATCH, want %d\n%s", got, failed, bjDump(res))
				}
				if got := isaCount(res, issue.DiagSlicingCardinalityMin); got != failed {
					t.Errorf("%d SLICING_CARDINALITY_MIN, want %d\n%s", got, failed, bjDump(res))
				}
			})
		}
	}
}

// Each entry is reported once, whatever the number of profiles its Bundle is checked against, and their order.
func TestBundleFullURLReportedOnce(t *testing.T) {
	entries := `"type":"collection","entry":[{"fullUrl":"Patient/p1","resource":{"resourceType":"Patient","id":"p1"}}]`
	root := `{"resourceType":"Bundle",` + entries + `}`
	held := `{"resourceType":"Bundle","type":"collection","entry":[{"fullUrl":"http://example.org/fhir/Bundle/b2","resource":` +
		`{"resourceType":"Bundle","id":"b2","meta":{"profile":["` + fuCore + `","` + fuInner + `"]},` + entries + `}}]}`
	for _, version := range abVersions {
		v := fuProfiled(t, version)
		for name, c := range map[string]struct{ body, path string }{
			"root": {root, "Bundle.entry[0]"},
			"held": {held, "Bundle.entry[0].resource.entry[0]"},
		} {
			for i, profiles := range [][]string{nil, {fuCore, fuInner}, {fuInner, fuCore}} {
				t.Run(fmt.Sprint(version, "/", name, "/", i), func(t *testing.T) {
					var opts []ValidateOption
					for _, p := range profiles {
						opts = append(opts, ValidateWithProfile(p))
					}
					res, err := v.Validate(checkedCtx(t), []byte(c.body), opts...)
					if err != nil {
						t.Fatal(err)
					}
					if got, want := fuIssues(t, res), []string{fuAbsolute + " " + c.path}; !slices.Equal(got, want) {
						t.Errorf("got %q, want %q\n%s", got, want, bjDump(res))
					}
				})
			}
		}
	}
}

// fuEntry is an entry: its resource and request are written as given, when not "".
func fuEntry(fullURL, resource, rest string) string {
	e := `{"fullUrl":"` + fullURL + `"`
	if resource != "" {
		e += `,"resource":` + resource
	}
	if rest != "" {
		e += "," + rest
	}
	return e + "}"
}

func fuBundle(kind string, entries ...string) string {
	return `{"resourceType":"Bundle","type":"` + kind + `","entry":[` + strings.Join(entries, ",") + `]}`
}

const (
	fuBase    = "http://example.org/fhir/"
	fuPatient = `{"resourceType":"Patient","id":"p1"}`
	fuNoIDRes = `{"resourceType":"Patient","active":true}`
	// What Composition requires in the three versions.
	fuComposition = `{"resourceType":"Composition","id":"c1","status":"final","type":{"text":"t"},"date":"2026-12-31","title":"t",` +
		`"author":[{"reference":"Patient/p1"}]}`
	fuParams = `{"resourceType":"Parameters","parameter":[{"name":"x","valueString":"y"}]}`
)

func fuRequest(method, url string) string {
	return `"request":{"method":"` + method + `","url":"` + url + `"}`
}

// The roles an entry has (plan §4.5): the entries that are right have no issue about their fullUrl.
func TestBundleFullURLRoles(t *testing.T) {
	ok := fuBundle
	p := fuBase + "Patient/p1"
	const urn = "urn:uuid:9f1c6a52-2f0e-4d8a-9a57-0a2a1f0e7c11" // what is sent to an operation or a search is no resource of a URL
	const status = `"response":{"status":"200"}`
	bundles := map[string]string{}
	bundles["document"] = ok("document", fuEntry(fuBase+"Composition/c1", fuComposition, ""), fuEntry(p, fuPatient, ""))
	bundles["document"] = strings.Replace(bundles["document"], `"type"`, `"identifier":{"system":"urn:example:s","value":"v"},"timestamp":"2026-12-31T00:00:00Z","type"`, 1)
	bundles["collection"] = ok("collection", fuEntry(p, fuPatient, ""))
	bundles["searchset"] = ok("searchset", fuEntry(p, fuPatient, `"search":{"mode":"match"}`))
	bundles["searchset"] = strings.Replace(bundles["searchset"], `"type"`, `"link":[{"relation":"self","url":"`+fuBase+`Patient"}],"type"`, 1)
	bundles["history"] = ok("history", fuEntry(p, fuPatient, fuRequest("PUT", "Patient/p1")+","+status),
		fuEntry(p, "", fuRequest("DELETE", "Patient/p1")+`,"response":{"status":"204"}`))
	for _, kind := range []string{"transaction", "batch"} {
		bundles[kind+" without body"] = ok(kind,
			fuEntry(p, "", fuRequest("GET", "Patient/p1")), fuEntry(fuBase+"Patient/p2", "", fuRequest("HEAD", "Patient/p2")),
			fuEntry(fuBase+"Patient/p3", "", fuRequest("DELETE", "Patient/p3")))
		for name, c := range map[string][3]string{
			"create":      {p, fuNoIDRes, fuRequest("POST", "Patient")},
			"operation":   {urn, fuParams, fuRequest("POST", "Patient/p1/$everything")},
			"search":      {urn, fuParams, fuRequest("POST", "Patient/_search")},
			"update":      {p, fuPatient, fuRequest("PUT", "Patient/p1")},
			"conditional": {p, fuNoIDRes, fuRequest("PUT", "Patient?identifier=x")},
			"patch":       {p, fuParams, fuRequest("PATCH", "Patient/p1")},
		} {
			bundles[kind+" "+name] = ok(kind, fuEntry(c[0], c[1], c[2]))
		}
		response := kind + "-response"
		bundles[response] = ok(response, fuEntry(p, fuPatient, status),
			fuEntry(urn, fuParams, status), fuEntry(fuBase+"Patient/p2", "", status))
	}
	for _, version := range abVersions {
		v := crValidator(t, version)
		roles := map[string]string{}
		for name, body := range bundles {
			roles[name] = body
		}
		header := `{"resourceType":"MessageHeader","id":"m1","eventUri":"urn:example:e","source":{"endpoint":"urn:example:s"}}`
		if version == "5.0.0" {
			header = `{"resourceType":"MessageHeader","id":"m1","eventCanonical":"http://example.org/fhir/EventDefinition/e","source":{"endpointUrl":"urn:example:s"}}`
			roles["subscription-notification"] = ok("subscription-notification",
				fuEntry(urn, `{"resourceType":"SubscriptionStatus","type":"heartbeat","subscription":{"reference":"Subscription/s1"}}`, ""),
				fuEntry(p, fuPatient, ""))
		}
		roles["message"] = ok("message", fuEntry(fuBase+"MessageHeader/m1", header, ""), fuEntry(p, fuPatient, ""))
		for name, body := range roles {
			t.Run(version+"/"+name, func(t *testing.T) {
				res := abRun(t, v, []byte(body))
				if got := fuIssues(t, res); len(got) != 0 {
					t.Errorf("got %q, want none\n%s", got, bjDump(res))
				}
				for _, is := range res.Issues {
					if is.Severity == issue.SeverityError {
						t.Errorf("the Bundle is not valid: %s %v %s", is.MessageID, is.Expression, is.Diagnostics)
					}
				}
			})
		}
		// In a history the method tells what happened, not what is sent: the rule of the identity applies to the resource.
		t.Run(version+"/history PATCH", func(t *testing.T) {
			res := abRun(t, v, []byte(fuBundle("history", fuEntry(p, fuParams, fuRequest("PATCH", "Patient/p1")+","+status))))
			if got, want := fuIssues(t, res), []string{fuMismatch + " Bundle.entry[0]"}; !slices.Equal(got, want) {
				t.Errorf("got %q, want %q\n%s", got, want, bjDump(res))
			}
		})
	}
}

// Rows of the plan's §3 that no probe of HL7 has.
func TestBundleFullURLOutOfHL7sReach(t *testing.T) {
	mismatch, noID := []string{fuMismatch + " Bundle.entry[0]"}, []string{fuNoID + " Bundle.entry[0]"}
	p := fuBase + "Patient/p1"
	for _, c := range []struct {
		name, kind, entry string
		want              []string
	}{
		// HL7 crashes: a fullUrl with only extensions has no value to judge.
		{"only extensions", "collection", `{"_fullUrl":{"extension":[{"url":"http://hl7.org/fhir/StructureDefinition/data-absent-reason","valueCode":"unknown"}]},"resource":` + fuPatient + `}`, []string{}},
		// No resource has an abstract type.
		{"abstract type", "collection", fuEntry(fuBase+"Resource/p9", fuPatient, ""), []string{}},
		{"wrong type, create", "transaction", fuEntry(fuBase+"Observation/p1", fuNoIDRes, fuRequest("POST", "Patient")), mismatch},
		{"wrong type, conditional", "transaction", fuEntry(fuBase+"Observation/p1", fuNoIDRes, fuRequest("PUT", "Patient?identifier=x")), mismatch},
		// A type after a type is its id: List "Patient" is updated, and its id is asked for.
		{"an id that is a type", "transaction", fuEntry(fuBase+"List/Patient", `{"resourceType":"List","status":"current","mode":"working"}`,
			fuRequest("PUT", "List/Patient?_format=json")), noID},
		{"dot segments", "batch", fuEntry(p, fuNoIDRes, fuRequest("PUT", "Patient/p1/../../Patient?identifier=x")), []string{}},
		{"final dot segment", "batch", fuEntry(p, fuNoIDRes, fuRequest("PUT", "Patient/p1/..?identifier=x")), []string{}},
		{"update of no id", "batch", fuEntry(p, fuNoIDRes, fuRequest("PUT", "Patient")), noID}, // with no query it is no conditional update
		{"encoded type", "batch", fuEntry(p, fuNoIDRes, fuRequest("PUT", "%50atient?identifier=x")), []string{}},
		{"the host is not a type", "batch", fuEntry(p, fuNoIDRes, fuRequest("PUT", "//Patient/Patient?identifier=x")), []string{}},
		{"empty segment", "batch", fuEntry(p, fuNoIDRes, fuRequest("PUT", "Patient//Patient?identifier=x")), []string{}},
		{"an encoded slash before the type", "batch", fuEntry(p, fuNoIDRes, fuRequest("PUT", "foo%2FPatient?x=1")), noID},
		{"an encoded slash in the base", "batch", fuEntry(p, fuNoIDRes, fuRequest("PUT", "prefix%2FList/Patient?x=1")), []string{}},
		{"an encoded dot segment", "batch", fuEntry(p, fuNoIDRes, fuRequest("PUT", "Patient/%2E?identifier=x")), []string{}},
		{"an encoded dot between types", "batch", fuEntry(p, fuNoIDRes, fuRequest("PUT", "Patient/%2e/List?x=1")), noID},
		{"an empty query", "batch", fuEntry(p, fuNoIDRes, fuRequest("PUT", "Patient?")), []string{}},
		{"a query in the fragment", "batch", fuEntry(p, fuNoIDRes, fuRequest("PUT", "Patient#x/Patient?identifier=x")), noID},
		{"scheme with a digit", "collection", fuEntry("a2:x", fuPatient, ""), []string{}},
		{"history without version", "collection", fuEntry(fuBase+"Patient/p9/_history/", fuPatient, ""), []string{}},
		{"space in the base", "collection", fuEntry("http://example.org/a b/Patient/p9", fuPatient, ""), []string{}},
		{"update with a query", "batch", fuEntry(p, fuNoIDRes, fuRequest("PUT", "Patient/p1?_format=json")), noID},
		{"_history in the base", "collection", fuEntry("http://example.org/_history/Patient/p9", fuPatient, ""), mismatch},
		{"id by suffix", "collection", fuEntry(fuBase+"Patient/xp1", fuPatient, ""), mismatch},
	} {
		for _, version := range abVersions {
			t.Run(version+"/"+c.name, func(t *testing.T) {
				res := abRun(t, crValidator(t, version), []byte(fuBundle(c.kind, c.entry)))
				if got := fuIssues(t, res); !slices.Equal(got, c.want) {
					t.Errorf("got %q, want %q\n%s", got, c.want, bjDump(res))
				}
			})
		}
	}
}

// ADR-010: the names the rule takes from prose exist in the three core packages.
func TestBundleFullURLNamesExist(t *testing.T) {
	for _, version := range abVersions {
		v := crValidator(t, version)
		for _, path := range []string{"Bundle.type", "Bundle.entry.fullUrl", "Bundle.entry.resource", "Bundle.entry.request.method", "Bundle.entry.request.url"} {
			if v.registry.GetElementDefinition(path) == nil {
				t.Errorf("%s: no element %s", version, path)
			}
		}
		for system, codes := range map[string][]string{"bundle-type": {"transaction", "batch"}, "http-verb": {"PATCH", "POST", "PUT"}} {
			for _, code := range codes {
				if valid, found := v.termRegistry.ValidateCodeContext(context.Background(), "http://hl7.org/fhir/ValueSet/"+system, "http://hl7.org/fhir/"+system, code); !valid || !found {
					t.Errorf("%s: %s has no code %s", version, system, code)
				}
			}
		}
	}
}

// A fullUrl with a version is an error of bdl-8 ("fullUrl cannot be a version specific reference"), and not of its id when it is right.
func TestBundleFullURLWithVersion(t *testing.T) {
	for _, version := range abVersions {
		res := abRun(t, crValidator(t, version), []byte(fuBundle("collection", fuEntry(fuBase+"Patient/p1/_history/1", fuPatient, ""))))
		if got := fuIssues(t, res); len(got) != 0 {
			t.Errorf("%s: got %q, want none", version, got)
		}
		if !slices.ContainsFunc(res.Issues, func(is issue.Issue) bool {
			return is.Severity == issue.SeverityError && strings.Contains(is.Diagnostics, "bdl-8")
		}) {
			t.Errorf("%s: no bdl-8\n%s", version, bjDump(res))
		}
	}
}

// The rule does not depend on the profile: one whose snapshot has no usable tree does not hide it, neither in the
// root nor in a Bundle it holds.
func TestBundleFullURLWithUnusableProfile(t *testing.T) {
	const url = "http://example.org/fhir/StructureDefinition/no-tree"
	held := fuEntry(fuBase+"Bundle/b2", strings.Replace(fuBundle("collection", fuEntry("Patient/p1", fuPatient, "")), `"type"`, `"id":"b2","type"`, 1), "")
	for _, version := range abVersions {
		v := crValidator(t, version, []byte(`{"resourceType":"StructureDefinition","url":"`+url+`","name":"NoTree","status":"draft","fhirVersion":"`+version+
			`","kind":"resource","abstract":false,"type":"Bundle","baseDefinition":"`+fuCore+`","derivation":"constraint","snapshot":{"element":[{"path":"Bundle"}]}}`))
		body := strings.Replace(fuBundle("collection", fuEntry(fuBase+"Patient/p9", fuPatient, ""), held), `"type"`, `"meta":{"profile":["`+url+`"]},"type"`, 1)
		res := abRun(t, v, []byte(body))
		if got, want := fuIssues(t, res), []string{fuMismatch + " Bundle.entry[0]", fuAbsolute + " Bundle.entry[1].resource.entry[0]"}; !slices.Equal(got, want) {
			t.Errorf("%s: got %q, want %q\n%s", version, got, want, bjDump(res))
		}
	}
}
