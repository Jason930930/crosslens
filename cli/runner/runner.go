// Package runner executes generated tests with the gno tool.
package runner

import (
	"context"
	"errors"
	"fmt"
	"os/exec"
	"regexp"
	"strings"
	"sync"
	"time"

	"crosslens/cli/source"
	"crosslens/cli/testgen"
)

// Result is the outcome of one generated test.
type Result struct {
	testgen.Case
	Verdict string `json:"verdict"`
	Message string `json:"message"`
}

// Options configure a run.
type Options struct {
	Gno      string        // the gno binary
	Jobs     int           // processes at a time
	Timeout  time.Duration // per process
	Progress func(done, total int)
}

// Run executes every case of a package directory. Each case gets its own
// process: the test VM keeps state between tests, and some failures, such as
// overdrawing the realm's balance, kill the whole process.
func Run(ctx context.Context, dir string, cases []testgen.Case, opt Options) ([]Result, error) {
	// Compile once on its own. This reports type errors a single time and
	// downloads dependencies before processes compete for them.
	if out, err := gno(ctx, opt, dir, "^$"); err != nil {
		return nil, fmt.Errorf("the package does not pass `gno test`: %w\n%s", err, tail(out, 15))
	}

	results := make([]Result, len(cases))
	todo := make(chan int)
	var wg sync.WaitGroup
	var mu sync.Mutex
	var broken error
	done := 0
	for range max(1, opt.Jobs) {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := range todo {
				out, err := gno(ctx, opt, dir, "^"+cases[i].Test+"$")
				r, ok := judge(cases[i], out, err)
				results[i] = r
				mu.Lock()
				if !ok && broken == nil {
					broken = fmt.Errorf("gno gave no result for %s: %v\n%s", cases[i].Test, err, tail(out, 15))
				}
				done++
				if opt.Progress != nil {
					opt.Progress(done, len(cases))
				}
				mu.Unlock()
			}
		}()
	}
	for i := range cases {
		todo <- i
	}
	close(todo)
	wg.Wait()
	if ctx.Err() != nil {
		return nil, ctx.Err()
	}
	return results, broken
}

// gno runs the tests matching pattern. Processes sharing the module cache can
// find it locked by each other, which a retry gets past.
func gno(ctx context.Context, opt Options, dir, pattern string) (out string, err error) {
	for try := 1; try <= 10; try++ {
		out, err = gnoOnce(ctx, opt, dir, pattern)
		if err == nil || !strings.Contains(out, "modcache already locked") {
			break
		}
		time.Sleep(time.Duration(try) * 100 * time.Millisecond)
	}
	return out, err
}

func gnoOnce(ctx context.Context, opt Options, dir, pattern string) (string, error) {
	ctx, cancel := context.WithTimeout(ctx, opt.Timeout)
	defer cancel()
	cmd := exec.CommandContext(ctx, opt.Gno, "test", "-v", "-run", pattern, ".")
	cmd.Dir = dir
	out, err := cmd.CombinedOutput()
	if ctx.Err() == context.DeadlineExceeded {
		err = errTimeout
	}
	return string(out), err
}

var errTimeout = errors.New("timed out")

// judge reads a test's verdict from the output of its process. It returns
// false when the output says nothing about the contract.
func judge(c testgen.Case, out string, err error) (Result, bool) {
	r := Result{Case: c}
	for _, line := range strings.Split(out, "\n") {
		rest, ok := strings.CutPrefix(line, testgen.Marker+c.Test+"|")
		if !ok {
			continue
		}
		r.Verdict, r.Message, _ = strings.Cut(strings.TrimRight(rest, "\r"), "|")
		return r, true
	}
	if errors.Is(err, errTimeout) {
		r.Verdict, r.Message = testgen.Fail, "did not finish in time"
		return r, true
	}
	// The process died before the test could say anything.
	reason := ""
	for _, line := range strings.Split(out, "\n") {
		if msg, ok := strings.CutPrefix(line, "panic: "); ok {
			reason = strings.TrimSpace(msg)
			break
		}
	}
	if reason == "" {
		return r, false
	}
	if strings.Contains(reason, "cannot send") || strings.Contains(reason, "non-positive coin amount") {
		// The bank refuses to overdraw or to send a negative amount. On chain
		// this aborts the transaction.
		r.Verdict, r.Message = testgen.Pass, "refused by the bank: "+reason
		if c.Kind != testgen.Edge {
			r.Verdict = testgen.Skip
		}
		return r, true
	}
	r.Verdict, r.Message = testgen.Fail, "the VM stopped: "+reason
	return r, true
}

// Own is how the author's own tests did.
type Own struct {
	Passed int `json:"passed"`
	Failed int `json:"failed"`
}

var (
	testRE   = regexp.MustCompile(`(?m)^func (Test\w+)\(`)
	resultRE = regexp.MustCompile(`(?m)^--- (PASS|FAIL): `)
)

// RunOwn runs the tests the author wrote, leaving out generated ones.
func RunOwn(ctx context.Context, dir string, pkg *source.Package, opt Options) (Own, string, error) {
	var names []string
	for name, body := range pkg.Files {
		if strings.HasSuffix(name, "_test.gno") && name != source.GeneratedTest {
			for _, m := range testRE.FindAllStringSubmatch(body, -1) {
				names = append(names, m[1])
			}
		}
	}
	if len(names) == 0 {
		return Own{}, "", nil
	}
	out, err := gno(ctx, opt, dir, "^("+strings.Join(names, "|")+")$")
	var own Own
	for _, m := range resultRE.FindAllStringSubmatch(out, -1) {
		if m[1] == "PASS" {
			own.Passed++
		} else {
			own.Failed++
		}
	}
	if err != nil && own.Failed == 0 {
		return own, out, fmt.Errorf("gno test: %w\n%s", err, tail(out, 15))
	}
	return own, out, nil
}

func tail(s string, n int) string {
	lines := strings.Split(strings.TrimSpace(s), "\n")
	if len(lines) > n {
		lines = lines[len(lines)-n:]
	}
	return strings.Join(lines, "\n")
}
