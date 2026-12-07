package value_test

import (
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"path/filepath"
	"strings"
	"testing"
)

// valueTypeNames are declared once, here, and mean labour-time (#526,
// R-c850e1). A service may alias them (type LabourMinutes = value.LabourMinutes)
// but may not declare its own type under these names, because that is how the
// same name came to mean minutes in one package and pence in another.
var valueTypeNames = map[string]bool{
	"LabourMinutes":   true,
	"ConstantCapital": true,
	"VariableCapital": true,
	"SurplusValue":    true,
}

// allowed lists the declarations left to another item, with the reason.
var allowed = map[string]string{
	// Ch. 11's laws are unit-free calculators on caller magnitudes (Marx's
	// shillings); the circuit's v is sourced from the labour-power purchase
	// instead (R-60a603).
	"services/simulation-engine/internal/surplus/surplus.go:VariableCapital":   "Ch. 11 unit-free",
	"services/simulation-engine/internal/surplus/third_law.go:ConstantCapital": "Ch. 11 unit-free",
	// A Ch. 16 record of the absolute/relative split, not a magnitude type.
	"services/simulation-engine/internal/surplus/absolute_relative.go:SurplusValue": "record",
}

func TestValueTypesDeclaredOnlyInPkgValue(t *testing.T) {
	t.Parallel()
	root := filepath.Join("..", "..")
	fset := token.NewFileSet()
	used := map[string]bool{}
	walk := func(dir string) error {
		return filepath.WalkDir(filepath.Join(root, dir), func(path string, d fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			rel, _ := filepath.Rel(root, path)
			rel = filepath.ToSlash(rel)
			if d.IsDir() {
				if d.Name() == "node_modules" || strings.HasPrefix(d.Name(), ".") || rel == "pkg/value" {
					return filepath.SkipDir
				}
				return nil
			}
			if !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
				return nil
			}
			f, err := parser.ParseFile(fset, path, nil, parser.SkipObjectResolution)
			if err != nil {
				return err
			}
			// Inspect every type spec, including those inside function bodies.
			ast.Inspect(f, func(n ast.Node) bool {
				ts, ok := n.(*ast.TypeSpec)
				if !ok || !valueTypeNames[ts.Name.Name] {
					return true
				}
				if ts.Assign.IsValid() && isPkgValueSelector(f, ts.Type, ts.Name.Name) {
					return true
				}
				key := rel + ":" + ts.Name.Name
				if _, ok := allowed[key]; ok {
					used[key] = true
					return true
				}
				t.Errorf("%s: declares its own %s; alias pkg/value.%s instead", fset.Position(ts.Pos()), ts.Name.Name, ts.Name.Name)
				return true
			})
			return nil
		})
	}
	for _, dir := range []string{"services", "pkg"} {
		if err := walk(dir); err != nil {
			t.Fatal(err)
		}
	}
	for key, why := range allowed {
		if !used[key] {
			t.Errorf("allowed entry %s (%s) matches no declaration; remove it", key, why)
		}
	}
}

const pkgValuePath = "github.com/theding0x/capital-simulator/pkg/value"

// isPkgValueSelector reports whether expr is <pkg>.<name> where <pkg> is the
// file's import of this package and name is the declared name, so neither an
// alias of a same-named type elsewhere nor value.ConstantCapital under the
// name VariableCapital passes.
func isPkgValueSelector(f *ast.File, expr ast.Expr, name string) bool {
	sel, ok := expr.(*ast.SelectorExpr)
	if !ok || sel.Sel.Name != name {
		return false
	}
	id, ok := sel.X.(*ast.Ident)
	if !ok {
		return false
	}
	for _, imp := range f.Imports {
		if strings.Trim(imp.Path.Value, `"`) != pkgValuePath {
			continue
		}
		local := "value"
		if imp.Name != nil {
			local = imp.Name.Name
		}
		return id.Name == local
	}
	return false
}
