package lab

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
)

// ErrPathMajor signale un chemin de module qui ne respecte pas la règle des versions majeures.
var ErrPathMajor = errors.New("module path does not match major version")

// parsed est une version découpée : majeure, mineure, correctif, et pré-version éventuelle.
type parsed struct {
	nums [3]int
	pre  []string
}

func parse(v string) (parsed, bool) {
	var p parsed
	rest, ok := strings.CutPrefix(v, "v")
	if !ok {
		return p, false
	}
	core, pre, hasPre := strings.Cut(rest, "-")
	parts := strings.Split(core, ".")
	if len(parts) != 3 {
		return p, false
	}
	for i, s := range parts {
		if !isNum(s) {
			return p, false
		}
		p.nums[i], _ = strconv.Atoi(s)
	}
	if hasPre {
		if pre == "" {
			return p, false
		}
		p.pre = strings.Split(pre, ".")
		for _, id := range p.pre {
			if id == "" || (isDigits(id) && !isNum(id)) || !isAlnum(id) {
				return p, false
			}
		}
	}
	return p, true
}

func isDigits(s string) bool {
	if s == "" {
		return false
	}
	for _, r := range s {
		if r < '0' || r > '9' {
			return false
		}
	}
	return true
}

// isNum : des chiffres, sans zéro en tête (sauf "0").
func isNum(s string) bool { return isDigits(s) && (s == "0" || s[0] != '0') }

func isAlnum(s string) bool {
	for _, r := range s {
		if !(r >= '0' && r <= '9' || r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r == '-') {
			return false
		}
	}
	return true
}

// IsValid indique si v est une version sémantique de la forme vMAJEUR.MINEUR.CORRECTIF[-pré].
func IsValid(v string) bool {
	_, ok := parse(v)
	return ok
}

// Compare renvoie -1, 0 ou +1 selon que v est plus ancienne, égale ou plus récente que w.
// Une version invalide est plus ancienne que toute version valide.
func Compare(v, w string) int {
	pv, okv := parse(v)
	pw, okw := parse(w)
	switch {
	case !okv && !okw:
		return 0
	case !okv:
		return -1
	case !okw:
		return 1
	}
	for i := range 3 {
		if c := cmpInt(pv.nums[i], pw.nums[i]); c != 0 {
			return c
		}
	}
	// Une pré-version précède la version finale.
	switch {
	case len(pv.pre) == 0 && len(pw.pre) == 0:
		return 0
	case len(pv.pre) == 0:
		return 1
	case len(pw.pre) == 0:
		return -1
	}
	for i := 0; i < len(pv.pre) && i < len(pw.pre); i++ {
		a, b := pv.pre[i], pw.pre[i]
		an, bn := isDigits(a), isDigits(b)
		switch {
		case an && bn:
			x, _ := strconv.Atoi(a)
			y, _ := strconv.Atoi(b)
			if c := cmpInt(x, y); c != 0 {
				return c
			}
		case an:
			return -1
		case bn:
			return 1
		default:
			if c := strings.Compare(a, b); c != 0 {
				return c
			}
		}
	}
	return cmpInt(len(pv.pre), len(pw.pre))
}

func cmpInt(a, b int) int {
	switch {
	case a < b:
		return -1
	case a > b:
		return 1
	}
	return 0
}

// CheckPath vérifie la règle d'import sémantique : à partir de v2, le chemin finit par /vN,
// où N est la version majeure ; en v0 et v1, il n'a pas de suffixe de version.
func CheckPath(path, version string) error {
	p, ok := parse(version)
	if !ok {
		return fmt.Errorf("%s@%s: invalid version", path, version)
	}
	suffix := 0
	if i := strings.LastIndex(path, "/v"); i >= 0 && isNum(path[i+2:]) {
		suffix, _ = strconv.Atoi(path[i+2:])
	}
	major := p.nums[0]
	if major >= 2 && suffix != major || major < 2 && suffix != 0 {
		return fmt.Errorf("%s@%s: %w", path, version, ErrPathMajor)
	}
	return nil
}
