package main

import (
	"fmt"
	"strings"

	"crosslens/cli/analyzer"
	"crosslens/cli/graph"
	"crosslens/cli/publisher"
	"crosslens/cli/runner"
	"crosslens/cli/testgen"
)

// checkup is the full result of one check.
type checkup struct {
	Submission publisher.Submission `json:"submission"`
	Analysis   *analyzer.Report     `json:"analysis"`
	Results    []runner.Result      `json:"results"`
	Skipped    []testgen.Skipped    `json:"skipped,omitempty"`
	Own        runner.Own           `json:"ownTests"`
}

func newCheckup(r *analyzer.Report, suite *testgen.Suite, results []runner.Result, own runner.Own) *checkup {
	c := &checkup{Analysis: r, Results: results, Skipped: suite.Skipped, Own: own}
	c.Submission = publisher.Submission{Target: r.Path, Hash: r.Hash, Counts: r.Counts(),
		Passed: c.count(testgen.Pass), Total: c.count(testgen.Pass) + c.count(testgen.Fail)}
	return c
}

func (c *checkup) count(verdict string) int {
	n := 0
	for _, r := range c.Results {
		if r.Verdict == verdict {
			n++
		}
	}
	return n
}

func (c *checkup) summary() string {
	s := fmt.Sprintf("%d of %d judged tests passed, %d warnings, %d could not tell.",
		c.Submission.Passed, c.Submission.Total, c.count(testgen.Warn), c.count(testgen.Skip))
	if c.Own != (runner.Own{}) {
		s += fmt.Sprintf(" The package's own tests: %d passed, %d failed.", c.Own.Passed, c.Own.Failed)
	}
	return s
}

func (c *checkup) text() string {
	var b strings.Builder
	b.WriteString("\nGenerated tests:\n")
	for _, r := range c.Results {
		name := r.Func + " " + r.Kind
		if r.Label != "" {
			name = r.Func + " with " + r.Label
		}
		fmt.Fprintf(&b, "  %-4s  %s: %s\n", r.Verdict, name, r.Message)
	}
	for _, s := range c.Skipped {
		fmt.Fprintf(&b, "  none  %s: %s\n", s.Func, s.Reason)
	}
	b.WriteString("\n" + c.summary() + "\n")
	return b.String()
}

// markdown is the report people share.
func (c *checkup) markdown() string {
	var b strings.Builder
	n := c.Submission.Counts
	fmt.Fprintf(&b, "# CrossLens checkup of `%s`\n\n", c.Submission.Target)
	fmt.Fprintf(&b, "%s\n\n", c.summary())
	fmt.Fprintf(&b, "| Exported functions | Crossing | Change state | Move value | Open to anyone |\n|---|---|---|---|---|\n| %d | %d | %d | %d | %d |\n\n",
		n.Functions, n.Crossing, n.Writers, n.Movers, n.Open)
	fmt.Fprintf(&b, "Source hash `%s`\n\n## Who can do what\n\n```mermaid\n%s```\n", c.Submission.Hash, graph.Mermaid(c.Analysis))

	if len(c.Analysis.Notes) > 0 {
		b.WriteString("\n## Look at these\n\n| Where | What | Rule |\n|---|---|---|\n")
		for _, n := range c.Analysis.Notes {
			text := n.Text
			if n.Func != "" {
				text = "`" + n.Func + "`: " + text
			}
			fmt.Fprintf(&b, "| %s | %s | %s |\n", n.Pos, cell(text), n.Rule)
		}
	}

	b.WriteString("\n## Generated tests\n\n| Function | Normal call | Stranger | Edge cases |\n|---|---|---|---|\n")
	for _, f := range c.Analysis.Functions {
		if !f.Entry() {
			continue
		}
		var normal, stranger string
		var edges []string
		for _, r := range c.Results {
			if r.Func != f.Name {
				continue
			}
			switch text := icon(r.Verdict) + " " + r.Message; r.Kind {
			case testgen.Normal:
				normal = text
			case testgen.Unauthorized:
				stranger = text
			default:
				edges = append(edges, icon(r.Verdict)+" "+r.Label)
			}
		}
		for _, s := range c.Skipped {
			if s.Func == f.Name {
				normal = "not generated: " + s.Reason
			}
		}
		fmt.Fprintf(&b, "| `%s` | %s | %s | %s |\n", f.Name, cell(normal), cell(stranger), cell(strings.Join(edges, ", ")))
	}
	b.WriteString("\n✅ passed, ❌ failed, ⚠️ allowed but worth confirming, ➖ the test could not tell.\n")
	return b.String()
}

func icon(verdict string) string {
	switch verdict {
	case testgen.Pass:
		return "✅"
	case testgen.Fail:
		return "❌"
	case testgen.Warn:
		return "⚠️"
	}
	return "➖"
}

func cell(s string) string {
	if s == "" {
		return "-"
	}
	if r := []rune(s); len(r) > 300 {
		s = string(r[:297]) + "..."
	}
	return strings.NewReplacer("|", "\\|", "\n", " ", "<", "&lt;").Replace(s)
}
