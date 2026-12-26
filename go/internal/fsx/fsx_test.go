package fsx

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func put(t *testing.T, path string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, nil, 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestFindUpStopsAtStop(t *testing.T) {
	t.Parallel()
	dir, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	put(t, filepath.Join(dir, "marker"))
	put(t, filepath.Join(dir, "repo/sub/x"))
	if got := FindUp(filepath.Join(dir, "repo/sub"), filepath.Join(dir, "repo"), "marker"); got != "" {
		t.Errorf("found above stop: %q", got)
	}
	if got := FindUp(filepath.Join(dir, "repo/sub"), dir, "marker"); got != filepath.Join(dir, "marker") {
		t.Errorf("got %q", got)
	}
}

func TestAPatternNameMatchesFilesInTheDirectory(t *testing.T) {
	t.Parallel()
	dir, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	put(t, filepath.Join(dir, "[x]/App.csproj"))
	put(t, filepath.Join(dir, "[x]/Lib.csproj"))
	put(t, filepath.Join(dir, "[x]/sub/y"))
	if err := os.Mkdir(filepath.Join(dir, "[x]/Dir.csproj"), 0o755); err != nil {
		t.Fatal(err)
	}
	proj := filepath.Join(dir, "[x]")
	want := []string{filepath.Join(proj, "App.csproj"), filepath.Join(proj, "Lib.csproj")}
	if got := FilesIn(proj, "*.csproj"); !slices.Equal(got, want) {
		t.Errorf("FilesIn(*.csproj) = %v, want %v", got, want)
	}
	if got := FilesIn(proj, "App.csproj"); !slices.Equal(got, want[:1]) {
		t.Errorf("FilesIn(App.csproj) = %v, want %v", got, want[:1])
	}
	if got := FilesIn(proj, "*.sln"); len(got) != 0 {
		t.Errorf("FilesIn(*.sln) = %v, want none", got)
	}
	if got := FindUp(filepath.Join(proj, "sub"), dir, "*.csproj"); got != want[0] {
		t.Errorf("FindUp(*.csproj) = %q, want %q", got, want[0])
	}
}

func TestWritesCreateTheDirectory(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	atomic, appended := filepath.Join(dir, "a/b/state.json"), filepath.Join(dir, "c/log.txt")
	if err := WriteAtomic(atomic, []byte("one"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := WriteAtomic(atomic, []byte("two"), 0o600); err != nil {
		t.Fatal(err)
	}
	for range 2 {
		if err := Append(appended, []byte("x\n")); err != nil {
			t.Fatal(err)
		}
	}
	for path, want := range map[string]string{atomic: "two", appended: "x\nx\n"} {
		if got, err := os.ReadFile(path); err != nil || string(got) != want {
			t.Errorf("%s = %q, %v; want %q", path, got, err, want)
		}
	}
	for _, path := range []string{atomic, appended} {
		if info, err := os.Stat(path); err != nil || info.Mode().Perm() != 0o600 {
			t.Errorf("%s: mode %v, %v; want 0600", path, info.Mode(), err)
		}
	}
}

func TestWithin(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		dir, path string
		want      bool
	}{
		{"/r/app", "/r/app", true},
		{"/r/app", "/r/app/web", true},
		{"/r/app", "/r/app2", false},
		{"/", "/web", true},
		{"/", "/", true},
	} {
		if got := Within(c.dir, c.path); got != c.want {
			t.Errorf("Within(%q, %q) = %v, want %v", c.dir, c.path, got, c.want)
		}
	}
}

// The repo of a path is the one git finds: the walk up for .git
// follows the physical path, as git does, not the link's parents.
func TestRepoRootWalksThePhysicalPath(t *testing.T) {
	t.Parallel()
	dir, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	a, b := filepath.Join(dir, "a"), filepath.Join(dir, "b")
	put(t, filepath.Join(a, ".git", "HEAD"))
	put(t, filepath.Join(b, ".git", "HEAD"))
	put(t, filepath.Join(b, "sub", "x"))
	if err := os.Symlink(filepath.Join(b, "sub"), filepath.Join(a, "link")); err != nil {
		t.Fatal(err)
	}
	if got := RepoRoot(filepath.Join(a, "link")); got != b {
		t.Errorf("RepoRoot through the link = %q, want %q", got, b)
	}
	if got := RepoRoot(dir); got != "" {
		t.Errorf("RepoRoot outside a repo = %q, want none", got)
	}
}

// A link gives a file more names: each hop to it, and a ".." after a link
// goes up from where the link leads.
func TestNamesFollowsEachLink(t *testing.T) {
	t.Parallel()
	dir, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	at := func(name string) string { return filepath.Join(dir, name) }
	put(t, at("real/sub/file"))
	for name, target := range map[string]string{"dir": "real/sub", "two": "one", "one": "real/sub/file", "loop": "loop"} {
		if err := os.Symlink(target, at(name)); err != nil {
			t.Fatal(err)
		}
	}
	for _, c := range []struct {
		path string
		want []string
	}{
		{at("real/./sub/file"), []string{at("real/sub/file")}},
		{at("dir/file"), []string{at("dir/file"), at("real/sub/file")}},
		{at("two"), []string{at("two"), at("one"), at("real/sub/file")}},
		{dir + "/dir/../new", []string{at("new"), at("real/new")}},
		{at("dir") + "/", []string{at("dir"), at("real/sub")}},
		{at("dir/none/new"), []string{at("dir/none/new"), at("real/sub/none/new")}},
		{at("loop"), []string{at("loop")}},
		{"/", []string{"/"}},
		{"sub/../file", []string{"file"}},
	} {
		if got := Names(c.path); !slices.Equal(got, c.want) {
			t.Errorf("Names(%q) = %q, want %q", c.path, got, c.want)
		}
	}
}

// OnDisk names what's there as its folder lists it, by any spelling the disk
// opens, and leaves the rest as written.
func TestOnDiskNamesAFileAsItsFolderListsIt(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	put(t, filepath.Join(root, "web", "Taskfile.yml"))
	put(t, filepath.Join(root, "b.json"))
	if err := os.Symlink("b.json", filepath.Join(root, "a.json")); err != nil {
		t.Fatal(err)
	}
	spellings := map[string]string{
		"web/Taskfile.yml": "web/Taskfile.yml",
		"a.json":           "a.json",
		"web/NEW.json":     "web/NEW.json",
		"new/Dir/x":        "new/Dir/x",
		"../Other/x":       "../Other/x",
		".":                ".",
	}
	if SameDir(filepath.Join(root, "web"), filepath.Join(root, "WEB")) {
		spellings["WEB/taſkﬁle.YML"] = "web/Taskfile.yml"
		spellings["WEB/NEW.json"] = "web/NEW.json"
		spellings["A.JSON"] = "a.json"
	}
	for spelled, want := range spellings {
		if got := OnDisk(root, spelled); got != want {
			t.Errorf("OnDisk(%q) = %q, want %q", spelled, got, want)
		}
	}
}
