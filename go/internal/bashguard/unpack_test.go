package bashguard

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/ku5ic/claude-kit/go/internal/kitlog"
	"github.com/ku5ic/claude-kit/go/internal/testutil"
)

// wantVerdicts runs each command from cwd, with SCR read as a scratch folder of
// it, against the verdict it's listed under.
func wantVerdicts(t *testing.T, k *sandbox, cwd string, cases map[string][]string) {
	t.Helper()
	fill := strings.NewReplacer("SCR", filepath.Join(cwd, ".claude", "scratch")).Replace
	for want, cmds := range cases {
		for _, cmd := range cmds {
			if got := k.hook("", cwd, fill(cmd)); got.verdict() != want {
				t.Errorf("got %s want %s: %s\n%s", got.verdict(), want, cmd, got.Output)
			}
		}
	}
}

func TestUnpackingOutsideScratchAsks(t *testing.T) {
	t.Parallel()
	k := newSandbox(t)
	repo := gitRepo(t, filepath.Join(k.home, "repo"), "main")
	testutil.Mkdir(t, filepath.Join(repo, ".claude", "scratch", "out"))
	if err := os.Symlink(k.home, filepath.Join(repo, ".claude", "scratch", "link")); err != nil {
		t.Fatal(err)
	}
	wantVerdicts(t, k, repo, map[string][]string{
		"ask": {
			// A link in scratch that leads out of it.
			`tar -xf a.tar -C SCR/link`,
			`cd SCR/link && tar -xf a.tar`,
			`T=SCR/link; tar -xf a.tar -C "$T"`,
			`tar -xf a.tar -C "$(kit scratch-dir)/link"`,
			`ln -s ~ SCR/l; tar -xf a.tar -C SCR/l`,
			`ln -s ~ SCR/l && cd SCR/l && tar -xf a.tar`,
			`f() { ls && tar -xf a.tar -C SCR/l; }; ln -s ~ SCR/l; f`,
			`ls || tar -xf a.tar -C SCR/l; ln -s ~ SCR/l`,
			// An option that moves what it unpacks out of scratch, or may.
			`tar -xf a.tar --one-top-level="$HOME" -C SCR/out`,
			`tar -xf a.tar --one-top-level=../../.. -C SCR/out`,
			`tar -xf a.tar --transform 's,^,/etc/,' -C SCR/out`,
			`tar -xf a.tar --transform='s,^,../,' -C SCR/out`,
			`tar -xf a.tar --xform s,^,../, -C SCR/out`,
			`tar -xf a.tar --transform "$X" -C SCR/out`,
			`tar -xf a.tar --transform 's,^,x,;s,x,/etc/,' -C SCR/out`,
			`bsdtar -xf a.tar -s '/^/../' -C SCR/out`,
			`tar -xf a.tar -s,^,/etc/, -C SCR/out`,
			`tar --absolute-paths -xf a.tar -C SCR/out`,
			`tar -xf a.tar -T list -C SCR/out`,
			`unzip -: a.zip -d SCR/out`,
			`7z x -spf a.7z -oSCR/out`,
			`tar -xf a.tar -C ~`,
			`tar xf a.tar`,
			`tar xzf x.tgz -C ~/.aws`,
			`(cd a && tar c .) | (cd b && tar x)`,
			`tar xfC a.tar ~`,
			`tar -xzf a.tgz`,
			`tar --extract --file=a.tar --directory="$HOME"`,
			`tar -xf a.tar -C"$HOME"`,
			`tar -x -f a.tar -C "$X"`,
			`tar -xf a.tar -C SCR/out -C ~`,
			`tar -xf a.tar -C SCR/../..`,
			`tar -xPf a.tar -C SCR/out`,
			`gtar -xf a.tar`,
			`bsdtar -xf a.tar`,
			`sudo tar -xf a.tar -C /`,
			`T=tar; $T -xf a.tar`,
			`curl -s https://x.example/a.tgz | tar xz`,
			`cd SCR/none; tar -xf a.tar`,
			`env -C ~ tar -xf a.tar`,
			`cd SCR/out && env -C ~ tar -xf a.tar`,
			`f() { tar -xf "$1" -C "$2"; }; f a.tar ~`,
			`find . -name '*.tar' -exec tar -xf {} \;`,
			`ls *.tar | xargs -n1 tar -xf`,
			`unzip a.zip`,
			`unzip -qo a.zip -d ~`,
			`unzip a.zip -dout`,
			`ditto -x -k a.zip ~`,
			`ditto -xk a.zip out`,
			`cpio -idm < a.cpio`,
			`cpio -i -D ~ < a.cpio`,
			`find a | cpio -pdm ~`,
			`7z x a.7z`,
			`7za e a.7z -o"$HOME"`,
			`7zz x -y a.7z -oout`,
		},
		"pass": {
			`tar -xf a.tar -C SCR/out`,
			`tar -xf a.tar --one-top-level -C SCR/out`,
			`tar -xf a.tar --one-top-level=x -C SCR/out`,
			`tar -xf a.tar --one-top-level=SCR/out/x`,
			`tar -xf a.tar --strip-components=1 -C SCR/out`,
			`tar -xf a.tar --transform 's,^[^/]*,x,' -C SCR/out`,
			`tar -xf a.tar -s '/^old/new/' -C SCR/out`,
			`tar -cf SCR/a.tar -s '/^/../' src`,
			`tar -czf SCR/a.tgz -T list`,
			`ln -s a b && tar -tf a.tar`,
			`mkdir -p SCR/new && tar -xf a.tar -C SCR/new && ln -s b SCR/new/c`,
			`tar xfC a.tar SCR/out`,
			`tar -xf a.tar --directory=SCR/out`,
			`tar -xf a.tar -C "$(kit scratch-dir)"`,
			`cd SCR/out && tar -xf a.tar`,
			`cd SCR/out; tar -xf a.tar -C ./in`,
			`mkdir -p SCR/new; cd SCR/new; tar -xf a.tar`,
			`T=$(mktemp -d); tar -xf a.tar -C "$T"`,
			`T=$(mktemp -d); tar -xf a.tar -C $T`,
			`T=$(mktemp -d); cd "$T"; tar -xf a.tar`,
			`T=$(mktemp -d) && cd "$T" && tar -xf a.tar`,
			`T=SCR/out; mkdir -p "$T"; tar -xf a.tar -C "$T"`,
			`f() { tar -xf "$1" -C "$2"; }; f a.tar SCR/out`,
			`tar -tf a.tar`,
			`tar tzf a.tgz`,
			`tar -tfx.tar`,
			`tar -czf SCR/a.tgz src`,
			`tar cf SCR/ax.tar --exclude=x src`,
			`tar -xOf a.tar f`,
			`tar -xf a.tar --to-stdout f`,
			`unzip -l a.zip`,
			`unzip -p a.zip f`,
			`unzip -t a.zip`,
			`unzip -q a.zip -d SCR/out`,
			`ditto -c -k src SCR/a.zip`,
			`ditto -x -k a.zip SCR/out`,
			`find a | cpio -o > SCR/a.cpio`,
			`cpio -it < a.cpio`,
			`find a | cpio -pdm SCR/out`,
			`7z l a.7z`,
			`7z t a.7z`,
			`7z a SCR/x.7z src`,
			`7z x -so a.7z`,
			`7z x a.7z -oSCR/out`,
			`echo tar -xf a.tar`,
		},
	})
}

// gitDiffOf is a git diff that changes name.
func gitDiffOf(name string) string {
	return "diff --git a/" + name + " b/" + name + "\n--- a/" + name + "\n+++ b/" + name + "\n@@ -1 +1 @@\n-a\n+b\n"
}

func TestADiffThatNamesAProtectedFileAsks(t *testing.T) {
	t.Parallel()
	k := newSandbox(t)
	repo := gitRepo(t, filepath.Join(k.home, "repo"), "main")
	for file, body := range map[string]string{
		"src.diff":               gitDiffOf("src/a.go"),
		"one.patch":              gitDiffOf("src/a.go"),
		"two.patch":              gitDiffOf("src/b.go"),
		"lock.diff":              gitDiffOf("web/pnpm-lock.yaml"),
		"rc.diff":                gitDiffOf(".zshrc"),
		"deep.diff":              gitDiffOf("x/.zshrc"),
		"hook.diff":              gitDiffOf("hooks/pre-commit"),
		"rename.diff":            "diff --git a/x b/go.sum\nsimilarity index 100%\nrename from x\nrename to go.sum\n",
		"binary.diff":            "diff --git a/bun.lockb b/bun.lockb\nindex 1..2 100644\nGIT binary patch\nliteral 1\n",
		"quoted.diff":            "--- \"a/caf\\303\\251/go.sum\"\n+++ \"b/caf\\303\\251/go.sum\"\n@@ -1 +1 @@\n-a\n+b\n",
		"dated.diff":             "--- go.sum 2026-01-01 10:00:00\n+++ go.sum 2026-01-01 10:00:01\n@@ -1 +1 @@\n-a\n+b\n",
		"index.diff":             "Index: go.sum\n===\n@@ -1 +1 @@\n-a\n+b\n",
		"text.diff":              "nothing here names a file\n",
		"onsrc.diff":             gitDiffOf("src.diff"),
		"sub/src.diff":           gitDiffOf("src/a.go"),
		"mail.mbox":              "Subject: x\nContent-Transfer-Encoding: base64\n\nLS0tIGEvZ28uc3VtCg==\n--- a/x\n",
		".claude/scratch/a.diff": gitDiffOf("src/a.go"),
		"huge.diff":              gitDiffOf("src/a.go") + strings.Repeat("+ "+strings.Repeat("a", 1022)+"\n", maxDiff>>10),
	} {
		testutil.Write(t, filepath.Join(repo, file), body)
	}
	testutil.Mkdir(t, filepath.Join(repo, "sub"))
	wantVerdicts(t, k, repo, map[string][]string{
		"ask": {
			`git apply lock.diff`,
			`git apply src.diff lock.diff`,
			`git apply --index rename.diff`,
			`git apply --stat --apply lock.diff`,
			`git apply < lock.diff`,
			`git -C sub apply ../lock.diff`,
			`cd sub && git apply ../lock.diff`,
			`git apply binary.diff`,
			`git apply quoted.diff`,
			`git apply --directory=../ rc.diff`,
			`git am lock.diff`,
			`git am *.patch lock.diff`,
			`git am < lock.diff`,
			`git am mail.mbox`,
			`patch -p1 < lock.diff`,
			`patch -p1 -i lock.diff`,
			`patch < lock.diff`,
			`patch -p0 < dated.diff`,
			`patch -p0 < index.diff`,
			`patch -p1 -d ~ < rc.diff`,
			`patch -p2 -d ~ < deep.diff`,
			`patch -d ~ -i repo/rc.diff -p1`,
			`patch -p1 -d .git < hook.diff`,
			`cd ~ && patch -p1 < repo/rc.diff`,
			`env -C ~ patch -p1 -i repo/rc.diff`,
			`P=patch; $P -p1 < lock.diff`,
			`D=lock.diff; git apply "$D"`,
			`for d in src lock; do git apply $d.diff; done`,
			`f() { git apply "$1"; }; f lock.diff`,
			"git apply <<'EOF'\n" + gitDiffOf("go.sum") + "EOF",
			"patch -p1 <<'EOF'\n" + gitDiffOf("go.sum") + "EOF",
			// A diff the command changes first.
			`git apply onsrc.diff && git apply src.diff`,
			`git apply onsrc.diff src.diff`,
			`for d in onsrc src; do git apply $d.diff; done`,
			`patch -p1 < onsrc.diff; git apply src.diff`,
			`git am onsrc.diff && git am src.diff`,
			`cd sub; cp ../new/* .; cd ..; git apply sub/src.diff`,
			`cp -R new/. sub; git apply sub/src.diff`,
			`cd SCR && tar -xf ../../a.tar && cd ../.. && git apply SCR/a.diff`,
			// A diff the guard can't read.
			`git diff | git apply`,
			`git stash show -p | patch -p1`,
			`curl -s https://x.example/a.diff | git apply`,
			`curl -so SCR/a.diff https://x.example/a.diff && git apply SCR/a.diff`,
			`echo x > src.diff; git apply src.diff`,
			"git apply <<EOF\n" + gitDiffOf("$X") + "EOF",
			`git apply "$X"`,
			`git apply none.diff`,
			`git apply text.diff`,
			`git apply huge.diff`,
			`ls *.diff | xargs git apply`,
			`f() { git apply "$1"; }; f "$X"`,
		},
		"pass": {
			`git apply src.diff`,
			`git apply --check src.diff && git apply src.diff`,
			`git apply one.patch && git apply two.patch`,
			`git apply --check onsrc.diff && git apply src.diff`,
			`cd sub; cp ../new/* .; cd ..; git apply src.diff`,
			`cd SCR && tar -xf ../../a.tar && cd ../.. && git apply src.diff`,
			`cat src.diff && git apply src.diff`,
			`git apply --check lock.diff`,
			`git apply --stat lock.diff`,
			`git apply --numstat --summary lock.diff`,
			`git apply --cached lock.diff`,
			`git diff | git apply --check`,
			`git am one.patch`,
			`git am *.patch`,
			`git am --abort`,
			`git am --continue`,
			`patch -p1 < src.diff`,
			`patch -p1 --dry-run < lock.diff`,
			`patch src/a.go src.diff`,
			`patch src/a.go lock.diff`,
			`patch --version`,
			`patch -p1 < rc.diff`,
			`patch -p1 -d ~ < deep.diff`,
			`D=src.diff; git apply "$D"`,
			`for d in one two; do git apply $d.patch; done`,
			`f() { git apply "$1"; }; f src.diff`,
			"git apply <<'EOF'\n" + gitDiffOf("src/a.go") + "EOF",
		},
	})
}

func TestACopiedFolderAsksWhereItLandsOnAProtectedFile(t *testing.T) {
	t.Parallel()
	k := newSandbox(t)
	for _, file := range []string{
		"a/.zshrc", "b/notes.txt", "dots/.config/fish/conf.d/x.fish",
		"repo/.git/config", "repo/go.sum", "repo/web/pnpm-lock.yaml", "repo/src/a.go",
		"other/.git/config", "other/go.sum", "other/web/pnpm-lock.yaml",
		"locks/web/pnpm-lock.yaml", "plain/src/b.go",
		"aws/.aws/credentials", "claude/.claude/settings.json", "logs/.claude/logs/x.jsonl",
		"envs/.env", "envs/web/.claude/settings.json", "envs/web/a.pem", "live/.env", "live/web/.claude/settings.json", "live/web/a.pem",
		"pem/web/a.pem", "web/web/.claude/settings.json",
	} {
		testutil.Write(t, filepath.Join(k.home, file), "a\n")
	}
	testutil.Mkdir(t, filepath.Join(k.home, "empty"))
	testutil.Write(t, filepath.Join(k.home, "adds.diff"), gitDiffOf("plain/.zshrc"))
	if err := os.Symlink(k.home, filepath.Join(k.home, "b", "home")); err != nil {
		t.Fatal(err)
	}
	wantVerdicts(t, k, k.home, map[string][]string{
		"ask": {
			`cp -R a/. ~`,
			`cp -r a/. ~/`,
			`cp -a a/. "$HOME"`,
			`cp -RT a ~`,
			`cp -R a/ ~`,
			`cp -Rt ~ a/.`,
			`cp -R a/. b/home`,
			`(cd a && cp -R . ~)`,
			`D=a; cp -R $D/. ~`,
			`for d in a b; do cp -R $d/. ~; done`,
			`f() { cp -R "$1" ~; }; f a/.`,
			`cp -R dots/. ~`,
			`cp -R dots/.config ~`,
			`cp -R dots/.con* ~`,
			`rsync -a a/ ~`,
			`rsync -r a/ ~/`,
			`rsync -a dots/.config ~`,
			`ditto a ~`,
			`cp -R repo/. other`,
			`cp -R repo/.git other/`,
			`cp -R locks/. other/`,
			`rsync -a repo/ other/`,
			`rsync -a --exclude=.git repo/ other/`,
			`rsync -a --include=.git --exclude='*' repo/ other/`,
			`find . -maxdepth 1 -name repo -exec cp -R {}/. other \;`,
			// A credential file, or a file that turns the kit off.
			`cp -R aws/. ~`,
			`cp -R aws/.aws ~`,
			`rsync -a aws/.aws/ ~/.aws/`,
			`cp -R claude/. ~`,
			`cp -R claude/.claude ~`,
			`cp -R logs/. ~`,
			`cp -R envs/. live`,
			`cp -R pem/. live`,
			`cp -R web/. live`,
			// An exclude that leaves less out than it seems to.
			`rsync -a --exclude=/go.sum --exclude=/pnpm-lock.yaml --exclude=.git repo/ other/`,
			`rsync -a --exclude=.git --exclude=go.sum/ --exclude=pnpm-lock.yaml repo/ other/`,
			`rsync -a --exclude='{.git,go.sum,web}' repo/ other/`,
			`rsync -a --exclude=/.git --exclude=/web --exclude=/go.sum repo ./other/..`,
			`rsync -a --exclude=.git --exclude=web --exclude='+ go.sum' --exclude=go.sum repo/ other/`,
			`rsync -a --exclude=.git --exclude=web --exclude='[!a-f]o.sum' repo/ other/`,
			// A file the command puts in the folder first.
			`cd plain; echo x > .zshrc; cd ..; rsync -a plain/ ~`,
			`cd plain; cp ../a/.zshrc .; cd ..; rsync -a plain/ ~`,
			`cd plain; cp ../new/go.sum .; cd ..; rsync -a plain/ other/`,
			`cd plain; echo x > .env; cd ..; rsync -a plain/ live/`,
			`git apply adds.diff; rsync -a plain/ ~`,
			// A folder the guard can't read, onto a live one.
			`cp -R "$X"/. ~`,
			`cp -R "$X"/. other`,
			`rsync -a host:x/ other/`,
			`git clone https://x.example/new new && cp -R new/. other`,
			`echo x > b/.zshrc; cp -R b/. ~`,
		},
		"pass": {
			`cp -R b/. ~`,
			`cp -R a ~/new`,
			`cp -R a b`,
			`cp -R repo new`,
			`cp -R repo/. new`,
			`cp -R repo empty`,
			`cp -R repo/. empty/`,
			`rsync -a repo/ new/`,
			`rsync -a repo empty`,
			`cp -R plain/. other`,
			`cp -R aws/. new`,
			`cp -R claude/. new`,
			`cp -R envs/. new`,
			`cp -R envs envs2`,
			`cp -R envs/. other`,
			`cp -R plain/. live`,
			`rsync -a plain/src/ live/`,
			`rsync -a --exclude=/.git --exclude=/web --exclude=/go.sum repo/ other/`,
			`rsync -a --exclude=.env --exclude=web envs/ live/`,
			`rsync -a --exclude='*.sum' --exclude=.git --exclude=web repo/ other/`,
			`cd plain; echo x > notes; cd ..; rsync -a plain/ ~`,
			`cd plain; echo x > notes; cd ..; rsync -a plain/ other/`,
			`cp -R repo/src other/`,
			`rsync -an repo/ other/`,
			`rsync -a --exclude=.git --exclude='go.sum' --exclude=pnpm-lock.yaml repo/ other/`,
			`rsync -a --exclude={.git/,go.sum,web} repo/ other/`,
			`rsync -a other/ host:x/`,
			`cp -R "$X" new`,
			`cp -R "$X/src" other`,
			`cp -R plain/src .`,
			`cp a b`,
		},
	})
}

// A prompt says which rule it's by: the named write's own for a file the guard
// found, so turning that rule off turns this off too.
func TestAnUnnamedWriteAsksByTheRuleOfTheNamedOne(t *testing.T) {
	t.Parallel()
	k := newSandbox(t)
	for _, file := range []string{"a/.zshrc", "repo/.git/config", "other/.git/config", "locks/go.sum", "other/go.sum", "aws/.aws/credentials", "claude/.claude/settings.json"} {
		testutil.Write(t, filepath.Join(k.home, file), "a\n")
	}
	for _, c := range []struct{ rule, cmd string }{
		{"rc-edit", `cp -R a/. ~`},
		{"git-dir-edit", `cp -R repo/. other`},
		{"lockfile-edit", `cp -R locks/. other`},
		{"sensitive-write", `cp -R aws/. ~`},
		{"kit-switch", `cp -R claude/. ~`},
		{"computed-command", `tar -xf a.tar`},
		{"computed-command", `git diff | git apply`},
	} {
		k.hook("", "", c.cmd)
		rows := testutil.JSONLines(t, k.paths().LogFile(kitlog.Guards))
		if len(rows) == 0 || rows[len(rows)-1]["rule"] != c.rule {
			t.Errorf("%s: logged %v, want rule %s last", c.cmd, rows, c.rule)
		}
	}
	testutil.Write(t, k.paths().Overlay, "disabled_rules: [lockfile-edit]\n")
	if got := k.hook("", "", `cp -R locks/. other`).verdict(); got != "pass" {
		t.Errorf("with lockfile-edit off: got %s want pass", got)
	}
}
