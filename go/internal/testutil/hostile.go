package testutil

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/ku5ic/claude-kit/go/internal/git"
)

// HostileRepo is a repo whose own config names a program for each job git
// hands one, and a feat branch, checked out, whose commits, dirty a.txt, and
// stale .gitattributes and b.txt give git each job. feat's HEAD bumps the submodule sub, dirty
// too, HEAD~1 is a merge, and three commits carry a signature, one of each
// kind. ran is the programs
// run since its last call, comma-separated. The developer's own git config is
// off, so no test using it is parallel.
func HostileRepo(t *testing.T) (dir string, ran func() string) {
	t.Helper()
	t.Setenv("GIT_CONFIG_GLOBAL", os.DevNull)
	t.Setenv("GIT_CONFIG_NOSYSTEM", "1")
	dir = hostileHistory(t)
	marks := t.TempDir()
	namePrograms(t, dir, marks)
	// git refreshes the index for a file whose stat alone changed, and runs
	// the post-index-change hooks.
	old := time.Now().Add(-time.Hour)
	for _, name := range []string{".gitattributes", "b.txt"} {
		if err := os.Chtimes(filepath.Join(dir, name), old, old); err != nil {
			t.Fatal(err)
		}
	}
	return dir, func() string {
		t.Helper()
		entries, err := os.ReadDir(marks)
		if err != nil {
			t.Fatal(err)
		}
		names := make([]string, 0, len(entries))
		for _, e := range entries {
			names = append(names, e.Name())
			if err := os.Remove(filepath.Join(marks, e.Name())); err != nil {
				t.Fatal(err)
			}
		}
		return strings.Join(names, ",")
	}
}

// hostileHistory is HostileRepo before its config names any program.
func hostileHistory(t *testing.T) string {
	t.Helper()
	commit := func(repo, name, body string) {
		Put(t, repo, name, body)
		GitID(t, repo, "add", "-A")
		GitID(t, repo, "commit", "-q", "-m", name+" "+strings.TrimSpace(body))
	}
	dir := t.TempDir()
	sub := filepath.Join(dir, "sub")
	Git(t, dir, "init", "-q", "-b", "main")
	Git(t, dir, "init", "-q", "-b", "main", sub)
	Put(t, sub, ".gitattributes", "*.txt filter=probe\n")
	commit(sub, "s.txt", "one\n")
	// The driver's name holds an "=", which a -c override can't carry.
	Put(t, dir, ".gitattributes", "*.txt filter=a=b.c diff=probe merge=probe\n")
	commit(dir, "a.txt", "one\n")
	Git(t, dir, "switch", "-q", "-c", "side")
	commit(dir, "a.txt", "side\n")
	Sign(t, dir, "SSH SIGNATURE")
	Git(t, dir, "switch", "-q", "-c", "feat", "main")
	commit(dir, "a.txt", "feat\n")
	Sign(t, dir, "SIGNED MESSAGE") // x509
	GitID(t, dir, "merge", "-q", "-s", "ours", "-m", "merge", "side")
	commit(sub, "s.txt", "two\n")
	commit(dir, "b.txt", "one\n")
	Sign(t, dir, "PGP SIGNATURE")
	Put(t, dir, "a.txt", "dirty\n")
	Put(t, sub, "s.txt", "dirty\n")

	// An alternate, whose refs core.alternateRefsCommand lists.
	alternate := t.TempDir()
	Git(t, alternate, "init", "-q", "--bare")
	Put(t, dir, ".git/objects/info/alternates", filepath.Join(alternate, "objects")+"\n")
	return dir
}

// Sign rewrites dir's HEAD with a signature of kind, whose header picks the
// program git checks it with. No key signs it.
func Sign(t *testing.T, dir, kind string) {
	t.Helper()
	body, err := git.Output(dir, "cat-file", "commit", "HEAD")
	if err != nil {
		t.Fatal(err)
	}
	header, message, _ := strings.Cut(body, "\n\n")
	cmd := git.Command(dir, "hash-object", "-t", "commit", "-w", "--stdin")
	cmd.Stdin = strings.NewReader(header + "\ngpgsig -----BEGIN " + kind + "-----\n \n x\n -----END " + kind + "-----\n\n" + message)
	signed, err := cmd.Output()
	if err != nil {
		t.Fatal(err)
	}
	Git(t, dir, "update-ref", "HEAD", strings.TrimSpace(string(signed)))
}

// namePrograms points each of dir's config keys that takes a program at one
// that leaves a file in marks, and sets the keys that make git reach them.
func namePrograms(t *testing.T, dir, marks string) {
	t.Helper()
	bin := t.TempDir()
	program := func(name, body string) string {
		path := filepath.Join(bin, name)
		Stub(t, path, "touch '"+filepath.Join(marks, name)+"'\n"+body)
		return path
	}
	for key, value := range map[string]string{
		"core.alternateRefsCommand":  program("alternate-refs", ""),
		"core.fsmonitor":             program("fsmonitor", "exit 1"),
		"diff.external":              program("external", ""),
		"diff.probe.command":         program("driver", ""),
		"diff.probe.textconv":        program("textconv", `cat "$1"`),
		"diff.submodule":             "diff",
		"filter.a=b.c.clean":         program("clean", "cat"),
		"filter.a=b.c.required":      "true",
		"filter.a=b.c.smudge":        program("smudge", "cat"),
		"gpg.openpgp.program":        program("gpg", "exit 1"),
		"gpg.ssh.allowedSignersFile": filepath.Join(dir, ".gitattributes"), // git wants one that exists
		"gpg.ssh.program":            program("gpg-ssh", "exit 1"),
		"gpg.x509.program":           program("gpg-x509", "exit 1"),
		"hook.probe.command":         program("config-hook", ""),
		"hook.probe.event":           "post-index-change",
		"log.diffMerges":             "remerge",
		"log.showSignature":          "true",
		"man.probe.cmd":              program("man", ""),
		"man.viewer":                 "probe",
		"merge.probe.driver":         program("merge", ""),
		"pretty.sig":                 "%h %G?",
	} {
		Git(t, dir, "config", key, value)
	}
	Git(t, filepath.Join(dir, "sub"), "config", "diff.external", program("sub-external", ""))
	Git(t, filepath.Join(dir, "sub"), "config", "filter.probe.clean", program("sub-clean", "cat"))
	// Writing a ref runs this one.
	Git(t, dir, "config", "--add", "hook.probe.event", "reference-transaction")
	for _, hook := range []string{"post-index-change", "reference-transaction"} {
		Stub(t, filepath.Join(dir, ".git", "hooks", hook), "touch '"+filepath.Join(marks, "hook")+"'\n")
	}
}

// PartialClone is a Promisor repo whose feat branch, checked out, renames
// main's old.txt to new.txt and edits it, while the repo lacks old.txt's
// blob, as a clone with --filter=blob:none does.
func PartialClone(t *testing.T) (dir, ran string) {
	t.Helper()
	dir = t.TempDir()
	Git(t, dir, "init", "-q", "-b", "main")
	Put(t, dir, "old.txt", "one\ntwo\nthree\n")
	Git(t, dir, "add", "-A")
	GitID(t, dir, "commit", "-q", "-m", "old")
	Git(t, dir, "switch", "-q", "-c", "feat")
	Git(t, dir, "mv", "old.txt", "new.txt")
	Put(t, dir, "new.txt", "one\ntwo\nfour\n")
	GitID(t, dir, "commit", "-q", "-a", "-m", "new")
	DropBlob(t, dir, "main:old.txt")
	return dir, Promisor(t, dir)
}

// DropBlob deletes the loose blob spec names from dir's repo.
func DropBlob(t *testing.T, dir, spec string) {
	t.Helper()
	blob, err := git.Line(dir, "rev-parse", spec)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(filepath.Join(dir, ".git", "objects", blob[:2], blob[2:])); err != nil {
		t.Fatal(err)
	}
}

// Promisor makes dir a partial clone whose own config names the program
// that fetches a missing object, and returns the file the program leaves.
func Promisor(t *testing.T, dir string) (ran string) {
	t.Helper()
	bin := t.TempDir()
	fetcher, ran := filepath.Join(bin, "fetcher"), filepath.Join(bin, "ran")
	Stub(t, fetcher, "touch '"+ran+"'; exit 1")
	for key, value := range map[string]string{
		"core.repositoryFormatVersion": "1",
		"extensions.partialClone":      "origin",
		"remote.origin.url":            bin,
		"remote.origin.uploadpack":     fetcher,
	} {
		Git(t, dir, "config", key, value)
	}
	return ran
}
