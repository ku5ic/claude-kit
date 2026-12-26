package compress

import (
	"fmt"
	"io"
	"slices"
	"strings"

	"github.com/ku5ic/claude-kit/go/internal/config"
	"github.com/ku5ic/claude-kit/go/internal/fsx"
	"github.com/ku5ic/claude-kit/go/internal/slop"
)

const (
	usage   = "usage: kit compress [--top] <file|->, or kit compress <old|-> <new|->"
	topFlag = "--top"
)

// Run is `kit compress`: with one file, what makes it hard to read and the
// filler in it; with two, the facts of the first that the second lacks. It
// exits 1 when the text would lose its reader or lost a fact, and 2 on a usage
// error.
func Run(cfg *config.Config, cwd string, args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	files := slices.DeleteFunc(slices.Clone(args), func(a string) bool { return a == topFlag })
	top := len(files) < len(args)
	for _, f := range files {
		if f != "-" && strings.HasPrefix(f, "-") {
			fmt.Fprintf(stderr, "kit compress: unknown flag %q\n%s\n", f, usage)
			return 2
		}
	}
	two := len(files) == 2 && !top && !slices.Equal(files, []string{"-", "-"})
	if len(files) != 1 && !two {
		fmt.Fprintln(stderr, usage)
		return 2
	}
	texts := make([]string, len(files))
	for i, f := range files {
		var err error
		if texts[i], err = fsx.ReadArg(cwd, f, stdin); err != nil {
			fmt.Fprintln(stderr, "kit compress:", err)
			return 2
		}
	}
	if two {
		return printLost(files, texts, stdout)
	}
	return printCheck(cfg, files[0], texts[0], top, stdout)
}

// printCheck prints each finding in text, and whether it's hard to read.
func printCheck(cfg *config.Config, file, text string, top bool, stdout io.Writer) int {
	form := Doc
	if top {
		form = Topped
	}
	r := read(cfg, text, form)
	for _, f := range r.Findings {
		fmt.Fprintf(stdout, "%s:%d: %s\n", file, f.Line, f)
	}
	d := slop.New(cfg)
	filler := d.Blocking(d.Scan(slop.Prose(text), "file"))
	for _, h := range filler {
		fmt.Fprintf(stdout, "%s:%d: filler, %s\n", file, h.Line, h)
	}
	verdict, code := "easy", 0
	if len(r.causes(levelOf(cfg.Reading()))) > 0 || len(filler) > 0 {
		verdict, code = "hard", 1
	}
	fmt.Fprintf(stdout, "%s: %s to read, %d of %d sentences packed\n", file, verdict, r.packed(), r.Sentences)
	return code
}

// printLost prints each fact of the first text that the second lacks, and each
// limiting word whose count changed, which loses nothing by itself.
func printLost(files, texts []string, stdout io.Writer) int {
	lost := Lost(texts[0], texts[1])
	for _, f := range lost {
		fmt.Fprintf(stdout, "%s:%d: lost %s %q\n", files[0], f.Line, f.Kind, f.Text)
	}
	for _, c := range Limits(texts[0], texts[1]) {
		fmt.Fprintf(stdout, "note: %s\n", c)
	}
	if len(lost) > 0 {
		fmt.Fprintf(stdout, "%s: %d fact(s) of %s missing\n", files[1], len(lost), files[0])
		return 1
	}
	fmt.Fprintf(stdout, "%s: no fact of %s is missing\n", files[1], files[0])
	return 0
}
