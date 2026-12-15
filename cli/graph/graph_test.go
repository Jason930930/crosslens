package graph

import (
	"strings"
	"testing"

	"crosslens/cli/analyzer"
)

func TestMermaid(t *testing.T) {
	r := &analyzer.Report{Path: "gno.land/r/a/b", Functions: []*analyzer.Func{
		{Name: "Open", Exported: true, Crossing: true, Auth: analyzer.AuthNone, Writes: []analyzer.Site{{What: "total"}}},
		{Name: "Set", Exported: true, Crossing: true, Auth: analyzer.AuthGuarded, Principal: `find("x")`,
			Guards: []analyzer.Site{{What: "g"}}, Writes: []analyzer.Site{{What: "total"}}, Money: []analyzer.Site{{What: analyzer.CoinsOut}}},
		{Name: "Get", Exported: true}, {Name: "hidden", Writes: []analyzer.Site{{What: "total"}}},
	}}
	got := Mermaid(r)
	for _, want := range []string{"anyone --> f0", `allowed -->|"only find(#quot;x#quot;)"|`, "(+1 read-only)", `:::open`, "==>"} {
		if !strings.Contains(got, want) {
			t.Errorf("missing %q in\n%s", want, got)
		}
	}
	if strings.Contains(got, "hidden") || strings.Count(got, `[("total")]`) != 1 {
		t.Errorf("unexpected nodes in\n%s", got)
	}
	if empty := Mermaid(&analyzer.Report{Path: "gno.land/p/a/b"}); !strings.Contains(empty, "No entry point") {
		t.Error(empty)
	}
}
