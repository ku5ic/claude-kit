package bashguard

import (
	"regexp"
	"slices"
	"strings"
)

// updateRefLoss is the ask reason for a git update-ref that deletes a ref,
// or reads updates from stdin the guard can't see, "" for any other.
func updateRefLoss(args []string) string {
	switch {
	case slices.ContainsFunc(args, func(a string) bool { return abbrevOf(a, "--delete") || shortBefore(a, 'd', 'm') }):
		return "git update-ref -d deletes the ref and its reflog, which recovers the commits only it named; confirm"
	case slices.ContainsFunc(args, func(a string) bool { return len(a) >= len("--s") && abbrevOf(a, "--stdin") }):
		return "git update-ref --stdin reads updates the guard can't see, deletes among them; confirm"
	case zeroNewValue(args):
		return "git update-ref with an all-zero new value deletes the ref and its reflog, which recovers the commits only it named; confirm"
	}
	return ""
}

// zeroOID is a SHA-1 or SHA-256 object name of zeros, the new value that
// deletes a ref.
var zeroOID = regexp.MustCompile(`^0{40}(0{24})?$`)

// zeroNewValue is whether update-ref's operands, past -m and its value, set
// the ref to the zero object name. A cluster ending in m (-dm) takes the
// next word; -mreason holds its own.
func zeroNewValue(args []string) bool {
	var ops []string
	for i := 0; i < len(args); i++ {
		switch a := args[i]; {
		case !strings.HasPrefix(a, "--") && strings.HasPrefix(a, "-") && strings.IndexByte(a, 'm') == len(a)-1:
			i++
		case strings.HasPrefix(a, "-"):
		default:
			ops = append(ops, a)
		}
	}
	return len(ops) > 1 && zeroOID.MatchString(ops[1])
}

// shortBefore is whether the short-flag cluster a holds flag before stop,
// whose value would take the rest of the word: -dm msg deletes, and -md
// is the message d.
func shortBefore(a string, flag, stop rune) bool {
	if !strings.HasPrefix(a, "-") || strings.HasPrefix(a, "--") {
		return false
	}
	for _, r := range a[1:] {
		switch r {
		case flag:
			return true
		case stop:
			return false
		}
	}
	return false
}
