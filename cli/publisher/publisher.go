// Package publisher writes checkups to the CrossLens realm and reads them back.
package publisher

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"strconv"
	"strings"

	"crosslens/cli/analyzer"
	"crosslens/cli/source"
)

// Network is a chain a checkup can be published to.
type Network struct{ RPC, ChainID, Web string }

// Networks by name.
var Networks = map[string]Network{
	"mainnet": {"https://rpc.gno.land:443", "gnoland-1", "https://gno.land"},
	"onyx":    {"https://rpc.onyx.testnets.gno.land:443", "onyx-1", "https://onyx.testnets.gno.land"},
	"local":   {"tcp://127.0.0.1:26657", "dev", "http://127.0.0.1:8888"},
}

// Submission is what goes on chain.
type Submission struct {
	Target string `json:"target"`
	Hash   string `json:"hash"`
	analyzer.Counts
	Passed int `json:"passed"`
	Total  int `json:"total"`
}

// Command builds the gnokey arguments that submit s to realm.
func Command(s Submission, realm, key string, n Network, broadcast bool) []string {
	simulate := "only"
	if broadcast {
		simulate = "test"
	}
	args := []string{"maketx", "call", "-pkgpath", realm, "-func", "SubmitReport"}
	for _, a := range []string{
		s.Target, s.Hash, strconv.Itoa(s.Functions), strconv.Itoa(s.Crossing), strconv.Itoa(s.Writers),
		strconv.Itoa(s.Movers), strconv.Itoa(s.Open), strconv.Itoa(s.Passed), strconv.Itoa(s.Total),
	} {
		args = append(args, "-args", a)
	}
	return append(args, "-gas-fee", "20000ugnot", "-gas-wanted", "20000000",
		"-remote", n.RPC, "-chainid", n.ChainID, "-simulate", simulate, key)
}

// Send runs gnokey attached to the terminal, so that it asks for the key's
// password itself.
func Send(gnokey string, args []string) error {
	cmd := exec.Command(gnokey, args...)
	cmd.Stdin, cmd.Stdout, cmd.Stderr = os.Stdin, os.Stdout, os.Stderr
	return cmd.Run()
}

// Author is the address whose namespace a package lives in, or "".
func Author(target string) string {
	parts := strings.Split(target, "/")
	if len(parts) > 2 && strings.HasPrefix(parts[2], "g1") && len(parts[2]) == 40 {
		return parts[2]
	}
	return ""
}

// Fetch reads submitter's report of target from the realm.
func Fetch(realm, target, submitter string, n Network) (*Submission, error) {
	out, err := source.Query(n.RPC, "vm/qeval", fmt.Sprintf("%s.GetReport(%q, %q)", realm, target, submitter))
	if err != nil {
		return nil, err
	}
	return parseReport(out)
}

// parseReport decodes a qeval answer, such as ("{\"target\":...}" string).
func parseReport(out string) (*Submission, error) {
	quoted, ok := strings.CutPrefix(strings.TrimSpace(out), "(")
	quoted, ok2 := strings.CutSuffix(quoted, " string)")
	if !ok || !ok2 {
		return nil, fmt.Errorf("unexpected answer %q", out)
	}
	text, err := strconv.Unquote(quoted)
	if err != nil {
		return nil, fmt.Errorf("unexpected answer %q", out)
	}
	if text == "" {
		return nil, nil
	}
	var s Submission
	if err := json.Unmarshal([]byte(text), &s); err != nil {
		return nil, err
	}
	return &s, nil
}

// Differences compares a published report with a fresh analysis.
func Differences(s *Submission, r *analyzer.Report) []string {
	var out []string
	diff := func(what string, claimed, found any) {
		if claimed != found {
			out = append(out, fmt.Sprintf("%s: report says %v, source gives %v", what, claimed, found))
		}
	}
	c := r.Counts()
	diff("source hash", s.Hash, r.Hash)
	diff("exported functions", s.Functions, c.Functions)
	diff("crossing functions", s.Crossing, c.Crossing)
	diff("functions changing state", s.Writers, c.Writers)
	diff("functions moving value", s.Movers, c.Movers)
	diff("open entry points", s.Open, c.Open)
	return out
}
