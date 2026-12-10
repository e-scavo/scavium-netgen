package main

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"os"
	"testing"
)

type fixtureImporter6565 struct{ ethereum *types.Package }

func (i fixtureImporter6565) Import(path string) (*types.Package, error) {
	if path == ethereumTypes {
		return i.ethereum, nil
	}
	return nil, fmt.Errorf("unexpected fixture import %q", path)
}

func fixtureHashTypes6565(t *testing.T) *types.Package {
	t.Helper()
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, "types.go", `package types
type Hash [32]byte
type Header struct{}
type Block struct{}
type Transaction struct{}
func (*Header) Hash() Hash { return Hash{} }
func (*Block) Hash() Hash { return Hash{} }
func (*Transaction) Hash() Hash { return Hash{} }
`, 0)
	if err != nil {
		t.Fatal(err)
	}
	p, err := (&types.Config{}).Check(ethereumTypes, fset, []*ast.File{f}, nil)
	if err != nil {
		t.Fatal(err)
	}
	return p
}

func TestCanonicalGuard6565DirectIndirectAndAliases(t *testing.T) {
	geth := fixtureHashTypes6565(t)
	for _, tc := range []struct {
		name, body string
		violations int
	}{
		{"direct header comparison", `func f(h *eth.Header, want eth.Hash) bool { return h.Hash()==want }`, 1},
		{"indirect computed identity", `func f(h *eth.Header, want eth.Hash) bool { computed:=h.Hash(); return computed==want }`, 1},
		{"variable alias", `func f(h *eth.Header) eth.Hash { copied:=h; return copied.Hash() }`, 1},
		{"type alias", `type H = eth.Header; func f(h *H) eth.Hash { return h.Hash() }`, 1},
		{"captured method value", `func f(h *eth.Header) eth.Hash { hash:=h.Hash; return hash() }`, 1},
		{"captured method expression", `func f(h *eth.Header) eth.Hash { hash:=(*eth.Header).Hash; return hash(h) }`, 1},
		{"embedded header", `type W struct { *eth.Header }; func f(w W) eth.Hash { return w.Hash() }`, 1},
		{"block hash hides header computation", `func f(b *eth.Block) eth.Hash { return b.Hash() }`, 1},
		{"interface erases concrete receiver", `func f(h interface {Hash() eth.Hash}) eth.Hash { return h.Hash() }`, 1},
		{"lookalike transaction name", `type Transaction struct{}; func (*Transaction) Hash() eth.Hash { return eth.Hash{} }; func f(t *Transaction) eth.Hash {return t.Hash()}`, 1},
		{"legitimate signed transaction", `func f(tx *eth.Transaction) eth.Hash { return tx.Hash() }`, 0},
		{"transaction method reference", `func f(tx *eth.Transaction) eth.Hash { hash:=tx.Hash; return hash() }`, 0},
		{"RPC published hash field", `type B struct{Hash eth.Hash}; func f(b B) eth.Hash { return b.Hash }`, 0},
		{"two invalid selections", `func f(h *eth.Header,b *eth.Block) bool {return h.Hash()==b.Hash()}`, 2},
	} {
		t.Run(tc.name, func(t *testing.T) {
			source := []byte("package sample\nimport eth \"" + ethereumTypes + "\"\n" + tc.body)
			fset := token.NewFileSet()
			file, err := parser.ParseFile(fset, "sample.go", source, parser.SkipObjectResolution)
			if err != nil {
				t.Fatal(err)
			}
			info := &types.Info{Selections: make(map[*ast.SelectorExpr]*types.Selection)}
			config := types.Config{Importer: fixtureImporter6565{geth}}
			if _, err := config.Check("sample", fset, []*ast.File{file}, info); err != nil {
				t.Fatal(err)
			}
			var got auditReport
			inspectFile(fset, file, "sample.go", source, info, &got)
			if len(got.Violations) != tc.violations {
				t.Fatalf("violations=%+v want=%d", got.Violations, tc.violations)
			}
		})
	}
}

func TestCanonicalGuard6565ExceptionCannotBeExtendedByName(t *testing.T) {
	source := []byte("package sample\nimport eth \"" + ethereumTypes + "\"\nfunc hashFiltered(h *eth.Header) eth.Hash { return h.Hash() }")
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, "verify.go", source, 0)
	if err != nil {
		t.Fatal(err)
	}
	info := &types.Info{Selections: make(map[*ast.SelectorExpr]*types.Selection)}
	config := types.Config{Importer: fixtureImporter6565{fixtureHashTypes6565(t)}}
	if _, err := config.Check("sample", fset, []*ast.File{file}, info); err != nil {
		t.Fatal(err)
	}
	var got auditReport
	inspectFile(fset, file, qbftExceptionFile, source, info, &got)
	if len(got.Violations) != 1 || got.QBFTExceptions != 0 {
		t.Fatalf("unreviewed body accepted by name: %+v", got)
	}
}

func TestCanonicalGuard6565ReviewedQBFTBodyIsPinned(t *testing.T) {
	source, err := os.ReadFile("../qbftproof/verify.go")
	if err != nil {
		t.Fatal(err)
	}
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, "verify.go", source, 0)
	if err != nil {
		t.Fatal(err)
	}
	for _, declaration := range file.Decls {
		if fn, ok := declaration.(*ast.FuncDecl); ok && fn.Name.Name == qbftExceptionFunction {
			start, end := fset.Position(fn.Pos()).Offset, fset.Position(fn.End()).Offset
			digest := sha256.Sum256(source[start:end])
			if hex.EncodeToString(digest[:]) != qbftExceptionSHA256 {
				t.Fatal("QBFT consensus function changed; explicit architectural review required")
			}
			return
		}
	}
	t.Fatal("reviewed QBFT consensus function absent")
}
