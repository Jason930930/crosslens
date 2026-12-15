// Package analyzer reads a Gno package and works out, for every function, what
// state it can change, what value it can move, which realms it calls and
// whether it checks who is calling. It is static and heuristic: it reports
// what the code could do, not what a given transaction will do.
package analyzer

import "strings"

// Auth says how a function uses its caller's identity.
type Auth string

const (
	// AuthNone means the caller is never looked at.
	AuthNone Auth = "none"
	// AuthScoped means the caller is used, for example as a key into a
	// balance table, but nothing is refused because of it.
	AuthScoped Auth = "scoped"
	// AuthGuarded means some path refuses callers that fail a check.
	AuthGuarded Auth = "guarded"
)

// Report is the analysis of one package.
type Report struct {
	Path      string  `json:"path"`
	Package   string  `json:"package"`
	Hash      string  `json:"sourceHash"`
	State     []State `json:"state"`
	Functions []*Func `json:"functions"`
	Notes     []Note  `json:"notes"`
}

// State is a package-level variable.
type State struct {
	Name string `json:"name"`
	Type string `json:"type,omitempty"`
	Pos  string `json:"pos"`
}

// Func describes one function or method.
type Func struct {
	Name        string  `json:"name"`
	Recv        string  `json:"recv,omitempty"`
	Pos         string  `json:"pos"`
	Exported    bool    `json:"exported"`
	Crossing    bool    `json:"crossing"`
	Public      bool    `json:"declaredPublic,omitempty"` // carries //crosslens:public
	Params      []Param `json:"params,omitempty"`
	Results     int     `json:"results"`
	ReturnsErr  bool    `json:"returnsError,omitempty"`
	Auth        Auth    `json:"auth"`
	SilentGuard bool    `json:"silentGuard,omitempty"` // refuses by returning, not failing
	UserOnly    bool    `json:"userOnly,omitempty"`    // asks for IsUserCall
	// Principal is a Gno expression for who passes the guard, when the code
	// compares the caller with package state or a constant.
	Principal     string      `json:"principal,omitempty"`
	PrincipalKind string      `json:"principalKind,omitempty"` // "address" or "pkgpath"
	Guards        []Site      `json:"guards,omitempty"`
	Writes        []Site      `json:"writes,omitempty"`
	Money         []Site      `json:"money,omitempty"`
	CrossCalls    []CrossCall `json:"crossCalls,omitempty"`
}

// Param is a parameter, without the leading realm of crossing functions.
type Param struct {
	Name     string `json:"name"`
	Type     string `json:"type"`
	Variadic bool   `json:"variadic,omitempty"`
	// Kind is the underlying kind, for choosing test values: string, bool,
	// int, uint, float, address, slice, map, pointer, struct, func, realm,
	// interface, or imported when only the name is known.
	Kind    string   `json:"-"`
	Imports []Import `json:"-"` // packages Type refers to
}

// Import is a package a type expression needs.
type Import struct{ Name, Path string }

// Site is something a function does, and where. Via names the local function
// that does it when it is not this one.
type Site struct {
	What string `json:"what"`
	Pos  string `json:"pos"`
	Via  string `json:"via,omitempty"`
}

// CrossCall is a call into another realm.
type CrossCall struct {
	Path   string `json:"path"`
	Func   string `json:"func"`
	Switch bool   `json:"switchesIdentity"` // called with cross(...)
	Pos    string `json:"pos"`
	Via    string `json:"via,omitempty"`
}

// Note is a risk worth a human look.
type Note struct {
	Rule string `json:"rule"`
	Func string `json:"func,omitempty"`
	Pos  string `json:"pos"`
	Text string `json:"text"`
}

// Money operation kinds.
const (
	CoinsIn  = "receives coins"
	CoinsOut = "sends coins"
	CoinMint = "mints coins"
	CoinBurn = "burns coins"
	TokenOp  = "moves tokens"
)

// IsRealm reports whether the package keeps state on chain.
func (r *Report) IsRealm() bool { return strings.Contains(r.Path, "/r/") }

// FullName is Recv.Name for methods and Name for functions.
func (f *Func) FullName() string {
	if f.Recv != "" {
		return f.Recv + "." + f.Name
	}
	return f.Name
}

// Entry reports whether the function can be called from outside as is.
func (f *Func) Entry() bool { return f.Exported && f.Recv == "" }

// MovesValue reports whether the function sends, mints or burns anything.
func (f *Func) MovesValue() bool {
	for _, m := range f.Money {
		if m.What != CoinsIn {
			return true
		}
	}
	return false
}

// Open reports whether anybody can trigger the function's effects and the
// author has not marked that as intended.
func (f *Func) Open() bool {
	return f.Entry() && !f.Public && f.Auth == AuthNone && (len(f.Writes) > 0 || f.MovesValue())
}

// Counts are the numbers published on chain.
type Counts struct {
	Functions int `json:"functions"`
	Crossing  int `json:"crossing"`
	Writers   int `json:"writers"`
	Movers    int `json:"movers"`
	Open      int `json:"open"`
}

// Counts summarises the package's entry points.
func (r *Report) Counts() Counts {
	var c Counts
	for _, f := range r.Functions {
		if !f.Entry() {
			continue
		}
		c.Functions++
		if f.Crossing {
			c.Crossing++
		}
		if len(f.Writes) > 0 {
			c.Writers++
		}
		if f.MovesValue() {
			c.Movers++
		}
		if r.IsRealm() && f.Open() {
			c.Open++
		}
	}
	return c
}
