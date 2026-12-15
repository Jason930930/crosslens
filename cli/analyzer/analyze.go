package analyzer

import (
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
	"sort"
	"strings"

	"crosslens/cli/source"
)

// origins names the long-lived memory a value may point into: package
// variables by name, the receiver as "@recv" and parameters as "@0", "@1"...
// The @ forms are resolved at each call site.
type origins map[string]bool

const recvOrigin = "@recv"

func paramOrigin(i int) string { return fmt.Sprintf("@%d", i) }

// function is a declaration plus what is known about it so far. Facts only
// grow, so analysing every function until nothing changes terminates.
type function struct {
	decl   *ast.FuncDecl
	out    *Func
	params map[types.Object]int

	writes     map[string]Site // by origin
	money      map[string]Site
	cross      map[string]CrossCall
	returns    origins
	returnsID  string         // identity kind returned, if any
	guards     []guard        // refusals based on the caller
	argChecks  map[int]*check // refuses when argument i fails this check
	predicate  map[int]bool   // returns a verdict about argument i
	predCaller bool           // returns a verdict about the caller
	panics     bool           // ends in an unconditional panic
	scoped     bool
	userOnly   bool
	originAuth bool // a guard relies on OriginCaller
}

type analysis struct {
	*pkg
	path  string
	funcs map[types.Object]*function
	order []*function
}

// Analyze examines a package.
func Analyze(src *source.Package) (*Report, error) {
	p, err := load(src)
	if err != nil {
		return nil, err
	}
	a := &analysis{pkg: p, path: src.Path, funcs: map[types.Object]*function{}}
	a.collect()
	for round := 0; round < 20; round++ {
		before := a.size()
		for _, f := range a.order {
			a.examine(f)
		}
		if round > 0 && a.size() == before {
			break
		}
	}

	r := &Report{Path: src.Path, Package: p.files[0].Name.Name, Hash: src.Hash(), State: a.state()}
	for _, f := range a.order {
		f.finish()
		r.Functions = append(r.Functions, f.out)
	}
	if r.IsRealm() {
		r.Notes = a.notes()
	}
	return r, nil
}

func (a *analysis) collect() {
	for _, file := range a.files {
		for _, d := range file.Decls {
			decl, ok := d.(*ast.FuncDecl)
			if !ok || decl.Body == nil || decl.Name.Name == "_" {
				continue
			}
			f := &function{
				decl: decl, params: map[types.Object]int{},
				writes: map[string]Site{}, money: map[string]Site{}, cross: map[string]CrossCall{},
				returns: origins{}, argChecks: map[int]*check{}, predicate: map[int]bool{},
			}
			f.out = &Func{
				Name: decl.Name.Name, Pos: a.pos(decl), Exported: decl.Name.IsExported(),
				Public: hasDirective(decl.Doc, "//crosslens:public"),
			}
			if decl.Recv != nil && len(decl.Recv.List) > 0 {
				f.out.Recv = strings.TrimPrefix(types.ExprString(decl.Recv.List[0].Type), "*")
			}
			f.collectParams(a)
			if res := decl.Type.Results; res != nil {
				f.out.Results = res.NumFields()
				f.out.ReturnsErr = types.ExprString(res.List[len(res.List)-1].Type) == "error"
			}
			a.order = append(a.order, f)
			if obj := a.info.Defs[decl.Name]; obj != nil {
				a.funcs[obj] = f
			}
		}
	}
}

func (f *function) collectParams(a *analysis) {
	i := 0
	for _, field := range f.decl.Type.Params.List {
		typ := types.ExprString(field.Type)
		names := field.Names
		if len(names) == 0 {
			names = []*ast.Ident{ast.NewIdent("_")}
		}
		for _, name := range names {
			if obj := a.info.Defs[name]; obj != nil {
				f.params[obj] = i
			}
			if i == 0 && typ == "realm" {
				f.out.Crossing = true
			} else {
				elem := field.Type
				ellipsis, variadic := elem.(*ast.Ellipsis)
				if variadic {
					elem = ellipsis.Elt
				}
				f.out.Params = append(f.out.Params, Param{
					Name: name.Name, Type: types.ExprString(elem), Variadic: variadic,
					Kind: a.kind(elem), Imports: a.imports(elem),
				})
			}
			i++
		}
	}
}

// kind classifies a parameter type; see Param.Kind.
func (a *analysis) kind(e ast.Expr) string {
	t := a.typeOf(e)
	if t == nil {
		switch e.(type) {
		case *ast.ArrayType:
			return "slice"
		case *ast.MapType:
			return "map"
		case *ast.StarExpr:
			return "pointer"
		}
		return "imported"
	}
	switch types.ExprString(e) {
	case "address", "realm":
		return types.ExprString(e)
	}
	switch u := t.Underlying().(type) {
	case *types.Basic:
		switch info := u.Info(); {
		case info&types.IsUnsigned != 0:
			return "uint"
		case info&types.IsInteger != 0:
			return "int"
		case info&types.IsFloat != 0:
			return "float"
		case info&types.IsBoolean != 0:
			return "bool"
		}
		return "string"
	case *types.Slice:
		return "slice"
	case *types.Map:
		return "map"
	case *types.Pointer:
		return "pointer"
	case *types.Struct:
		return "struct"
	case *types.Signature:
		return "func"
	case *types.Interface:
		return "interface"
	}
	return "imported"
}

// imports lists the packages a type expression mentions.
func (a *analysis) imports(e ast.Expr) []Import {
	var out []Import
	ast.Inspect(e, func(n ast.Node) bool {
		if id, ok := n.(*ast.Ident); ok {
			if path, ok := a.qualifier(id); ok {
				out = append(out, Import{Name: id.Name, Path: path})
			}
		}
		return true
	})
	return out
}

func hasDirective(doc *ast.CommentGroup, directive string) bool {
	if doc == nil {
		return false
	}
	for _, c := range doc.List {
		if strings.TrimSpace(c.Text) == directive {
			return true
		}
	}
	return false
}

// size measures how much is known, to detect the fixpoint.
func (a *analysis) size() int {
	n := 0
	for _, f := range a.order {
		n += len(f.writes) + len(f.money) + len(f.cross) + len(f.returns) + len(f.guards) +
			len(f.argChecks) + len(f.predicate) + len(f.returnsID)
		for _, b := range []bool{f.predCaller, f.panics, f.scoped, f.userOnly, f.originAuth} {
			if b {
				n++
			}
		}
	}
	return n
}

func (a *analysis) pos(n ast.Node) string {
	p := a.fset.Position(n.Pos())
	return fmt.Sprintf("%s:%d", p.Filename, p.Line)
}

// global returns the package variable an object is, if it is one.
func (a *analysis) global(obj types.Object) (*types.Var, bool) {
	v, ok := obj.(*types.Var)
	return v, ok && !v.IsField() && v.Parent() == a.types.Scope()
}

func (a *analysis) obj(id *ast.Ident) types.Object {
	if o := a.info.Uses[id]; o != nil {
		return o
	}
	return a.info.Defs[id]
}

// qualifier returns the import path if e is a package name.
func (a *analysis) qualifier(e ast.Expr) (string, bool) {
	if id, ok := e.(*ast.Ident); ok {
		if pn, ok := a.info.Uses[id].(*types.PkgName); ok {
			return pn.Imported().Path(), true
		}
	}
	return "", false
}

// callee returns the local function a call runs, and its receiver expression.
func (a *analysis) callee(call *ast.CallExpr) (*function, ast.Expr) {
	switch fun := ast.Unparen(call.Fun).(type) {
	case *ast.Ident:
		return a.funcs[a.info.Uses[fun]], nil
	case *ast.SelectorExpr:
		if sel := a.info.Selections[fun]; sel != nil {
			return a.funcs[sel.Obj()], fun.X
		}
	}
	return nil, nil
}

// typeOf returns an expression's type, or nil when it comes from an import.
func (a *analysis) typeOf(e ast.Expr) types.Type {
	t := a.info.TypeOf(e)
	if t == nil || t == types.Typ[types.Invalid] {
		return nil
	}
	return t
}

func (a *analysis) isConversion(call *ast.CallExpr) bool {
	tv, ok := a.info.Types[call.Fun]
	return ok && tv.IsType() && len(call.Args) == 1
}

// isCross reports whether a call's first argument is cross(...).
func isCross(args []ast.Expr) bool {
	if len(args) == 0 {
		return false
	}
	call, ok := ast.Unparen(args[0]).(*ast.CallExpr)
	if !ok {
		return false
	}
	id, ok := call.Fun.(*ast.Ident)
	return ok && id.Name == "cross"
}

func (a *analysis) state() []State {
	var out []State
	for _, file := range a.files {
		for _, d := range file.Decls {
			g, ok := d.(*ast.GenDecl)
			if !ok || g.Tok != token.VAR {
				continue
			}
			for _, s := range g.Specs {
				spec := s.(*ast.ValueSpec)
				for i, name := range spec.Names {
					if name.Name == "_" {
						continue
					}
					st := State{Name: name.Name, Pos: a.pos(name)}
					if spec.Type != nil {
						st.Type = types.ExprString(spec.Type)
					} else if i < len(spec.Values) {
						st.Type = initType(spec.Values[i])
					}
					out = append(out, st)
				}
			}
		}
	}
	return out
}

// initType describes a variable by its initialiser when it has no type.
func initType(e ast.Expr) string {
	switch e := e.(type) {
	case *ast.CallExpr:
		return types.ExprString(e.Fun) + "()"
	case *ast.UnaryExpr:
		if c, ok := e.X.(*ast.CompositeLit); ok && e.Op == token.AND {
			return "*" + types.ExprString(c.Type)
		}
	case *ast.CompositeLit:
		return types.ExprString(e.Type)
	}
	return ""
}

// finish turns the collected facts into the public, sorted form.
func (f *function) finish() {
	for what, s := range f.writes {
		if !strings.HasPrefix(what, "@") {
			f.out.Writes = append(f.out.Writes, s)
		}
	}
	for _, s := range f.money {
		f.out.Money = append(f.out.Money, s)
	}
	for _, c := range f.cross {
		f.out.CrossCalls = append(f.out.CrossCalls, c)
	}
	sort.Slice(f.out.Writes, func(i, j int) bool { return f.out.Writes[i].What < f.out.Writes[j].What })
	sort.Slice(f.out.Money, func(i, j int) bool { return f.out.Money[i].What < f.out.Money[j].What })
	sort.Slice(f.out.CrossCalls, func(i, j int) bool {
		a, b := f.out.CrossCalls[i], f.out.CrossCalls[j]
		return a.Path+"."+a.Func < b.Path+"."+b.Func
	})

	f.out.UserOnly = f.userOnly
	f.out.Auth = AuthNone
	if f.scoped {
		f.out.Auth = AuthScoped
	}
	if len(f.guards) > 0 {
		f.out.Auth = AuthGuarded
		f.out.SilentGuard = true
	}
	for _, g := range f.guards {
		f.out.Guards = append(f.out.Guards, g.site)
		f.out.SilentGuard = f.out.SilentGuard && g.silent
		if f.out.Principal == "" && g.principal != "" {
			f.out.Principal, f.out.PrincipalKind = g.principal, g.kind
		}
	}
}
