package codegraph

import (
	"fmt"
	"io"
	"maps"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"

	"github.com/ku5ic/claude-kit/go/internal/git"
	"github.com/ku5ic/claude-kit/go/internal/lazyre"
)

const (
	// maxFilesPerCommit skips bulk commits: a rename or a format pass
	// couples everything it touches.
	maxFilesPerCommit = 30
	// minShared is how many commits a pair shares before it counts.
	minShared = 5
)

// couplingNoise changes alongside everything: lock files, manifests, CI,
// docs, and generated files. Data files stay in: flags.json and
// routes.yaml are the registries hidden coupling exposes.
var couplingNoise = lazyre.New(`\.snap$|\.lock$|-lock\.|go\.(sum|mod)$|generated|\.(md|svg|css|scss|txt)$|(^|/)\.github/` +
	`|(^|/)(package|composer|tsconfig[^/]*)\.json$|(^|/)(Cargo|pyproject)\.toml$|(^|/)pubspec\.yaml$`)

// Coupling reads logFile, from git log --format='--%H' --name-only, and
// resolved, the imports-resolved.tsv Deps writes, and writes to out each
// pair of files in different directories that changed together at least
// minShared times, under a header row: shared commits, coupling degree
// (shared over the less-changed file's commits), whether either imports
// the other, and both paths. A file root no longer tracks, or one under
// skipDirs or testdata, as imports and deps skip it, is in no pair.
func Coupling(logFile, resolved, root string, skipDirs []string, out io.Writer) error {
	history, err := os.Open(filepath.Clean(logFile))
	if err != nil {
		return err
	}
	defer history.Close()
	commits, err := readCommits(history)
	if err != nil {
		return err
	}
	tracked, err := trackedFiles(root, skipDirs)
	if err != nil {
		return err
	}
	changes, pairs := cochanges(commits, tracked)
	rows, err := readTSV(resolved, 2)
	if err != nil {
		return err
	}
	imports := map[pair]bool{}
	for _, r := range rows {
		imports[pair{moduleStem(r[0]), targetID(r[0], r[1], tracked)}] = true
	}
	fmt.Fprintln(out, "shared\tdegree\tlink\tfile_a\tfile_b")
	for _, p := range byCount(pairs, pair.compare) {
		shared := pairs[p]
		if shared < minShared {
			break
		}
		link := "no-import"
		if imports[pair{moduleStem(p.a), importTarget(p.b)}] || imports[pair{moduleStem(p.b), importTarget(p.a)}] {
			link = "imports"
		}
		fmt.Fprintf(out, "%d\t%.2f\t%s\t%s\t%s\n", shared, degree(shared, changes, p), link, p.a, p.b)
	}
	return nil
}

// Partner is a file that changes together with another: the commits they
// share, and their coupling degree, as Coupling counts both.
type Partner struct {
	File   string
	Shared int
	Degree float64
}

// Partners is each file Coupling would pair with file over the last
// defaultSince, most shared commits first.
func Partners(root, file string, skipDirs []string) ([]Partner, error) {
	history, err := gitLog(root, defaultSince, "--%H")
	if err != nil {
		return nil, err
	}
	commits, err := readCommits(strings.NewReader(history))
	if err != nil {
		return nil, err
	}
	tracked, err := trackedFiles(root, skipDirs)
	if err != nil {
		return nil, err
	}
	changes, pairs := cochanges(commits, tracked)
	maps.DeleteFunc(pairs, func(p pair, shared int) bool { return shared < minShared || p.a != file && p.b != file })
	var partners []Partner
	for _, p := range byCount(pairs, pair.compare) {
		other := p.a
		if other == file {
			other = p.b
		}
		partners = append(partners, Partner{other, pairs[p], degree(pairs[p], changes, p)})
	}
	return partners, nil
}

// degree is a pair's shared commits over its less-changed file's.
func degree(shared int, changes map[string]int, p pair) float64 {
	return float64(shared) / float64(min(changes[p.a], changes[p.b]))
}

// trackedFiles is each file root tracks, less those under skipDirs.
func trackedFiles(root string, skipDirs []string) (map[string]bool, error) {
	files, err := git.Paths(root, "ls-files", "-z")
	if err != nil {
		return nil, fmt.Errorf("git ls-files: %w", err)
	}
	tracked := map[string]bool{}
	for _, f := range files {
		if !skipped(f, skipDirs) {
			tracked[f] = true
		}
	}
	return tracked, nil
}

// cochanges is how many commits changed each tracked file, and each pair
// of tracked files in different directories, skipping a commit past
// maxFilesPerCommit.
func cochanges(commits []commit, tracked map[string]bool) (map[string]int, map[pair]int) {
	changes, pairs := map[string]int{}, map[pair]int{}
	for _, c := range commits {
		if c.size > maxFilesPerCommit {
			continue
		}
		files := slices.DeleteFunc(c.files, func(f string) bool { return !tracked[f] })
		for _, f := range files {
			changes[f]++
		}
		slices.Sort(files)
		files = slices.Compact(files)
		for i, a := range files {
			for _, b := range files[i+1:] {
				if dirOf(a) != dirOf(b) {
					pairs[pair{a, b}]++
				}
			}
		}
	}
	return changes, pairs
}

// importTarget is how imports-resolved.tsv names file as an import's
// target: a Go file by its package's directory, any other by its module stem.
func importTarget(file string) string {
	if path.Ext(file) == ".go" {
		return dirOf(file)
	}
	return moduleStem(file)
}

// commit is one commit's changed files, minus noise and tests, and how
// many files it changed before those went.
type commit struct {
	files []string
	size  int
}

// readCommits is each commit in history, a git log as Coupling reads it.
func readCommits(history io.Reader) ([]commit, error) {
	rows, err := linesOf(history)
	var commits []commit
	for _, line := range rows {
		line = strings.TrimSpace(line)
		switch {
		case strings.HasPrefix(line, "--"):
			commits = append(commits, commit{})
		case line != "" && len(commits) > 0:
			c := &commits[len(commits)-1]
			c.size++
			if !couplingNoise().MatchString(line) && !testOrStory().MatchString(line) {
				c.files = append(c.files, line)
			}
		}
	}
	return commits, err
}
