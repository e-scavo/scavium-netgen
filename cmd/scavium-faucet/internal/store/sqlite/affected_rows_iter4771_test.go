package sqlite

import (
	"go/ast"
	"go/parser"
	"go/token"
	"testing"
)

// Iter4771: SQL write outcomes must never discard RowsAffected driver errors.
// This source-level regression covers the whole SQLite store without needing
// an artificial driver that violates database/sql's normal Result contract.
func TestSQLite4771RowsAffectedErrorsAreNotDiscarded(t *testing.T) {
	file, err := parser.ParseFile(token.NewFileSet(), "store.go", nil, 0)
	if err != nil {
		t.Fatal(err)
	}
	seen := 0
	ast.Inspect(file, func(n ast.Node) bool {
		assignment, ok := n.(*ast.AssignStmt)
		if !ok {
			return true
		}
		for _, rhs := range assignment.Rhs {
			call, ok := rhs.(*ast.CallExpr)
			if !ok {
				continue
			}
			selector, ok := call.Fun.(*ast.SelectorExpr)
			if !ok || selector.Sel.Name != "RowsAffected" {
				continue
			}
			seen++
			if len(assignment.Lhs) != 2 {
				t.Errorf("RowsAffected assignment must capture result and error at %d", call.Pos())
				continue
			}
			if id, ok := assignment.Lhs[1].(*ast.Ident); !ok || id.Name == "_" {
				t.Errorf("RowsAffected error discarded at %d", call.Pos())
			}
		}
		return true
	})
	if seen < 7 {
		t.Fatalf("expected to inspect at least seven affected-row sites, found %d", seen)
	}
}
