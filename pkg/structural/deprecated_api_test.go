package structural

import (
	"go/ast"
	"go/parser"
	"go/token"
	"strings"
	"testing"
)

// Plan docs/plans/2026-12-10-ele1-unknown-only.md (v10, §15.3.3, §16.8): la API vieja que filtraba ele-1 se marca Deprecated
// (Normalized.ContentJudged, Normalized.HadContent y el campo ValidateOptions.ContentJudged de pkg/constraint) y conserva su
// comportamiento (TestNormalizeLegacyContentMethodsWithUnknowns y pkg/constraint TestValidateOptionsContentJudgedFiltersEle1).
func TestLegacyContentAPIIsDeprecated(t *testing.T) {
	fset := token.NewFileSet()
	check := func(file string, want func(f *ast.File) map[string]*ast.CommentGroup) {
		f, err := parser.ParseFile(fset, file, nil, parser.ParseComments)
		if err != nil {
			t.Fatal(err)
		}
		for name, doc := range want(f) {
			if doc == nil || !strings.Contains(doc.Text(), "Deprecated:") {
				t.Errorf("%s in %s has no `Deprecated:` paragraph in its doc comment", name, file)
			}
		}
	}
	check("normalize.go", func(f *ast.File) map[string]*ast.CommentGroup {
		out := map[string]*ast.CommentGroup{}
		for _, d := range f.Decls {
			if fd, ok := d.(*ast.FuncDecl); ok && fd.Recv != nil && (fd.Name.Name == "ContentJudged" || fd.Name.Name == "HadContent") {
				out["Normalized."+fd.Name.Name] = fd.Doc
			}
		}
		if len(out) != 2 {
			t.Fatalf("found %d of the 2 legacy methods", len(out))
		}
		return out
	})
	check("../constraint/constraint.go", func(f *ast.File) map[string]*ast.CommentGroup {
		out := map[string]*ast.CommentGroup{}
		ast.Inspect(f, func(n ast.Node) bool {
			if ts, ok := n.(*ast.TypeSpec); ok && ts.Name.Name == "ValidateOptions" {
				for _, fld := range ts.Type.(*ast.StructType).Fields.List {
					for _, nm := range fld.Names {
						if nm.Name == "ContentJudged" {
							out["ValidateOptions.ContentJudged"] = fld.Doc
						}
					}
				}
			}
			return true
		})
		if len(out) != 1 {
			t.Fatal("ValidateOptions.ContentJudged not found")
		}
		return out
	})
}
