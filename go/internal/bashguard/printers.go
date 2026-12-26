package bashguard

import (
	"regexp"
	"slices"
	"strings"

	"github.com/ku5ic/claude-kit/go/internal/classify"
)

// secretPrinters are, per command, whether its words print a stored secret.
var secretPrinters = func() map[string]func([]string) bool {
	return map[string]func([]string) bool{
		"gh": hostAuthPrints, "glab": hostAuthPrints,
		// git's own credential command, run by its path in git's exec dir.
		"git-credential": credentialFill,
		// -w prints the password alone, -g among the item's other fields, and
		// dump-keychain -d every item's.
		"security": joined(regexp.MustCompile(`(^| )(find-(generic|internet)-password (.* )?-[a-zA-Z]*[wg]|dump-keychain (.* )?-[a-zA-Z]*d)`)),
		"kubectl":  kubectlRaw,
		"aws":      awsCredentials,
		"git":      gitCredential,
		"gcloud":   gcloudToken,
		"npm":      npmAuthConfig,
	}
}()

// joined is re matched against words joined by spaces, their quotes off.
func joined(re *regexp.Regexp) func([]string) bool {
	return func(words []string) bool { return re.MatchString(strings.Join(words, " ")) }
}

// inOrder is whether words hold each of want, in that order, with any words
// between: an option and its value may sit between two subcommands.
func inOrder(words []string, want ...string) (rest []string, ok bool) {
	for _, w := range want {
		i := slices.Index(words, w)
		if i < 0 {
			return nil, false
		}
		words = words[i+1:]
	}
	return words, true
}

// pflagTrue are the values pflag reads as true for a boolean flag.
var pflagTrue = []string{"1", "t", "T", "true", "TRUE", "True"}

// hostAuthPrints is gh or glab auth token, auth git-credential get, config
// get of the key each keeps its token under, or auth status showing the
// token. Cobra reads flags before and between subcommands, so the
// subcommands match in order with any words between.
func hostAuthPrints(words []string) bool {
	_, token := inOrder(words, "auth", "token")
	_, helper := inOrder(words, "auth", "git-credential", "get")
	_, status := inOrder(words, "auth", "status")
	key, config := inOrder(words, "config", "get")
	config = config && (slices.Contains(key, "token") || slices.Contains(key, "oauth_token"))
	return token || helper || config || status && slices.ContainsFunc(words, showsToken)
}

// showsToken is whether w sets auth status's --show-token (-t) to true, as
// pflag reads it: in a short cluster, -h takes the rest of the word as its
// value, and -t= takes a value pflag reads as true or false.
func showsToken(w string) bool {
	if v, ok := strings.CutPrefix(w, "--show-token"); ok {
		return v == "" || strings.HasPrefix(v, "=") && slices.Contains(pflagTrue, v[1:])
	}
	if !strings.HasPrefix(w, "-") || strings.HasPrefix(w, "--") {
		return false
	}
	for i, r := range w[1:] {
		switch r {
		case 't':
			v := w[2+i:]
			return !strings.HasPrefix(v, "=") || slices.Contains(pflagTrue, v[1:])
		case 'h':
			return false
		}
	}
	return false
}

// kubectlRaw is kubectl config view with --raw or --flatten, either of
// which skips the redaction, set to any true value pflag reads.
func kubectlRaw(words []string) bool {
	_, ok := inOrder(words, "config", "view")
	return ok && slices.ContainsFunc(words, func(w string) bool { return flagTrue(w, "--raw") || flagTrue(w, "--flatten") })
}

// flagTrue is whether w sets the boolean long flag name to a value pflag
// reads as true.
func flagTrue(w, name string) bool {
	value, set := strings.CutPrefix(w, name+"=")
	return w == name || set && slices.Contains(pflagTrue, value)
}

// gcloudToken is gcloud auth print-access-token or print-identity-token,
// application-default's included, or config config-helper, whose output
// holds an access token.
func gcloudToken(words []string) bool {
	if _, helper := inOrder(words, "config", "config-helper"); helper {
		return true
	}
	rest, ok := inOrder(words, "auth")
	return ok && slices.ContainsFunc(rest, func(w string) bool { return strings.HasPrefix(w, "print-") && strings.HasSuffix(w, "-token") })
}

// npmAuthConfig is npm config get of a registry token or password.
func npmAuthConfig(words []string) bool {
	return slices.ContainsFunc(nonOptionsAfter(words, "get"), func(w string) bool {
		return strings.HasSuffix(w, "_authToken") || strings.HasSuffix(w, "_auth") || strings.HasSuffix(w, "_password")
	}) && slices.Contains(words, "config")
}

// awsCredentials is aws configure export-credentials, or configure get of a
// secret key or session token.
func awsCredentials(words []string) bool {
	rest, ok := inOrder(words, "configure")
	if !ok {
		return false
	}
	return slices.Contains(rest, "export-credentials") || slices.ContainsFunc(nonOptionsAfter(rest, "get"), func(w string) bool {
		return strings.Contains(w, "secret") || strings.Contains(w, "session_token")
	})
}

// nonOptionsAfter is the operands after word in words, none when it's
// absent.
func nonOptionsAfter(words []string, word string) []string {
	if rest, ok := inOrder(words, word); ok {
		return nonOptions(rest)
	}
	return nil
}

// gitCredential is git credential fill, or a credential helper's get, run
// through git: each prints the stored password.
func gitCredential(words []string) bool {
	sub, args, _ := classify.GitSubcommand(words)
	return sub == "credential" && credentialFill(args) || strings.HasPrefix(sub, "credential-") && slices.Contains(nonOptions(args), "get")
}

// credentialFill is whether git credential's arguments run fill.
func credentialFill(args []string) bool {
	ops := nonOptions(args)
	return len(ops) > 0 && ops[0] == "fill"
}

// helperGets is a git-credential-* or docker-credential-* helper run on its own with get. Its
// options' values (--file, --socket) are operands to nonOptions, so get
// counts anywhere among them.
func helperGets(words []string) bool { return slices.Contains(nonOptions(words), "get") }
