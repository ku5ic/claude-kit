package project

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/ku5ic/claude-kit/go/internal/testutil"
)

func tmp(t *testing.T) string {
	t.Helper()
	return testutil.Physical(t, t.TempDir())
}

// pnpm root with packages/a, a uv project at services/api, and an untracked
// node_modules manifest that must not count.
func monorepo(t *testing.T) string {
	dir := tmp(t)
	testutil.Git(t, dir, "init", "-q", "-b", "main")
	testutil.Put(t, dir, "package.json", `{"name":"root","private":true}`)
	testutil.Put(t, dir, "pnpm-workspace.yaml", "packages:\n  - \"packages/*\"\n")
	testutil.Put(t, dir, "pnpm-lock.yaml", "")
	testutil.Put(t, dir, "packages/a/package.json", `{"name":"a","scripts":{"test":"vitest"}}`)
	testutil.Put(t, dir, "services/api/pyproject.toml", "[project]\nname = \"api\"\n")
	testutil.Put(t, dir, "services/api/uv.lock", "")
	testutil.Put(t, dir, "node_modules/dep/package.json", `{"name":"dep"}`)
	testutil.Git(t, dir, "add", "package.json", "pnpm-workspace.yaml", "pnpm-lock.yaml", "packages", "services")
	return dir
}

func TestSubprojectsRootWorkspaceAndNested(t *testing.T) {
	dir := monorepo(t)
	if got := strings.Join(Subprojects(dir), "\n"); got != ".\npackages/a\nservices/api" {
		t.Errorf("got %q", got)
	}
}

func TestSubprojectsRespectMaxDepth(t *testing.T) {
	dir := tmp(t)
	testutil.Git(t, dir, "init", "-q", "-b", "main")
	testutil.Put(t, dir, "a/b/c/d/package.json", "{}")
	testutil.Put(t, dir, "a/b/c/d/e/package.json", "{}")
	testutil.Git(t, dir, "add", "a")
	if got := strings.Join(Subprojects(dir), "\n"); got != ".\na/b/c/d" {
		t.Errorf("got %q", got)
	}
}

func TestSubprojectsFindProjectFilesByPattern(t *testing.T) {
	dir := tmp(t)
	testutil.Git(t, dir, "init", "-q", "-b", "main")
	testutil.Put(t, dir, "App.slnx", "")
	testutil.Put(t, dir, "src/Api/Api.csproj", "<Project />\n")
	testutil.Git(t, dir, "add", "-A")
	if got := strings.Join(Subprojects(dir), "\n"); got != ".\nsrc/Api" {
		t.Errorf("got %q", got)
	}
}

func TestSubprojectsGoWorkAndCargoMembers(t *testing.T) {
	dir := tmp(t)
	testutil.Git(t, dir, "init", "-q", "-b", "main")
	for _, d := range []string{"svc", "tools", "with space", "crates/x"} {
		if err := os.MkdirAll(filepath.Join(dir, d), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	testutil.Put(t, dir, "go.work", "go 1.22\n\nuse (\n\t./svc\n\t\"./with space\"\n)\nuse ./tools\n")
	testutil.Put(t, dir, "Cargo.toml", "[workspace]\nmembers = [\"crates/*\"]\n")
	if got := strings.Join(Subprojects(dir), "\n"); got != ".\ncrates/x\nsvc\ntools\nwith space" {
		t.Errorf("got %q", got)
	}
}

func globbed(dir, pattern string) string { return strings.Join(globDirs(dir, pattern), ",") }

func TestGlobDirsSkipsDotDirs(t *testing.T) {
	dir := tmp(t)
	for _, d := range []string{"apps/web", "apps/.hidden", "apps/deep/nested"} {
		testutil.Mkdir(t, filepath.Join(dir, d))
	}
	testutil.Put(t, dir, "apps/file", "")
	if got := globbed(dir, "apps/*"); got != "apps/deep,apps/web" {
		t.Errorf("apps/* = %q", got)
	}
}

// ** reaches into every folder, so it takes only one the repo keeps a
// manifest in: installed packages have manifests too.
func TestGlobstarTakesOnlyTheReposOwnPackages(t *testing.T) {
	dir := tmp(t)
	for _, f := range []string{
		"apps/package.json", "apps/web/package.json", "apps/web/ui/package.json", "apps/new/pyproject.toml", "apps/plain/src/x.ts", "apps/.hidden/package.json",
		"apps/web/node_modules/leftish/package.json", "apps/node_modules/@a/b/package.json", "apps/web/out/package.json",
	} {
		testutil.Put(t, dir, f, "{}")
	}
	if got, want := globbed(dir, "apps/**"), "apps,apps/new,apps/plain,apps/plain/src,apps/web,apps/web/out,apps/web/ui"; got != want {
		t.Errorf("outside git: apps/** = %q, want %q", got, want)
	}
	testutil.Git(t, dir, "init", "-q")
	testutil.Put(t, dir, ".gitignore", "node_modules\nout\n")
	testutil.Git(t, dir, "add", "apps/package.json", "apps/web/package.json", "apps/web/ui")
	for pattern, want := range map[string]string{
		"apps/**":    "apps,apps/new,apps/web,apps/web/ui",
		"**":         "apps,apps/new,apps/web,apps/web/ui",
		"apps/**/*":  "apps/new,apps/web,apps/web/ui",
		"apps/**/ui": "apps/web/ui",
		"**/web":     "apps/web",
	} {
		if got := globbed(dir, pattern); got != want {
			t.Errorf("%s = %q, want %q", pattern, got, want)
		}
	}
	testutil.Put(t, dir, "pnpm-workspace.yaml", "packages:\n  - \"apps/**\"\n")
	if got, want := strings.Join(Subprojects(dir), ","), ".,apps,apps/new,apps/web,apps/web/ui"; got != want {
		t.Errorf("Subprojects = %q, want %q", got, want)
	}
}
