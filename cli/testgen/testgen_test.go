package testgen

import (
	"go/parser"
	"go/token"
	"strings"
	"testing"

	"crosslens/cli/analyzer"
	"crosslens/cli/source"
)

func generate(t *testing.T, files map[string]string) *Suite {
	t.Helper()
	src := &source.Package{Path: "gno.land/r/test/shop", Files: files}
	r, err := analyzer.Analyze(src)
	if err != nil {
		t.Fatal(err)
	}
	s, err := Generate(src, r)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := parser.ParseFile(token.NewFileSet(), "x.gno", s.Source, 0); err != nil {
		t.Fatal(err)
	}
	return s
}

func has(t *testing.T, s *Suite, want ...string) {
	t.Helper()
	for _, w := range want {
		if !strings.Contains(s.Source, w) {
			t.Errorf("missing %q in\n%s", w, s.Source)
		}
	}
}

const shop = `package shop

import "gno.land/p/nt/grc20/v0"

type Color string

var (
	owner address
	price int64
)

func SetPrice(cur realm, amount int64) {
	if cur.Previous().Address() != owner { panic("no") }
	price = amount
}
func Buy(cur realm, c Color) (int, error) { price++; return 0, nil }
func Price() int64 { return price }
func Use(cur realm, t *grc20.Token) { price = 1 }
func Render(path string) string { return path }
`

func TestGenerate(t *testing.T) {
	s := generate(t, map[string]string{"shop.gno": shop})
	has(t, s,
		"SetPrice(cross(cur), 1)",
		"testing.SetRealm(testing.NewUserRealm(crosslensStranger))",
		"testing.SetRealm(testing.NewUserRealm(address(owner)))",
		"crosslensRefused(t, \"TestCrossLens_SetPrice_Unauthorized\", stranger, &allowed, false)",
		"SetPrice(cross(cur), -1)",
		"crosslensEdge(t, \"TestCrossLens_SetPrice_Edge_amount_negative\", out, func() crosslensOutcome {",
		"\t}, true)",
		"_, err := Buy(cross(cur), \"demo\")",
		"Color(strings.Repeat(",
		"crosslensOpen(t, \"TestCrossLens_Buy_Unauthorized\", stranger, false)",
		"crosslensMarkup(",
	)
	if strings.Contains(s.Source, "TestCrossLens_Price_Unauthorized") {
		t.Error("a getter has nothing to protect")
	}
	if strings.Contains(s.Source, "grc20") {
		t.Error("imports of skipped functions must not be emitted")
	}
	if len(s.Skipped) != 1 || s.Skipped[0] != (Skipped{"Use", "needs a *grc20.Token"}) {
		t.Errorf("skipped %v", s.Skipped)
	}
	seen := map[string]bool{}
	for _, c := range s.Cases {
		if seen[c.Test] {
			t.Errorf("duplicate test %s", c.Test)
		}
		seen[c.Test] = true
		has(t, s, "func "+c.Test+"(cur realm, t *testing.T)")
	}
}

func TestAuthorHooks(t *testing.T) {
	s := generate(t, map[string]string{"shop.gno": shop, "setup_test.gno": "package shop\n\nvar crosslensAdmin address = \"g1x\"\n\nfunc crosslensSetup(cur realm) {}\n"})
	has(t, s, "\tcrosslensSetup(cur)\n", "testing.NewUserRealm(crosslensAdmin)")

	// The generated file mentions both names in its comments.
	s = generate(t, map[string]string{"shop.gno": shop, source.GeneratedTest: s.Source})
	if strings.Contains(s.Source, "\tcrosslensSetup(cur)\n") {
		t.Error("a previous generated file does not define the hooks")
	}
}
