package analyzer

import (
	"go/ast"
	"go/token"
	"go/types"
	"regexp"
	"strings"
)

// walker examines one function body.
type walker struct {
	*analysis
	f       *function
	from    map[types.Object]origins // what local variables may point into
	ident   map[types.Object]string  // locals holding a caller identity
	verdict map[types.Object]*check  // locals holding the result of a caller check
	handed  map[types.Object]bool    // realm parameters other than cur
}

func (a *analysis) examine(f *function) {
	w := &walker{analysis: a, f: f,
		from: map[types.Object]origins{}, ident: map[types.Object]string{}, verdict: map[types.Object]*check{}, handed: map[types.Object]bool{}}
	if r := f.decl.Recv; r != nil && len(r.List[0].Names) > 0 {
		if obj := a.info.Defs[r.List[0].Names[0]]; obj != nil {
			w.from[obj] = origins{recvOrigin: true}
		}
	}
	for obj, i := range f.params {
		if !isBasic(obj.Type()) {
			w.from[obj] = origins{paramOrigin(i): true}
		}
		if t := obj.Type().String(); t == "string" || strings.HasSuffix(t, ".address") {
			w.ident[obj] = paramOrigin(i)
		}
		// In "func F(_ int, rlm realm)" rlm is the calling realm itself.
		if i > 0 && strings.HasSuffix(obj.Type().String(), ".realm") {
			w.ident[obj] = "realm"
			w.handed[obj] = true
		}
	}
	// A local can be used above the assignment that matters (in loops), so
	// settle them first.
	for i := 0; i < 4; i++ {
		ast.Inspect(f.decl.Body, w.locals)
	}
	ast.Inspect(f.decl.Body, w.effects)
	w.findGuards()
	f.panics = endsInPanic(f.decl.Body)
}

func isBasic(t types.Type) bool {
	if t == nil || t == types.Typ[types.Invalid] {
		return false
	}
	_, ok := t.Underlying().(*types.Basic)
	return ok
}

// locals records what local variables hold.
func (w *walker) locals(n ast.Node) bool {
	switch n := n.(type) {
	case *ast.AssignStmt:
		if n.Tok != token.ASSIGN && n.Tok != token.DEFINE {
			return true
		}
		for i, lhs := range n.Lhs {
			rhs := n.Rhs[0]
			if len(n.Rhs) == len(n.Lhs) {
				rhs = n.Rhs[i]
			}
			w.bind(lhs, rhs)
		}
	case *ast.ValueSpec:
		for i, name := range n.Names {
			if len(n.Values) == len(n.Names) {
				w.bind(name, n.Values[i])
			} else if len(n.Values) == 1 {
				w.bind(name, n.Values[0])
			}
		}
	case *ast.RangeStmt:
		if n.Value != nil {
			w.point(n.Value, w.origins(n.X))
		}
	case *ast.CallExpr:
		// Iterating over state hands its elements to the callback.
		sel, ok := n.Fun.(*ast.SelectorExpr)
		if !ok {
			return true
		}
		if f, _ := w.callee(n); f != nil {
			return true
		}
		from := w.origins(sel.X)
		for _, arg := range n.Args {
			if lit, ok := arg.(*ast.FuncLit); ok {
				for _, field := range lit.Type.Params.List {
					for _, name := range field.Names {
						w.point(name, from)
					}
				}
			}
		}
	}
	return true
}

func (w *walker) bind(lhs, rhs ast.Expr) {
	id, ok := lhs.(*ast.Ident)
	if !ok {
		return
	}
	obj := w.obj(id)
	if obj == nil {
		return
	}
	if _, isGlobal := w.global(obj); isGlobal {
		return
	}
	if !w.copies(rhs) {
		w.point(lhs, w.origins(rhs))
	}
	if kind := w.identity(rhs); kind != "" {
		w.ident[obj] = kind
	} else if c := w.lookup(rhs); c != nil {
		w.verdict[obj] = c
	}
}

// copies reports whether evaluating e yields a fresh struct value. go/types
// cannot tell when the operand comes from an import.
func (w *walker) copies(e ast.Expr) bool {
	switch e := ast.Unparen(e).(type) {
	case *ast.StarExpr:
		return true
	case *ast.TypeAssertExpr:
		if e.Type != nil {
			if t := w.typeOf(e.Type); t != nil {
				_, isStruct := t.Underlying().(*types.Struct)
				return isStruct
			}
		}
	}
	return false
}

func (w *walker) point(e ast.Expr, from origins) {
	id, ok := e.(*ast.Ident)
	if !ok || len(from) == 0 {
		return
	}
	obj := w.obj(id)
	if obj == nil || isBasic(obj.Type()) {
		return
	}
	if w.from[obj] == nil {
		w.from[obj] = origins{}
	}
	for o := range from {
		w.from[obj][o] = true
	}
}

// origins returns the long-lived memory e may point into.
func (w *walker) origins(e ast.Expr) origins {
	switch e := e.(type) {
	case *ast.Ident:
		obj := w.obj(e)
		if v, ok := w.global(obj); ok {
			return origins{v.Name(): true}
		}
		return w.from[obj]
	case *ast.ParenExpr:
		return w.origins(e.X)
	case *ast.SelectorExpr:
		if _, ok := w.qualifier(e.X); ok {
			return nil
		}
		return w.origins(e.X)
	case *ast.IndexExpr:
		return w.origins(e.X)
	case *ast.SliceExpr:
		return w.origins(e.X)
	case *ast.StarExpr:
		return w.origins(e.X)
	case *ast.TypeAssertExpr:
		return w.origins(e.X)
	case *ast.UnaryExpr:
		if e.Op == token.AND {
			return w.origins(e.X)
		}
	case *ast.CallExpr:
		return w.callOrigins(e)
	}
	return nil
}

func (w *walker) callOrigins(e *ast.CallExpr) origins {
	if isBasic(w.typeOf(e)) {
		return nil // the result is a plain copy
	}
	if w.isConversion(e) {
		return w.origins(e.Args[0])
	}
	if id, ok := e.Fun.(*ast.Ident); ok && id.Name == "append" && len(e.Args) > 0 {
		return w.origins(e.Args[0])
	}
	if f, recv := w.callee(e); f != nil {
		out := origins{}
		for o := range f.returns {
			for r := range w.resolve(o, recv, e.Args) {
				out[r] = true
			}
		}
		return out
	}
	// A method of an imported type: assume it hands out what it holds, as
	// containers do.
	if sel, ok := e.Fun.(*ast.SelectorExpr); ok {
		if _, imported := w.qualifier(sel.X); !imported {
			return w.origins(sel.X)
		}
	}
	return nil
}

// resolve maps a callee's origin to the caller's point of view.
func (w *walker) resolve(o string, recv ast.Expr, args []ast.Expr) origins {
	if !strings.HasPrefix(o, "@") {
		return origins{o: true}
	}
	if o == recvOrigin {
		if recv == nil {
			return nil
		}
		return w.origins(recv)
	}
	for i, arg := range args {
		if o == paramOrigin(i) {
			return w.origins(arg)
		}
	}
	return nil
}

// target returns what an assignment to lhs changes beyond local variables.
func (w *walker) target(lhs ast.Expr) origins {
	byRef := false
	for e := lhs; ; {
		switch x := e.(type) {
		case *ast.Ident:
			if _, ok := w.global(w.obj(x)); ok || byRef {
				return w.origins(lhs)
			}
			return nil // changes a local copy
		case *ast.ParenExpr:
			e = x.X
		case *ast.SelectorExpr:
			byRef = byRef || isRef(w.typeOf(x.X))
			e = x.X
		case *ast.IndexExpr:
			byRef = byRef || isRef(w.typeOf(x.X))
			e = x.X
		case *ast.StarExpr:
			byRef = true
			e = x.X
		default:
			return w.origins(lhs)
		}
	}
}

// isRef reports whether writing through a value of type t reaches shared
// memory. Unknown types are assumed to.
func isRef(t types.Type) bool {
	if t == nil {
		return true
	}
	switch t.Underlying().(type) {
	case *types.Pointer, *types.Slice, *types.Map:
		return true
	}
	return false
}

func (w *walker) write(to origins, n ast.Node, via string) {
	for o := range to {
		if _, ok := w.f.writes[o]; !ok {
			w.f.writes[o] = Site{What: o, Pos: w.pos(n), Via: via}
		}
	}
}

func (w *walker) moves(what string, n ast.Node) {
	if _, ok := w.f.money[what]; !ok {
		w.f.money[what] = Site{What: what, Pos: w.pos(n)}
	}
}

// mutatorRE matches method names that, by convention, change their receiver.
// They decide for imported types, whose source is not loaded.
var mutatorRE = regexp.MustCompile(`^(Set|Add|Remove|Delete|Del|Push|Pop|Insert|Append|Prepend|Put|Mint|Burn|Transfer|SafeTransfer|Approve|Register|Unregister|Update|Upsert|Clear|Reset|Next|TryNext|Increment|Decrement|Drop|Grant|Revoke|Create|Pause|Unpause|Enqueue|Dequeue|Swap|Replace)([A-Z0-9]|$)`)

var tokenOps = map[string]bool{
	"Transfer": true, "TransferFrom": true, "SafeTransferFrom": true, "Mint": true, "Burn": true, "SafeMint": true,
}

// effects records writes, money movements and calls to other realms.
func (w *walker) effects(n ast.Node) bool {
	switch n := n.(type) {
	case *ast.AssignStmt:
		if n.Tok != token.DEFINE {
			for _, lhs := range n.Lhs {
				w.write(w.target(lhs), n, "")
			}
		}
	case *ast.IncDecStmt:
		w.write(w.target(n.X), n, "")
	case *ast.ReturnStmt:
		for i, res := range n.Results {
			if !isBasic(w.typeOf(res)) {
				for o := range w.origins(res) {
					w.f.returns[o] = true
				}
			}
			if kind := w.identity(res); i == 0 && kind != "" && !strings.HasPrefix(kind, "@") {
				w.f.returnsID = kind
			}
		}
	case *ast.CallExpr:
		return w.call(n)
	}
	return true
}

func (w *walker) call(n *ast.CallExpr) bool {
	if id, ok := n.Fun.(*ast.Ident); ok && len(n.Args) > 0 {
		switch id.Name {
		case "delete", "copy", "clear":
			w.write(w.origins(n.Args[0]), n, "")
		}
	}
	if f, recv := w.callee(n); f != nil {
		w.absorb(n, f, recv)
		return true
	}
	if kind := w.identity(n); kind != "" && !strings.HasPrefix(kind, "@") {
		w.f.scoped = true
	}
	sel, ok := n.Fun.(*ast.SelectorExpr)
	if !ok {
		return true
	}
	name := sel.Sel.Name
	if strings.HasPrefix(name, "IsUser") && w.identity(sel.X) != "" {
		return false // asks what kind of caller, not which one
	}
	path, imported := w.qualifier(sel.X)
	otherRealm := strings.Contains(path, "/r/")
	switch {
	case path == "chain" && name == "Emit":
		return false // events describe a call, they do not affect it
	case strings.HasPrefix(path, "chain/runtime") && name == "AssertOriginCall":
		w.f.userOnly = true
	case name == "OriginSend":
		w.moves(CoinsIn, n)
	case name == "SendCoins":
		w.moves(CoinsOut, n)
	case name == "IssueCoin":
		w.moves(CoinMint, n)
	case name == "RemoveCoin":
		w.moves(CoinBurn, n)
	case tokenOps[name] && (!imported || otherRealm):
		w.moves(TokenOp, n)
	}
	if otherRealm {
		key := path + "." + name
		if _, ok := w.f.cross[key]; !ok {
			w.f.cross[key] = CrossCall{Path: path, Func: name, Switch: isCross(n.Args), Pos: w.pos(n)}
		}
	}
	if !imported && mutatorRE.MatchString(name) {
		w.write(w.origins(sel.X), n, "")
	}
	// Handing over a live realm value lets the library read the caller from it.
	if path != "chain/banker" && !isCross(n.Args) {
		for _, arg := range n.Args {
			if w.isRealm(arg) {
				w.f.scoped = true
			}
		}
	}
	return true
}

// absorb adds what a local callee does to the calling function.
func (w *walker) absorb(n *ast.CallExpr, f *function, recv ast.Expr) {
	deepest := func(via string) string {
		if via != "" {
			return via
		}
		return f.out.FullName()
	}
	for o, s := range f.writes {
		w.write(w.resolve(o, recv, n.Args), n, deepest(s.Via))
	}
	for k, s := range f.money {
		if _, ok := w.f.money[k]; !ok {
			s.Via = deepest(s.Via)
			w.f.money[k] = s
		}
	}
	for k, c := range f.cross {
		if _, ok := w.f.cross[k]; !ok {
			c.Via = deepest(c.Via)
			w.f.cross[k] = c
		}
	}
	if isCross(n.Args) {
		return // the callee sees this realm as its caller, not ours
	}
	w.f.scoped = w.f.scoped || f.scoped
	w.f.userOnly = w.f.userOnly || f.userOnly
	if f.returnsBool() {
		return // a predicate informs its caller, it refuses nobody
	}
	for _, g := range f.guards {
		if !g.silent && (!g.handed || w.handsOver(n)) {
			w.guard(g)
			w.f.originAuth = w.f.originAuth || f.originAuth
		}
	}
}

// handsOver reports whether a call passes on a realm this function was handed,
// rather than its own.
func (w *walker) handsOver(n *ast.CallExpr) bool {
	for _, arg := range n.Args {
		if id, ok := arg.(*ast.Ident); ok && w.handed[w.obj(id)] {
			return true
		}
	}
	return false
}

func (w *walker) isRealm(e ast.Expr) bool {
	t := w.typeOf(e)
	return t != nil && strings.HasSuffix(t.String(), ".realm")
}
