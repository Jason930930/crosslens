package analyzer

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"regexp"
	"strconv"
	"strings"

	"crosslens/cli/source"
)

// prelude declares what Gno adds to Go's universe, so that go/types can
// resolve names. It is type-checked next to the package's own files.
const prelude = `package %s

type address string

func (address) String() string { return "" }
func (address) IsValid() bool { return false }

type realm interface {
	Address() address
	PkgPath() string
	Previous() realm
	IsCurrent() bool
	IsCode() bool
	IsUser() bool
	IsUserCall() bool
	IsUserRun() bool
	IsEphemeral() bool
	String() string
	Sub(string) realm
	Subpath() string
}

func cross(realm) realm { return nil }
func revive(func()) any { return nil }
`

const preludeFile = "crosslens_prelude.gno"

type pkg struct {
	fset  *token.FileSet
	files []*ast.File
	info  *types.Info
	types *types.Package
}

func load(src *source.Package) (*pkg, error) {
	p := &pkg{fset: token.NewFileSet()}
	for _, name := range src.SourceNames() {
		f, err := parser.ParseFile(p.fset, name, src.Files[name], parser.ParseComments)
		if err != nil {
			return nil, err
		}
		p.files = append(p.files, f)
	}
	name := p.files[0].Name.Name
	pre, err := parser.ParseFile(p.fset, preludeFile, fmt.Sprintf(prelude, name), 0)
	if err != nil {
		return nil, err
	}
	p.info = &types.Info{
		Types:      map[ast.Expr]types.TypeAndValue{},
		Defs:       map[*ast.Ident]types.Object{},
		Uses:       map[*ast.Ident]types.Object{},
		Selections: map[*ast.SelectorExpr]*types.Selection{},
	}
	conf := types.Config{
		Importer: stubImporter(importNames(p.files)),
		// Imports are stubs, so their members are unknown and every use of
		// one is an error. Local names still resolve, which is all we need.
		Error: func(error) {},
	}
	p.types, _ = conf.Check(src.Path, p.fset, append([]*ast.File{pre}, p.files...), p.info)
	return p, nil
}

// stubImporter returns an empty package for every import.
type stubImporter map[string]string

func (names stubImporter) Import(path string) (*types.Package, error) {
	p := types.NewPackage(path, names[path])
	p.MarkComplete()
	return p, nil
}

var versionRE = regexp.MustCompile(`^v\d+$`)

// importNames guesses the package name behind each import path. Gno paths
// often end in a version ("p/nt/avl/v0" is avl), so it prefers the last path
// element that the importing file uses as a qualifier.
func importNames(files []*ast.File) map[string]string {
	names := map[string]string{}
	for _, f := range files {
		used := map[string]bool{}
		ast.Inspect(f, func(n ast.Node) bool {
			if s, ok := n.(*ast.SelectorExpr); ok {
				if id, ok := s.X.(*ast.Ident); ok {
					used[id.Name] = true
				}
			}
			return true
		})
		for _, spec := range f.Imports {
			path, err := strconv.Unquote(spec.Path.Value)
			if err != nil || names[path] != "" && spec.Name != nil {
				continue
			}
			parts := strings.Split(path, "/")
			guess := parts[len(parts)-1]
			if versionRE.MatchString(guess) && len(parts) > 1 {
				guess = parts[len(parts)-2]
			}
			for i := len(parts) - 1; i >= 0 && !used[guess]; i-- {
				if used[parts[i]] {
					guess = parts[i]
				}
			}
			if names[path] == "" || used[guess] {
				names[path] = guess
			}
		}
	}
	return names
}
