package pkgcheck

import (
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/ku5ic/claude-kit/go/internal/fsx"
	"github.com/ku5ic/claude-kit/go/internal/proc"
	"github.com/ku5ic/claude-kit/go/internal/resolve/kittool"
	"github.com/ku5ic/claude-kit/go/internal/sources"
)

var (
	// rubyRequire's name starts with a word character, so gem never reads one
	// as a flag.
	rubyRequire  = regexp.MustCompile(`(?m)^([ \t]*)require[ \t(]+['"](\w[^'"#\n]*)['"]`)
	rubyFallback = regexp.MustCompile(`\brescue\s+LoadError\b`)
	// rubyFeatures are the interpreter's own, in no file gem which finds;
	// java and jruby are JRuby's.
	rubyFeatures = []string{"complex", "enumerator", "fiber", "java", "jruby", "pathname", "rational", "ruby2_keywords", "set", "thread"}
	// rubyElsewhere are gems a lockfile lists for other platforms, or for
	// building nokogiri from source, that no code requires by another name.
	rubyElsewhere = []string{"mini_portile2", "tzinfo-data", "wdm"}
	rubyRelease   = regexp.MustCompile(`^\d+(\.\w+)*$`)
	// rubyPins are the files that pin a project's Ruby, each with its version.
	rubyPins = []struct {
		file    string
		version *regexp.Regexp
	}{
		{".ruby-version", regexp.MustCompile(`^\s*(?:ruby-)?(\S+)`)},
		{".tool-versions", regexp.MustCompile(`(?m)^ruby[ \t]+(\S+)`)},
		{"mise.toml", miseRuby},
		{".mise.toml", miseRuby},
	}
	miseRuby = regexp.MustCompile(`(?m)^\s*ruby\s*=\s*["']?([^"'\n]+)`)
	// rubyNoFile is the line gem which prints for a name it can't find.
	rubyNoFile = regexp.MustCompile(`(?mi)^ERROR:\s+Can't find ruby library file or shared library (\S+)\s*$`)
)

func (l *Lookups) rubyUnknown(path, before, after string) []string {
	names := added(rubyRequires(before), rubyRequires(after))
	if strings.Contains(strings.TrimPrefix(path, l.root), "/templates/") {
		return nil // a generator's file, for the project it generates
	}
	lock := fsx.FindUp(filepath.Dir(path), l.root, "Gemfile.lock")
	if len(names) == 0 || lock == "" {
		return nil
	}
	local, ok := l.localNames(path, ".rb", ".so", ".bundle")
	if !ok {
		return nil
	}
	dir := filepath.Dir(lock)
	names = slices.DeleteFunc(names, func(name string) bool {
		head, _, _ := strings.Cut(name, "/")
		return local[head]
	})
	if len(names) == 0 || !l.installs(dir, sources.RubyDeps(dir)) {
		return nil
	}
	return slices.DeleteFunc(l.noFile(dir, names), func(name string) bool {
		return slices.Contains(l.allMissing("bundle", gemNames(name)), false)
	})
}

// rubyRequires is each library src requires, without its extension, less the
// interpreter's own.
func rubyRequires(src string) []string {
	var out []string
	for _, name := range imports(rubyRequire, rubyFallback, 2, src) {
		name = strings.TrimSuffix(strings.TrimSuffix(name, ".rb"), ".so")
		if head, _, _ := strings.Cut(name, "/"); !slices.Contains(rubyFeatures, head) {
			out = append(out, name)
		}
	}
	return out
}

// installs is whether dir's Ruby has every one of gems. A gem it lacks may
// hold a library of any name, as actionpack holds action_dispatch.
func (l *Lookups) installs(dir string, gems sources.Deps) bool {
	installed := strings.Fields(l.gem(dir, "list", "--no-versions"))
	for gem := range gems {
		if !slices.Contains(installed, gem) && !slices.Contains(rubyElsewhere, gem) {
			return false
		}
	}
	return len(gems) > 0
}

// noFile is each of names that no installed gem and no standard library file
// provides, by gem which. None when gem which can't run.
func (l *Lookups) noFile(dir string, names []string) []string {
	missing := rubyNoFile.FindAllStringSubmatch(l.gem(dir, append([]string{"which"}, names...)...), -1)
	none := make([]string, 0, len(missing))
	for _, m := range missing {
		none = append(none, m[1])
	}
	return none
}

// gem is what gem prints for args with the Ruby dir's project pins, "" when
// it can't run. Its exit status is dropped, since gem which fails when any
// one name has no file. It runs outside the project, since a version manager
// there may start a program the project names.
func (l *Lookups) gem(dir string, args ...string) string {
	bin, err := kittool.Path("gem")
	left, work := time.Until(l.deadline), l.workDir()
	version, ok := l.rubyVersion(dir)
	if left <= 0 || err != nil || work == "" || !ok {
		return ""
	}
	cmd := proc.Command(left, bin, args...)
	cmd.Dir = work
	if version != "" {
		cmd.Env = append(os.Environ(), "ASDF_RUBY_VERSION="+version, "MISE_RUBY_VERSION="+version, "RBENV_VERSION="+version)
	}
	out, _ := cmd.CombinedOutput()
	return string(out)
}

// rubyVersion is the Ruby release the nearest version file from dir up pins,
// "" with none. ok is false for a pin that isn't a plain release, as asdf's
// path:<dir> isn't.
func (l *Lookups) rubyVersion(dir string) (version string, ok bool) {
	for up := range fsx.Up(dir, l.root) {
		for _, pin := range rubyPins {
			data, _ := os.ReadFile(filepath.Join(up, pin.file))
			if m := pin.version.FindSubmatch(data); m != nil {
				return string(m[1]), rubyRelease.Match(m[1])
			}
		}
	}
	return "", true
}

// gemNames are the gems that may hold the library a require names:
// google/cloud/storage is in google-cloud-storage, and active_record in
// activerecord.
func gemNames(name string) []string {
	parts := strings.Split(name, "/")
	head := parts[0]
	out := []string{head, strings.ReplaceAll(head, "_", "-"), plain(head), "ruby-" + head, head + "-ruby"}
	for n := 2; n <= min(len(parts), 3); n++ {
		joined := strings.Join(parts[:n], "-")
		out = append(out, joined, strings.ReplaceAll(joined, "-", "_"))
	}
	return added(nil, out)
}
