// Package vault is a deliberately flawed tip jar for trying CrossLens on.
// Do not deploy it. See the README for what CrossLens finds here.
package vault

import (
	"chain"
	"chain/banker"
	"chain/runtime/unsafe"
	"strconv"

	"gno.land/p/nt/avl/v0"
)

var (
	owner   address = "g1jg8mtutu9khhfwc4nxmuhcpftf0pajdhfvsqf5"
	tips            = avl.NewTree() // address -> int64
	history []string
	notice  string
)

// Tip records the coins sent with the call.
func Tip(cur realm) {
	if !cur.Previous().IsUserCall() {
		panic("only direct user calls can tip")
	}
	amount := unsafe.OriginSend().AmountOf("ugnot")
	if amount <= 0 {
		panic("send some ugnot")
	}
	from := cur.Previous().Address().String()
	before, _ := tips.Get(from).(int64)
	tips.Set(from, before+amount)
	history = append(history, from)
}

// Withdraw pays the owner.
func Withdraw(cur realm, amount int64) {
	assertOwner(cur)
	pay(cur, owner, amount)
}

// SetNotice changes the banner. Only the owner may.
func SetNotice(cur realm, text string) {
	assertOwner(cur)
	notice = text
}

// Refund was meant to be for the owner, but nothing checks that.
func Refund(cur realm, to address, amount int64) {
	pay(cur, to, amount)
}

// SetOwner hands the jar over. Handing it to "" by mistake leaves it up for
// grabs: the next caller becomes the owner.
func SetOwner(cur realm, newOwner address) {
	if owner != "" && cur.Previous().Address() != owner {
		panic("owner only")
	}
	owner = newOwner
}

// TipperAt returns who sent tip number i.
func TipperAt(i int) string {
	return history[i]
}

func Render(path string) string {
	return "# Tip jar\n\n" + notice + "\n\n" + strconv.Itoa(len(history)) + " tips\n\nYou are viewing " + path + "\n"
}

func assertOwner(cur realm) {
	if cur.Previous().Address() != owner {
		panic("owner only")
	}
}

func pay(cur realm, to address, amount int64) {
	b := banker.NewBanker(banker.BankerTypeRealmSend, cur)
	b.SendCoins(cur.Address(), to, chain.Coins{chain.NewCoin("ugnot", amount)})
}
