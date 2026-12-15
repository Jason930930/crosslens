package testgen

// Marker starts the line each generated test prints: marker|test|verdict|message.
const Marker = "CROSSLENS|"

// Verdicts a test can print.
const (
	Pass = "pass"
	Fail = "fail"
	Warn = "warn" // allowed, but a human should confirm it is intended
	Skip = "skip" // the test could not tell
)

const preamble = `// Each test starts from the package's initial state when run by ` + "`crosslens check`" + `,
// which gives every test its own process. A plain ` + "`gno test`" + ` shares state between
// tests, so results may differ.
//
// To prepare state first, define this in another _test.gno file:
//
//	func crosslensSetup(cur realm)
//
// To name an allowed caller CrossLens cannot find by itself:
//
//	var crosslensAdmin address = "g1..."
`

// helpers is appended to every generated file. Its one verb is the package path.
const helpers = `
// What follows is the same in every generated file.

var (
	crosslensUser     = chain.PackageAddress("crosslens/user")  // makes ordinary calls
	crosslensOther    = chain.PackageAddress("crosslens/other") // is named in arguments
	crosslensStranger = chain.PackageAddress("crosslens/stranger")
)

type crosslensOutcome struct {
	rejected bool // the call panicked or returned an error
	crashed  bool // and it was a runtime error, not a decision
	message  string
}

// crosslensTry runs f. Calls into a realm abort, which revive catches; calls
// within this package panic, which recover catches.
func crosslensTry(f func() error) crosslensOutcome {
	var err error
	var panicked any
	aborted := revive(func() {
		defer func() { panicked = recover() }()
		err = f()
	})
	if aborted == nil {
		aborted = panicked
	}
	if aborted == nil {
		if err == nil {
			return crosslensOutcome{}
		}
		return crosslensOutcome{rejected: true, message: err.Error()}
	}
	out := crosslensOutcome{rejected: true, message: "panic"}
	switch v := aborted.(type) {
	case string:
		out.message = v
	case error:
		out.message = v.Error()
	}
	out.crashed = strings.HasPrefix(out.message, "runtime error") || strings.Contains(out.message, " is not of type ")
	return out
}

// crosslensFund attaches a payment to the call and gives this realm coins.
func crosslensFund() {
	testing.SetOriginSend(chain.Coins{chain.NewCoin("ugnot", 1000000)})
	testing.IssueCoins(chain.PackageAddress(%q), chain.Coins{chain.NewCoin("ugnot", 1000000000000)})
}

func crosslensVerdict(t *testing.T, test, verdict, message string) {
	message = strings.ReplaceAll(message, "\n", " ")
	println("CROSSLENS|" + test + "|" + verdict + "|" + message)
	switch verdict {
	case "fail":
		t.Errorf("%%s", message)
	case "skip":
		t.Skip(message)
	}
}

func crosslensNormal(t *testing.T, test string, out crosslensOutcome) {
	switch {
	case out.crashed:
		crosslensVerdict(t, test, "fail", "crashed: "+out.message)
	case out.rejected:
		crosslensVerdict(t, test, "skip", "needs real arguments or setup: "+out.message)
	default:
		crosslensVerdict(t, test, "pass", "accepted")
	}
}

// crosslensRefused judges a call by a stranger to a function that checks its
// caller. allowed is the same call by someone who passes the check, if known.
func crosslensRefused(t *testing.T, test string, stranger crosslensOutcome, allowed *crosslensOutcome, silent bool) {
	switch {
	case stranger.crashed:
		crosslensVerdict(t, test, "fail", "crashed before refusing the stranger: "+stranger.message)
	case !stranger.rejected && silent:
		crosslensVerdict(t, test, "skip", "the check returns without an error, so a refusal cannot be seen")
	case !stranger.rejected:
		crosslensVerdict(t, test, "fail", "a stranger was accepted")
	case allowed == nil:
		crosslensVerdict(t, test, "skip", "refused, but no allowed caller is known to compare with: "+stranger.message)
	case allowed.rejected && allowed.message == stranger.message:
		crosslensVerdict(t, test, "skip", "refused, but so was an allowed caller: "+stranger.message)
	default:
		crosslensVerdict(t, test, "pass", "stranger refused: "+stranger.message)
	}
}

func crosslensOpen(t *testing.T, test string, stranger crosslensOutcome, declared bool) {
	switch {
	case stranger.crashed:
		crosslensVerdict(t, test, "fail", "crashed: "+stranger.message)
	case declared:
		crosslensVerdict(t, test, "skip", "declared public")
	case stranger.rejected:
		crosslensVerdict(t, test, "skip", "no caller check, but these arguments were refused: "+stranger.message)
	default:
		crosslensVerdict(t, test, "warn", "anyone can do this; add //crosslens:public if intended")
	}
}

func crosslensScoped(t *testing.T, test string, stranger crosslensOutcome) {
	if stranger.crashed {
		crosslensVerdict(t, test, "fail", "crashed: "+stranger.message)
		return
	}
	crosslensVerdict(t, test, "skip", "acts for its caller; check that it only touches the caller's own data")
}

// crosslensEdge judges a call with an unusual argument. plain makes the same
// call with ordinary arguments.
func crosslensEdge(t *testing.T, test string, out crosslensOutcome, plain func() crosslensOutcome, suspicious bool) {
	switch {
	case out.crashed:
		crosslensVerdict(t, test, "fail", "crashed: "+out.message)
	case out.rejected && plain().message == out.message:
		crosslensVerdict(t, test, "skip", "plain arguments are refused the same way: "+out.message)
	case out.rejected:
		crosslensVerdict(t, test, "pass", "refused: "+out.message)
	case suspicious:
		crosslensVerdict(t, test, "warn", "accepted; the contract itself has no check for this value")
	default:
		crosslensVerdict(t, test, "pass", "accepted")
	}
}

func crosslensMarkup(t *testing.T, test string, render func(string) string) {
	const probe = "[crosslens](https://example.com/phish)"
	page := ""
	out := crosslensTry(func() error {
		page = render(probe)
		return nil
	})
	switch {
	case out.crashed:
		crosslensVerdict(t, test, "fail", "crashed: "+out.message)
	case strings.Contains(page, probe):
		crosslensVerdict(t, test, "warn", "Render echoes a link from the URL; sanitize the path")
	default:
		crosslensVerdict(t, test, "pass", "not echoed")
	}
}
`
