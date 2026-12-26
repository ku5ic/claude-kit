package bashguard

import (
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/ku5ic/claude-kit/go/internal/testutil"
)

// The guard reads a find's tests as find does: each file find prints is one
// the guard says find may reach, and where it can tell, no other is.
func TestAFindReachesTheFilesFindPrints(t *testing.T) {
	t.Parallel()
	dir := testutil.Physical(t, t.TempDir())
	for _, name := range []string{".git/config", ".git/hooks/pre-commit", ".git/hooks/a.sample", "src/a.go", "src/b.md", "src/deep/hooks/c.go", "node_modules/x/a.go", "a.go", "!"} {
		testutil.Write(t, filepath.Join(dir, name), "x\n")
	}
	for _, c := range []struct {
		tests string
		loose bool // some test here is one the guard can't tell
	}{
		{"", false},
		{"-name '*.go'", false},
		{"-name '.*'", false},
		{"-iname 'A.GO'", false},
		{"-path '*it/hooks/*'", false},
		{"-path './.g?t/*'", false},
		{"-path './.[!a]it/hooks'", false},
		{"-path '*hooks*' -name '*.go'", false},
		{"-not -path './.git/*'", false},
		{"! -path '*/.git/*' ! -path '*/node_modules/*' -name '*.go'", false},
		{"-path ./.git -prune -o -name '*.go'", false},
		{"-name node_modules -prune -o -name .git -prune -o -name 'a*'", false},
		{"'(' -name .git -o -name node_modules ')' -prune -o -name '*o*'", false},
		{"! '(' -path './.git*' -o -name '*.md' ')'", false},
		{"'(' -path './.git/*' -a -name '*.sample' ')' -o -name '*.md'", false},
		{"'(' -name a.go -o -name b.md", false},
		{"! ! -name b.md", false},
		{"-name a.go , -name b.md", false},
		{"-maxdepth 1 -name '*'", false},
		{"-maxdepth 2 -path '*/a.go'", false},
		{"-type f -name '*.go'", false},
		{"-type d", true},
		{"! -type d -path '*/hooks/*'", true},
		{"-regex '.*it/hooks/.*'", false},
		{"-not -regex '.*it/hooks/.*' -name '*e*'", false},
		{"-not -regex './src/[a-d]*' -path './src/*'", true},
		{"-not -regex './.gi[a-t]*/hooks/.*' -name '*e*'", true},
		{"-regex './.\\.go'", false},
		{"-regex './s.*/.*o*d'", false},
		{"-iregex '.*/B.MD'", false},
		{"-regex '.*/\\(src\\)/a.go'", true},
		{"-not -regex '.*\\.\\(go\\|md\\)'", true},
		{"-depth 2 -name '*.go'", false},
		{"! -depth 1 -name '*.go'", false},
		{"-newer '!' -name '*.go'", true},
		{"-type f -size -9k -mtime -9 ! -empty -name '*.go'", true},
		{"-exec echo + '!' ';' -name '*.go'", true},
		{"-name a.go ! -path './a.go'", false},
		{"! -path './\\*' -name '*.go'", false},
		{"-path ./.git -prune -o -name '*e*' -depth", true},
		{"-depth -path ./.git -prune -o -name '*e*'", true},
	} {
		t.Run(c.tests, func(t *testing.T) {
			t.Parallel()
			closing := ""
			if strings.Count(c.tests, "'('") > strings.Count(c.tests, "')'") {
				closing = " ')'"
			}
			// -mindepth, since the guard looks only below each folder.
			find := exec.CommandContext(t.Context(), "sh", "-c", "find . -mindepth 1 "+c.tests+" -print"+closing)
			find.Dir = dir
			printed, err := find.Output()
			if err != nil && (strings.Contains(c.tests, ",") || strings.Contains(c.tests, "-depth ")) {
				t.Skip(err) // kit: allow only GNU find has a ",", and only BSD's a -depth <n>
			}
			if err != nil {
				t.Fatal(err)
			}
			var want []string
			for file := range strings.Lines(string(printed)) {
				if folder := filepath.Dir(filepath.Join(dir, strings.TrimSpace(file))); !slices.Contains(want, folder) {
					want = append(want, folder)
				}
			}
			w := newWriteWalk("find . "+c.tests+` -execdir x \;`+closing, dir, dir, "")
			words := w.st.segs[0].Calls[0].Words
			got := w.holding(w.searchOf(words[1:], runsOf("find", words[1:])[0]), dir, ".")
			for i := range got {
				got[i] = filepath.Clean(got[i])
			}
			for _, folder := range want {
				if !slices.Contains(got, folder) {
					t.Errorf("find prints a file in %s, which the guard leaves out", folder)
				}
			}
			for _, folder := range got {
				if !c.loose && !slices.Contains(want, folder) {
					t.Errorf("the guard counts %s, where find prints nothing", folder)
				}
			}
		})
	}
}
