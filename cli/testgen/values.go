package testgen

import (
	"strings"

	"crosslens/cli/analyzer"
)

// normalValue picks a plausible argument, or says why there is none.
func normalValue(f *analyzer.Func, p analyzer.Param) (value, reason string) {
	name := strings.ToLower(p.Name)
	switch p.Kind {
	case "string":
		switch {
		case f.Name == "Render":
			return `""`, ""
		case strings.Contains(name, "addr"):
			return convert(p.Type, "string(crosslensOther)"), ""
		case strings.Contains(name, "hash"):
			return convert(p.Type, `strings.Repeat("0", 64)`), ""
		case strings.Contains(name, "pkgpath") || strings.Contains(name, "realm") || name == "target":
			return `"gno.land/r/demo/counter"`, ""
		case strings.Contains(name, "url") || strings.Contains(name, "link"):
			return `"https://example.com"`, ""
		case strings.HasSuffix(name, "id") || strings.Contains(name, "amount") || strings.Contains(name, "num"):
			return `"1"`, ""
		}
		return `"demo"`, ""
	case "address":
		switch name { // whose things are used, as opposed to who gets them
		case "from", "owner", "account", "holder":
			return "crosslensUser", ""
		}
		return "crosslensOther", ""
	case "int", "uint", "float":
		return "1", ""
	case "bool":
		return "true", ""
	case "slice", "map", "struct":
		return p.Type + "{}", ""
	case "pointer":
		if len(p.Imports) == 0 {
			return "new(" + strings.TrimPrefix(p.Type, "*") + ")", ""
		}
		return "nil", "needs a " + p.Type
	case "interface":
		if p.Type == "any" || p.Type == "interface{}" {
			return `"demo"`, ""
		}
	case "imported":
		switch p.Type {
		case "chain.Coins":
			return `chain.Coins{chain.NewCoin("ugnot", 1)}`, ""
		case "chain.Coin":
			return `chain.NewCoin("ugnot", 1)`, ""
		case "time.Time", "time.Duration":
			return "*new(" + p.Type + ")", ""
		}
		if strings.HasSuffix(p.Type, "ID") { // a number or string by convention
			return "*new(" + p.Type + ")", ""
		}
	}
	return "", "needs a " + p.Type
}

// convert wraps a string expression for parameters of a named string type.
func convert(typ, expr string) string {
	if typ == "string" {
		return expr
	}
	return typ + "(" + expr + ")"
}

type edge struct {
	label, value string
	suspicious   bool // being accepted deserves a warning
}

// edgeValues lists the arguments most likely to have been forgotten.
func edgeValues(f *analyzer.Func, p analyzer.Param) []edge {
	if p.Name == "_" {
		return nil
	}
	changes := len(f.Writes) > 0 || f.MovesValue()
	switch p.Kind {
	case "string":
		return []edge{{"empty", `""`, false}, {"very long", convert(p.Type, `strings.Repeat("x", 5000)`), false}}
	case "address":
		lost := changes && isDestination(p.Name)
		return []edge{{"empty", `address("")`, lost}, {"invalid", `address("not-an-address")`, lost}}
	case "int":
		return []edge{{"zero", "0", false}, {"negative", "-1", changes && isQuantity(p.Name)}, {"maximum", maximum(p.Type), false}}
	case "uint":
		return []edge{{"zero", "0", false}}
	case "float":
		return []edge{{"zero", "0", false}, {"negative", "-1", changes && isQuantity(p.Name)}}
	case "slice", "map":
		if !p.Variadic {
			return []edge{{"nil", "nil", false}}
		}
	case "pointer":
		return []edge{{"nil", "nil", false}}
	case "imported":
		if p.Type == "chain.Coins" {
			return []edge{{"empty", "chain.Coins{}", false}, {"negative", `chain.Coins{chain.Coin{Denom: "ugnot", Amount: -1}}`, changes}}
		}
	}
	return nil
}

func maximum(typ string) string {
	switch typ {
	case "int8":
		return "127"
	case "int16":
		return "32767"
	case "int32", "rune":
		return "2147483647"
	case "int", "int64":
		return "9223372036854775807"
	}
	return "127" // a named type: its width is not spelled out here
}

func isQuantity(name string) bool {
	name = strings.ToLower(name)
	for _, w := range []string{"amount", "amt", "qty", "quantity", "price", "value", "supply", "fee", "stake", "deposit", "count", "shares"} {
		if strings.Contains(name, w) {
			return true
		}
	}
	return false
}

func isDestination(name string) bool {
	switch strings.ToLower(name) {
	case "to", "recipient", "receiver", "dest", "destination", "newowner", "newadmin", "beneficiary", "payee":
		return true
	}
	return false
}
