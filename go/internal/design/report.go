package design

import (
	"bufio"
	"bytes"
	"cmp"
	"errors"
	"fmt"
	"io"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/ku5ic/claude-kit/go/internal/codegraph"
)

var (
	// themeSelector is a selector that sets tokens for a page or a mode. A
	// custom property under any other one is a component's own.
	themeSelector = regexp.MustCompile(`(?i)@theme|:root|:host|\bhtml\b|\bbody\b|\b(?:dark|light)\b|theme|color-scheme`)
	alias         = regexp.MustCompile(`^(?:var\([^()]*\)|\{[^{}]*\})$`)
	varMention    = regexp.MustCompile(`var\(\s*(--[\w-]+)\s*([,)])`)
	property      = regexp.MustCompile(`@property\s+--[\w-]+`)
	// fontVariable is next/font's way to define a custom property.
	fontVariable = regexp.MustCompile(`\bvariable\s*:\s*["'](--[\w-]+)`)
	// markupValue is a Tailwind arbitrary value, or a color outside one.
	markupValue = regexp.MustCompile(`-?[a-z][\w-]*-\[([^\]\s]+)\]|` + colorValue.String())
	// typeHint tells Tailwind what an arbitrary value is: text-[color:#111].
	typeHint = regexp.MustCompile(`^[a-z-]+:`)
	// spaced are the properties a spacing, size, or radius token is for.
	spaced = regexp.MustCompile(`^(?:margin|padding|scroll-(?:margin|padding)|inset|(?:row-|column-)?gap|font-size|border-(?:\w+-)*radius)`)
)

// place is where in the repo something is.
type place struct {
	path string
	line int
}

func (p place) String() string { return p.path + ":" + strconv.Itoa(p.line) }

// token is one definition of a design token. file marks one from a design
// tokens file, whose name is a path and which has no theme.
type token struct {
	name, value, theme string
	file               bool
	at                 place
}

// mention is a token a UI file uses.
type mention struct {
	name, note string
	at         place
}

// literal is a value a UI file writes out: a declaration's, or a class's.
type literal struct {
	prop, class, value string
	at                 place
}

// row is one line of the report.
type row struct {
	kind, token, value, theme string
	at                        place
	uses, see                 string
}

// project is what Tokens reads from a repo.
type project struct {
	tokens             []token
	literals           []literal
	vars, shades       []mention
	defined            map[string]bool
	made               map[string]bool // squashed, each name a tokens file defines
	uses               *usage
	tailwind, jsConfig bool
}

// Tokens is `kit tokens [root]`: a row for each design token, then for each
// one that repeats another's value, each used and never defined, and each
// value written out that a token holds. root is cwd by default. A token no
// count can settle has ? uses, and see says why.
func Tokens(args []string, cwd string, skipDirs, lockfiles []string, stdout, stderr io.Writer) int {
	if len(args) > 1 {
		fmt.Fprintln(stderr, "usage: kit tokens [root]")
		return 2
	}
	files, err := codegraph.Files(cmp.Or(append(args, cwd)...), skipDirs, lockfiles)
	if err != nil {
		fmt.Fprintln(stderr, "kit tokens:", err)
		return 1
	}
	p := project{defined: map[string]bool{}, made: map[string]bool{}, uses: newUsage()}
	for f := range files {
		if err := p.read(f); err != nil {
			fmt.Fprintf(stderr, "kit tokens: %s: not read: %v\n", f.Path, err)
		}
	}
	w := bufio.NewWriter(stdout)
	fmt.Fprintln(w, "kind\ttoken\tvalue\ttheme\twhere\tuses\tsee")
	for _, rows := range [][]row{p.tokenRows(), p.duplicates(), p.undefinedRows(), p.hardCoded()} {
		slices.SortStableFunc(rows, func(a, b row) int {
			return cmp.Or(strings.Compare(a.at.path, b.at.path), cmp.Compare(a.at.line, b.at.line))
		})
		for _, r := range rows {
			fmt.Fprintf(w, "%s\t%s\t%s\t%s\t%s\t%s\t%s\n", r.kind, r.token, strings.Join(strings.Fields(r.value), " "), r.theme, r.at, r.uses, r.see)
		}
	}
	if w.Flush() != nil {
		return 1
	}
	return 0
}

// read adds one file to p.
func (p *project) read(f codegraph.File) error {
	if f.Kind == "asset" || bytes.IndexByte(f.Data, 0) >= 0 {
		return nil
	}
	text, at := string(f.Data), placer(f.Path, f.Data)
	if isTokensFile(f.Path) {
		return p.readTokensFile(f.Data, text, at)
	}
	if strings.HasPrefix(filepath.Base(f.Path), "tailwind.config.") {
		p.jsConfig = true
	}
	ext := strings.ToLower(filepath.Ext(f.Path))
	if f.Kind == "template" || f.Kind != "doc" && slices.Contains(uiExts, ext) {
		return p.readUI(f.Kind, ext, text, at)
	}
	if f.Kind != "generated" && f.Kind != "data" {
		p.uses.add(text)
	}
	if f.Kind == "code" {
		p.addBuilt(text, at)
		p.addBuiltReads(text, at)
	}
	return nil
}

// readUI adds a file that can define a token or draw with one. A generated
// file's tokens count only as defined, because its source sets and uses
// them. A test's or story's values are examples.
func (p *project) readUI(kind, ext, text string, at func(int) place) error {
	style, markup := splitStyle(ext, text)
	p.define(style)
	p.define(markup)
	if kind == "generated" {
		return nil
	}
	p.uses.add(blank(style, property.FindAllStringIndex(style, -1)))
	p.uses.add(markup)
	p.addBuilt(markup, at)
	p.addBuiltReads(text, at)
	p.addStyle(style, at)
	if kind != "test" {
		p.addMentions(style, at)
		p.addMentions(markup, at)
		p.addMarkup(markup, at)
	}
	if ext == ".sass" && propDef.MatchString(text) {
		return errors.New("indented Sass has no braces to parse")
	}
	return nil
}

// readTokensFile adds each token of a design tokens file, and what it
// refers to. A build makes a custom property of each, in a case of its own.
func (p *project) readTokensFile(data []byte, text string, at func(int) place) error {
	p.uses.add(referring(text))
	found, err := tokensFile(data)
	for _, t := range found {
		p.tokens = append(p.tokens, token{name: t.name, value: t.value, file: true, at: at(t.offset)})
		p.made[squash(t.name)] = true
	}
	return err
}

// placer turns an offset in data, path's bytes, into its place.
func placer(path string, data []byte) func(int) place {
	var newlines []int
	for i, b := range data {
		if b == '\n' {
			newlines = append(newlines, i)
		}
	}
	return func(offset int) place {
		line, _ := slices.BinarySearch(newlines, offset)
		return place{path, line + 1}
	}
}

// define records each custom property a UI file's text sets, and whether
// it loads Tailwind.
func (p *project) define(text string) {
	define(p.defined, text)
	for _, m := range fontVariable.FindAllStringSubmatch(text, -1) {
		p.defined[m[1]] = true
	}
	for _, m := range property.FindAllString(text, -1) {
		p.defined[strings.Fields(m)[1]] = true
	}
	p.tailwind = p.tailwind || tailwindImport.MatchString(text)
}

// addBuiltReads records each custom property text reads by a name it
// builds. One with no fixed start may be any of them.
func (p *project) addBuiltReads(text string, at func(int) place) {
	for _, m := range builtRead.FindAllStringSubmatchIndex(text, -1) {
		p.uses.built = append(p.uses.built, builtUse{text[m[2]:m[3]], at(m[2]).String()})
	}
}

// addBuilt records each name text builds from a string. One with no fixed
// start may be a flag or a class, so addBuiltReads alone counts it.
func (p *project) addBuilt(text string, at func(int) place) {
	for _, m := range builtName.FindAllStringSubmatchIndex(text, -1) {
		start, end := max(m[2], m[4]), max(m[3], m[5])
		if prefix := text[start:end]; strings.Trim(prefix, "-") != "" {
			p.uses.built = append(p.uses.built, builtUse{prefix, at(start).String()})
		}
	}
}

// addStyle records each token style defines and each value it writes out.
func (p *project) addStyle(style string, at func(int) place) {
	for _, d := range declarations(style) {
		if strings.HasPrefix(d.prop, "--") {
			p.tokens = append(p.tokens, token{name: d.prop, value: d.value, theme: d.selector, at: at(d.offset)})
		} else {
			p.literals = append(p.literals, literal{prop: d.prop, value: d.value, at: at(d.offset)})
		}
	}
}

// addMentions records each var() and shaded color utility in text.
func (p *project) addMentions(text string, at func(int) place) {
	for _, m := range varMention.FindAllStringSubmatchIndex(text, -1) {
		note := ""
		if text[m[4]] == ',' {
			note = "fallback"
		}
		p.vars = append(p.vars, mention{text[m[2]:m[3]], note, at(m[0])})
	}
	for _, m := range shadedColor.FindAllStringSubmatchIndex(text, -1) {
		if shade := text[m[2]:m[3]]; !inPalette(shade) {
			p.shades = append(p.shades, mention{name: "--color-" + shade, at: at(m[2])})
		}
	}
}

// addMarkup records each color and Tailwind arbitrary value in markup.
func (p *project) addMarkup(markup string, at func(int) place) {
	for _, m := range markupValue.FindAllStringSubmatchIndex(markup, -1) {
		l := literal{value: markup[m[0]:m[1]], at: at(m[0])}
		if m[2] >= 0 {
			value := typeHint.ReplaceAllString(markup[m[2]:m[3]], "")
			l.class, l.value = l.value, strings.ReplaceAll(value, "_", " ")
		}
		p.literals = append(p.literals, l)
	}
}
