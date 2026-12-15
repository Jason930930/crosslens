// Package graph renders an analysis as a Mermaid flowchart and as text.
package graph

import (
	"fmt"
	"strings"

	"crosslens/cli/analyzer"
)

// Mermaid draws who can reach which state, coins and realms:
// caller -> entry point -> effect. Entry points without effects are left out.
func Mermaid(r *analyzer.Report) string {
	var b strings.Builder
	b.WriteString("flowchart LR\n")

	ids := map[string]string{}
	id := func(kind, name string) string {
		key := kind + " " + name
		if ids[key] == "" {
			ids[key] = fmt.Sprintf("%s%d", kind, len(ids))
		}
		return ids[key]
	}

	var funcs, state, money, realms, edges []string
	seen := map[string]bool{}
	node := func(list *[]string, def string) {
		if !seen[def] {
			seen[def] = true
			*list = append(*list, def)
		}
	}
	callers := map[string]bool{}
	readers := 0
	for _, f := range r.Functions {
		if !f.Entry() {
			continue
		}
		if len(f.Writes) == 0 && len(f.Money) == 0 && len(f.CrossCalls) == 0 {
			readers++
			continue
		}
		fn := id("f", f.Name)
		name := f.Name
		if !f.Crossing {
			name += " (not crossing)"
		}
		node(&funcs, fmt.Sprintf("%s[\"%s\"]:::%s", fn, escape(name), class(f)))

		who, how := "anyone", ""
		switch f.Auth {
		case analyzer.AuthGuarded:
			who, how = "allowed", guardText(f)
		case analyzer.AuthScoped:
			how = "acts as itself"
		}
		callers[who] = true
		if how != "" {
			edges = append(edges, fmt.Sprintf("%s -->|\"%s\"| %s", who, escape(how), fn))
		} else {
			edges = append(edges, fmt.Sprintf("%s --> %s", who, fn))
		}

		for _, w := range f.Writes {
			s := id("s", w.What)
			node(&state, fmt.Sprintf("%s[(\"%s\")]:::state", s, escape(w.What)))
			edges = append(edges, fmt.Sprintf("%s -->|writes| %s", fn, s))
		}
		for _, m := range f.Money {
			c := id("m", m.What)
			node(&money, fmt.Sprintf("%s{{\"%s\"}}:::money", c, escape(m.What)))
			edges = append(edges, fmt.Sprintf("%s ==> %s", fn, c))
		}
		for _, c := range f.CrossCalls {
			x := id("x", c.Path)
			node(&realms, fmt.Sprintf("%s[[\"%s\"]]:::realm", x, escape(strings.TrimPrefix(c.Path, "gno.land"))))
			label := c.Func
			if c.Switch {
				label += ", as this realm"
			}
			edges = append(edges, fmt.Sprintf("%s -.->|\"%s\"| %s", fn, escape(label), x))
		}
	}

	if callers["anyone"] {
		b.WriteString("  anyone([\"Anyone\"]):::anyone\n")
	}
	if callers["allowed"] {
		b.WriteString("  allowed([\"Allowed callers\"]):::allowed\n")
	}
	group := func(name, title string, nodes []string) {
		if len(nodes) == 0 {
			return
		}
		fmt.Fprintf(&b, "  subgraph %s[\"%s\"]\n", name, escape(title))
		for _, n := range nodes {
			b.WriteString("    " + n + "\n")
		}
		b.WriteString("  end\n")
	}
	title := strings.TrimPrefix(r.Path, "gno.land")
	if readers > 0 {
		title += fmt.Sprintf(" (+%d read-only)", readers)
	}
	if len(funcs) == 0 {
		funcs = []string{"none[\"No entry point changes anything\"]"}
	}
	group("entry", title, funcs)
	group("stateGroup", "State", state)
	group("moneyGroup", "Value", money)
	group("realmGroup", "Other realms", realms)
	for _, e := range edges {
		b.WriteString("  " + e + "\n")
	}
	b.WriteString(`  classDef open fill:#fde2e1,stroke:#c0392b,color:#5b1a13
  classDef scoped fill:#fff4d6,stroke:#b7791f,color:#4a3208
  classDef guarded fill:#dff3e4,stroke:#2f855a,color:#173d29
  classDef public fill:#e8ecf1,stroke:#64748b,color:#1f2937
  classDef state fill:#e1ecfb,stroke:#2b6cb0,color:#12304f
  classDef money fill:#efe3fb,stroke:#6b46c1,color:#2f1a5c
  classDef realm fill:#f3f4f6,stroke:#4b5563,color:#1f2937
  classDef anyone fill:#ffffff,stroke:#c0392b,color:#5b1a13
  classDef allowed fill:#ffffff,stroke:#2f855a,color:#173d29
`)
	return b.String()
}

func class(f *analyzer.Func) string {
	switch {
	case f.Open():
		return "open"
	case f.Auth == analyzer.AuthGuarded:
		return "guarded"
	case f.Auth == analyzer.AuthScoped:
		return "scoped"
	}
	return "public"
}

func guardText(f *analyzer.Func) string {
	if f.Principal != "" {
		return "only " + f.Principal
	}
	return "if " + f.Guards[0].What
}

// escape makes s safe inside a quoted Mermaid label.
func escape(s string) string {
	if r := []rune(s); len(r) > 60 {
		s = string(r[:57]) + "..."
	}
	return strings.NewReplacer(`"`, "#quot;", "<", "#lt;", ">", "#gt;", "\n", " ").Replace(s)
}

// Text renders the analysis for a terminal.
func Text(r *analyzer.Report) string {
	var b strings.Builder
	c := r.Counts()
	fmt.Fprintf(&b, "%s\nsource %s\n\n", r.Path, r.Hash)
	fmt.Fprintf(&b, "%d exported functions, %d crossing. %d change state, %d move value, %d open to anyone.\n\n",
		c.Functions, c.Crossing, c.Writers, c.Movers, c.Open)

	for _, f := range r.Functions {
		if !f.Entry() {
			continue
		}
		fmt.Fprintf(&b, "%-9s %s  (%s)\n", label(f), f.Name, f.Pos)
		if f.Auth == analyzer.AuthGuarded {
			fmt.Fprintf(&b, "            %s\n", guardText(f))
		}
		for _, w := range f.Writes {
			fmt.Fprintf(&b, "            writes %s%s\n", w.What, via(w.Via))
		}
		for _, m := range f.Money {
			fmt.Fprintf(&b, "            %s%s\n", m.What, via(m.Via))
		}
		for _, x := range f.CrossCalls {
			verb := "reads"
			if x.Switch {
				verb = "crosses into"
			}
			fmt.Fprintf(&b, "            %s %s.%s%s\n", verb, x.Path, x.Func, via(x.Via))
		}
	}
	if len(r.Notes) > 0 {
		b.WriteString("\nLook at these:\n")
		for _, n := range r.Notes {
			name := n.Func
			if name != "" {
				name += ": "
			}
			fmt.Fprintf(&b, "  %s  %s%s [%s]\n", n.Pos, name, n.Text, n.Rule)
		}
	}
	return b.String()
}

func via(name string) string {
	if name == "" {
		return ""
	}
	return " via " + name
}

func label(f *analyzer.Func) string {
	switch {
	case f.Open():
		return "OPEN"
	case len(f.Writes) == 0 && !f.MovesValue():
		return "read"
	case f.Public:
		return "public"
	}
	return string(f.Auth)
}
