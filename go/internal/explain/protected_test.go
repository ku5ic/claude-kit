package explain

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/ku5ic/claude-kit/go/internal/config"
	"github.com/ku5ic/claude-kit/go/internal/testutil"
)

// protectedHome is a home with a repo in it, and what runs `kit explain`
// from that repo for a user of shell. With linked, each protected file is a
// link to a plainly named one; with homeLinked, the home itself is reached
// through a link.
// tohome, torepo, g, wf, those in scratch, and the *link files lead to the home
// and to protected places by another name.
func protectedHome(t *testing.T, linked, homeLinked bool, shell string) (home string, explain func(args ...string) string) {
	t.Helper()
	base := testutil.Physical(t, t.TempDir())
	physical := filepath.Join(base, "physical")
	repo := filepath.Join(physical, "repo")
	home = physical
	if homeLinked {
		home = filepath.Join(base, "home")
	}
	link := func(target, name string) {
		t.Helper()
		if err := os.MkdirAll(filepath.Dir(name), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.Symlink(target, name); err != nil {
			t.Fatal(err)
		}
	}
	for name, target := range map[string]string{
		filepath.Join(physical, ".zshrc"):               filepath.Join(physical, "dots/zshrc"),
		filepath.Join(physical, ".aws/credentials"):     filepath.Join(physical, "dots/aws"),
		filepath.Join(repo, ".env"):                     filepath.Join(repo, "store/env"),
		filepath.Join(repo, "go.sum"):                   filepath.Join(repo, "store/sum"),
		filepath.Join(repo, ".github/workflows/ci.yml"): filepath.Join(repo, "store/flow.yml"),
	} {
		testutil.Write(t, target, "x\n")
		if linked {
			link(target, name)
		} else {
			testutil.Write(t, name, "x\n")
		}
	}
	testutil.Git(t, repo, "init", "-q", "-b", "main")
	if homeLinked {
		link(physical, home)
	}
	link(physical, filepath.Join(base, "tohome"))
	link(repo, filepath.Join(base, "torepo"))
	link("../.zshrc", filepath.Join(repo, "rclink"))
	link(".env", filepath.Join(repo, "envlink"))
	link("../../go.sum", filepath.Join(repo, ".claude/scratch/out"))
	link("../../store", filepath.Join(repo, ".claude/scratch/dir"))
	link(".git", filepath.Join(repo, "g"))
	link(".github/workflows", filepath.Join(repo, "wf"))
	link("go.sum", filepath.Join(repo, "sumlink"))

	kitYML, err := filepath.Abs("../../../kit.yml")
	if err != nil {
		t.Fatal(err)
	}
	claude := filepath.Join(home, ".claude")
	paths := config.Paths{Root: filepath.Dir(kitYML), ClaudeDir: claude, Base: kitYML, Overlay: filepath.Join(claude, "claude-kit.local.yml")}
	cfg := testutil.KitConfig(t)
	return home, func(args ...string) string {
		t.Helper()
		var stdout, stderr strings.Builder
		if status := Run(paths, cfg, repo, home, shell, args, &stdout, &stderr); status != 0 {
			t.Fatalf("status %d, want 0; stderr:\n%s", status, stderr.String())
		}
		return stdout.String()
	}
}

// numbered is n copies of text, each with its own number after it.
func numbered(text string, n int) string {
	var b strings.Builder
	for i := range n {
		fmt.Fprintf(&b, "%s%d", text, i)
	}
	return b.String()
}

// strongest is the verdict the hook acts on in explain's output: a block
// over an ask over a pass.
func strongest(out string) string {
	for _, v := range []string{"block", "ask"} {
		if strings.Contains(out, ": "+v+"\n") || strings.Contains(out, ": "+v+"  ") {
			return v
		}
	}
	return "pass"
}

// A protected path gets its verdict by any name that reaches it: another
// spelling, a cd, or a link on either side. HOME is set, so no t.Parallel.
func TestAProtectedPathIsKnownByAnyName(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	for _, setup := range []struct {
		name               string
		linked, homeLinked bool
	}{{"plain files", false, false}, {"linked files", true, false}, {"linked home", false, true}} {
		home, explain := protectedHome(t, setup.linked, setup.homeLinked, "")
		tohome := filepath.Join(filepath.Dir(home), "tohome")
		for _, c := range []struct{ want, cmd string }{
			{"block", "echo x >> ~/.zshrc"},
			{"block", "echo x >> ~/./.zshrc"},
			{"block", "echo x >> ~//.zshrc"},
			{"block", "echo x >> ~/repo/../.zshrc"},
			{"block", "echo x >> $HOME/./.zshrc"},
			{"block", "echo x >> ../.zshrc"},
			{"block", "echo x >> " + tohome + "/.zshrc"},
			{"block", "cd ~ && echo x >> .zshrc"},
			{"block", "(cd ~ && echo x >> .zshrc)"},
			{"block", "cd .. && echo x >> ./.zshrc"},
			{"block", "cd " + tohome + " && echo x >> .zshrc"},
			{"block", "cd ~; echo x | tee .zshrc"},
			{"block", "cd ~ && cp a .zshrc"},
			{"block", "cp a/.zshrc ~"},
			{"block", "cp -t ~ a/.zshrc"},
			{"block", "mv a ~/./.zshrc"},
			{"block", "cd ~ && sed -i '' s/a/b/ .zshrc"},
			{"block", "D=~; echo x >> $D/.zshrc"},
			{"block", "F='a " + home + "/.zshrc'; tee $F"},
			{"block", "HOME=$(mktemp -d) true; echo x > ~/./.zshrc"},
			{"ask", "D=$HOME/.claude; echo x > $D/logs/a.txt"},
			{"block", "pushd ~ && echo x >> .zshrc"},
			{"block", "echo x > ./go.sum"},
			{"block", "echo x > sumlink"},
			{"block", "cp a go.sum"},
			{"block", "echo x > .git/hooks/pre-commit"},
			{"block", "echo x > g/hooks/pre-commit"},
			{"block", "cd g/hooks && echo x > pre-commit"},
			{"ask", "echo x > .github/./workflows/ci.yml"},
			{"ask", "echo x > wf/ci.yml"},
			{"ask", "cd wf && echo x > ci.yml"},
			{"ask", "cd ~/.claude && echo x > settings.json"},
			{"ask", "echo x > " + tohome + "/.claude/settings.json"},
			{"block", "echo x >> " + filepath.Join(filepath.Dir(home), "torepo") + "/../.zshrc"},
			{"block", "echo x >> rclink"},
			{"block", "pushd store; popd; echo x > go.sum"},
			{"block", strings.Repeat("pushd store; ", 12) + strings.Repeat("popd; ", 12) + "echo x > go.sum"},
			{"block", "pushd store; pushd; echo x > go.sum"},
			{"block", "pushd .git; pushd; popd; echo x > config"},
			{"block", "pushd store; (popd); popd; echo x > go.sum"},
			{"block", strings.Repeat("echo | cd store; ", 8) + "echo x > go.sum"},
			{"ask", "echo | cd " + strings.Join(strings.Split("mnopqstuv", ""), "; echo | cd ") + "; echo x > sub/new.txt"},
			{"block", "echo x > .claude/scratch/dir/../go.sum"},
			{"block", "echo K=1 > .claude/scratch/dir/../.env"},
			{"block", "echo x > .claude/scratch/out"},
			{"block", "echo K=1 >> envlink"},
			{"block", "cat envlink"},
			{"block", "cat " + filepath.Join(filepath.Dir(home), "torepo") + "/../.aws/credentials"},
			// Every writer, and home itself.
			{"block", "truncate -s 0 ~/.zshrc"},
			{"block", "rsync a ~/.zshrc"},
			{"block", "rsync -at a/.zshrc ~/"},
			{"block", "echo x | sponge ~/.zshrc"},
			{"block", "perl -i -pe s/a/b/ ~/.zshrc"},
			{"block", "perl -pi.bak -e s/a/b/ go.sum"},
			{"block", "ruby -i -pe '$_' go.sum"},
			{"block", "gawk -i inplace '{print}' ~/.zshrc"},
			{"block", "sort -o ~/.zshrc a"},
			{"block", "sort a -o~/.zshrc"},
			{"block", "sort --output=go.sum a"},
			{"block", "patch ~/.zshrc a.diff"},
			{"block", "patch -o go.sum a a.diff"},
			{"block", "ed -s go.sum"},
			{"block", "vim -es -c wq go.sum"},
			{"block", "rsync a .git/hooks/pre-commit"},
			{"block", "ln -sf ../../a .git/hooks/pre-commit"},
			{"block", "ln -s ../../a g/hooks/"},
			{"block", "cd .git/hooks && ln -s ../../a/pre-commit"},
			{"block", "ln -s -t.git/hooks ../../a/pre-commit"},
			{"block", "ln -st .git/hooks ../../a/pre-commit"},
			{"block", "ln -s --target=.git/hooks -- ../../a/pre-commit"},
			{"block", "cp -t.git/hooks a/pre-commit"},
			{"block", "cp -vt .git/hooks a/pre-commit"},
			{"block", "mv -S .bak -t ~ a/.zshrc"},
			{"ask", "yq -i .a=1 .github/workflows/ci.yml"},
			{"ask", "yq eval -i .a=1 wf/ci.yml"},
			{"ask", "rsync a .github/workflows/ci.yml"},
			{"block", "sed -i '' s/a/b/ ~/.zshr*"},
			{"block", "sed -i '' s/a/b/ go.s?m"},
			{"block", "tee {a,go.sum}"},
			{"block", "sh -c 'echo x > go.sum'"},
			{"block", "sudo tee ~/./.zshrc"},
			// A folder or an option the guard can't be sure of.
			{"block", "pushd .git/hooks && ln -s ../../a pre-commit"},
			{"block", "(cd .git/hooks && ln -s ../../a pre-commit)"},
			{"block", "cd .git/hooks; cd none; ln -s ../../a pre-commit"},
			{"block", "(cd ~/.. && mv " + filepath.Base(home) + " /tmp/x)"},
			{"block", "pushd ~/.. && mv " + filepath.Base(home) + " /tmp/x"},
			{"block", "pushd ~ && rm -rf ./*"},
			{"block", "cd ~; cd none; echo x > ./.zshrc"},
			{"block", "cd ~; cd none || true; tee .zshrc"},
			{"block", "cd ~; false && cd /tmp; tee .zshrc"},
			{"block", "pushd ~; false && popd; tee .zshrc"},
			{"block", "pushd ~; pushd /tmp; false && popd; popd; tee .zshrc"},
			{"block", "cd -P ~ && tee .zshrc"},
			{"block", "cd -- ~ && tee .zshrc"},
			{"block", "pushd -q ~ && tee .zshrc"},
			{"block", "cd ~; pushd -n /tmp; tee .zshrc"},
			{"block", "cd " + filepath.Dir(home) + "/none; cd none " + filepath.Base(home) + "; tee .zshrc"},
			{"block", "install -groot -t .git/hooks a/pre-commit"},
			{"block", "install -T tag a .git/hooks/pre-commit"},
			{"block", "cp -S a .git/hooks/pre-commit"},
			{"block", "rsync a .git/hooks/pre-commit -e ssh"},
			{"block", "rsync a .git/hooks/pre-commit --exclude x"},
			{"block", "rsync -e ssh a .git/hooks/pre-commit"},
			{"block", "rsync --compress a .git/hooks/pre-commit"},
			{"block", "cd ~; true || cd /tmp && tee .zshrc"},
			{"block", "cd ~; (if false; then echo a; cd /tmp; fi; tee .zshrc)"},
			{"block", "cd ~; (false && { true; cd /tmp; }; tee .zshrc)"},
			{"block", "cd ~; ! cd none && tee .zshrc"},
			{"block", "cd /tmp; cd ~ x; tee .zshrc"},
			{"block", "cd ~; pushd /tmp; cd +1; tee .zshrc"},
			{"block", "cd ~; cd /tmp; cd -1; tee .zshrc"},
			{"block", "cd ~; cd /tmp; popd; tee .zshrc"},
			{"block", "cd ~; sudo cd /tmp; tee .zshrc"},
			{"block", "cd ~; env cd /tmp; tee .zshrc"},
			{"block", "env -C ~ tee .zshrc"},
			{"block", "sudo --chdir=$HOME tee .zshrc"},
			{"block", "D=~; env -C $D tee .zshrc"},
			{"block", "D=~; sudo --chdir=$D cp a .zshrc"},
			{"block", "D=$HOME; cd \"$D\" && cp a .zshrc"},
			{"block", "D=/tmp; false && D=~; cd $D; cp a .zshrc"},
			{"block", "D=~; false && D=/tmp; cd $D; cp a .zshrc"},
			{"block", "cd ~; false && D=/tmp; cd $D; cp a .zshrc"},
			{"block", "cd /tmp; false && D=/tmp; cd $D && cp a .zshrc"},
			{"block", "cd ~; false && D=/tmp; cd \"$D\" && cp a .zshrc"},
			{"block", "cd /tmp; false && D=$(echo x); cd $D && cp a .zshrc"},
			{"block", "A=~; false && A=/tmp; D=$A; cd $D; cp a .zshrc"},
			{"block", "D=" + filepath.Dir(home) + "; D=$D/" + filepath.Base(home) + "; cd $D; cp a .zshrc"},
			{"block", "D=" + filepath.Base(home) + "; false && D=x; cd " + filepath.Dir(home) + "/$D; cp a .zshrc"},
			{"block", "A=~; false && A=/tmp; B=.; cd $A/$B; cp a .zshrc"},
			{"block", "cd ~; D=" + strings.Repeat("x", 5000) + "; cd $D; cp a .zshrc"},
			{"block", "D=~; E=' '; for D in $E; do :; done; cd $D && cp a .zshrc"},
			{"block", "D=~; IFS=x; E=x; for D in $E; do :; done; cd $D && cp a .zshrc"},
			{"block", "D=' '; cd $D && cp a .zshrc"},
			{"block", "D='.git '; cd $D && cp a config"},
			{"block", "T='.git/config '; cp a $T"},
			{"block", "IFS=:; D=/tmp:~; for E in $D; do cd $E && cp a .zshrc; done"},
			{"block", "D=/tmp; f() { cd $D && cp a .zshrc; }; D=~; f"},
			{"block", "D=/tmp; f() { cd $D && cp a .zshrc; }; D=~ f"},
			{"block", "D=/tmp; f() { cd $D && cp a .zshrc; D=~; }; f; f"},
			{"block", "D=/tmp; f() { cd $D && cp a .zshrc; }; g() { D=~; f; }; g"},
			{"block", "D=/tmp; f() { cd $D && cp a .zshrc; }; for D in / ~; do f; done"},
			{"block", "D=/tmp; f() { cd $D && cp a .zshrc; }; unset D; f"},
			{"block", "T=a; f() { cp a $T; }; T=.git/config; f"},
			{"block", "T=.git; for i in 1 2; do cp a $T; T+=/config; done"},
			{"block", "T=.e; for i in 1 2; do cat $T; T+=nv; done"},
			{"block", "R=r; for i in 1 2; do $R -rf ~; R+=m; done"},
			{"block", "R=r; for i in 1 2; do $R -rf ~; R=${R}m; done"},
			{"block", "R=ls; f() { $R -rf ~; }; R=rm; f"},
			{"block", "for R in" + numbered(" a", 300) + " rm; do $R -rf ~; done"},
			{"block", "for i in 1; do $R -rf ~" + numbered("; R=a", 300) + "; R=rm; done"},
			{"block", "for T in" + numbered(" a", 300) + " .git/config; do cp a $T; done"},
			{"block", "for T in" + numbered(" a", 300) + " .env; do cat $T; done"},
			{"block", "for T in" + numbered(" a", 300) + " .git/config; do echo a | xargs sh -c 'cp a $1' _ $T; done"},
			{"block", "for A in" + numbered(" a", 20) + " .git; do for B in" + numbered(" b", 20) + " config; do cp a $A/$B; done; done"},
			{"ask", "for A in" + numbered(" a", 80) + "; do for B in" + numbered(" b", 80) + "; do cp a $A$B; done; done"},
			{"block", "D=/tmp:~; for i in 1 2; do for E in $D; do cd $E && cp a .zshrc; done; IFS=:; done"},
			{"block", "D=/tmp:~; f() { for E in $D; do cd $E && cp a .zshrc; done; }; IFS=:; f"},
			{"block", "D=/tmp:~; f() { for E in $D; do cd $E && cp a .zshrc; done; }; IFS=: f"},
			{"block", "f() { $R ~; }; R=rm:-rf; IFS=:; f"},
			{"block", "R=rm; for i in 1 2; do $R -rf ~; IFS=m; done"},
			{"block", "T=.git; f() { cp a $T; }; T+=/config f"},
			{"block", "R=r; f() { $R -rf ~; }; R+=m f"},
			{"ask", "D=~/a/b/c/d/e/f; f() { cd $D && cp a .zshrc; D+=/..; }; f; f; f; f; f; f; f"},
			{"ask", "D=~/a/b/c/d/e/f; f() { cd $D && cp a .zshrc; D=$D/..; }; for i in 1 2 3 4 5 6; do f; done"},
			{"ask", "D=~/a/b/c/d/e/f; f() { cd $D && cp a .zshrc; }" + strings.Repeat("; D=$D/..; f", 6)},
			{"pass", "for f in" + numbered(" a", 300) + "; do cp $f store/$f; done"},
			{"pass", "f() { local d=$1; d=$d/x; cd $d && cp a b; }; f a; f b; f c; f d; f e"},
			{"pass", "f() { d=$1; d=$d/x; cd $d && cp a b; }; f a; f b; f c; f d; f e"},
			{"pass", "D=store; f() { cd $D && cp a b; }; f; f; f; f; f"},
			{"pass", "IFS=,; for f in a,b; do cp $f store; done"},
			{"block", "D=" + filepath.Dir(home) + "; f() { cd $D && cp a .zshrc; D+=/" + filepath.Base(home) + "; }; f; f"},
			{"block", "D=" + filepath.Dir(home) + "; for i in 1 2; do cd $D && cp a .zshrc; D+=/" + filepath.Base(home) + "; done"},
			{"block", "D=" + filepath.Dir(home) + "; for i in 1 2; do cd $D/. && cp a .zshrc; D+=/" + filepath.Base(home) + "; done"},
			{"block", "D=" + filepath.Dir(home) + "; for i in 1 2; do E=$D; cd $E && cp a .zshrc; D+=/" + filepath.Base(home) + "; done"},
			{"block", "D=" + filepath.Dir(home) + "; export D; for i in 1 2; do sh -c 'cd $D && cp a .zshrc'; D+=/" + filepath.Base(home) + "; done"},
			{"ask", "while true; do :" + numbered("; A=$B/", 200) + numbered("; B=$C/", 200) + numbered("; C=$E/", 200) + "; cd $A; cp a b; done"},
			{"block", "for D in /tmp ~; do E=$D; cd $E; cp a .zshrc; done"},
			{"block", "D=~; false && D=/tmp; find . -exec env -C $D cat .aws/credentials \\;"},
			{"block", "for D in /tmp ~; do echo a | xargs env -C $D cat .aws/credentials; done"},
			{"block", "D=~; (E=$D; echo a | xargs env -C $E cat .aws/credentials)"},
			{"block", "D=" + filepath.Dir(home) + "; cd $D/'" + filepath.Base(home) + "'; cp a .zshrc"},
			{"block", "D=~; cd $D''; cp a .zshrc"},
			{"block", "D=~; cd \"$D\"/\\.; cp a .zshrc"},
			{"block", "cd ~; false && D=/tmp; cd \"$D\"'' && cp a .zshrc"},
			{"block", "cd /tmp; for i in 1 2; do cd $D && cp a .zshrc; D=/tmp; done"},
			{"block", "cd ~; D=/tmp; false && D=" + strings.Repeat("x", 5000) + "; cd $D; cp a .zshrc"},
			{"block", "D='~ " + strings.Repeat("x", 5000) + "'; cd $D; cp a .zshrc"},
			{"block", "echo a | xargs tee .git/hooks/pre-commit"},
			{"block", "echo a | xargs -n 1 sudo cp b .git/hooks/pre-commit"},
			{"block", "find . -name a -exec cp {} go.sum \\;"},
			{"block", "find . -name a -exec cp {} b \\; -exec cp {} go.sum \\;"},
			{"block", "find . -exec sh -c 'cp \"$1\" go.sum' _ {} \\;"},
			{"block", "find .git/hooks -type f -exec sed -i '' s/a/b/ {} +"},
			{"block", "fd a -x cp {} go.sum"},
			{"block", "fd a -xtee go.sum"},
			{"block", "cd ~ && echo a | xargs tee .zshrc"},
			{"block", "D=~; false && D=/tmp; echo a | xargs env -C $D cp b .zshrc"},
			{"block", "echo a | xargs xargs tee go.sum"},
			{"block", "cd /tmp; for i in 1; do cd $D && cp a .zshrc; for D in /tmp; do :; done; done"},
			{"block", "D=" + home + strings.Repeat("/.", 2100) + "; cd $D && cp a .zshrc"},
			{"ask", "D=" + strings.Repeat("x", 1<<16) + "; D=$D$D; cd $D; cp a b"},
			{"block", "D=" + filepath.Base(home) + "; cd $'/x\\'/.." + filepath.Dir(home) + "/'$D; cp a .zshrc"},
			{"block", "D=/tmp; echo a | xargs sh -c 'cd $D && cat .aws/credentials'"},
			{"block", "D=/tmp; echo a | xargs sh -c 'cd $D && cp a .zshrc'"},
			{"block", "D=/tmp; sh -c 'cd $D && cat .aws/credentials'"},
			{"block", "for D in /tmp; do sh -c 'cd $D && cp a .zshrc'; done"},
			{"block", "D=~ xargs sh -c 'cd $D; cp a .zshrc'"},
			{"block", "find -L .git/hooks -type f -exec sed -i '' s/a/b/ {} +"},
			{"block", "find -Xf .git/hooks -- -type f -exec sed -i '' s/a/b/ {} +"},
			{"block", "find .git/hooks -maxdepth 0 -exec cp a {}/pre-commit \\;"},
			{"block", "find .git -maxdepth 0 -exec sh -c 'cp a {}/config' \\;"},
			{"block", "find .git -maxdepth 0 -exec sh -c 'cp a \"$1/config\"' _ {} \\;"},
			{"block", "find .git -maxdepth 0 -exec sh -c 'cp $1 {}/config' _ a \\;"},
			{"block", "find .git/hooks -exec sh -c 'for f in \"$@\"; do cp a \"$f\"; done' _ {} +"},
			{"block", "find ~ -maxdepth 1 -name .zshrc -exec sed -i '' s/a/b/ {} \\;"},
			{"block", "find . -name go.sum -exec cp a {} \\;"},
			{"block", "find -name go.sum -exec cp a {} \\;"},
			{"block", "find . -path './.git/hooks/*' -exec cp a {} \\;"},
			{"block", "find .git/hooks -name x -execdir tee pre-commit \\;"},
			{"block", "find .git/hooks -maxdepth 0 -execdir cp a hooks/pre-commit \\;"},
			{"block", "find ~ -maxdepth 1 -name .zshrc -execdir sed -i '' s/a/b/ {} \\;"},
			{"block", "env D=" + home + " xargs sh -c 'cd $D; cp a .zshrc'"},
			{"block", "echo a | xargs sh -c 'cp a $1' _ .git/hooks/pre-commit"},
			{"block", "echo a | xargs sh -c 'cp a ${0}' .git/hooks/pre-commit"},
			{"block", "D=.git; echo a | xargs sh -c 'cp a \"$1\"/config' _ \"$D\""},
			{"block", "D=/tmp; sh -c 'cd $D && cat .aws/credentials'; export D"},
			{"block", "D=/tmp; false && export D; sh -c 'cd $D && cat .aws/credentials'"},
			{"block", "D=/tmp; (export D); sh -c 'cd $D && cat .aws/credentials'"},
			{"block", "D=/tmp; echo a | xargs sh -c 'cd $D && cp a .zshrc'; export D"},
			{"block", "D=/tmp; sh -c 'false && D=/tmp; cd $D && cat .aws/credentials'"},
			{"block", "export D=/tmp; env -u D sh -c 'cd $D && cat .aws/credentials'"},
			{"block", "export D=/tmp; env -iu X sh -c 'cd $D && cat .aws/credentials'"},
			{"block", "export D=/tmp; env - sh -c 'cd $D && cat .aws/credentials'"},
			{"block", "export D=/tmp; sudo -n sh -c 'cd $D && cat .aws/credentials'"},
			{"block", "export D=/tmp; echo a | xargs env -u D sh -c 'cd $D && cp a .zshrc'"},
			{"block", "export D=/tmp; sh -c 'unset D; cd $D && cat .aws/credentials'"},
			{"block", "D=/tmp; unset -v D; cd $D && cat .aws/credentials"},
			{"block", "D=/tmp; for i in 1 2; do cd $D && cp a .zshrc; unset D; done"},
			{"block", "D=~ sh -c 'cd $D; cp a .zshrc'"},
			{"block", "echo a | xargs sh -c 'cp a ${1:-x}' _ .git/config"},
			{"block", "echo a | xargs sh -c 'cp a ${1:-.git/config}'"},
			{"block", "echo a | xargs sh -c 'cp a \"${1%/*}/config\"' _ .git/x"},
			{"block", "echo a | xargs sh -c 'cp a \"$1\"' _ '.git/hooks/my hook'"},
			{"block", "echo a | xargs sh -c 'cp a \"$1\"' _ \".git/hooks/it's\""},
			{"block", "find . -path './.git/hooks/*' -execdir tee pre-commit \\;"},
			{"block", "find . -path '*/.git/config' -execdir sed -i '' s/a/b/ {} \\;"},
			{"block", "find . -iwholename './.git/config' -exec cp a {} \\;"},
			{"block", "find . -regex '.*/\\.git/config' -exec cp a {} \\;"},
			{"block", "find " + strings.Repeat("d ", 300) + ".git/hooks -name x -execdir tee pre-commit \\;"},
			{"block", `P=.git/hooks; find . -path "./$P/*" -execdir tee pre-commit \;`},
			{"block", `P='./.git/hooks/*'; find . -path "$P" -execdir tee pre-commit \;`},
			{"block", `P=.git; find . -regex ".*/$P/config" -execdir sed -i "" s/a/b/ {} \;`},
			{"block", `find . -path '*it/hooks/*' -execdir tee pre-commit \;`},
			{"block", `find . -path './.g?t/hooks/*' -execdir tee pre-commit \;`},
			{"block", `find . -path './.[g]it/hooks/*' -execdir tee pre-commit \;`},
			{"block", `find . -path '*hooks*' -execdir tee pre-commit \;`},
			{"block", `find . -regex '.*it/hooks/.*' -execdir tee pre-commit \;`},
			{"block", `find . -execdir tee pre-commit \;`},
			{"block", `find . -name go.sum ! -path './go.sum' -exec sed -i '' s/a/b/ {} +`},
			{"block", `find . -path ./go.sum -prune -o -name go.sum -exec sed -i '' s/a/b/ {} +`},
			{"block", `find . -path ./.git -prune -o -name config -execdir sed -i '' s/a/b/ {} \; -depth`},
			{"block", `find . -path ./.git -prune -depth -o -name config -execdir sed -i '' s/a/b/ {} \;`},
			{"block", `find . -path ./.git -prune -o -name config -execdir sed -i '' s/a/b/ {} \; -delete`},
			{"block", `find -d . -path ./.git -prune -o -name config -execdir sed -i '' s/a/b/ {} \;`},
			{"block", `find . -path ./.git -prune -o -name config -execdir sed -i '' s/a/b/ {} \; $O`},
			{"block", `find . -path './.git/*' ! -path './.git/\*' -exec sed -i '' s/a/b/ {} +`},
			{"block", `find ~ -name .zshrc ! -path '~/*' -exec sed -i '' s/a/b/ {} +`},
			{"block", `echo a | xargs zsh -c 'for f ($@) cp a $f' _ .git/config`},
			{"block", `echo a | xargs zsh -c 'cp a ${(U)1}' _ .git/config`},
			{"block", `echo a | xargs zsh -c 'cp a $argv[1]' _ .git/config`},
			{"ask", `echo a | xargs sh -c 'cp a $1; if' _ .git/config`},
			{"ask", `echo a | xargs zsh -c 'for f ($@) cat $f' _ .git/HEAD`},
			{"pass", `find . -path ./.git -prune -o -name config -execdir sed -i '' s/a/b/ {} \; -print`},
			{"pass", `echo a | xargs zsh -c 'cp a ${1:t}' _ x`},
			{"block", `find . -printf '!' -path './.git/*' -exec sed -i '' s/a/b/ {} +`},
			{"block", `find . -fprintf /dev/null '!' -path './.git/*' -exec sed -i '' s/a/b/ {} +`},
			{"block", `find . -newer '!' -path './.git/*' -exec sed -i '' s/a/b/ {} +`},
			{"block", `find . -samefile -prune -o -path './.git/*' -exec sed -i '' s/a/b/ {} +`},
			{"block", `find . -unknown '!' -path './.git/*' -exec sed -i '' s/a/b/ {} +`},
			{"block", `find . -exec echo + '!' \; -path './.git/*' -exec sed -i '' s/a/b/ {} +`},
			{"block", `O=!; find . $O $O -path './.git/*' -exec sed -i '' s/a/b/ {} +`},
			{"block", `O=!; find . -type f $O ! -path './.git/*' -exec sed -i '' s/a/b/ {} +`},
			{"block", `O=-o; find . -path './.git/*' -prune $O ! -path './.git/*' -exec sed -i '' s/a/b/ {} +`},
			{"block", `find . ! -path './.git/*' ')' -exec sed -i '' s/a/b/ {} +`},
			{"block", `find . -path './.git/*' ! -path './.git/?' -exec sed -i '' s/a/b/ {} +`},
			{"block", `find . -path './.git/*' ! -regex './.git/[a-c]*' -exec sed -i '' s/a/b/ {} +`},
			{"block", `find . -depth -path ./.git -prune -o -name config -execdir sed -i '' s/a/b/ {} +`},
			{"block", `find . -name config -execdir sed -i '' s/a/b/ {} +`},
			{"block", `find . '(' -name x -o -path './.git/*' ')' -exec sed -i '' s/a/b/ {} +`},
			{"block", `echo a | xargs sh -c 'cp a ${1:-${X:-.git/config}}'`},
			{"block", `echo a | xargs sh -c 'cp a ${1:-${2:-.git/config}}'`},
			{"block", `echo a | xargs sh -c 'cp a ${1:+.git/config}' _ b`},
			{"block", `echo a | xargs sh -c 'cp a ${1:-$HOME/.zshrc}'`},
			{"block", `echo a | xargs bash -c 'cp a ${!#}' _ .git/config`},
			{"block", `echo a | xargs sh -c 'cp a "$1"' _ "$HOME/.zshrc"`},
			{"block", `echo a | xargs sh -c 'cp a "$1/.zshrc"' _ "${HOME}"`},
			{"block", `echo a | xargs sh -c 'cd "$1" && cp a .zshrc' _ "$HOME"`},
			{"block", `D=$HOME; echo a | xargs sh -c 'cd "$1" && cp a .zshrc' _ "$D"`},
			{"block", `find "$HOME" -name .zshrc -exec sh -c 'cp a "$1"' _ {} \;`},
			{"block", `find $HOME -name .zshrc -exec sh -c 'cp a {}' \;`},
			{"ask", "find" + numbered(" d", 300) + numbered(" -name x", 5) + " -execdir sh -c 'cp a $1' _" + numbered(" v", 20) + ` {} \;`},
			{"ask", "echo a | xargs sh -c 'cd " + strings.Join(strings.Split("mnopqstuv", ""), "; cd ") + "; cp a b'"},
			{"block", "export D=/tmp; sudo --preserve-env=PATH sh -c 'cd $D && cat .aws/credentials'"},
			{"block", "D=/tmp env -u D sh -c 'cd $D && cat .aws/credentials'"},
			{"block", "D=/tmp sudo sh -c 'cd $D && cat .aws/credentials'"},
			{"block", "env D=/tmp env -i sh -c 'cd $D && cat .aws/credentials'"},
			{"block", "D=/tmp env -u D xargs sh -c 'cd $D && cat .aws/credentials'"},
			{"block", "export D=/tmp; sudo xargs sh -c 'cd $D && cp a .zshrc'"},
			{"block", "export D=/tmp; unset D; D=/tmp; sh -c 'cd $D && cat .aws/credentials'"},
			{"block", "D=" + filepath.Dir(home) + "; D+=/" + filepath.Base(home) + "; cd $D && cp a .zshrc"},
			{"block", "D=/tmp; f() { local D; cd $D && cp a .zshrc; }; f"},
			{"block", "D=/tmp; f() { typeset D; cd $D && cp a .zshrc; }; f"},
			{"block", "N=D; D=/tmp; unset $N; cd $D && cp a .zshrc"},
			{"block", "D=~; declare D; cd $D && cp a .zshrc"},
			{"block", "D=~; (D=/x; (D=/tmp)); cd $D && cp a .zshrc"},
			{"block", "D=/x; (D=~; (D=/tmp); cd $D && cp a .zshrc)"},
			{"block", "export D=/tmp; export -n D; sh -c 'cd $D && cat .aws/credentials'"},
			{"block", "export D=/tmp; false || declare +x D; sh -c 'cd $D && cat .aws/credentials'"},
			{"block", "HUSKY+=0 git commit -m x"},
			{"block", "R+=rm; $R -rf ~"},
			{"block", "R=r; R+=m; $R -rf ~"},
			{"block", "D+=~; cd $D && cp a .zshrc"},
			{"block", "D=" + filepath.Dir(home) + "; D+=/" + filepath.Base(home) + " sh -c 'cd $D && cp a .zshrc'"},
			{"block", "N=D; D=.git; true || unset $N; cd $D && cp a config"},
			{"block", "if true; then D=.git; declare D; cd $D && cp a config; fi"},
			{"block", "export D=.git; env -u - sh -c 'cd $D && cp a config'"},
			{"block", "export D=/tmp; sudo -p --preserve-env=D sh -c 'cd $D && cp a .zshrc'"},
			{"block", "for D in /tmp .git; do :; done; cd $D && cp a config"},
			{"block", "D=.git; for D in $(ls); do :; done; cd $D && cp a config"},
			{"block", "if a; then D=.git; else D=/tmp; D+=/x; fi; cd $D && cp a config"},
			{"block", "D=.git/a/b; for i in 1 2; do D+=/..; done; cd $D && cp a config"},
			{"block", "D=.git/a/b; while a; do E=$D/..; D=$E; done; cd $D && cp a config"},
			{"block", "watch env -C .. 'cp a .zshrc'"},
			{"block", "env -C ../.. -C .. cp a .zshrc"},
			{"block", "sudo -D ../.. -D .. cp a .zshrc"},
			{"block", "env -C ../.. -S '-C .. cp a .zshrc'"},
			{"ask", "for d in " + strings.Join(strings.Split("abcdefghijklmnopqrstuvwxyz", ""), " ") + "; do env -C $d env -C $d env -C $d cp a b; done"},
			{"block", "cd ~; env -S 'cd /tmp'; tee .zshrc"},
			{"block", "cd ~; watch 'cd /tmp'; tee .zshrc"},
			{"block", "cd ~; flock /tmp/l -c 'cd /tmp'; tee .zshrc"},
			{"block", "cd ~; git rebase -x 'cd /tmp' main; tee .zshrc"},
			{"block", "cd ~; trap 'cd /tmp' HUP; trap 'tee .zshrc' EXIT"},
			{"block", "cd ~; (trap 'cd /tmp' EXIT; trap 'tee .zshrc' EXIT; true)"},
			{"block", "env -C ~ sh -c 'cp a .zshrc'"},
			{"block", "D=~; sudo -D $D sh -c 'cp a .zshrc'"},
			{"block", "env -C ~ bash <<EOF\ncp a .zshrc\nEOF"},
			{"block", "env -C ~ flock /tmp/l -c 'cp a .zshrc'"},
			{"block", "env -C ~ watch 'cp a .zshrc'"},
			{"block", "env -C ~ -S 'cp a .zshrc'"},
			{"block", "env -S '-C " + home + " cp a .zshrc'"},
			{"block", "env -S '-i rm -rf ~'"},
			{"block", "exec > ~/./.zshrc"},
			{"block", "echo x >| ~/./.zshrc"},
			{"block", "echo x &> ~/./.zshrc"},
			{"block", "cat a > >(tee ~/./.zshrc)"},
			{"block", "tee {a},.git}/config"},
			{"block", "tee a}/../{.git,z}/config"},
			{"block", "tee {x,{.git,z}}/config"},
			{"ask", "tee ~/{1..1100}{a,.zshrc}"},
			{"ask", "tee ~/.zshr{a..z}{1..60}"},
			{"block", "cd ~; cd none && (cd /tmp; true); tee .zshrc"},
			{"block", "cd ~; cd none && (cd /tmp; cd /; true); tee .zshrc"},
			{"block", "ln -s ../../a .git/hooks/$(echo pre-commit)"},
			{"block", "ln -s ../../a .git/hooks/$NAME"},
			{"block", "for d in .git/hooks; do ln -s ../../a $d/pre-commit; done"},
			{"block", "(cd ~; false && cd /tmp; tee .zshrc)"},
			{"block", "cd ~; if false; then cd /tmp; fi; tee .zshrc"},
			{"block", "sed -i '' s/a/b/ go.s[!x]m"},
			{"block", "sed -i '' s/a/b/ go.su{l..n}"},
			{"block", "tee ~/.zshr{b..d}"},
			{"ask", "cd " + strings.Join(strings.Split("mnopqstuv", ""), "; cd ") + "; echo x > sub/new.txt"},
			{"block", "mv ~/. /tmp/x"},
			{"block", "mv " + home + " /tmp/x"},
			{"block", "mv " + home + "/* /tmp/x"},
			{"block", "mv " + tohome + "/ /tmp/x"},
			{"block", "cd ~/.. && mv " + filepath.Base(home) + " /tmp/x"},
			{"block", "rm -rf " + home},
			{"block", "cd ~ && rm -rf ./*"},
			// What the guards let through.
			{"pass", "echo x >> ~/dots/zshrc"},
			{"pass", "cd ~/dots && echo x >> zshrc"},
			{"pass", "cd ~; env -C repo sh -c 'cp a b'"},
			{"pass", "env -S 'node x.js'"},
			{"pass", "D=~; cd '$D'/none && cp a .zshrc"},
			{"pass", "for D in /tmp; do cd $D && cp a .zshrc; done"},
			{"pass", "find . -name '*.go' -exec sed -i '' s/a/b/ {} +"},
			{"pass", "echo a | xargs cat go.sum"},
			{"pass", "find .git/hooks -type f -exec ls {} +"},
			{"pass", "export D=/tmp; sh -c 'cd $D && cat .aws/credentials'"},
			{"pass", "D=/tmp; export D; echo a | xargs sh -c 'cd $D && cp a .zshrc'"},
			{"pass", "sh -c 'D=/tmp; cd $D && cp a .zshrc'"},
			{"pass", "D=/tmp; env -C $D sh -c 'cp a .zshrc'"},
			{"pass", "for i in 1; do for D in /tmp; do cd $D && cp a .zshrc; done; done"},
			{"pass", "find . -name '*.go' -execdir gofmt -w {} +"},
			{"pass", "find src -type f -exec sh -c 'cp \"$1\" /tmp' _ {} \\;"},
			{"pass", "echo a | xargs sh -c 'cat $1 > /tmp/x' _ .git/HEAD"},
			{"pass", "export D=/tmp; sudo -nE sh -c 'cd $D && cp a .zshrc'"},
			{"pass", "D=~; D=/tmp sh -c 'cd $D && cp a .zshrc'"},
			{"pass", "env -i D=/tmp sh -c 'cd $D && cp a .zshrc'"},
			{"pass", "true && export D=/tmp && sh -c 'cd $D && cp a .zshrc'"},
			{"pass", "D=~; unset D; D=/tmp; cd $D && cp a .zshrc"},
			{"pass", "D=/tmp; unset -f D; cd $D && cp a .zshrc"},
			{"pass", "find . -path './src/*' -execdir tee x \\;"},
			{"pass", "echo a | xargs sh -c 'cp \"${1:-x}\" /tmp' _ 'my file'"},
			{"pass", "D=store; f() { cd $D && cp a b; }; D=/tmp; f"},
			{"pass", "i=0; while a; do (cd store$i && cp a b); i=$(($i+1)); done"},
			{"pass", "f() { local d; d=$1; cp a \"$d/b\"; }; f store; f sub"},
			{"pass", "for f in a b; do cp $f store/$A; A+=x; done"},
			{"pass", `find . -type f -not -path '*/.git/*' -exec sed -i '' s/a/b/ {} +`},
			{"pass", `find . -type f ! -path './.git/*' -exec sed -i '' s/a/b/ {} +`},
			{"pass", `find . -type f -size +1k -mtime -7 -newermt 2026-01-01 ! -empty -perm -u+w ! -path './.git/*' -exec sed -i '' s/a/b/ {} +`},
			{"pass", `find -E . -depth 2 ! -path './.git/*' -exec sed -i '' s/a/b/ {} +`},
			{"pass", `find $(git rev-parse --show-toplevel) -type f ! -path '*/.git/*' -exec sed -i '' s/a/b/ {} +`},
			{"pass", `D=src; find "$D" -type f ! -path '*/.git/*' -exec sed -i '' s/a/b/ {} +`},
			{"pass", `find . ! '(' -path './.git*' -o -name '*.sum' ')' -exec sed -i '' s/a/b/ {} +`},
			{"pass", `find . -path ./.git -prune -o -type f -exec sed -i '' s/a/b/ {} +`},
			{"pass", `find . -path ./.git -prune -o -type f -execdir tee x \;`},
			{"pass", `find . -name '*.go' -not -path './.git/*' -execdir sed -i '' s/a/b/ {} +`},
			{"pass", `echo a | xargs sh -c 'cp "$1" "$2"' _ "$HOME/a" /tmp/b`},
			{"pass", "export D=/tmp; sudo --preserve-env=PATH,D sh -c 'cd $D && cp a .zshrc'"},
			{"pass", "export D=/tmp; sudo --preserve-env sh -c 'cd $D && cp a .zshrc'"},
			{"pass", "sudo D=/tmp sh -c 'cd $D && cp a .zshrc'"},
			{"pass", "env -u D D=/tmp sh -c 'cd $D && cp a .zshrc'"},
			{"pass", "D=/tmp; D+=/x; cd $D && cp a .zshrc"},
			{"pass", "D=/tmp; declare D; cd $D && cp a .zshrc"},
			{"pass", "D=/tmp; (D=~); cd $D && cp a .zshrc"},
			{"pass", "D=/tmp; (D=~; (D=/x)); cd $D && cp a .zshrc"},
			{"pass", "export D=/tmp; (unset D); sh -c 'cd $D && cp a .zshrc'"},
			{"pass", "export D=/tmp; export -n D; export D; sh -c 'cd $D && cp a .zshrc'"},
			{"pass", "D=~; for D in /tmp /x; do :; done; cd $D && cp a .zshrc"},
			{"pass", "D=/tmp; for i in 1 2; do E=$D/$i; cd $E && cp a .zshrc; done"},
			{"pass", "(D=/tmp; cd $D && cp a .zshrc)"},
			{"pass", "true && D=/tmp && cd $D && cp a .zshrc"},
			{"pass", "D=~; D=/tmp; cd $D && cp a .zshrc"},
			// A sure value leaves no other folder, though eval may set it unseen.
			{"pass", "S=.claude; U=$S/scratch; cd $U; for r in x; do mkdir -p $r; cp go.sum $r/; done; read S"},
			{"pass", "echo x > a/.zshrc"},
			{"pass", "echo x > store/new.txt"},
			{"pass", "echo x > .claude/scratch/go.sum"},
			{"pass", "pushd store && echo x > sub/new.txt"},
			{"pass", "cat ~/.zshrc go.sum"},
			{"pass", "cp ~/.zshrc a/zshrc"},
			{"pass", "ln -sf ~/dots/zshrc ~/.zshrc"},
			{"pass", "truncate -s 0 a.log"},
			{"pass", "rsync ~/.zshrc a"},
			{"pass", "sort go.sum"},
			{"pass", "sort -o a go.sum"},
			{"pass", "patch README.md go.sum"},
			{"pass", "perl -ne print go.sum"},
			{"pass", "perl -i -pe s/x/go.sum/ a"},
			{"pass", "yq -i .env a.yml"},
			{"pass", "yq .on .github/workflows/ci.yml"},
			{"pass", "ln -s ../store/env a/.env"},
			{"pass", "mv a " + home + "/"},
			{"pass", "ln -s store/new.txt"},
			{"pass", "ln -s a store/$NAME"},
			{"pass", "cp -vt store a.txt"},
			{"pass", "cd none; echo x > sub/a.txt"},
			{"pass", "mkdir -p none && cd none && ln -s ../a b"},
			{"pass", "cd ~ && cd /tmp && tee sub/.zshrc"},
			{"pass", "cd ~; command cd /tmp; tee .zshrc"},
			{"pass", "cd ~; (cd /tmp; sed -i '' s/a/b/ .zshrc)"},
			{"pass", "echo '{'\"$(seq 1 9)\"'}'"},
			{"pass", "tee ${NAME}/{a,b}.txt"},
			{"pass", "cd ~ && cd none && echo x > ./sub/a && tee .zshrc"},
			{"pass", "install -m 755 a store/a"},
			{"pass", "rsync go.sum a -e ssh"},
			{"pass", "rsync --partial go.sum a"},
			{"pass", "install --strip go.sum a"},
			{"pass", "mv a.txt b.txt; cd none; mv c d"},
			{"pass", "tee store/{a..c}.txt"},
			{"pass", "export HOME=$(mktemp -d); D=$HOME/.claude; echo x > $D/logs/a.txt"},
			{"pass", "for c in 'cat ~/.zshrc'; do tee \"$c\"; done"},
			{"pass", "mv " + tohome + " /tmp/x"},
		} {
			t.Run(setup.name+"/"+c.cmd, func(t *testing.T) {
				if out := explain("bash", c.cmd); strongest(out) != c.want {
					t.Errorf("want %s:\n%s", c.want, out)
				}
			})
		}
		for _, c := range []struct{ want, path string }{
			{"block", home + "/.zshrc"},
			{"block", home + "/./.zshrc"},
			{"block", home + "/.config/../.zshrc"},
			{"block", tohome + "/.zshrc"},
			{"block", "go.sum"},
			{"block", "sumlink"},
			{"block", "rclink"},
			{"block", ".git/hooks/pre-commit"},
			{"block", "g/hooks/pre-commit"},
			{"ask", ".github/./workflows/ci.yml"},
			{"ask", "wf/ci.yml"},
			{"pass", home + "/dots/zshrc"},
			{"pass", "a/.zshrc"},
		} {
			t.Run(setup.name+"/edit "+c.path, func(t *testing.T) {
				guardEdit, _, _ := strings.Cut(explain("edit", c.path, "Edit"), "guard-slop")
				if strongest(guardEdit) != c.want {
					t.Errorf("want %s:\n%s", c.want, guardEdit)
				}
			})
		}
	}
}

// Each shell's startup files are blocked by a redirect, tee, and an Edit, a
// file in a folder a shell runs whole included. A dotfiles repo's copy stays
// open, also when the home links to its folder. HOME is set, so no
// t.Parallel.
func TestEveryShellsStartupFilesAreProtected(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	home, explain := protectedHome(t, false, false, "")
	testutil.Write(t, filepath.Join(home, "dots/elvish/rc.elv"), "x\n")
	testutil.Mkdir(t, filepath.Join(home, ".config"))
	if err := os.Symlink("../dots/elvish", filepath.Join(home, ".config/elvish")); err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct{ shell, want, name string }{
		{"zsh", "block", ".zlogin"},
		{"zsh", "block", ".zlogout"},
		{"bash", "block", ".bash_login"},
		{"bash", "block", ".bash_logout"},
		{"ksh93", "block", ".kshrc"},
		{"mksh", "block", ".mkshrc"},
		{"tcsh", "block", ".tcshrc"},
		{"csh", "block", ".cshrc"},
		{"csh", "block", ".login"},
		{"fish", "block", ".config/fish/config.fish"},
		{"fish", "block", ".config/fish/conf.d/new.fish"},
		{"fish function", "pass", ".config/fish/functions/greet.fish"},
		{"nushell", "block", ".config/nushell/config.nu"},
		{"nushell", "block", ".config/nushell/autoload/new.nu"},
		{"nushell on macOS", "block", "Library/Application Support/nushell/env.nu"},
		{"elvish, its folder linked", "block", ".config/elvish/rc.elv"},
		{"elvish, the dotfiles copy", "pass", "dots/elvish/rc.elv"},
		{"xonsh", "block", ".xonshrc"},
		{"xonsh", "block", ".config/xonsh/rc.d/new.py"},
		{"PowerShell", "block", ".config/powershell/profile.ps1"},
		{"ion", "block", ".config/ion/initrc"},
		{"murex", "block", ".murex_profile"},
		{"another tool", "pass", ".config/fishing/config.toml"},
	} {
		t.Run(c.shell+"/"+c.name, func(t *testing.T) {
			path := filepath.Join(home, c.name)
			guardEdit, _, _ := strings.Cut(explain("edit", path, "Edit"), "guard-slop")
			for how, out := range map[string]string{
				"redirect": explain("bash", `echo x >> "$HOME/`+c.name+`"`),
				"tee":      explain("bash", `echo x | tee "`+path+`"`),
				"edit":     guardEdit,
			} {
				if strongest(out) != c.want {
					t.Errorf("%s: want %s:\n%s", how, c.want, out)
				}
			}
		})
	}
}
