package reference

import (
	"fmt"
	"net/url"
	"strings"

	"github.com/gofhir/validator/v2/internal/bundleref"
	"github.com/gofhir/validator/v2/pkg/issue"
	"github.com/gofhir/validator/v2/pkg/registry"
)

// checkFullURLs reports, at most once for each entry of the Bundle at fhirPath, a fullUrl that is not an
// absolute URL ("The Absolute URL for the resource") or that is the RESTful address of another resource than
// the one in the entry ("the 'id' portion of the fullUrl SHALL end with the Resource.id"). ADR-010.
func (v *Validator) checkFullURLs(bundle map[string]any, fhirPath string, result *issue.Result) {
	entries, _ := bundle["entry"].([]any)
	bundleKind, _ := bundle["type"].(string)
	// In a transaction or a batch the entry's resource is what is sent, not what the URL holds.
	sends := bundleKind == "transaction" || bundleKind == "batch"
	for i, e := range entries {
		entry, _ := e.(map[string]any)
		fullURL, _ := entry["fullUrl"].(string)
		if fullURL == "" {
			continue
		}
		at := func(id issue.DiagnosticID, params map[string]any) {
			params["fullUrl"] = fullURL
			result.AddErrorWithID(id, params, fmt.Sprintf("%s.entry[%d]", fhirPath, i))
		}
		if !isAbsolute(fullURL) {
			at(issue.DiagBundleFullURLNotAbsolute, map[string]any{})
			continue
		}
		var method, requestURL string
		if request, ok := entry["request"].(map[string]any); ok && sends {
			method, _ = request["method"].(string)
			requestURL, _ = request["url"].(string)
		}
		if method == "PATCH" {
			continue // the resource is the patch
		}
		urlType, urlID, ok := bundleref.RESTful(fullURL)
		if !ok {
			continue
		}
		// A resource of no type a resource can have has its own error, and no identity to compare.
		resource, _ := entry["resource"].(map[string]any)
		resourceType, _ := resource[resourceTypeKey].(string)
		if !v.isResourceName(resourceType) || urlType != resourceType && !v.isResourceName(urlType) {
			continue
		}
		id, _ := resource["id"].(string)
		switch {
		case urlType != resourceType || id != "" && id != urlID:
			at(issue.DiagBundleFullURLMismatch, map[string]any{typeParam: resourceType, "id": id})
		case id == "" && method != "POST" && (method != "PUT" || !v.isConditional(requestURL)):
			// A create and a conditional update send a resource with no id (http.html).
			at(issue.DiagBundleFullURLNoID, map[string]any{typeParam: resourceType})
		}
	}
}

// typeParam is the {type} of a message.
const typeParam = "type"

func (v *Validator) isResourceName(name string) bool {
	_, why := v.registry.ResourceDefinition(name)
	return why == registry.ResourceOK
}

// serverRoot is what a request.url is resolved from; only its path and query are read.
var serverRoot = &url.URL{Scheme: "http", Host: "server", Path: "/"}

// isConditional reports whether requestURL is [type]?[search parameters] (http.html, conditional update),
// resolved as RFC 3986 §5.2 says and with or without a final slash. A type after a type is an id.
func (v *Validator) isConditional(requestURL string) bool {
	u, err := serverRoot.Parse(bundleref.DecodeUnreserved(requestURL))
	if err != nil || u.RawQuery == "" && !u.ForceQuery {
		return false
	}
	// The path as written: %2F is no segment boundary.
	segments := strings.Split(strings.TrimSuffix(u.EscapedPath(), "/"), "/")
	n := len(segments)
	return v.isResourceName(segments[n-1]) && (n < 2 || !v.isResourceName(segments[n-2]))
}

// isAbsolute reports whether s starts with a scheme (RFC 3986 §3.1), ":" and something more.
func isAbsolute(s string) bool {
	colon := strings.IndexByte(s, ':')
	if colon < 1 || colon == len(s)-1 {
		return false
	}
	for i := 0; i < colon; i++ {
		c := s[i]
		switch {
		case 'a' <= c && c <= 'z' || 'A' <= c && c <= 'Z':
		case i > 0 && ('0' <= c && c <= '9' || c == '+' || c == '-' || c == '.'):
		default:
			return false
		}
	}
	return true
}
