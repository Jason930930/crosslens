package analyzer

import (
	"slices"
	"strings"
	"testing"

	"crosslens/cli/source"
)

const header = `package vault

import (
	"chain"
	"chain/banker"
	"chain/runtime"
	"chain/runtime/unsafe"

	"gno.land/p/nt/avl/v0"
	"gno.land/p/nt/ownable/v0"
	"gno.land/r/demo/wugnot"
)

type Account struct{ Balance int64; Tags []string }

func (a *Account) Add(n int64)  { a.Balance += n }
func (a Account) Total() int64 { return a.Balance }

var (
	owner    address
	admins   = map[string]bool{}
	accounts = avl.NewTree()
	total    int64
	Ownable  = ownable.New()
)
`

func analyze(t *testing.T, body string) *Report {
	t.Helper()
	r, err := Analyze(&source.Package{Path: "gno.land/r/test/vault", Files: map[string]string{"vault.gno": header + body}})
	if err != nil {
		t.Fatal(err)
	}
	return r
}

func find(t *testing.T, r *Report, name string) *Func {
	t.Helper()
	for _, f := range r.Functions {
		if f.FullName() == name {
			return f
		}
	}
	t.Fatalf("no function %s", name)
	return nil
}

func writes(f *Func) string {
	var s []string
	for _, w := range f.Writes {
		s = append(s, w.What)
	}
	return strings.Join(s, ",")
}

func TestWrites(t *testing.T) {
	for name, tc := range map[string]struct{ body, want string }{
		"assignment":           {`func F(cur realm) { total = 1 }`, "total"},
		"increment":            {`func F(cur realm) { total++ }`, "total"},
		"map entry":            {`func F(cur realm, k string) { admins[k] = true }`, "admins"},
		"delete":               {`func F(cur realm, k string) { delete(admins, k) }`, "admins"},
		"library container":    {`func F(cur realm) { accounts.Set("a", 1) }`, "accounts"},
		"shadowed":             {`func F(cur realm) { total := int64(1); total = 2; _ = total }`, ""},
		"read only":            {`func F() int64 { return total }`, ""},
		"read through tree":    {`func F() int { return accounts.Size() }`, ""},
		"through an alias":     {`func F(cur realm) { a := accounts.Get("x").(*Account); a.Balance = 1 }`, "accounts"},
		"value copy":           {`func F(cur realm) { a := *accounts.Get("x").(*Account); a.Balance = 1 }`, ""},
		"through a getter":     {`func get(k string) *Account { return accounts.Get(k).(*Account) }; func F(cur realm) { get("x").Balance = 1 }`, "accounts"},
		"through a method":     {`func F(cur realm) { accounts.Get("x").(*Account).Add(1) }`, "accounts"},
		"value method":         {`func F() int64 { return accounts.Get("x").(*Account).Total() }`, ""},
		"through a helper":     {`func set(n int64) { total = n }; func F(cur realm) { set(1) }`, "total"},
		"helper's argument":    {`func zero(a *Account) { a.Balance = 0 }; func F(cur realm) { zero(accounts.Get("x").(*Account)) }`, "accounts"},
		"helper, own value":    {`func zero(a *Account) { a.Balance = 0 }; func F(cur realm) { zero(&Account{}) }`, ""},
		"iteration callback":   {`func F(cur realm) { accounts.Iterate("", "", func(_ string, v any) bool { v.(*Account).Balance = 0; return false }) }`, "accounts"},
		"used before assigned": {`func F(cur realm) { var a *Account; for { if a != nil { a.Balance = 1 }; a = accounts.Get("x").(*Account) } }`, "accounts"},
	} {
		t.Run(name, func(t *testing.T) {
			if got := writes(find(t, analyze(t, tc.body), "F")); got != tc.want {
				t.Errorf("writes %q, want %q", got, tc.want)
			}
		})
	}
}

func TestAuth(t *testing.T) {
	for name, tc := range map[string]struct {
		body      string
		auth      Auth
		principal string
	}{
		"none":               {`func F(cur realm) { total = 1 }`, AuthNone, ""},
		"not equal":          {`func F(cur realm) { if cur.Previous().Address() != owner { panic("no") }; total = 1 }`, AuthGuarded, "owner"},
		"local, as string":   {`func F(cur realm) { c := cur.Previous().Address().String(); if c != string(owner) { panic("no") } }`, AuthGuarded, "string(owner)"},
		"early return":       {`func F(cur realm) error { if cur.Previous().Address() == owner { total = 1; return nil }; panic("no") }`, AuthGuarded, "owner"},
		"error":              {`func F(cur realm) error { if owner != cur.Previous().Address() { return errNo }; return nil }; var errNo error`, AuthGuarded, "owner"},
		"helper, realm":      {`func check(cur realm) { if cur.Previous().Address() != owner { panic("no") } }; func F(cur realm) { check(cur) }`, AuthGuarded, "owner"},
		"helper, address":    {`func check(a address) { if a != owner { panic("no") } }; func F(cur realm) { check(cur.Previous().Address()) }`, AuthGuarded, "owner"},
		"helper, arg only":   {`func check(a address) { if a != owner { panic("no") } }; func F(cur realm, to address) { check(to) }`, AuthNone, ""},
		"predicate":          {`func isOwner(a address) bool { return a == owner }; func F(cur realm) { if !isOwner(cur.Previous().Address()) { panic("no") } }`, AuthGuarded, ""},
		"membership":         {`func F(cur realm) { if !admins[cur.Previous().Address().String()] { panic("no") } }`, AuthGuarded, ""},
		"membership, ok":     {`func F(cur realm) { _, ok := admins[cur.Previous().Address().String()]; if !ok { panic("no") } }`, AuthGuarded, ""},
		"already exists":     {`func F(cur realm) { k := cur.Previous().Address().String(); if accounts.Has(k) { panic("exists") }; accounts.Set(k, 1) }`, AuthScoped, ""},
		"ownable":            {`func F(cur realm) { Ownable.AssertOwnedBy(cur.Previous().Address()); total = 1 }`, AuthGuarded, "Ownable.Owner()"},
		"keyed by caller":    {`func F(cur realm) { accounts.Set(cur.Previous().Address().String(), 1) }`, AuthScoped, ""},
		"only in an event":   {`func F(cur realm) { total = 1; chain.Emit("x", "by", cur.Previous().Address().String()) }`, AuthNone, ""},
		"self transfer":      {`func F(cur realm, to address) { if to == cur.Previous().Address() { panic("self") }; accounts.Set(to.String(), 1) }`, AuthScoped, ""},
		"record's owner":     {`type Item struct{ Owner address }; func F(cur realm, id string) { it := accounts.Get(id).(*Item); if it.Owner != cur.Previous().Address() { panic("no") } }`, AuthGuarded, ""},
		"package path":       {`func F(cur realm) { if cur.Previous().PkgPath() != "gno.land/r/a/b" { panic("no") } }`, AuthGuarded, `"gno.land/r/a/b"`},
		"user call only":     {`func F(cur realm) { if !cur.Previous().IsUserCall() { panic("no") }; total = 1 }`, AuthNone, ""},
		"crossing into self": {`func G(cur realm) { if cur.Previous().Address() != owner { panic("no") } }; func F(cur realm) { G(cross(cur)) }`, AuthNone, ""},
		"switch":             {`func F(cur realm) { switch { case cur.Previous().Address() != owner: panic("no") } }`, AuthGuarded, "owner"},
	} {
		t.Run(name, func(t *testing.T) {
			f := find(t, analyze(t, tc.body), "F")
			if f.Auth != tc.auth || f.Principal != tc.principal {
				t.Errorf("auth %s principal %q, want %s %q", f.Auth, f.Principal, tc.auth, tc.principal)
			}
		})
	}
}

func TestHandedRealm(t *testing.T) {
	r := analyze(t, `
func Lib(_ int, rlm realm) { if rlm.PkgPath() != "gno.land/r/a/b" { panic("no") }; total = 1 }
func Own(cur realm) { Lib(0, cur); total = 1 }
func prev(_ int, rlm realm) { if rlm.Previous().Address() != owner { panic("no") } }
func Prev(cur realm) { prev(0, cur); total = 1 }`)
	// A realm value passed as a plain argument is the caller itself...
	if f := find(t, r, "Lib"); f.Auth != AuthGuarded || f.Principal != `"gno.land/r/a/b"` {
		t.Errorf("Lib: %s %q", f.Auth, f.Principal)
	}
	// ...so checking it says nothing about who called Own.
	if f := find(t, r, "Own"); f.Auth == AuthGuarded {
		t.Error("Own only checks itself")
	}
	if f := find(t, r, "Prev"); f.Auth != AuthGuarded || f.Principal != "owner" {
		t.Errorf("Prev: %s %q", f.Auth, f.Principal)
	}
}

func TestSilentGuard(t *testing.T) {
	r := analyze(t, `
func Quiet(cur realm) { if cur.Previous().Address() != owner { return }; total = 1 }
func Loud(cur realm) { if cur.Previous().Address() != owner { panic("no") }; total = 1 }`)
	if !find(t, r, "Quiet").SilentGuard || find(t, r, "Loud").SilentGuard {
		t.Error("only Quiet refuses silently")
	}
}

func TestMoneyAndCrossCalls(t *testing.T) {
	r := analyze(t, `
func pay(cur realm, to address) {
	banker.NewBanker(banker.BankerTypeRealmSend, cur).SendCoins(cur.Address(), to, chain.Coins{})
}
func Withdraw(cur realm) { pay(cur, cur.Previous().Address()) }
func Deposit(cur realm) { total += unsafe.OriginSend().AmountOf("ugnot") }
func Wrap(cur realm, to address) { wugnot.Transfer(cross(cur), to, 1); _ = wugnot.BalanceOf(to) }`)

	w := find(t, r, "Withdraw")
	if len(w.Money) != 1 || w.Money[0].What != CoinsOut || w.Money[0].Via != "pay" {
		t.Errorf("Withdraw money: %+v", w.Money)
	}
	d := find(t, r, "Deposit")
	if d.MovesValue() || len(d.Money) != 1 {
		t.Errorf("receiving coins is not moving them: %+v", d.Money)
	}
	c := find(t, r, "Wrap").CrossCalls
	if len(c) != 2 || c[0].Func != "BalanceOf" || c[0].Switch || !c[1].Switch {
		t.Errorf("cross calls: %+v", c)
	}
}

func TestNotes(t *testing.T) {
	r := analyze(t, `
func Open(cur realm) { total = 1 }
//crosslens:public
func Faucet(cur realm) { total = 1 }
func Origin(cur realm) { c := unsafe.OriginCaller(); if c != owner { panic("no") }; total = 1 }
func Pay(cur realm) { accounts.Set(cur.Previous().Address().String(), unsafe.OriginSend()) }
func PayDirect(cur realm) { runtime.AssertOriginCall(); accounts.Set(cur.Previous().Address().String(), unsafe.OriginSend()) }
func Leak() *avl.Tree { return accounts }
func Get(k string) *Account { return accounts.Get(k).(*Account) }
func Size() int { return accounts.Size() }
func ForLoader(_ int, rlm realm) *avl.Tree { if rlm.PkgPath() != "gno.land/r/a/b" { panic("no") }; return accounts }
func internal() *avl.Tree { return accounts }
var Public = avl.NewTree()`)
	var got []string
	for _, n := range r.Notes {
		got = append(got, n.Rule+":"+n.Func)
	}
	want := []string{"open-entry:Open", "origin-caller-auth:Origin", "payment-user-call:Pay", "exported-pointer:Leak", "exported-pointer:Get", "exported-pointer:"}
	if !slices.Equal(got, want) {
		t.Errorf("notes\n got %v\nwant %v", got, want)
	}
	if c := r.Counts(); c != (Counts{Functions: 9, Crossing: 5, Writers: 5, Open: 1}) {
		t.Errorf("counts %+v", c)
	}
}
