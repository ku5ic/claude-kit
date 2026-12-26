package bashguard

import "strings"

// sedFiles is the files sed's args name: not a script given with -e,
// --expression, -f, or --file, nor BSD's empty suffix after -i
// or -I, nor, with no script flag, the first operand, which is the script.
func sedFiles(args []string) []string {
	var files []string
	scripted, done := false, false
	for i := 0; i < len(args); i++ {
		a := args[i]
		switch {
		case done:
			files = append(files, a)
		case a == "--":
			done = true
		case strings.HasPrefix(a, "-"):
			script, skip := sedOption(a, args[i+1:])
			scripted, i = scripted || script, i+skip
		default:
			files = append(files, a)
		}
	}
	if !scripted && len(files) > 0 {
		files = files[1:]
	}
	return files
}

// sedOption reads sed's option a, rest the words after it: whether it
// gives the script, and how many of rest it takes. BSD's -i or -I,
// alone or ending a cluster (-Ei), takes an empty suffix as a word of its own.
func sedOption(a string, rest []string) (script bool, skip int) {
	switch {
	case a == "-e" || a == "--expression" || a == "-f" || a == "--file":
		return true, 1
	case strings.HasPrefix(a, "--expression=") || strings.HasPrefix(a, "--file="):
		return true, 0
	case !strings.HasPrefix(a, "--") && (strings.HasPrefix(a, "-e") || strings.HasPrefix(a, "-f")) && len(a) > 2:
		return true, 0
	case !strings.HasPrefix(a, "--") && strings.ContainsAny(a[len(a)-1:], "iI") && len(rest) > 0 && rest[0] == "":
		return false, 1
	}
	return false, 0
}

// inPlaceFlags are the short flags that edit in place, and the ones whose
// value, a script, takes the rest of their cluster (-es/i/x/).
var inPlaceFlags = map[string]patternFlag{
	"sed":  {file: "iI", valued: "ef"},
	"perl": {file: "i", valued: "eE"},
	"ruby": {file: "i", valued: "e"},
}

// inPlace is true when the args of name, sed, perl, or ruby, edit the file
// in place: a flag of inPlaceFlags before any --, or GNU sed's --in-place,
// cut short or not.
func inPlace(name string, args []string) bool {
	for _, a := range args {
		if a == "--" {
			return false
		}
		if _, _, found := inPlaceFlags[name].inCluster(a); found || abbrevOf(a, "--in-place") {
			return true
		}
	}
	return false
}
