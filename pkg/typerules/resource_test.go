package typerules_test

import (
	"context"
	"encoding/json"
	"slices"
	"testing"

	"github.com/gofhir/validator/v2/pkg/issue"
	"github.com/gofhir/validator/v2/pkg/typerules"
)

// The rules of a resource (ADR-015) on data as written, which a caller of the package may give: a single object where
// an array goes is its item 0, as for the rules of a datatype.
func TestResourceRulesSingleObjectForAnArray(t *testing.T) {
	const body = `{"resourceType":"ValueSet","status":"active",
		"compose":{"include":{"system":"a"},"exclude":{"system":"b"}},"expansion":{"contains":{"system":"c"}}}`
	var data map[string]any
	if err := json.Unmarshal([]byte(body), &data); err != nil {
		t.Fatal(err)
	}
	for _, version := range versions {
		reg := envOf(t, version).reg
		result := issue.NewResult()
		typerules.New(reg).ValidateDataContext(context.Background(), data, reg.GetByType("ValueSet"), result)
		got := make([]string, 0, len(result.Issues))
		for _, is := range result.Issues {
			got = append(got, is.MessageID+" "+is.Expression[0])
		}
		slices.Sort(got)
		want := []string{
			"VALUESET_SYSTEM_NOT_ABSOLUTE ValueSet.compose.exclude[0]",
			"VALUESET_SYSTEM_NOT_ABSOLUTE ValueSet.compose.include[0]",
			"VALUESET_SYSTEM_NOT_ABSOLUTE ValueSet.expansion.contains[0]",
		}
		if !slices.Equal(got, want) {
			t.Errorf("%s: got %q, want %q", version, got, want)
		}
	}
}
