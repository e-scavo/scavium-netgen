// Command canonicalguard enforces the published-block-identity boundary.
// It type-checks production packages; it does not run application code or tests.
package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"go/ast"
	"go/importer"
	"go/parser"
	"go/token"
	"go/types"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"time"
)

const ethereumTypes = "github.com/ethereum/go-ethereum/core/types"

// This is a reviewed consensus algorithm, not a generic canonicality fallback.
// Lock its exact function body: extending the exception requires an explicit
// architectural review. Import regrouping and file line changes do not affect it.
const qbftExceptionFile = "scripts/impl26/qbftproof/verify.go"
const qbftExceptionFunction = "hashFiltered"
const qbftExceptionSHA256 = "a32e1b325cb2bc94006ca626c56323d02ce8182096d8330e279e1115b3b35293"

type listedPackage struct {
	Dir, ImportPath, Export string
	GoFiles, CgoFiles       []string
	Module                  *struct{ Main bool }
}

type violation struct {
	File   string `json:"file"`
	Line   int    `json:"line"`
	Reason string `json:"reason"`
}

type auditReport struct {
	Status            string      `json:"status"`
	ProductionFiles   int         `json:"production_files"`
	CheckedPackages   int         `json:"checked_packages"`
	TransactionHashes int         `json:"transaction_hash_selectors"`
	QBFTExceptions    int         `json:"reviewed_qbft_hash_exceptions"`
	Violations        []violation `json:"violations"`
}

func main() {
	root := flag.String("root", ".", "module root")
	goBinary := flag.String("go", "go", "Go executable for local export metadata")
	timeout := flag.Duration("timeout", 180*time.Second, "bounded local analysis timeout")
	flag.Parse()
	if *timeout <= 0 || flag.NArg() != 0 {
		fmt.Fprintln(os.Stderr, "canonical guard: invalid arguments")
		os.Exit(2)
	}
	ctx, cancel := context.WithTimeout(context.Background(), *timeout)
	defer cancel()
	report, err := audit(ctx, *root, *goBinary)
	if err != nil {
		fmt.Fprintln(os.Stderr, "canonical guard refused:", err)
		os.Exit(2)
	}
	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "  ")
	if err := enc.Encode(report); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}
	if report.Status != "PASS" {
		os.Exit(1)
	}
}

func audit(ctx context.Context, root, goBinary string) (auditReport, error) {
	out := auditReport{Status: "FAIL", Violations: []violation{}}
	root, err := filepath.Abs(root)
	if err != nil {
		return out, err
	}
	// Export data is produced by the normal Go compiler for the actual module
	// graph. No extra analysis dependency and no fabricated receiver typing.
	cmd := exec.CommandContext(ctx, goBinary, "list", "-buildvcs=false", "-export", "-deps", "-json", "./...")
	cmd.Dir = root
	cmd.Env = append(os.Environ(), "GOWORK=off")
	var output, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &output, &stderr
	if err := cmd.Run(); err != nil {
		return out, fmt.Errorf("production package exports unavailable: %w: %s", err, strings.TrimSpace(stderr.String()))
	}
	decoder := json.NewDecoder(&output)
	var packages []listedPackage
	exports := make(map[string]string)
	for {
		var p listedPackage
		err := decoder.Decode(&p)
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return out, err
		}
		if p.Export != "" {
			exports[p.ImportPath] = p.Export
		}
		if p.Module != nil && p.Module.Main {
			packages = append(packages, p)
		}
	}
	if len(packages) == 0 {
		return out, errors.New("no production packages found")
	}
	fset := token.NewFileSet()
	imp := importer.ForCompiler(fset, "gc", func(path string) (io.ReadCloser, error) {
		filename, ok := exports[path]
		if !ok {
			return nil, fmt.Errorf("missing compiled export for %s", path)
		}
		return os.Open(filename)
	})
	checked := make(map[string]bool)
	for _, p := range packages {
		if err := ctx.Err(); err != nil {
			return out, err
		}
		if len(p.CgoFiles) > 0 {
			return out, fmt.Errorf("production cgo source needs explicit analysis support: %s", p.ImportPath)
		}
		var files []*ast.File
		sources := make(map[*ast.File][]byte)
		paths := make(map[*ast.File]string)
		for _, name := range p.GoFiles {
			filename := filepath.Join(p.Dir, name)
			source, err := os.ReadFile(filename)
			if err != nil {
				return out, err
			}
			file, err := parser.ParseFile(fset, filename, source, parser.SkipObjectResolution)
			if err != nil {
				return out, err
			}
			relative, err := filepath.Rel(root, filename)
			if err != nil || strings.HasPrefix(relative, "..") {
				return out, errors.New("production source lies outside module root")
			}
			paths[file] = filepath.ToSlash(relative)
			sources[file] = source
			files = append(files, file)
			checked[filepath.Clean(filename)] = true
			out.ProductionFiles++
		}
		info := &types.Info{Selections: make(map[*ast.SelectorExpr]*types.Selection)}
		config := types.Config{Importer: imp, Sizes: types.SizesFor("gc", runtime.GOARCH)}
		if _, err := config.Check(p.ImportPath, fset, files, info); err != nil {
			return out, fmt.Errorf("cannot classify production types in %s: %w", p.ImportPath, err)
		}
		out.CheckedPackages++
		for _, file := range files {
			inspectFile(fset, file, paths[file], sources[file], info, &out)
		}
	}
	// Files behind build constraints are not silently skipped. Any Hash selector
	// there requires an explicit target-platform check before being accepted.
	err = filepath.WalkDir(root, func(path string, entry fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if entry.IsDir() {
			if path != root && (strings.HasPrefix(entry.Name(), ".") || entry.Name() == "vendor" || entry.Name() == "testdata") {
				return filepath.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") || checked[filepath.Clean(path)] {
			return nil
		}
		file, err := parser.ParseFile(fset, path, nil, parser.SkipObjectResolution)
		if err != nil {
			return err
		}
		out.ProductionFiles++
		rel, err := filepath.Rel(root, path)
		if err != nil {
			return err
		}
		ast.Inspect(file, func(node ast.Node) bool {
			if sel, ok := node.(*ast.SelectorExpr); ok && sel.Sel.Name == "Hash" {
				out.Violations = append(out.Violations, violation{filepath.ToSlash(rel), fset.Position(sel.Pos()).Line, "Hash selector in source excluded by current build constraints; target-platform review required"})
			}
			return true
		})
		return nil
	})
	if err != nil {
		return out, err
	}
	sort.Slice(out.Violations, func(i, j int) bool {
		if out.Violations[i].File == out.Violations[j].File {
			return out.Violations[i].Line < out.Violations[j].Line
		}
		return out.Violations[i].File < out.Violations[j].File
	})
	if len(out.Violations) == 0 && out.QBFTExceptions == 1 {
		out.Status = "PASS"
	} else if out.QBFTExceptions != 1 {
		out.Violations = append(out.Violations, violation{qbftExceptionFile, 0, "reviewed QBFT exception missing, duplicated or changed"})
	}
	return out, nil
}

func inspectFile(fset *token.FileSet, file *ast.File, path string, source []byte, info *types.Info, report *auditReport) {
	allowed := make(map[*ast.SelectorExpr]bool)
	for _, declaration := range file.Decls {
		fn, ok := declaration.(*ast.FuncDecl)
		if !ok || path != qbftExceptionFile || fn.Name.Name != qbftExceptionFunction {
			continue
		}
		start, end := fset.Position(fn.Pos()).Offset, fset.Position(fn.End()).Offset
		if start < 0 || end > len(source) || end <= start {
			continue
		}
		digest := sha256.Sum256(source[start:end])
		if hex.EncodeToString(digest[:]) != qbftExceptionSHA256 {
			continue
		}
		ast.Inspect(fn, func(node ast.Node) bool {
			if sel, ok := node.(*ast.SelectorExpr); ok && sel.Sel.Name == "Hash" {
				allowed[sel] = true
			}
			return true
		})
	}
	for expr, selection := range info.Selections {
		if expr.Pos() < file.Pos() || expr.Pos() > file.End() || expr.Sel.Name != "Hash" || selection.Kind() == types.FieldVal {
			continue
		}
		method, ok := selection.Obj().(*types.Func)
		if !ok {
			continue
		}
		receiver, pkg := declaredReceiver(method)
		if pkg == ethereumTypes && receiver == "Transaction" {
			report.TransactionHashes++
			continue
		}
		if allowed[expr] && pkg == ethereumTypes && receiver == "Header" {
			report.QBFTExceptions++
			continue
		}
		report.Violations = append(report.Violations, violation{path, fset.Position(expr.Pos()).Line,
			"unapproved Hash method (receiver " + pkg + "." + receiver + "); canonical block identity must use the published RPC hash"})
	}
}

func declaredReceiver(method *types.Func) (name, path string) {
	sig, ok := method.Type().(*types.Signature)
	if !ok || sig.Recv() == nil {
		return "unknown", ""
	}
	t := sig.Recv().Type()
	if pointer, ok := t.(*types.Pointer); ok {
		t = pointer.Elem()
	}
	t = types.Unalias(t)
	if named, ok := t.(*types.Named); ok {
		if named.Obj().Pkg() != nil {
			return named.Obj().Name(), named.Obj().Pkg().Path()
		}
		return named.Obj().Name(), ""
	}
	return types.TypeString(t, nil), ""
}
