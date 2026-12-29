// Package horda_test checks rules that apply to the whole repository.
package horda_test

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"path"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

// The same seed must always give the same run, so these packages receive time
// and randomness from outside and never start goroutines.
var deterministicPackages = []string{"internal/queue", "internal/wal", "internal/sim"}

// Using the time.Duration and time.Time types is fine; reading the clock is not.
var forbiddenTime = map[string]bool{
	"Now": true, "Since": true, "Until": true, "Sleep": true, "After": true,
	"AfterFunc": true, "Tick": true, "NewTimer": true, "NewTicker": true,
}

// Everything else in math/rand/v2, such as rand.IntN, uses the global generator.
var allowedRand = map[string]bool{
	"New": true, "NewPCG": true, "NewChaCha8": true, "NewZipf": true,
	"Rand": true, "Source": true, "PCG": true, "ChaCha8": true, "Zipf": true,
}

func TestCoreIsDeterministic(t *testing.T) {
	for _, dir := range deterministicPackages {
		files, err := filepath.Glob(filepath.Join(filepath.FromSlash(dir), "*.go"))
		if err != nil {
			t.Fatal(err)
		}
		if len(files) == 0 {
			t.Errorf("%s: no Go files found; was the package moved?", dir)
		}
		for _, name := range files {
			if strings.HasSuffix(name, "_test.go") {
				continue
			}
			problems, err := findNondeterminism(name, nil)
			if err != nil {
				t.Fatal(err)
			}
			for _, p := range problems {
				t.Error(p)
			}
		}
	}
}

// findNondeterminism does not detect behavior that depends on map iteration
// order: that needs review and the trace hash test in M2.
func findNondeterminism(name string, src any) ([]string, error) {
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, name, src, parser.SkipObjectResolution)
	if err != nil {
		return nil, err
	}

	var problems []string
	report := func(n ast.Node, msg string) {
		problems = append(problems, fmt.Sprintf("%s: %s", fset.Position(n.Pos()), msg))
	}

	imports := map[string]string{} // name used in the file -> import path
	for _, spec := range file.Imports {
		importPath, err := strconv.Unquote(spec.Path.Value)
		if err != nil {
			return nil, err
		}
		switch importPath {
		case "math/rand", "crypto/rand":
			report(spec, importPath+" is not allowed: use a seeded math/rand/v2 generator")
		case "time", "math/rand/v2":
			local := path.Base(importPath)
			if importPath == "math/rand/v2" {
				local = "rand"
			}
			if spec.Name != nil {
				local = spec.Name.Name
			}
			if local == "." {
				report(spec, "dot import of "+importPath+" is not allowed")
			}
			imports[local] = importPath
		}
	}

	ast.Inspect(file, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.GoStmt:
			report(n, "goroutines are not allowed")
		case *ast.SelectStmt:
			report(n, "select is not allowed: it picks a ready case at random")
		case *ast.SelectorExpr:
			pkg, ok := n.X.(*ast.Ident)
			if !ok {
				return true
			}
			switch imports[pkg.Name] {
			case "time":
				if forbiddenTime[n.Sel.Name] {
					report(n, "time."+n.Sel.Name+" is not allowed: receive the time as an argument")
				}
			case "math/rand/v2":
				if !allowedRand[n.Sel.Name] {
					report(n, "rand."+n.Sel.Name+" is not allowed: use the generator of the run")
				}
			}
		}
		return true
	})
	return problems, nil
}

// A checker that never complains would also pass, so check the checker.
func TestFindNondeterminism(t *testing.T) {
	tests := []struct {
		name string
		src  string
		want int
	}{
		{"clock", `import "time"; var x = time.Now()`, 1},
		{"renamed clock", `import tm "time"; var x = tm.Now()`, 1},
		{"time types", `import "time"; var x time.Time; var y = 3 * time.Second`, 0},
		{"goroutine", `func f() { go f() }`, 1},
		{"select", `func f() { select {} }`, 1},
		{"global random", `import "math/rand/v2"; var x = rand.IntN(3)`, 1},
		{"seeded random", `import "math/rand/v2"; var x = rand.New(rand.NewPCG(1, 2)).IntN(3)`, 0},
		{"old random", `import "math/rand"; var x = rand.Int()`, 1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := findNondeterminism("example.go", "package example; "+tt.src)
			if err != nil {
				t.Fatal(err)
			}
			if len(got) != tt.want {
				t.Errorf("got %d problems %q, want %d", len(got), got, tt.want)
			}
		})
	}
}
