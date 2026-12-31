package validator

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/gofhir/validator/v2/pkg/issue"
	"github.com/gofhir/validator/v2/pkg/registry"
)

// Plan docs/plans/2026-12-31-attachment-base64.md (#295, #298).
//
// The file testdata/attachment_base64/cases.jsonl holds, for each case, what the HL7 validator 7.0.11 gave for it (`-tx n/a`, with
// the definitions of profiles.jsonl): the message ids about an attachment, base64 or a slice, and where. The expected values
// are those, changed only by abDifferences, each with its reason. None comes from running this library.

const (
	abSize   = "TYPE_ATTACHMENT_SIZE_MISMATCH"
	abHash   = "TYPE_ATTACHMENT_HASH_MISMATCH"
	abFormat = "TYPE_INVALID_FORMAT"
)

var abVersions = []string{"4.0.1", "4.3.0", "5.0.0"}

type abCase struct {
	Name     string          `json:"name"`
	Versions []string        `json:"versions"`
	HL7      []string        `json:"hl7"`
	Body     json.RawMessage `json:"body"`
}

func abLines(t testing.TB, name string) [][]byte {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join("testdata", "attachment_base64", name))
	if err != nil {
		t.Fatal(err)
	}
	return bytes.Split(bytes.TrimSpace(raw), []byte("\n"))
}

func abCases(t testing.TB) []abCase {
	t.Helper()
	lines := abLines(t, "cases.jsonl")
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

func abValidator(t testing.TB, version string) *Validator {
	t.Helper()
	lines := abLines(t, "profiles.jsonl")
	defs := make([][]byte, 0, len(lines))
	for _, line := range lines {
		defs = append(defs, bytes.Replace(line, []byte(`{`), []byte(`{"fhirVersion":"`+version+`",`), 1))
	}
	return crValidator(t, version, defs...)
}

func abRun(t testing.TB, v *Validator, body []byte) *issue.Result {
	t.Helper()
	res, err := v.Validate(checkedCtx(t), body)
	if err != nil {
		t.Fatal(err)
	}
	return res
}

// abIssues are the issues of res this change is about, as "ID path", sorted: size, hash, and the format of a base64 text
// (any other format error, such as that of a size, is of another rule).
func abIssues(t testing.TB, res *issue.Result) []string {
	t.Helper()
	out := make([]string, 0, len(res.Issues))
	for _, is := range res.Issues {
		switch {
		case is.MessageID == abSize || is.MessageID == abHash:
			// IssueType.STRUCTURE, as HL7.
			if is.Severity != issue.SeverityError || is.Code != issue.CodeStructure {
				t.Errorf("%s has severity %q and code %q; want error, structure", is.MessageID, is.Severity, is.Code)
			}
		case is.MessageID == abFormat && strings.HasSuffix(is.Diagnostics, "for type base64Binary"):
		default:
			continue
		}
		out = append(out, is.MessageID+" "+strings.Join(is.Expression, ","))
	}
	slices.Sort(out)
	return out
}

var abPath = strings.NewReplacer(".value.ofType(Attachment)", ".valueAttachment", ".value.ofType(base64Binary)", ".valueBase64Binary",
	".value.ofType(RelatedArtifact)", ".valueRelatedArtifact",
	"/*Patient/null*/", "", "/*Patient/p*/", "", "/*Practitioner/o*/", "")

// abFromHL7 are the issues that the messages of HL7 stand for, and how many of them are about slices.
func abFromHL7(t testing.TB, messages []string) (issues []string, noMatch, minimum int) {
	t.Helper()
	issues = make([]string, 0, len(messages))
	for _, m := range messages {
		id, path, _ := strings.Cut(m, " ")
		path = abPath.Replace(path)
		switch id {
		case "TYPE_SPECIFIC_CHECKS_DT_ATT_SIZE_CORRECT", "TYPE_SPECIFIC_CHECKS_DT_ATT_SIZE_INVALID":
			issues = append(issues, abSize+" "+path)
		case "TYPE_SPECIFIC_CHECKS_DT_ATT_HASH_MISMATCH":
			issues = append(issues, abHash+" "+path)
		case "TYPE_SPECIFIC_CHECKS_DT_ATT_B64_DECODE_FAIL", "Type_Specific_Checks_DT_Base64_Valid":
			issues = append(issues, abFormat+" "+path)
		case "Validation_VAL_Profile_NotSlice":
			noMatch++
		case "Validation_VAL_Profile_Minimum_SLICE", "Validation_VAL_Profile_Minimum_SLICE_EXT":
			minimum++
		default:
			t.Fatalf("message id %s has no counterpart", id)
		}
	}
	return issues, noMatch, minimum
}

// abDifference is a difference with HL7 that the standard decides: what is added to its result and what is taken from it.
type abDifference struct {
	why       string
	versions  []string // nil: the three
	add, drop string
	cases     []string
}

var (
	abR4 = []string{"4.0.1", "4.3.0"}
	abR5 = []string{"5.0.0"}
)

const (
	abAt     = " Patient.photo[0]"
	abParams = " Parameters.parameter[0].valueAttachment.data"
)

var abDifferences = []abDifference{
	// HL7 only warns about whitespace. The published regex of R5 admits none, and that of R4 and R4B only between groups of
	// four characters. Older than this change (plan §3.2).
	{why: "regex of R5: no whitespace", versions: abR5, add: abFormat + abAt + ".data", cases: []string{"att-ws-mid", "att-ws-tab"}},
	{why: "regex of R5: no whitespace", versions: abR5, add: abFormat + abAt + ".hash", cases: []string{"hash-ws-group", "hash-ws-group-ok"}},
	{why: "regex of R5: no whitespace", versions: abR5, add: abFormat + " Binary.data", cases: []string{"bin-ws"}},
	{why: "regex of R5: no whitespace", versions: abR5, add: abFormat + " Patient.extension[0].valueBase64Binary", cases: []string{"ext64-ws"}},
	{why: "regex of R5: no whitespace", versions: abR5, add: abFormat + abParams, cases: []string{"tc-linebreaks", "tc-spaces", "tc-wrong-hash", "tc-wrong-size"}},
	{why: "regex: no whitespace in a group", add: abFormat + abAt + ".data", cases: []string{"att-ws-odd", "att-ws-pad", "att-ws-only", "ws", "ws0"}},
	{why: "regex: no whitespace in a group", add: abFormat + abAt + ".hash", cases: []string{"att-hash-ws", "hash-ws-only"}},
	// HL7 reports an empty text with other messages. The regex of R4 and R4B asks for one group; that of R5 admits none.
	{why: "regex of R4: one group at least", versions: abR4, add: abFormat + abAt + ".data", cases: []string{"empty"}},
	{why: "regex of R4: one group at least", versions: abR4, add: abFormat + abAt + ".hash", cases: []string{"hash-empty"}},

	// RFC 4648 §4 is cited for the type, wherever it appears; HL7 decodes only the texts of an Attachment.
	{why: "RFC 4648 is of the type", add: abFormat + " Binary.data", cases: []string{"bin-badpad"}},
	{why: "RFC 4648 is of the type", add: abFormat + " Patient.extension[0].valueBase64Binary", cases: []string{"ext64-badpad"}},
	{why: "RFC 4648 is of the type", add: abFormat + " Parameters.parameter[0].valueSignature.data", cases: []string{"sig-badpad"}},

	// With two profiles for the type, HL7 gives no error at all for "QQ".
	{why: "the text is as wrong as with one profile", add: abFormat + " Patient.extension[0].valueAttachment.data", cases: []string{"conf-layers-nopad"}},

	// json.html, "JSON representation of primitive elements": a primitive may have extensions and no value.
	{why: "a size with no value states nothing", drop: abSize + abAt, cases: []string{"only-_size", "only-_size-hash"}},
	{why: "a hash with no value states nothing", drop: abFormat + abAt + ".hash", cases: []string{"_hash", "only-_hash", "only-_hash-size"}},

	// The regex of integer64 admits a sign: "+1" is the number of bytes. In R4 and R4B it has its format error.
	{why: "+1 is 1", drop: abSize + abAt, cases: []string{"size-plus"}},
	// HL7 adds its error to that of the format. 1.0 and 1e0 have none in R4 and R4B: #314.
	{why: "1.0 is 1, the number of bytes", drop: abSize + abAt, cases: []string{"size-1_0", "size-1e0"}},
	{why: "not an integer: no number to compare", drop: abSize + abAt, cases: []string{"size-1_5", "size-1_5-hash", "size-abc-hash", "size-bool"}},
	{why: "not base64: no digest to compare", drop: abHash + abAt, cases: []string{"hash-QU-size"}},
}

// Whether a base64 text that is wrong makes a slice fail is that of any other format error of a primitive, which HL7 and
// this library already decide differently: see TestBadPaddingConformsAsAnyOtherFormatError.
func abIsPadConformance(name string) bool {
	return strings.HasPrefix(name, "conf-") && strings.HasSuffix(name, "pad")
}

// Cases that are valid by the text of the standard, in every version they run in: no error of any kind.
// "size-plus" is one only in R5, where the regex of integer64 admits the sign.
var abValid = []string{
	"only-_size", "_hash", "only-_hash", "only-_data", "att-ext-data", // json.html: extensions and no value
	"att-ok", "att-noncanon", "noncanon-hash", "att-url-only", "bin-ok", "ext64-ok", "tc-clean",
	"conf-self-ok", "conf-below-ok", "conf-layers-ok",
}

func TestAttachmentAgainstHL7(t *testing.T) {
	cases := abCases(t)
	used := map[string]bool{}
	for _, version := range abVersions {
		v := abValidator(t, version)
		for _, c := range cases {
			if !slices.Contains(c.Versions, version) || c.Name == abKnownLoss {
				continue
			}
			want, noMatch, minimum := abFromHL7(t, c.HL7)
			for i, d := range abDifferences {
				if !slices.Contains(d.cases, c.Name) || (d.versions != nil && !slices.Contains(d.versions, version)) {
					continue
				}
				used[fmt.Sprint(i, c.Name)] = true
				if d.add != "" {
					if slices.Contains(want, d.add) {
						t.Errorf("%s/%s: %q is no difference, HL7 gives it", version, c.Name, d.add)
					}
					want = append(want, d.add)
				}
				if d.drop != "" {
					at := slices.Index(want, d.drop)
					if at < 0 {
						t.Fatalf("%s/%s: %q is no difference, HL7 does not give it", version, c.Name, d.drop)
					}
					want = slices.Delete(want, at, at+1)
				}
			}
			slices.Sort(want)
			t.Run(version+"/"+c.Name, func(t *testing.T) {
				res := abRun(t, v, c.Body)
				if got := abIssues(t, res); !slices.Equal(got, want) {
					t.Errorf("\n got: %q\nwant: %q\n%s", got, want, bjDump(res))
				}
				if (slices.Contains(abValid, c.Name) || (version == "5.0.0" && c.Name == "size-plus")) && res.HasErrors() {
					t.Errorf("the resource is valid\n%s", bjDump(res))
				}
				if abIsPadConformance(c.Name) {
					return
				}
				if got := isaCount(res, issue.DiagSlicingNoMatch); got != noMatch {
					t.Errorf("%d SLICING_NO_MATCH, want %d\n%s", got, noMatch, bjDump(res))
				}
				if got := isaCount(res, issue.DiagSlicingCardinalityMin); got != minimum {
					t.Errorf("%d SLICING_CARDINALITY_MIN, want %d\n%s", got, minimum, bjDump(res))
				}
				if got := isaCount(res, issue.DiagProfileNoMatch); got != 0 {
					t.Errorf("%d PROFILE_NO_MATCH, want 0\n%s", got, bjDump(res))
				}
			})
		}
	}
	for i, d := range abDifferences {
		for _, name := range d.cases {
			if !used[fmt.Sprint(i, name)] {
				t.Errorf("the difference %q names a case that does not exist: %s", d.why, name)
			}
		}
	}
}

// KNOWN LOSS of ADR-007, kept as it is today: with two profiles for the type of a value (`profileOnly`), the rules on what is
// below the value do not count. HL7 finds that neither profile matches and gives the error once for each and once more;
// this library finds that both match, and gives it once.
const abKnownLoss = "conf-artifact-layers-size"

func TestAttachmentKnownLossTypeProfileAlternatives(t *testing.T) {
	found := 0
	for _, c := range abCases(t) {
		if c.Name != abKnownLoss {
			continue
		}
		for _, version := range c.Versions {
			found++
			res := abRun(t, abValidator(t, version), c.Body)
			if got := abIssues(t, res); !slices.Equal(got, []string{abSize + " Patient.extension[0].valueRelatedArtifact.document"}) {
				t.Errorf("%s: got %q, want the size once\n%s", version, got, bjDump(res))
			}
			if multiple, none := isaCount(res, issue.DiagProfileMultipleMatches), isaCount(res, issue.DiagProfileNoMatch); multiple != 1 || none != 0 {
				t.Errorf("%s: %d PROFILE_MULTIPLE_MATCHES and %d PROFILE_NO_MATCH, want 1 and 0\n%s", version, multiple, none, bjDump(res))
			}
		}
	}
	if found != len(abVersions) {
		t.Errorf("the case is there for %d versions, want %d", found, len(abVersions))
	}
}

// Padding in the middle is a format error like that of "QQ": in each context of conformance both give the same issues.
func TestBadPaddingConformsAsAnyOtherFormatError(t *testing.T) {
	bodies := map[string]map[string]json.RawMessage{}
	for _, version := range abVersions {
		bodies[version] = map[string]json.RawMessage{}
	}
	for _, c := range abCases(t) {
		for _, version := range c.Versions {
			bodies[version][c.Name] = c.Body
		}
	}
	ids := func(res *issue.Result) []string {
		out := make([]string, 0, len(res.Issues))
		for _, is := range res.Issues {
			out = append(out, string(is.Severity)+" "+is.MessageID+" "+strings.Join(is.Expression, ","))
		}
		slices.Sort(out)
		return out
	}
	for _, version := range abVersions {
		v := abValidator(t, version)
		for _, where := range []string{"conf-self", "conf-below", "conf-layers"} {
			t.Run(version+"/"+where, func(t *testing.T) {
				pad, other := abRun(t, v, bodies[version][where+"-pad"]), abRun(t, v, bodies[version][where+"-nopad"])
				if len(abIssues(t, other)) != 1 {
					t.Fatalf("the control has no format error\n%s", bjDump(other))
				}
				if a, b := ids(pad), ids(other); !slices.Equal(a, b) {
					t.Errorf("\npadding: %q\n  other: %q", a, b)
				}
			})
		}
	}
}

const (
	abData    = "aGVsbG8gd29ybGQ=" // "hello world", 11 bytes
	abDigest  = "Kq5sNclPz7QV2+lfQIuc6R7oRu0="
	abAnother = "EfatjsUqKYSrqv18O1FlA3hcIHI="
)

// abPhoto is a Patient with one photo; size, when not "", is written as the version writes it: a number, or a string in R5.
func abPhoto(version, size, rest string) []byte {
	if size != "" {
		if version == "5.0.0" {
			size = `"` + size + `"`
		}
		size = `"size":` + size + `,`
	}
	return []byte(`{"resourceType":"Patient","photo":[{"contentType":"text/plain",` + size + rest + `}]}`)
}

// The rows of the plan's table (D3) that HL7 cannot judge: it stops at a size beyond int64 (NumberFormatException), and it
// takes 1.0 as no number.
func TestAttachmentSizeOutOfHL7sReach(t *testing.T) {
	size := []string{abSize + abAt}
	for _, version := range abVersions {
		v := abValidator(t, version)
		for _, c := range []struct {
			size     string
			versions []string
			data     string
			want     []string
		}{
			{"9223372036854775808", abVersions, abData, size},
			{"-9223372036854775809", abVersions, abData, size},
			{"100000000000000000000000000000", abVersions, abData, size},
			{"18446744073709551627", abVersions, abData, size}, // 2^64 + 11: the number of bytes, if it wrapped around
			{"-11", abVersions, abData, size},
			{"1.0", abR4, "QQ==", []string{}},
			{"1.0", abR4, abData, size},
			{"11.0", abR4, abData, []string{}},
			{"1.1e1", abR4, abData, []string{}},
			{"0", abVersions, abData, size},
			{"+11", abR5, abData, []string{}},
			{"+12", abR5, abData, size},
		} {
			if !slices.Contains(c.versions, version) {
				continue
			}
			t.Run(version+"/"+c.size, func(t *testing.T) {
				res := abRun(t, v, abPhoto(version, c.size, `"data":"`+c.data+`"`))
				if got := abIssues(t, res); !slices.Equal(got, c.want) {
					t.Errorf("got %q, want %q\n%s", got, c.want, bjDump(res))
				}
			})
		}
	}
}

func TestAttachmentMessages(t *testing.T) {
	for _, version := range abVersions {
		v := abValidator(t, version)
		for name, c := range map[string]struct {
			size, rest string
			want       []string
		}{
			"size": {"99", `"data":"` + abData + `"`, []string{"Attachment.size is 99, but its data has 11 bytes"}},
			"hash": {"", `"data":"` + abData + `","hash":"` + abAnother + `"`,
				[]string{"Attachment.hash is '" + abAnother + "', but the SHA-1 of its data is '" + abDigest + "'"}},
			"both": {"12", `"data":"` + abData + `","hash":"QUJD"`, []string{"Attachment.size is 12, but its data has 11 bytes",
				"Attachment.hash is 'QUJD', but the SHA-1 of its data is '" + abDigest + "'"}},
			"empty": {"1", `"data":""`, []string{"Attachment.size is 1, but its data has 0 bytes"}},
			"long hash": {"", `"data":"` + abData + `","hash":"` + strings.Repeat("QUJD", 1000) + `"`,
				[]string{"Attachment.hash is '" + strings.Repeat("QUJD", 11) + "QUJ...', but the SHA-1 of its data is '" + abDigest + "'"}},
		} {
			t.Run(version+"/"+name, func(t *testing.T) {
				res := abRun(t, v, abPhoto(version, c.size, c.rest))
				var got []string
				for _, is := range res.Issues {
					if is.MessageID == abSize || is.MessageID == abHash {
						got = append(got, is.Diagnostics)
					}
				}
				if !slices.Equal(got, c.want) {
					t.Errorf("\n got: %q\nwant: %q", got, c.want)
				}
			})
		}
	}
}

// Line breaks in the data, and the order of the keys, do not change what the rules say.
func TestAttachmentMetamorphic(t *testing.T) {
	content := []byte(strings.Repeat("the content of an attachment. ", 20))
	text := base64.StdEncoding.EncodeToString(content)
	var wrapped strings.Builder
	for i := 0; i < len(text); i += 76 {
		wrapped.WriteString(text[i:min(i+76, len(text))] + `\r\n`)
	}
	only := func(version string, body []byte) []string {
		return slices.DeleteFunc(abIssues(t, abRun(t, abValidator(t, version), body)), func(s string) bool { return strings.HasPrefix(s, abFormat) })
	}
	for _, version := range abVersions {
		for _, c := range []struct {
			size, hash string
			want       []string
		}{
			{"600", "", []string{}},
			{"601", "", []string{abSize + abAt}},
			{"600", abDigest, []string{abHash + abAt}},
			{"601", abDigest, []string{abHash + abAt, abSize + abAt}},
		} {
			hash := ""
			if c.hash != "" {
				hash = `"hash":"` + c.hash + `",`
			}
			for name, rest := range map[string]string{
				"plain":     hash + `"data":"` + text + `"`,
				"wrapped":   hash + `"data":"` + wrapped.String() + `"`,
				"reordered": `"data":"` + text + `",` + hash + `"title":"t"`,
			} {
				if got := only(version, abPhoto(version, c.size, rest)); !slices.Equal(got, c.want) {
					t.Errorf("%s size %s hash %q %s: got %q, want %q", version, c.size, c.hash, name, got, c.want)
				}
			}
		}
	}
}

// ADR-009: the names that the rules of Attachment read exist, with these types, in the core package of the three versions.
func TestAttachmentRulesAreInTheCorePackages(t *testing.T) {
	for _, version := range abVersions {
		sd := crValidator(t, version).Registry().GetByType("Attachment")
		if sd == nil || sd.Kind != registry.KindComplexType {
			t.Fatalf("%s: Attachment is no complex type", version)
		}
		size := "unsignedInt"
		if version == "5.0.0" {
			size = "integer64"
		}
		want := map[string]string{"data": "base64Binary", "hash": "base64Binary", "size": size}
		for _, c := range sd.Tree().Root().Children {
			if code, ok := want[c.Name()]; ok {
				if len(c.Def.Type) != 1 || c.Def.Type[0].Code != code {
					t.Errorf("%s: Attachment.%s has types %v, want %s", version, c.Name(), c.Def.Type, code)
				}
				delete(want, c.Name())
			}
		}
		if len(want) > 0 {
			t.Errorf("%s: Attachment lacks %v", version, want)
		}
	}
}

// hl7diff pairs each new ID with the messages of HL7 it stands for.
func TestAttachmentIDsAreInAFamilyWithHL7(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join("..", "..", "internal", "tools", "hl7diff", "families.json"))
	if err != nil {
		t.Fatal(err)
	}
	var doc struct {
		Families []struct {
			Gofhir []string `json:"gofhir"`
			HL7    []string `json:"hl7"`
		} `json:"families"`
	}
	if err := json.Unmarshal(raw, &doc); err != nil {
		t.Fatal(err)
	}
	for id, want := range map[string][]string{
		abSize: {"TYPE_SPECIFIC_CHECKS_DT_ATT_SIZE_CORRECT", "TYPE_SPECIFIC_CHECKS_DT_ATT_SIZE_INVALID"},
		abHash: {"TYPE_SPECIFIC_CHECKS_DT_ATT_HASH_MISMATCH"},
	} {
		found := false
		for _, f := range doc.Families {
			if slices.Contains(f.Gofhir, id) {
				found = slices.Equal(f.HL7, want)
			}
		}
		if !found {
			t.Errorf("%s has no family with %v", id, want)
		}
	}
}
