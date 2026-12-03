// Package apicheck guards the public API: it lists every exported identifier
// of the module's public packages and compares the list with
// testdata/api.txt. A change to the public API must update that file on
// purpose, so that it shows up in review.
//
// Regenerate with: go test ./internal/apicheck -update
package apicheck

import (
	"flag"
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

var update = flag.Bool("update", false, "rewrite testdata/api.txt")

// skipped holds the top-level directories that are not public packages.
var skipped = map[string]bool{
	"internal": true, "examples": true, "comparatif": true, "scripts": true, "docs": true,
}

func TestPublicAPI(t *testing.T) {
	got := strings.Join(publicAPI(t, "../.."), "\n") + "\n"
	golden := filepath.Join("testdata", "api.txt")
	if *update {
		if err := os.WriteFile(golden, []byte(got), 0o644); err != nil {
			t.Fatal(err)
		}
		return
	}
	want, err := os.ReadFile(golden)
	if err != nil {
		t.Fatal(err)
	}
	if got != string(want) {
		gotSet, wantSet := lines(got), lines(string(want))
		for _, l := range wantSet {
			if !slices.Contains(gotSet, l) {
				t.Errorf("missing from the API: %s", l)
			}
		}
		for _, l := range gotSet {
			if !slices.Contains(wantSet, l) {
				t.Errorf("new in the API:       %s", l)
			}
		}
	}
}

func lines(s string) []string { return strings.Split(strings.TrimSpace(s), "\n") }

// publicAPI returns "pkg/path Kind Name" for every exported top-level
// identifier and every exported method of the public packages under root.
func publicAPI(t *testing.T, root string) []string {
	t.Helper()
	var out []string
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(root, path)
		if d.IsDir() {
			if rel != "." && (skipped[strings.Split(rel, string(filepath.Separator))[0]] || strings.HasPrefix(d.Name(), ".")) {
				return filepath.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return nil
		}
		f, err := parser.ParseFile(token.NewFileSet(), path, nil, parser.SkipObjectResolution)
		if err != nil {
			return err
		}
		pkg := filepath.ToSlash(filepath.Dir(rel))
		for _, decl := range f.Decls {
			out = append(out, declNames(pkg, decl)...)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	slices.Sort(out)
	return slices.Compact(out)
}

func declNames(pkg string, decl ast.Decl) []string {
	var out []string
	switch d := decl.(type) {
	case *ast.FuncDecl:
		if !d.Name.IsExported() {
			return nil
		}
		if d.Recv == nil {
			return []string{pkg + " func " + d.Name.Name}
		}
		recv := d.Recv.List[0].Type
		if star, ok := recv.(*ast.StarExpr); ok {
			recv = star.X
		}
		if id, ok := recv.(*ast.Ident); ok && id.IsExported() {
			return []string{pkg + " method " + id.Name + "." + d.Name.Name}
		}
	case *ast.GenDecl:
		for _, spec := range d.Specs {
			switch s := spec.(type) {
			case *ast.TypeSpec:
				if s.Name.IsExported() {
					out = append(out, pkg+" type "+s.Name.Name)
				}
			case *ast.ValueSpec:
				for _, n := range s.Names {
					if n.IsExported() {
						out = append(out, pkg+" "+d.Tok.String()+" "+n.Name)
					}
				}
			}
		}
	}
	return out
}
