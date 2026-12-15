// Command crosslens checks a Gno package before it goes to mainnet.
package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"crosslens/cli/analyzer"
	"crosslens/cli/graph"
	"crosslens/cli/publisher"
	"crosslens/cli/runner"
	"crosslens/cli/source"
	"crosslens/cli/testgen"
)

const usage = `CrossLens checks a Gno package before it goes to mainnet.

  crosslens analyze <package>   who can change state, move coins, call other realms
  crosslens gentest <dir>       write adversarial tests to ` + source.GeneratedTest + `
  crosslens check   <package>   analyze, generate tests, run them, write a report
  crosslens publish <report>    submit a check's JSON report to the CrossLens realm
  crosslens verify  <path>      compare a published report with the on-chain source

<package> is a directory or an on-chain path such as gno.land/r/demo/counter.
Run "crosslens <command> -h" for its flags.
`

// errFailed means the command worked and the package did not pass.
var errFailed = errors.New("checks failed")

func main() {
	if len(os.Args) < 2 {
		fmt.Fprint(os.Stderr, usage)
		os.Exit(2)
	}
	commands := map[string]func([]string) error{
		"analyze": analyze, "gentest": gentest, "check": check, "publish": publish, "verify": verify,
	}
	run, ok := commands[os.Args[1]]
	if !ok {
		fmt.Fprint(os.Stderr, usage)
		os.Exit(2)
	}
	switch err := run(os.Args[2:]); {
	case errors.Is(err, errFailed):
		os.Exit(1)
	case err != nil:
		fmt.Fprintln(os.Stderr, "crosslens:", err)
		os.Exit(2)
	}
}

// parse accepts flags before and after the single argument.
func parse(fs *flag.FlagSet, args []string, what string) (string, error) {
	var rest []string
	for len(args) > 0 {
		if err := fs.Parse(args); err != nil {
			os.Exit(2) // flag has printed the problem
		}
		if args = fs.Args(); len(args) > 0 {
			rest, args = append(rest, args[0]), args[1:]
		}
	}
	if len(rest) != 1 {
		return "", fmt.Errorf("%s needs exactly one %s", fs.Name(), what)
	}
	return rest[0], nil
}

func networkFlag(fs *flag.FlagSet) func() (publisher.Network, error) {
	name := fs.String("network", "mainnet", "mainnet, onyx (testnet) or local")
	return func() (publisher.Network, error) {
		n, ok := publisher.Networks[*name]
		if !ok {
			return n, fmt.Errorf("unknown network %q", *name)
		}
		return n, nil
	}
}

// open loads and analyses a package.
func open(target string, network func() (publisher.Network, error)) (*source.Package, *analyzer.Report, error) {
	n, err := network()
	if err != nil {
		return nil, nil, err
	}
	pkg, err := source.Load(target, n.RPC)
	if err != nil {
		return nil, nil, err
	}
	r, err := analyzer.Analyze(pkg)
	return pkg, r, err
}

func analyze(args []string) error {
	fs := flag.NewFlagSet("analyze", flag.ExitOnError)
	format := fs.String("format", "text", "text, mermaid or json")
	network := networkFlag(fs)
	target, err := parse(fs, args, "package")
	if err != nil {
		return err
	}
	_, r, err := open(target, network)
	if err != nil {
		return err
	}
	switch *format {
	case "text":
		fmt.Print(graph.Text(r))
	case "mermaid":
		fmt.Print(graph.Mermaid(r))
	case "json":
		return printJSON(r)
	default:
		return fmt.Errorf("unknown format %q", *format)
	}
	return nil
}

func gentest(args []string) error {
	fs := flag.NewFlagSet("gentest", flag.ExitOnError)
	dir, err := parse(fs, args, "directory")
	if err != nil {
		return err
	}
	if source.IsRemote(dir) {
		return errors.New("gentest writes into a directory; use check for an on-chain package")
	}
	pkg, r, err := open(dir, func() (publisher.Network, error) { return publisher.Network{}, nil })
	if err != nil {
		return err
	}
	suite, err := testgen.Generate(pkg, r)
	if err != nil {
		return err
	}
	file := filepath.Join(dir, source.GeneratedTest)
	if err := os.WriteFile(file, []byte(suite.Source), 0o644); err != nil {
		return err
	}
	fmt.Printf("%d tests written to %s\n", len(suite.Cases), file)
	for _, s := range suite.Skipped {
		fmt.Printf("  no test for %s: %s\n", s.Func, s.Reason)
	}
	return nil
}

func check(args []string) error {
	fs := flag.NewFlagSet("check", flag.ExitOnError)
	gno := fs.String("gno", "gno", "gno binary")
	jobs := fs.Int("jobs", max(1, runtime.NumCPU()/2), "tests to run at a time")
	timeout := fs.Duration("timeout", 2*time.Minute, "limit for each test")
	jsonFile := fs.String("json", "", "write the report `file` that publish needs")
	mdFile := fs.String("md", "", "write a Markdown report with the diagram to `file`")
	network := networkFlag(fs)
	target, err := parse(fs, args, "package")
	if err != nil {
		return err
	}
	pkg, r, err := open(target, network)
	if err != nil {
		return err
	}
	suite, err := testgen.Generate(pkg, r)
	if err != nil {
		return err
	}

	dir := pkg.Dir
	if dir == "" {
		if dir, err = os.MkdirTemp("", "crosslens-"); err != nil {
			return err
		}
		defer os.RemoveAll(dir)
		if err := pkg.WriteTo(dir); err != nil {
			return err
		}
	}
	if err := os.WriteFile(filepath.Join(dir, source.GeneratedTest), []byte(suite.Source), 0o644); err != nil {
		return err
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	opt := runner.Options{Gno: *gno, Jobs: *jobs, Timeout: *timeout}
	if st, err := os.Stderr.Stat(); err == nil && st.Mode()&os.ModeCharDevice != 0 {
		opt.Progress = func(done, total int) {
			fmt.Fprintf(os.Stderr, "\rrunning generated tests %d/%d", done, total)
			if done == total {
				fmt.Fprint(os.Stderr, "\r\033[K")
			}
		}
	}
	results, err := runner.Run(ctx, dir, suite.Cases, opt)
	if err != nil {
		return err
	}
	own, _, err := runner.RunOwn(ctx, dir, pkg, opt)
	if err != nil {
		return err
	}

	rep := newCheckup(r, suite, results, own)
	fmt.Print(graph.Text(r))
	fmt.Print(rep.text())
	if *jsonFile != "" {
		b, err := json.MarshalIndent(rep, "", "  ")
		if err != nil {
			return err
		}
		if err := os.WriteFile(*jsonFile, append(b, '\n'), 0o644); err != nil {
			return err
		}
	}
	if *mdFile != "" {
		if err := os.WriteFile(*mdFile, []byte(rep.markdown()), 0o644); err != nil {
			return err
		}
	}
	if rep.Submission.Passed < rep.Submission.Total || own.Failed > 0 {
		return errFailed
	}
	return nil
}

func publish(args []string) error {
	fs := flag.NewFlagSet("publish", flag.ExitOnError)
	realm := fs.String("realm", "", "path of the CrossLens realm (required)")
	key := fs.String("key", "", "gnokey key name (required)")
	gnokey := fs.String("gnokey", "gnokey", "gnokey binary")
	broadcast := fs.Bool("broadcast", false, "send the transaction instead of simulating it")
	network := networkFlag(fs)
	file, err := parse(fs, args, "report file")
	if err != nil {
		return err
	}
	if *realm == "" || *key == "" {
		return errors.New("publish needs -realm and -key")
	}
	n, err := network()
	if err != nil {
		return err
	}
	b, err := os.ReadFile(file)
	if err != nil {
		return err
	}
	var rep checkup
	if err := json.Unmarshal(b, &rep); err != nil || rep.Submission.Target == "" {
		return fmt.Errorf("%s is not a report written by crosslens check -json", file)
	}
	cmd := publisher.Command(rep.Submission, *realm, *key, n, *broadcast)
	fmt.Printf("%s %s\n\n", *gnokey, strings.Join(cmd, " "))
	if err := publisher.Send(*gnokey, cmd); err != nil {
		return fmt.Errorf("gnokey: %w", err)
	}
	if *broadcast {
		fmt.Printf("\n%s%s:%s\n", n.Web, strings.TrimPrefix(*realm, "gno.land"), rep.Submission.Target)
	} else {
		fmt.Println("\nSimulation only, nothing was sent. Add -broadcast to publish.")
	}
	return nil
}

func verify(args []string) error {
	fs := flag.NewFlagSet("verify", flag.ExitOnError)
	realm := fs.String("realm", "", "path of the CrossLens realm (required)")
	submitter := fs.String("submitter", "", "address that signed the report (default: the package author)")
	network := networkFlag(fs)
	target, err := parse(fs, args, "package path")
	if err != nil {
		return err
	}
	if !source.IsRemote(target) || *realm == "" {
		return errors.New("verify needs an on-chain package path and -realm")
	}
	if *submitter == "" {
		if *submitter = publisher.Author(target); *submitter == "" {
			return errors.New("the path does not name its author; pass -submitter")
		}
	}
	_, r, err := open(target, network)
	if err != nil {
		return err
	}
	n, err := network()
	if err != nil {
		return err
	}
	s, err := publisher.Fetch(*realm, target, *submitter, n)
	if err != nil {
		return err
	}
	if s == nil {
		return fmt.Errorf("%s has not published a report of %s", *submitter, target)
	}
	if diffs := publisher.Differences(s, r); len(diffs) > 0 {
		fmt.Printf("The report does not match the source on chain:\n  %s\n", strings.Join(diffs, "\n  "))
		return errFailed
	}
	fmt.Printf("The report matches the source on chain (%s).\n", r.Hash)
	fmt.Printf("It also claims %d of %d generated tests passed; run `crosslens check %s` to repeat them.\n", s.Passed, s.Total, target)
	return nil
}

func printJSON(v any) error {
	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "  ")
	return enc.Encode(v)
}
