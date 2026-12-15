package analyzer

import (
	"fmt"
	"go/ast"
	"go/types"
	"sort"
	"strings"
)

// notes lists entry points anyone can use to change state or move value, and
// patterns the official Gno security guide warns about.
func (a *analysis) notes() []Note {
	var out []Note
	for _, f := range a.order {
		o := f.out
		note := func(rule, pos, format string, args ...any) {
			out = append(out, Note{Rule: rule, Func: o.FullName(), Pos: pos, Text: fmt.Sprintf(format, args...)})
		}
		if o.Open() {
			note("open-entry", o.Pos, "anyone can call this and it %s; no caller check found", effectText(o))
		}
		if o.Entry() && f.originAuth {
			note("origin-caller-auth", o.Guards[0].Pos, "authorises with OriginCaller, so any realm that the right person calls can act for them; use cur.Previous() unless that is intended")
		}
		if o.Entry() && !o.UserOnly {
			for _, m := range o.Money {
				if m.What == CoinsIn {
					note("payment-user-call", m.Pos, "reads OriginSend without requiring IsUserCall, so the payment may never have reached this realm")
				}
			}
		}
		if o.Crossing {
			ast.Inspect(f.decl.Body, func(n ast.Node) bool {
				if sel, ok := n.(*ast.SelectorExpr); ok && sel.Sel.Name == "PreviousRealm" {
					if path, ok := a.qualifier(sel.X); ok && strings.HasPrefix(path, "chain/runtime") {
						note("unsafe-previous-realm", a.pos(n), "uses PreviousRealm although it receives cur; use cur.Previous()")
					}
				}
				return true
			})
		}
		if v := a.leaks(f); v != "" {
			note("exported-pointer", o.Pos, "returns a live pointer into %s; other realms can change it through its methods", v)
		}
	}
	for _, s := range a.state() {
		if !ast.IsExported(s.Name) {
			continue
		}
		obj := a.types.Scope().Lookup(s.Name)
		if isContainer(s.Type) || obj != nil && a.hasMutators(obj.Type()) {
			out = append(out, Note{Rule: "exported-pointer", Pos: s.Pos,
				Text: s.Name + " is exported and has methods that change it; other realms can call them"})
		}
	}
	return out
}

func effectText(f *Func) string {
	var parts []string
	if len(f.Writes) > 0 {
		var names []string
		for _, w := range f.Writes {
			names = append(names, w.What)
		}
		parts = append(parts, "changes "+strings.Join(names, ", "))
	}
	for _, m := range f.Money {
		if m.What != CoinsIn {
			parts = append(parts, m.What)
		}
	}
	return strings.Join(parts, " and ")
}

// leaks names the state an exported function returns a mutable pointer into.
func (a *analysis) leaks(f *function) string {
	if !f.out.Entry() || f.decl.Type.Results == nil || len(f.guards) > 0 {
		return ""
	}
	var vars []string
	for v := range f.returns {
		if !isParam(v) {
			vars = append(vars, v)
		}
	}
	if len(vars) == 0 {
		return ""
	}
	sort.Strings(vars)
	for _, res := range f.decl.Type.Results.List {
		if isContainer(types.ExprString(res.Type)) || a.hasMutators(a.info.TypeOf(res.Type)) {
			return vars[0]
		}
	}
	return ""
}

// isContainer recognises the standard mutable trees by name.
func isContainer(typ string) bool {
	switch typ {
	case "*avl.Tree", "avl.Tree", "avl.NewTree()", "*bptree.BPTree", "bptree.BPTree", "bptree.NewBPTree32()", "bptree.NewBPTreeN()":
		return true
	}
	return false
}

// hasMutators reports whether t points to a local type with an unguarded
// exported method that writes to its receiver.
func (a *analysis) hasMutators(t types.Type) bool {
	ptr, ok := t.(*types.Pointer)
	if !ok {
		return false
	}
	named, ok := ptr.Elem().(*types.Named)
	if !ok {
		return false
	}
	for i := 0; i < named.NumMethods(); i++ {
		m := named.Method(i)
		if f := a.funcs[m]; f != nil && m.Exported() && len(f.guards) == 0 {
			if _, writes := f.writes[recvOrigin]; writes {
				return true
			}
		}
	}
	return false
}
