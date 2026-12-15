package analyzer

import (
	"go/ast"
	"go/token"
	"go/types"
	"regexp"
	"strings"
)

// guard is a place where a function refuses some callers.
type guard struct {
	site      Site
	principal string
	kind      string // "address" or "pkgpath"
	silent    bool   // refuses by returning without an error
	handed    bool   // checks a realm parameter itself, not the one before it
}

// check is a condition on an identity: the caller's, or a parameter's when
// subject is an "@i" origin.
type check struct {
	subject   string
	passes    bool // the condition holds for callers who pass
	principal string
	kind      string
	node      ast.Expr
}

func isParam(subject string) bool { return strings.HasPrefix(subject, "@") }

func (w *walker) guard(g guard) {
	for _, have := range w.f.guards {
		if have.site.What == g.site.What {
			return
		}
	}
	w.f.guards = append(w.f.guards, g)
}

// identity says whether e evaluates to who is calling: "realm", "address",
// "pkgpath", or "@i" when e is parameter i and could be one.
func (w *walker) identity(e ast.Expr) string {
	switch e := e.(type) {
	case *ast.ParenExpr:
		return w.identity(e.X)
	case *ast.Ident:
		return w.ident[w.obj(e)]
	case *ast.CallExpr:
		if w.isConversion(e) {
			return w.identity(e.Args[0])
		}
		if f, _ := w.callee(e); f != nil {
			if isCross(e.Args) {
				return ""
			}
			return f.returnsID
		}
		sel, ok := e.Fun.(*ast.SelectorExpr)
		if !ok {
			return ""
		}
		if path, ok := w.qualifier(sel.X); ok {
			if strings.HasPrefix(path, "chain/runtime") {
				switch sel.Sel.Name {
				case "PreviousRealm":
					return "realm"
				case "OriginCaller":
					return "address"
				}
			}
			return ""
		}
		if sel.Sel.Name == "Previous" && len(e.Args) == 0 {
			return "realm"
		}
		kind := w.identity(sel.X)
		if kind == "" {
			return ""
		}
		switch sel.Sel.Name {
		case "Address":
			return "address"
		case "PkgPath":
			return "pkgpath"
		case "String":
			return kind
		}
	}
	return ""
}

// lookup describes a value computed from an identity, such as
// admins.Has(caller), members[caller] or isOwner(caller).
func (w *walker) lookup(e ast.Expr) *check {
	switch e := e.(type) {
	case *ast.ParenExpr:
		return w.lookup(e.X)
	case *ast.TypeAssertExpr:
		return w.lookup(e.X)
	case *ast.Ident:
		return w.verdict[w.obj(e)]
	case *ast.IndexExpr:
		if id := w.identity(e.Index); id != "" {
			return &check{subject: id, passes: true, node: e}
		}
	case *ast.BinaryExpr:
		if e.Op == token.EQL || e.Op == token.NEQ {
			return w.compare(e)
		}
	case *ast.CallExpr:
		return w.lookupCall(e)
	}
	return nil
}

func (w *walker) lookupCall(e *ast.CallExpr) *check {
	if w.isConversion(e) || isCross(e.Args) {
		return nil
	}
	f, _ := w.callee(e)
	if f != nil && f.predCaller {
		return &check{subject: "caller", passes: true, node: e}
	}
	for i, arg := range e.Args {
		id := w.identity(arg)
		if id == "" {
			continue
		}
		if f != nil && !f.predicate[i] && len(f.returns) == 0 {
			continue // does not say anything about the identity
		}
		c := &check{subject: id, passes: true, node: e}
		if sel, ok := e.Fun.(*ast.SelectorExpr); ok && sel.Sel.Name == "OwnedBy" {
			if _, imported := w.qualifier(sel.X); !imported {
				c.principal, c.kind = w.static(sel.X, ".Owner()"), "address"
			}
		}
		return c
	}
	return nil
}

// compare describes "identity == other" and "identity != other".
func (w *walker) compare(e *ast.BinaryExpr) *check {
	id, other := w.identity(e.X), e.Y
	otherID := w.identity(e.Y)
	if id == "" || isParam(id) && otherID != "" && !isParam(otherID) {
		id, other, otherID = otherID, e.X, id
	}
	switch {
	case id == "" || isEmpty(other):
		return nil
	case isParam(id) && otherID != "":
		return nil // compares two arguments
	case !isParam(id) && otherID != "" && !isParam(otherID):
		w.f.userOnly = true // previous realm against transaction origin
		return nil
	}
	c := &check{subject: id, passes: e.Op == token.EQL, kind: "address", node: e, principal: w.static(other, "")}
	if id == "pkgpath" {
		c.kind = "pkgpath"
	}
	return c
}

func isEmpty(e ast.Expr) bool {
	switch e := e.(type) {
	case *ast.BasicLit:
		return e.Value == `""` || e.Value == "``"
	case *ast.CallExpr:
		return len(e.Args) == 1 && isEmpty(e.Args[0])
	case *ast.Ident:
		return e.Name == "nil"
	}
	return false
}

// static returns e+suffix as source text if a test in the same package could
// evaluate it: it may use package-level names only, and no imports.
func (w *walker) static(e ast.Expr, suffix string) string {
	ok := true
	ast.Inspect(e, func(n ast.Node) bool {
		id, isIdent := n.(*ast.Ident)
		if !isIdent {
			return ok
		}
		switch obj := w.obj(id).(type) {
		case *types.PkgName:
			ok = false
		case *types.Var:
			ok = ok && (obj.IsField() || obj.Parent() == w.types.Scope())
		case *types.Func:
			if f := w.funcs[obj]; f != nil && f.out.Crossing {
				ok = false
			}
		}
		return ok
	})
	if !ok {
		return ""
	}
	return types.ExprString(e) + suffix
}

// checks splits a condition into what it says about identities.
func (w *walker) checks(cond ast.Expr, negated bool) []check {
	switch e := cond.(type) {
	case *ast.ParenExpr:
		return w.checks(e.X, negated)
	case *ast.UnaryExpr:
		if e.Op == token.NOT {
			return w.checks(e.X, !negated)
		}
		return nil
	case *ast.BinaryExpr:
		switch e.Op {
		case token.LAND, token.LOR:
			return append(w.checks(e.X, negated), w.checks(e.Y, negated)...)
		case token.EQL, token.NEQ:
			equal := (e.Op == token.EQL) != negated
			x, y := e.X, e.Y
			if constName(x) != "" {
				x, y = y, x
			}
			switch constName(y) {
			case "nil":
				c := w.lookup(x)
				if c == nil {
					return nil
				}
				// A nil error passes; a nil record does not.
				out := *c
				out.passes = equal == isError(w.typeOf(x), x)
				return []check{out}
			case "true":
				return w.checks(x, !equal)
			case "false":
				return w.checks(x, equal)
			}
		}
	case *ast.CallExpr:
		sel, ok := e.Fun.(*ast.SelectorExpr)
		if ok && strings.HasPrefix(sel.Sel.Name, "IsUser") && w.identity(sel.X) != "" {
			w.f.userOnly = true
			return nil
		}
	}
	if c := w.lookup(cond); c != nil {
		out := *c
		out.passes = c.passes != negated
		return []check{out}
	}
	return nil
}

func constName(e ast.Expr) string {
	if id, ok := e.(*ast.Ident); ok && (id.Name == "nil" || id.Name == "true" || id.Name == "false") {
		return id.Name
	}
	return ""
}

func isError(t types.Type, e ast.Expr) bool {
	if t != nil {
		return t.String() == "error"
	}
	id, ok := e.(*ast.Ident)
	return ok && strings.HasPrefix(strings.ToLower(id.Name), "err")
}

// assertRE matches library methods that refuse the caller themselves.
var assertRE = regexp.MustCompile(`^(Assert|Must|Require|Only|Ensure|Enforce)|ByPrevious$|ByCurrent$|OnAuthList$`)

// findGuards looks for the ways a function refuses a caller.
func (w *walker) findGuards() {
	ast.Inspect(w.f.decl.Body, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.IfStmt:
			w.branch(n.Cond, n.Body.List, n.Else)
		case *ast.SwitchStmt:
			if n.Tag != nil {
				return true
			}
			for _, s := range n.Body.List {
				c := s.(*ast.CaseClause)
				for _, cond := range c.List {
					w.branch(cond, c.Body, nil)
				}
			}
		case *ast.ReturnStmt:
			for _, res := range n.Results {
				for _, c := range w.checks(res, false) {
					w.predicate(c)
				}
			}
		case *ast.CallExpr:
			w.assertion(n)
		}
		return true
	})
}

// branch decides whether an if statement refuses callers.
func (w *walker) branch(cond ast.Expr, then []ast.Stmt, els ast.Stmt) {
	thenRefuses, thenLoud := w.refuses(then)
	elseRefuses, elseLoud := false, false
	if els != nil {
		elseRefuses, elseLoud = w.refuses([]ast.Stmt{els})
	} else if n := len(then); n > 0 {
		// "if allowed { ...; return }; panic(...)"
		if _, returns := then[n-1].(*ast.ReturnStmt); returns {
			list := w.f.decl.Body.List
			_, elseLoud = w.refuses(list[len(list)-1:])
			elseRefuses = elseLoud
		}
	}
	for _, c := range w.checks(cond, false) {
		refuses, loud := thenRefuses, thenLoud
		if c.passes {
			refuses, loud = elseRefuses, elseLoud
		}
		if w.f.returnsBool() {
			w.predicate(c)
		} else if refuses {
			w.refuse(c, !loud)
		}
	}
}

// refuse records a check that stops the function.
func (w *walker) refuse(c check, silent bool) {
	if isParam(c.subject) {
		for _, i := range w.f.params {
			if c.subject == paramOrigin(i) && w.f.argChecks[i] == nil && !silent {
				w.f.argChecks[i] = &c
			}
		}
		return
	}
	handed := false
	ast.Inspect(c.node, func(n ast.Node) bool {
		if sel, ok := n.(*ast.SelectorExpr); ok && sel.Sel.Name == "Previous" {
			return false
		}
		if id, ok := n.(*ast.Ident); ok {
			handed = handed || w.handed[w.obj(id)]
			if id.Name == "OriginCaller" || w.fromOrigin(id) {
				w.f.originAuth = true
			}
		}
		return true
	})
	w.guard(guard{
		site:      Site{What: types.ExprString(c.node), Pos: w.pos(c.node)},
		principal: c.principal, kind: c.kind, silent: silent, handed: handed,
	})
}

// fromOrigin reports whether a local was assigned from OriginCaller().
func (w *walker) fromOrigin(id *ast.Ident) bool {
	obj := w.obj(id)
	if obj == nil || w.ident[obj] != "address" {
		return false
	}
	found := false
	ast.Inspect(w.f.decl.Body, func(n ast.Node) bool {
		as, ok := n.(*ast.AssignStmt)
		if !ok || len(as.Lhs) != len(as.Rhs) {
			return true
		}
		for i, lhs := range as.Lhs {
			if l, ok := lhs.(*ast.Ident); ok && w.obj(l) == obj {
				found = found || strings.Contains(types.ExprString(as.Rhs[i]), "OriginCaller()")
			}
		}
		return true
	})
	return found
}

func (w *walker) predicate(c check) {
	if !w.f.returnsBool() {
		return
	}
	if !isParam(c.subject) {
		w.f.predCaller = true
		return
	}
	for _, i := range w.f.params {
		if c.subject == paramOrigin(i) {
			w.f.predicate[i] = true
		}
	}
}

func (f *function) returnsBool() bool {
	res := f.decl.Type.Results
	if res == nil || len(res.List) != 1 {
		return false
	}
	id, ok := res.List[0].Type.(*ast.Ident)
	return ok && id.Name == "bool"
}

// assertion recognises calls that refuse the caller themselves, such as
// assertAdmin(caller) or Ownable.AssertOwnedBy(caller).
func (w *walker) assertion(n *ast.CallExpr) {
	if isCross(n.Args) {
		return
	}
	if f, _ := w.callee(n); f != nil {
		for i, arg := range n.Args {
			if k, id := f.argChecks[i], w.identity(arg); k != nil && id != "" {
				w.refuse(check{subject: id, node: n, principal: k.principal, kind: k.kind}, false)
			}
		}
		return
	}
	sel, ok := n.Fun.(*ast.SelectorExpr)
	if !ok || !assertRE.MatchString(sel.Sel.Name) {
		return
	}
	c := check{node: n, kind: "address"}
	if _, imported := w.qualifier(sel.X); !imported && strings.Contains(sel.Sel.Name, "Owned") {
		c.principal = w.static(sel.X, ".Owner()")
	}
	for _, arg := range n.Args {
		if c.subject = w.identity(arg); c.subject != "" {
			break
		}
		if w.isRealm(arg) {
			c.subject = "caller"
			break
		}
	}
	if c.subject == "" && strings.Contains(sel.Sel.Name, "Previous") {
		c.subject = "caller"
	}
	if c.subject != "" {
		w.refuse(c, false)
	}
}

// refuses reports whether a block ends the function early, and whether the
// caller can tell (a panic or an error, rather than a bare return).
func (w *walker) refuses(list []ast.Stmt) (refuses, loud bool) {
	for _, s := range list {
		ast.Inspect(s, func(n ast.Node) bool {
			switch n := n.(type) {
			case *ast.FuncLit:
				return false
			case *ast.ReturnStmt:
				refuses = true
				if k := len(n.Results); k > 0 && w.f.out.ReturnsErr && constName(n.Results[k-1]) != "nil" {
					loud = true
				}
			case *ast.CallExpr:
				id, _ := n.Fun.(*ast.Ident)
				f, _ := w.callee(n)
				if id != nil && id.Name == "panic" || f != nil && f.panics {
					refuses, loud = true, true
				}
			}
			return true
		})
	}
	return refuses, loud
}

func endsInPanic(body *ast.BlockStmt) bool {
	if len(body.List) == 0 {
		return false
	}
	s, ok := body.List[len(body.List)-1].(*ast.ExprStmt)
	if !ok {
		return false
	}
	call, ok := s.X.(*ast.CallExpr)
	if !ok {
		return false
	}
	id, ok := call.Fun.(*ast.Ident)
	return ok && id.Name == "panic"
}
