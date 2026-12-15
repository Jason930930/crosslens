package runner

import (
	"errors"
	"testing"

	"crosslens/cli/testgen"
)

func TestJudge(t *testing.T) {
	edge := testgen.Case{Test: "TestX", Kind: testgen.Edge}
	stranger := testgen.Case{Test: "TestX", Kind: testgen.Unauthorized}
	died := errors.New("exit status 2")
	for name, tc := range map[string]struct {
		c             testgen.Case
		out           string
		err           error
		verdict, text string
	}{
		"verdict":         {edge, "=== RUN\nCROSSLENS|TestX|pass|refused: a|b\nok\n", nil, "pass", "refused: a|b"},
		"overdraft":       {edge, "panic: source address g1 has 1ugnot; cannot send 5ugnot\ngoroutine 1", died, "pass", "refused by the bank: source address g1 has 1ugnot; cannot send 5ugnot"},
		"overdraft, who?": {stranger, "panic: source address g1 has ; cannot send 5ugnot\n", died, "skip", "refused by the bank: source address g1 has ; cannot send 5ugnot"},
		"negative send":   {edge, "panic: invalid result: non-positive coin amount: -1\n", died, "pass", "refused by the bank: invalid result: non-positive coin amount: -1"},
		"vm crash":        {edge, "panic: boom\n", died, "fail", "the VM stopped: boom"},
		"timeout":         {edge, "", errTimeout, "fail", "did not finish in time"},
	} {
		t.Run(name, func(t *testing.T) {
			if r, ok := judge(tc.c, tc.out, tc.err); !ok || r.Verdict != tc.verdict || r.Message != tc.text {
				t.Errorf("got %s %q", r.Verdict, r.Message)
			}
		})
	}
}

func TestToolTroubleIsNotTheContractsFault(t *testing.T) {
	c := testgen.Case{Test: "TestX", Kind: testgen.Edge}
	for _, out := range []string{"CROSSLENS|TestXY|pass|ok\n", "modcache already locked\nFAIL\n", ""} {
		if r, ok := judge(c, out, errors.New("exit status 1")); ok {
			t.Errorf("%q judged %s", out, r.Verdict)
		}
	}
}
