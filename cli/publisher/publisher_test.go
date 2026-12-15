package publisher

import (
	"slices"
	"strings"
	"testing"

	"crosslens/cli/analyzer"
)

var sub = Submission{Target: "gno.land/r/a/b", Hash: "ab", Counts: analyzer.Counts{Functions: 5, Crossing: 4, Writers: 3, Movers: 2, Open: 1}, Passed: 8, Total: 9}

func TestCommandOrderMatchesTheRealm(t *testing.T) {
	args := Command(sub, "gno.land/r/me/crosslens", "key", Networks["onyx"], false)
	var values []string
	for i, a := range args {
		if a == "-args" {
			values = append(values, args[i+1])
		}
	}
	if want := []string{"gno.land/r/a/b", "ab", "5", "4", "3", "2", "1", "8", "9"}; !slices.Equal(values, want) {
		t.Errorf("args %v", values)
	}
	if line := strings.Join(args, " "); !strings.Contains(line, "-simulate only") || !strings.Contains(line, "-chainid onyx-1") {
		t.Error(line)
	}
	if line := strings.Join(Command(sub, "r", "key", Networks["onyx"], true), " "); !strings.Contains(line, "-simulate test") {
		t.Error("broadcast must still simulate first: " + line)
	}
}

func TestParseReport(t *testing.T) {
	s, err := parseReport(`("{\"target\":\"gno.land/r/a/b\",\"submitter\":\"g1\",\"hash\":\"ab\",\"height\":7,\"functions\":5,\"crossing\":4,\"writers\":3,\"movers\":2,\"open\":1,\"passed\":8,\"total\":9}" string)` + "\n")
	if err != nil || *s != sub {
		t.Errorf("%+v %v", s, err)
	}
	if s, err := parseReport(`("" string)`); s != nil || err != nil {
		t.Errorf("no report: %v %v", s, err)
	}
	if _, err := parseReport("garbage"); err == nil {
		t.Error("garbage accepted")
	}
}

func TestDifferences(t *testing.T) {
	r := &analyzer.Report{Path: "gno.land/r/a/b", Hash: "cd"}
	s := Submission{Hash: "ab", Counts: analyzer.Counts{Open: 1}}
	if d := Differences(&s, r); len(d) != 2 {
		t.Errorf("%v", d)
	}
	if d := Differences(&Submission{Hash: "cd"}, r); d != nil {
		t.Errorf("%v", d)
	}
}

func TestAuthor(t *testing.T) {
	addr := "g1jg8mtutu9khhfwc4nxmuhcpftf0pajdhfvsqf5"
	if Author("gno.land/r/"+addr+"/x") != addr || Author("gno.land/r/demo/x") != "" {
		t.Error("only address namespaces name their author")
	}
}
