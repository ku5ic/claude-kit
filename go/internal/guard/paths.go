// Package guard holds the path predicates the edit and bash guards share:
// credential files, shell rc files, lockfiles, and the overlay.
package guard

import (
	"errors"
	"io/fs"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"strings"
	"sync"
	"unicode"

	"github.com/ku5ic/claude-kit/go/internal/bashglob"
	"github.com/ku5ic/claude-kit/go/internal/config"
	"github.com/ku5ic/claude-kit/go/internal/fsx"
	"github.com/ku5ic/claude-kit/go/internal/layout"
)

// ExpandHome turns a leading ~, $HOME, or ${HOME} into home.
func ExpandHome(home, path string) string {
	for _, prefix := range []string{"~", "$HOME", "${HOME}"} {
		if strings.HasPrefix(path, prefix) {
			return home + path[len(prefix):]
		}
	}
	return path
}

// IsSensitive is true when path is a credential or key file per
// sensitive_paths. A "~/" entry is a path under home, a directory when it
// ends in "/"; any other entry is a basename glob. The path may still carry
// the quotes of a shell word: cat "$HOME/.ssh/id_rsa". An absolute path
// also matches cleaned and with its symlinks resolved.
func IsSensitive(cfg *config.Config, home, path string) bool {
	if path != "" && (path[0] == '"' || path[0] == '\'') {
		path = path[1:]
	}
	if path != "" && (path[len(path)-1] == '"' || path[len(path)-1] == '\'') {
		path = path[:len(path)-1]
	}
	return matchSensitive(cfg, home, ExpandHome(home, path), false)
}

// foldsCase is whether two paths that differ only in case name one file, as
// on macOS by default. A basename entry of sensitive_paths always folds: a
// key copied in from such a system keeps its PROD.PEM anywhere.
var foldsCase = runtime.GOOS == "darwin"

// SensitiveExclusion is an rg glob excluding every basename entry of
// sensitive_paths in any case ("!{.[eE][nN][vV],*.[pP][eE][mM]}"), "" when
// there is none. Bracket classes, not --iglob, since the Grep tool has
// none. An entry holding a brace, a comma, or a bracket would break the
// glob and is left out. A "!entry" exception is left out too: one glob
// can't carve it from the entry it narrows, so .env.example under .env.*
// stays excluded from a tree search, and is read when named.
func SensitiveExclusion(cfg *config.Config) string {
	var names []string
	for _, entry := range cfg.SensitivePaths {
		if !strings.HasPrefix(entry, "~/") && !strings.HasPrefix(entry, "!") && !strings.ContainsAny(entry, "{},/[]") {
			names = append(names, anyCase(entry))
		}
	}
	if len(names) == 0 {
		return ""
	}
	return "!{" + strings.Join(names, ",") + "}"
}

// anyCase is glob with each letter a bracket class of both its cases.
func anyCase(glob string) string {
	var b strings.Builder
	for _, r := range glob {
		if lower, upper := unicode.ToLower(r), unicode.ToUpper(r); lower != upper {
			b.WriteString("[" + string(lower) + string(upper) + "]")
			continue
		}
		b.WriteRune(r)
	}
	return b.String()
}

// SearchesSensitive is true when a recursive search from root, its files
// filtered by glob, can read a credential or key file: root is one, or,
// with holds, has a "~/" entry under it, or glob names one. Root is
// absolute, or "" for none.
// shortcut: a search with no telling glob over a directory that merely
// holds a basename entry (a loose *.pem) passes. Inside the project, the
// Grep guard and a Bash rg, alone or piped only into bashguard's
// stdinFilters, exclude them with SensitiveExclusion; outside, and for
// grep -r or a chained rg, catching it means walking the tree.
func SearchesSensitive(cfg *config.Config, home, root, glob string, holds bool) bool {
	return root != "" && matchSensitive(cfg, home, root, holds) || namesSensitive(cfg, glob)
}

// HoldsCredential is true when path, absolute, is the directory that
// directly holds a "~/" credential file that exists, such as ~/.aws. Home
// itself isn't one, nor is a directory further up (~/.config): reading one
// is seldom a reach for the credential below it.
func HoldsCredential(cfg *config.Config, home, path string) bool {
	path = fsx.PhysicalPath(filepath.Clean(path))
	return slices.ContainsFunc(cfg.SensitivePaths, func(entry string) bool {
		rest, ok := strings.CutPrefix(entry, "~/")
		if !ok || strings.HasSuffix(rest, "/") || !strings.Contains(rest, "/") {
			return false
		}
		file := filepath.Join(home, rest)
		return FoldCase(fsx.PhysicalPath(filepath.Dir(file))) == FoldCase(path) && fsx.IsFile(file)
	})
}

// below is file's path from the first of folders it's in.
func below(folders []string, file string) (rest string, ok bool) {
	for _, folder := range folders {
		// By its slashes: a name's spellings differ in length.
		past := strings.Count(strings.TrimSuffix(folder, "/"), "/") + 1
		if parts := strings.SplitN(file, "/", past+1); fsx.Within(FoldCase(folder), FoldCase(file)) && len(parts) > past {
			return parts[past], true
		}
	}
	return "", false
}

// Listed is each file under root, an absolute folder, that cfg protects by its
// path, a startup file or a credential, as its path from root. whole is false
// when root is in a folder of credentials with more than listedLimit files, so
// some are missing.
func Listed(cfg *config.Config, home, root string) (files []string, whole bool) {
	roots := []string{filepath.Clean(root), fsx.PhysicalPath(filepath.Clean(root))}
	add := func(file string) {
		for _, name := range []string{file, targetParent(file)} {
			if rest, ok := below(roots, name); ok {
				files = append(files, rest)
			}
		}
	}
	whole = true
	for _, entry := range slices.Concat(cfg.RCFiles, cfg.SensitivePaths) {
		file := filepath.Clean(entry)
		if rest, ok := strings.CutPrefix(entry, "~/"); ok {
			file = filepath.Join(home, rest)
		} else if !filepath.IsAbs(entry) {
			continue
		}
		if !strings.HasSuffix(entry, "/") {
			add(file)
			if compiled := file + ".zwc"; fsx.IsFile(compiled) {
				add(compiled)
			}
			continue
		}
		from := physicalTarget(file)
		_, inside := below([]string{file, from}, roots[1])
		_, holds := below(roots, file)
		_, leads := below(roots, from)
		switch {
		case inside:
			file, from = roots[0], roots[1]
		case !holds && !leads:
			continue // root is elsewhere, so nothing there is under it
		}
		held, all := filesIn(from)
		whole = whole && (all || !inside)
		for _, name := range held {
			add(filepath.Join(file, name))
		}
	}
	return files, whole
}

// listedLimit caps the entries Listed reads in one folder.
const listedLimit = 5000

// filesIn is each file in folder and the folders in it, by its path from
// there, and whether that's all of them.
func filesIn(folder string) (files []string, all bool) {
	seen := 0
	err := filepath.WalkDir(folder, func(path string, d fs.DirEntry, err error) error {
		if seen++; seen > listedLimit {
			return errWalkLimit
		}
		if err == nil && !d.IsDir() {
			files = append(files, strings.TrimPrefix(path[len(folder):], "/"))
		}
		return nil
	})
	return files, err == nil
}

// SearchFindsSensitive is SearchesSensitive, but a glob that names a
// credential file counts only when a file under root it picks out is one:
// a Grep for *12* over docs/ reads no *.p12 when docs/ holds none. A glob
// holding a "/", which rg matches against the whole path, one past maxGlob,
// or a walk past walkLimit entries keeps the name test. A file under scratch counts as
// SensitiveOutsideScratch says.
func SearchFindsSensitive(cfg *config.Config, paths config.Paths, home, root, glob string, holds bool) bool {
	if root != "" && matchSensitive(cfg, home, root, holds) {
		return true
	}
	if !namesSensitive(cfg, glob) {
		return false
	}
	if len(glob) > maxGlob || root == "" || strings.Contains(glob, "/") {
		return true
	}
	alts, ok := bashglob.Braces(glob)
	if !ok {
		return true
	}
	found, seen := false, 0
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if seen++; err != nil || seen > walkLimit {
			return errWalkLimit
		}
		if !d.IsDir() && slices.ContainsFunc(alts, func(alt string) bool { return bashglob.Match(alt, d.Name()) }) && SensitiveOutsideScratch(cfg, paths, home, path) {
			found = true
			return fs.SkipAll
		}
		return nil
	})
	return found || err != nil
}

// walkLimit caps the entries SearchFindsSensitive reads, inside the hook's
// timeout, which fails open.
const walkLimit = 20000

var errWalkLimit = errors.New("walk limit")

// SensitiveOutsideScratch is IsSensitive for a path outside every scratch
// root: a fixture .env or .pem a test wrote under scratch holds no
// credential. Its symlinks resolve first, so a scratch link to
// ~/.ssh/id_rsa stays sensitive.
func SensitiveOutsideScratch(cfg *config.Config, paths config.Paths, home, path string) bool {
	return IsSensitive(cfg, home, path) && !paths.IsScratch(fsx.Final(ExpandHome(home, path)))
}

// matchSensitive is IsSensitive past the quotes and ~, and with holds, also
// true when a "~/" entry sits under path. A "!entry" is an exception: the
// last entry path matches decides, and an exception matches only path
// itself, never a directory holding it. Each name is judged on its own, so
// a .env.example linked to .env is sensitive through its target.
func matchSensitive(cfg *config.Config, home, path string, holds bool) bool {
	forms := []string{path}
	if filepath.IsAbs(path) {
		forms = fsx.Names(path)
	}
	return slices.ContainsFunc(forms, func(form string) bool {
		sensitive := false
		for _, entry := range cfg.SensitivePaths {
			pattern, exception := strings.CutPrefix(entry, "!")
			if entryMatches(pattern, home, []string{form}, holds && !exception) {
				sensitive = !exception
			}
		}
		return sensitive
	})
}

// entryMatches is true when one of forms is the sensitive_paths entry, or
// with holds, a directory holding a "~/" entry.
func entryMatches(entry, home string, forms []string, holds bool) bool {
	rest, ok := strings.CutPrefix(entry, "~/")
	if !ok {
		return slices.ContainsFunc(forms, func(f string) bool { return bashglob.Match(foldName(entry), foldName(filepath.Base(f))) })
	}
	target := filepath.Join(home, rest)
	isDir := strings.HasSuffix(rest, "/")
	for _, t := range []string{target, physicalTarget(target)} {
		t := FoldCase(t)
		if slices.ContainsFunc(forms, func(f string) bool {
			f = FoldCase(f)
			return f == t || isDir && strings.HasPrefix(f, t+"/") || holds && (f == "/" || strings.HasPrefix(t, f+"/"))
		}) {
			return true
		}
	}
	return false
}

// FoldCase is path, or a glob for one, as foldName folds it where foldsCase, to
// compare with another.
func FoldCase(path string) string {
	if foldsCase {
		return foldName(path)
	}
	return path
}

// foldName is name in lower case, each character of plainLetters by the letters
// it stands for.
func foldName(name string) string { return plainLetters.Replace(strings.ToLower(name)) }

// plainLetters are the lower-case characters APFS reads as plain ones, found by
// trying each: TestFoldCaseKnowsEachCharacterTheDiskFolds.
var plainLetters = strings.NewReplacer("ß", "ss", "ſ", "s", "ﬀ", "ff", "ﬁ", "fi", "ﬂ", "fl", "ﬃ", "ffi", "ﬄ", "ffl", "ﬅ", "st", "ﬆ", "st")

// namesSensitive is true when glob picks out a credential file by name,
// whatever its case: a
// basename entry matches its last element taken literally (*.pem), or that
// element, unless it's only wildcards, matches an entry (*.env -> .env).
// Each {a,b} alternative is checked on its own. A glob past maxGlob, or with
// more of them than bashglob.Braces expands, counts as naming one, since
// reading it all could outrun the hook's timeout, which fails open.
func namesSensitive(cfg *config.Config, glob string) bool {
	if glob == "" {
		return false
	}
	if len(glob) > maxGlob {
		return true
	}
	alts, ok := bashglob.Braces(glob)
	if !ok {
		return true
	}
	return slices.ContainsFunc(alts, func(alt string) bool {
		base := alt[strings.LastIndex(alt, "/")+1:]
		generic := strings.Trim(base, "*?") == ""
		base = foldName(base)
		return slices.ContainsFunc(cfg.SensitivePaths, func(entry string) bool {
			entry = foldName(entry)
			return !strings.HasPrefix(entry, "~/") && !strings.HasPrefix(entry, "!") && (bashglob.Match(entry, base) || !generic && bashglob.Match(base, entry))
		})
	})
}

// maxGlob is the longest glob, in bytes, namesSensitive reads.
const maxGlob = 4096

// oncePer is find, run once per process for each path: every operand of every
// command is checked against all the protected ones.
func oncePer[T any](find func(string) T) func(string) T {
	var found sync.Map
	return func(path string) T {
		if v, ok := found.Load(path); ok {
			return v.(T)
		}
		v := find(path)
		found.Store(path, v)
		return v
	}
}

// physicalTarget, targetNames, and targetParent are fsx.PhysicalPath, Names, and
// ResolvedParent of a path the config protects.
var (
	physicalTarget = oncePer(fsx.PhysicalPath)
	targetNames    = oncePer(fsx.Names)
	targetParent   = oncePer(fsx.ResolvedParent)
)

// OutsideHome is whether entry, one of rc_files, isn't a path from home: it's
// absolute, or starts with a "$NAME" as config's AddStartupPlaces writes it.
func OutsideHome(entry string) bool {
	return strings.HasPrefix(entry, "/") || strings.HasPrefix(entry, "$")
}

// rcPlaces is entry, one of rc_files, by each path that names it.
func rcPlaces(homes []string, entry string) []string {
	if OutsideHome(entry) {
		entry = filepath.Clean(entry)
		return []string{entry, targetParent(entry)}
	}
	places := make([]string, len(homes))
	for i, home := range homes {
		places[i] = filepath.Join(home, strings.TrimPrefix(entry, "~/"))
	}
	return places
}

// bracedVar is a ${NAME} that opens a path.
var bracedVar = regexp.MustCompile(`^\$\{(\w+)\}`)

// IsRCFile is true when path, by any of its names, is a shell startup file
// per rc_files, or in a folder entry of it, or the .zwc zsh runs in place of
// one. The file one links to, in a dotfiles repo, is none: that's where the
// edit belongs.
func IsRCFile(cfg *config.Config, home, path string) bool {
	names, homes := fsx.Names(bracedVar.ReplaceAllString(ExpandHome(home, path), "$$$1")), targetNames(home)
	for i, name := range names {
		names[i] = strings.TrimSuffix(FoldCase(name), ".zwc")
	}
	return slices.ContainsFunc(cfg.RCFiles, func(entry string) bool {
		return slices.ContainsFunc(rcPlaces(homes, entry), func(place string) bool {
			rc := FoldCase(place)
			return slices.ContainsFunc(names, func(name string) bool {
				return name == rc || strings.HasSuffix(entry, "/") && fsx.Within(rc, name)
			})
		})
	})
}

// gitDir is a path inside a .git folder.
var gitDir = regexp.MustCompile(`/\.git/`)

// InGitDir is whether any of a file's names is inside a .git folder.
func InGitDir(names []string) bool { return AnyMatches(gitDir, names) }

// AnyMatches is whether re, which spells its letters small, matches any of
// names, in any case where paths fold it.
func AnyMatches(re *regexp.Regexp, names []string) bool {
	return slices.ContainsFunc(names, func(name string) bool { return re.MatchString(FoldCase(name)) })
}

// IsGuardedLockfile is true when path's basename matches lockfile_globs.
func IsGuardedLockfile(cfg *config.Config, path string) bool {
	base := FoldCase(path[strings.LastIndex(path, "/")+1:])
	return slices.ContainsFunc(cfg.LockfileGlobs, func(glob string) bool { return bashglob.Match(FoldCase(glob), base) })
}

// KitSwitch names what path is when a write to it can turn the kit off or
// rewrite its record, so the write gets a prompt: the overlay, a Claude
// Code settings file, the kit's logs and state, and the installed plugin.
// "" for any other path. A plugin root that's a checkout someone works on
// isn't an install for a session whose cwd is inside it; from anywhere
// else a write there could turn the running kit's guards off.
//
// path is judged by each of its names against the guarded paths resolved,
// and as written against them as written, so a link in either direction is
// caught: one into a guarded place, and a guarded name linked out to a
// dotfiles tree.
func KitSwitch(paths config.Paths, cwd, path string) string {
	names := fsx.Names(path)
	for _, name := range slices.Backward(names) {
		if what := kitSwitch(paths, cwd, name, physicalTarget); what != "" {
			return what
		}
	}
	return kitSwitch(paths, cwd, names[0], filepath.Clean)
}

// kitSwitch is KitSwitch for one form of path, with inForm putting a guarded
// path in that form.
func kitSwitch(paths config.Paths, cwd, path string, inForm func(string) string) string {
	norm := func(guarded string) string { return FoldCase(inForm(guarded)) }
	p := FoldCase(path)
	dir, base := filepath.Dir(p), filepath.Base(p)
	in := func(d string) bool { return fsx.Within(norm(d), p) }
	switch {
	case paths.Overlay != "" && p == norm(paths.Overlay):
		return "the claude-kit overlay"
	case (base == "settings.json" || base == "settings.local.json") && (filepath.Base(dir) == ".claude" || dir == norm(paths.ClaudeDir)) &&
		!paths.IsScratch(path):
		// One under scratch is a test fixture no session reads.
		return "a Claude Code settings file"
	case in(paths.LogDir()):
		return "the kit's logs"
	case in(paths.CacheDir()):
		return "the kit's state"
	case paths.Root != "" && in(paths.Root) && !in(filepath.Join(paths.Root, ".claude", "scratch")) &&
		(!checkout(paths) || !fsx.Within(norm(paths.Root), norm(cwd))):
		return "the installed claude-kit plugin"
	}
	return ""
}

// checkout is whether the plugin root is a repository's own top, outside
// Claude's config dir, where installs live: a git init above an install,
// or in one under that dir, doesn't turn it into a checkout.
func checkout(paths config.Paths) bool {
	root := fsx.PhysicalPath(paths.Root)
	dotGit := filepath.Join(root, ".git")
	return (fsx.IsDir(dotGit) || fsx.IsFile(dotGit)) && (paths.ClaudeDir == "" || !fsx.Within(fsx.PhysicalPath(paths.ClaudeDir), root))
}

// ReadBlock blocks a read of a credential file, by a tool or a command.
const ReadBlock = "reading a credential or key file is not permitted"

// GitDirBlock blocks a write inside a .git folder.
const GitDirBlock = "edit inside .git/"

// RCWriteBlock blocks a write to a shell rc file, by a tool or a command.
var RCWriteBlock = "direct write to a shell rc file\n" + layout.KV("do", "use the dotfiles repo")

// ExcludedAllow says why search, which kit rewrote to skip credential
// files, runs with no prompt.
func ExcludedAllow(search string) string {
	return "kit excluded credential files from " + search + " inside the project"
}

// KitSwitchAsk is the prompt for a write to what, as KitSwitch names it.
func KitSwitchAsk(what string) string {
	return "this writes " + what + ", which can turn the kit's checks off or rewrite its record; confirm the change"
}
