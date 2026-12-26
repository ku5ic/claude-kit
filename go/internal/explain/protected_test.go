package explain

import (
	"fmt"
	"os"
	"os/user"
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
			{"block", "HOME=$(mktemp -d) true; echo x > ~/./.zshrc"},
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
			{"block", "echo x > .claude/scratch/out"},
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
			{"block", "fd a -x cp {} go.sum"},
			{"block", "fd a -xtee go.sum"},
			{"block", "HUSKY+=0 git commit -m x"},
			{"block", "cd ~; watch 'cd /tmp'; tee .zshrc"},
			{"block", "cd ~; flock /tmp/l -c 'cd /tmp'; tee .zshrc"},
			{"block", "cd ~; git rebase -x 'cd /tmp' main; tee .zshrc"},
			{"block", "cd ~; trap 'cd /tmp' HUP; trap 'tee .zshrc' EXIT"},
			{"block", "cd ~; (trap 'cd /tmp' EXIT; trap 'tee .zshrc' EXIT; true)"},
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
			{"pass", "i=0; while a; do (cd store$i && cp a b); i=$(($i+1)); done"},
			// A sure value leaves no other folder, though eval may set it unseen.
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
			{"pass", "perl -ne print go.sum"},
			{"pass", "perl -i -pe s/x/go.sum/ a"},
			{"pass", "yq .on .github/workflows/ci.yml"},
			{"pass", "mv a " + home + "/"},
			{"pass", "ln -s store/new.txt"},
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
			{"pass", "mv " + tohome + " /tmp/x"},
			{"ask", "mv " + tohome + "/. /tmp/x"},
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

// The user's own ~name gets each verdict ~ does, and a ~ that names a folder
// the guard can't read asks. One the shell keeps as text does neither. HOME is
// set, so no t.Parallel.
func TestAHomeIsKnownByItsUser(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	who, err := user.Current()
	if err != nil {
		t.Fatal(err)
	}
	_, explain := protectedHome(t, false, false, "")
	for _, c := range []struct{ want, cmd string }{
		{"block", "echo x > ~me/.zshrc"},
		{"block", "cat ~me/.aws/credentials"},
		{"block", "cat < ~me/.aws/credentials"},
		{"block", "cat ~me/.aws/*"},
		{"block", "rm -rf ~me"},
		{"block", "rm -rf ~me/"},
		{"block", "mv ~me /tmp/x"},
		{"block", "cd ~me && cp a .zshrc"},
		{"block", "D=~me; cp a $D/.zshrc"},
		{"block", "export D=~me; cat $D/.aws/credentials"},
		{"block", "for d in ~me; do cp a $d/.zshrc; done"},
		{"block", "sh -c 'cp a ~me/.zshrc'"},
		{"block", "echo a | xargs sh -c 'cp a ~me/.zshrc'"},
		{"block", "find ~me -name .zshrc -exec sed -i '' s/a/b/ {} +"},
		{"block", "env -C ~me tee .zshrc"},
		{"block", "patch -d ~me .zshrc a.diff"},
		{"block", "env D=~me sh -c 'cp a $D/.zshrc'"},
		{"block", "HOME=/tmp; cp a ~me/.zshrc"},
		{"ask", "HOME=/tmp; cat ~me/a"},
		{"ask", "export HOME=$(mktemp -d); cat ~me/a"},
		{"ask", "cp a ~me$X/.zshrc"},
		{"ask", "cat ~other/a"},
		{"ask", "cat < ~other/a"},
		{"ask", "cd ~other && cat a"},
		{"ask", "D=~other; cat $D/a"},
		{"ask", "env D=~other sh -c 'cat $D/a'"},
		{"ask", "sh -c 'cat ~other/a'"},
		{"ask", "cat <<EOF\n$(cat ~other/a)\nEOF"},
		{"ask", "cd ~; cat ~+/.aws/credentials"},
		{"ask", "cat ~-/a"},
		{"ask", "cat ~1/a"},
		{"ask", "q=~/.aws; cat ~q/credentials"},
		{"ask", "cat ~$USER/a"},
		{"ask", "cat ~$(whoami)/a"},
		{"ask", "cat ~{me,x}/a"},
		{"ask", "cat {a,~other}/a"},
		{"ask", "tee {~/.zshrc,a}"},
		{"ask", "tee {{a,b},~/.zshrc}"},
		{"ask", "tee {$X,~/.zshrc}"},
		{"ask", "cat ~me\"x\"/a"},
		{"pass", "cat ~me/a"},
		{"pass", "ls ~me"},
		{"pass", "cat '~other/a'"},
		{"pass", "cat \"~other/a\""},
		{"pass", "cat \\~other/a"},
		{"pass", "ls a~other"},
		{"pass", "ls {a,'~other'}"},
		{"pass", "ls ~\"/x\""},
		{"pass", "git rev-parse HEAD~1"},
		{"pass", "PATH=~:$PATH ls"},
		{"pass", "ls ~ ~/a"},
		{"pass", "awk '$1 ~ x' a"},
		{"pass", "[[ a =~ b ]]"},
		{"pass", "cat <<EOF\n~other is text\nEOF"},
	} {
		t.Run(c.cmd, func(t *testing.T) {
			if out := explain("bash", strings.ReplaceAll(c.cmd, "~me", "~"+who.Username)); strongest(out) != c.want {
				t.Errorf("want %s:\n%s", c.want, out)
			}
		})
	}
}

// A find reaches a credential however deep it sits in a folder of them, and by
// the name of the folder a link leads to. HOME is set, so no t.Parallel.
func TestAFindReachesCredentialsBelowAndThroughLinks(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	home, explain := protectedHome(t, false, false, "")
	testutil.Write(t, filepath.Join(home, "dots/config/gcloud/legacy/me/adc.json"), "x\n")
	testutil.Write(t, filepath.Join(home, "dots/config/gh/hosts.yml"), "x\n")
	if err := os.Symlink("dots/config", filepath.Join(home, ".config")); err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct{ want, cmd string }{
		{"block", "find ~/.config/gcloud -name adc.json -exec cat {} +"},
		{"block", "find ~/.config/gcloud/legacy -type f -exec cat {} +"},
		{"block", "find ~ -path '*gcloud*adc.json' -exec cat {} +"},
		{"block", "find ~/.config -name hosts.yml -exec cat {} +"},
		{"block", "find ~/.config/fish -type f -exec sed -i '' s/a/b/ {} +"},
		{"block", "find ~/.config/ -name hosts.yml -exec cat {} +"},
		{"block", "find ~/dots -name hosts.yml -exec cat {} +"},
		{"block", "find ~/dots/config/gcloud -type f -exec cat {} +"},
		{"pass", "find ~/dots -name '*.md' -exec cat {} +"},
	} {
		t.Run(c.cmd, func(t *testing.T) {
			if out := explain("bash", c.cmd); strongest(out) != c.want {
				t.Errorf("want %s:\n%s", c.want, out)
			}
		})
	}
}

// A write or a read is found through whatever hands the command its path: a
// variable, a function, a loop, a wrapper, find, xargs, or a nested shell. HOME
// is set, so no t.Parallel.
func TestAProtectedPathIsFollowedThroughACommand(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	home, explain := protectedHome(t, false, false, "")
	testutil.Write(t, filepath.Join(home, "repo/a.diff"), "--- a/new.txt\n+++ b/new.txt\n@@ -1 +1 @@\n-x\n+y\n")
	for _, c := range []struct{ want, cmd string }{
		{"block", "find . -name config -exec sh -c '>$1 cat $2' _ {} x \\; ; rm -rf ~"},
		{"block", "find . -name x -exec sh -c 'cat <<E >\"$1\"\n$2\nE' _ {} x \\; ; rm -rf ~"},
		{"block", "find . -maxdepth 2 -name config -exec sed -i '' s/a/b/ {} +"},
		{"block", "find ~ -maxdepth 2 -name credentials -exec cat {} +"},
		{"block", "$@ rm -rf ~"},
		{"block", "\"$@\" rm -rf ~"},
		{"block", "$* tee .git/config"},
		{"block", "$1 rm -rf ~"},
		{"block", "${X:-} rm -rf ~"},
		{"block", "${SUDO:-sudo} rm -rf ~"},
		{"block", "$X$Y rm -rf ~"},
		{"block", "D=; $D${X} rm -rf ~"},
		{"block", "A=~ D=$A; cd $D && cp a .zshrc"},
		{"block", "A=/tmp; A=~ D=$A; cp a $D/.zshrc"},
		{"block", "A=~; export A=/tmp D=$A; cp a $D/.zshrc"},
		{"pass", "find store -name 'config*' -exec sed -i '' s/a/b/ {} +"},
		{"pass", "find . -maxdepth 1 -name config -exec sed -i '' s/a/b/ {} +"},
		{"pass", "find ~ -maxdepth 1 -name credentials -exec cat {} +"},
		{"ask", "D=echo; $D$X rm -rf ~"},
		{"ask", "$@ ls store"},
		{"pass", "A=~; A=/tmp D=$A; cp a $D/.zshrc"},
		{"ask", "${X:-} ls store"},
		{"ask", "find" + numbered(" store/a", 300) + " -path '*/b'" + strings.Repeat(" -o -path '*/b'", 200) + " -exec tee {} +"},
		{"block", "echo x >> $HOME/./.zshrc"},
		{"block", "D=~; echo x >> $D/.zshrc"},
		{"block", "F='a " + home + "/.zshrc'; tee $F"},
		{"ask", "D=$HOME/.claude; echo x > $D/logs/a.txt"},
		{"block", "echo K=1 > .claude/scratch/dir/../.env"},
		{"block", "echo K=1 >> envlink"},
		{"block", "patch ~/.zshrc a.diff"},
		{"block", "patch -o go.sum a a.diff"},
		{"block", "sh -c 'echo x > go.sum'"},
		{"block", "sudo tee ~/./.zshrc"},
		{"block", "cd ~; sudo cd /tmp; tee .zshrc"},
		{"block", "cd ~; env cd /tmp; tee .zshrc"},
		{"block", "env -C ~ tee .zshrc"},
		{"block", "sudo --chdir=$HOME tee .zshrc"},
		{"block", "D=~; env -C $D tee .zshrc"},
		{"block", "D=~; sudo --chdir=$D cp a .zshrc"},
		{"block", "D=$HOME; cd \"$D\" && cp a .zshrc"},
		{"block", "D=/tmp; false && D=~; cd $D; cp a .zshrc"},
		{"block", "D=~; false && D=/tmp; cd $D; cp a .zshrc"},
		{"block", "D=~; (D=/tmp); cp a $D/.zshrc"},
		{"block", "D=~; D=/tmp | cat; cp a $D/.zshrc"},
		{"block", "D=~; D=/tmp & cp a $D/.zshrc"},
		{"block", "D=~; false && D=/tmp; cp a $D/.zshrc"},
		{"block", "D=~; true || D=/tmp; cp a $D/.zshrc"},
		{"block", "D=~; f() { D=/tmp; }; cp a $D/.zshrc"},
		{"block", "D=~; if false; then D=/tmp; fi; cp a $D/.zshrc"},
		{"block", "D=~; case x in a) D=/tmp;; esac; cp a $D/.zshrc"},
		{"block", "D=~; while false; do D=/tmp; done; cp a $D/.zshrc"},
		{"block", "D=~; sh -c 'D=/tmp'; cp a $D/.zshrc"},
		{"block", "D=~; x=$(D=/tmp); cp a $D/.zshrc"},
		{"block", "R=rm; (R=ls); $R -rf ~"},
		{"block", "R=rm; false && R=ls; $R -rf ~"},
		{"block", "A=.env; (A=b); cat $A"},
		{"block", "A=.env; (A=b); cat < $A"},
		{"block", "A=~; B=$A; C=$B; E=$C; cp a $E/.zshrc"},
		{"block", "A=rm; B=$A; C=$B; E=$C; F=$E; $F -rf ~"},
		{"block", "f() { cp a $E/.zshrc; }; A=~; B=$A; C=$B; E=$C; f"},
		{"block", "f() { cd $E; cp a .zshrc; }; A=~; B=$A; C=$B; E=$C; F=$E; f"},
		{"block", "f() { { cat; } < $IN; }; IN=.env; f"},
		{"block", "f() { (cat) < $IN; }; IN=.env; f"},
		{"block", "f() { if true; then cat; fi < $IN; }; IN=.env; f"},
		{"block", "f() { while read l; do echo $l; done < $IN; }; IN=.env; f"},
		{"block", "f() { { echo x; } > $OUT; }; OUT=~/.zshrc; f"},
		{"block", "f() { echo x; } > $OUT; OUT=~/.zshrc; f"},
		{"block", "env -P /bin tee ~/.zshrc"},
		{"block", "env -iP /bin rm -rf ~"},
		{"block", "env -a x rm -rf ~"},
		{"block", "env --argv0 x rm -rf ~"},
		{"block", "env --arg=x rm -rf ~"},
		{"block", "env -P /bin -S 'rm -rf' ~"},
		{"block", "env -a x -S 'rm -rf ~'"},
		{"block", "env -P /bin -C ~ tee .zshrc"},
		{"block", "chrt -d -T 100 -P 1000 0 rm -rf ~"},
		{"block", "patch -d ~ .zshrc a.diff"},
		{"block", "patch --directory=.git hooks/pre-commit a.diff"},
		{"block", "patch --dir .git hooks/pre-commit a.diff"},
		{"block", "patch -sd.git -o config a a.diff"},
		{"block", "patch -d store -d ../.git config a.diff"},
		{"block", "patch .zshrc a.diff -d ~"},
		{"block", "patch -r go.sum a a.diff"},
		{"block", "patch -d .git -r config a a.diff"},
		{"block", "D=~; patch -d $D .zshrc a.diff"},
		{"block", "cd ~; patch -d . .zshrc a.diff"},
		{"block", "D=; (D=x); cp a ~/$D.zshrc"},
		{"block", "D=''; false && D=x; cp a ~/$D.zshrc"},
		{"block", "D=; if a; then D=x; fi; cat ~/$D.aws/credentials"},
		{"block", "E=; D=$E; (D=x); cp a ~/$D.zshrc"},
		{"block", "D=; D+=; (D=x); cp a ~/$D.zshrc"},
		{"block", "export D=; (D=x); sh -c 'cp a ~/$D.zshrc'"},
		{"block", "env D= sh -c '(D=x); cp a ~/$D.zshrc'"},
		{"block", "export D=; (D=x); echo a | xargs sh -c 'cp a ~/$D.zshrc'"},
		{"block", "echo a | env D= xargs sh -c '(D=x); cp a ~/$D.zshrc'"},
		{"block", "for D in '' x; do cp a ~/$D.zshrc; break; done; (D=y); cp a ~/$D.zshrc"},
		{"block", "D=; $D rm -rf ~"},
		{"block", "$D rm -rf ~"},
		{"block", "sudo $D rm -rf ~"},
		{"block", "if a; then D=echo; fi; $D rm -rf ~"},
		{"block", "$D cp a ~/.zshrc"},
		{"block", "D=; $D $D cat .env"},
		{"ask", "patch -d ~/.claude settings.json a.diff"},
		{"ask", "for d in" + numbered(" store/a", 300) + "; do patch -d $d f a.diff; done"},
		{"block", "find .git -name config -exec sh -c 'for f; do cp a \"$f\"; done' _ {} +"},
		{"block", "find .git -name config -exec sh -c 'for f do cp a \"$f\"; done' _ {} +"},
		{"block", "echo a | xargs sh -c 'for f; do cp a \"$f\"; done' _ .git/config"},
		{"block", "echo a | xargs sh -c 'for f\ndo cp a \"$f\"; done' _ .git/config"},
		{"block", "echo a | xargs sh -c 'echo b\ncp a \"$1\"' _ .git/config"},
		{"block", "fd -x'tee' .git/config"},
		{"block", "echo a | xargs bash -c 'for f; do for g; do cp a \"$g\"; done; done' _ .git/config"},
		{"block", "echo a | xargs bash -c 'select f; do cp a \"$f\"; done' _ .git/config"},
		{"block", "echo a | xargs zsh -c 'for f; cp a $f' _ .git/config"},
		{"block", "find ~ -path '*/.zshrc' -exec sed -i '' s/a/b/ {} +"},
		{"block", "find ~ -wholename '*.zshrc' -exec sed -i '' s/a/b/ {} +"},
		{"block", "find ~ -path '*zshrc' -exec sed -i '' s/a/b/ {} +"},
		{"block", "find ~ -path '/*/.zshrc' -exec sed -i '' s/a/b/ {} +"},
		{"block", "find ~ -ipath '*/.ZSHRC' -exec sed -i '' s/a/b/ {} +"},
		{"block", "find ~ -regex '.*/\\.zshrc' -exec sed -i '' s/a/b/ {} +"},
		{"block", "find ~ -regex '.*/.zsh.c' -exec sed -i s/a/b/ {} +"},
		{"block", "find ~ -iregex '.*/.ZSH.C' -exec sed -i s/a/b/ {} +"},
		{"block", "find store ~/ -path '*/.zshrc' -exec sed -i '' s/a/b/ {} +"},
		{"block", "D=~; P='*/.zshrc'; find $D -path \"$P\" -exec sed -i '' s/a/b/ {} +"},
		{"block", "find ~ ! -path '*/x' -path '*/.zshrc' -exec sh -c 'for f; do cp a \"$f\"; done' _ {} +"},
		{"block", "$D env -S 'rm -rf ~'"},
		{"block", "$D watch 'rm -rf ~'"},
		{"block", "$D script -c 'rm -rf ~' f"},
		{"block", "$D sh -c 'rm -rf ~'"},
		{"block", "$D bash -c \"$X\""},
		{"block", "$D cp a .git/config"},
		{"block", "$D tee .git/config"},
		{"block", "$D xargs tee .git/config"},
		{"block", "$D patch .git/config x.diff"},
		{"block", "$D $E tee .git/config"},
		{"block", "sudo $D tee .git/config"},
		{"block", "sh -c '$D tee .git/config'"},
		{"block", "echo a | xargs $D tee .git/config"},
		{"block", "echo a | xargs sh -c '$D tee .git/config'"},
		{"block", "find . -name x -exec $D tee .git/config \\;"},
		{"block", "$D cd ~; tee .zshrc"},
		{"block", "$D bash <<< 'rm -rf ~'"},
		{"block", "echo 'rm -rf ~' | $D bash"},
		{"block", "{ echo a; } | $D tee .git/config"},
		{"block", "x=$($D cat ~/.aws/credentials)"},
		{"block", "D=; $D tee .git/config"},
		{"block", "if a; then D=echo; fi; $D tee .git/config"},
		{"block", "A=; (B=rm); $A $B -rf ~"},
		{"block", "$D rm -rf ~"},
		{"block", "patch --suffix .bak ~/.zshrc a.diff"},
		{"block", "patch --prefix x ~/.zshrc a.diff"},
		{"block", "patch --ifdef X ~/.zshrc a.diff"},
		{"block", "patch --get 1 ~/.zshrc a.diff"},
		{"block", "patch --version-control t ~/.zshrc a.diff"},
		{"block", "patch --basename-prefix x ~/.zshrc a.diff"},
		{"block", "patch --quoting-style shell ~/.zshrc a.diff"},
		{"block", "patch --debug 1 ~/.zshrc a.diff"},
		{"block", "patch --reject-format unified ~/.zshrc a.diff"},
		{"block", "patch --read-only ignore ~/.zshrc a.diff"},
		{"block", "f() { D=~; }; D=/tmp; f; cp a $D/.zshrc"},
		{"block", "f() { D=~; }; g() { f; }; D=/tmp; g; cp a $D/.zshrc"},
		{"block", "f() { D=~; }; D=/tmp; f && cp a $D/.zshrc"},
		{"block", "f() { D=~; }; D=/tmp; f; cd $D; cp a .zshrc"},
		{"block", "f() { D=; }; D=x; f; cp a ~/$D.zshrc"},
		{"block", "f() { R=rm; }; R=echo; f; $R -rf ~"},
		{"block", "f() { export D=~; }; D=/tmp; f; sh -c 'cp a $D/.zshrc'"},
		{"block", "f() { for D in ~; do :; done; }; D=/tmp; f; cp a $D/.zshrc"},
		{"block", "f() { D+=c; }; D=~/.zshr; f; cp a ${D}"},
		{"block", "f() { unset D; }; D=x; f; $D rm -rf ~"},
		{"block", "f() { if a; then D=~; fi; }; D=/tmp; f; cp a $D/.zshrc"},
		{"block", "f() { D=~; }; D=/tmp; (f; cp a $D/.zshrc)"},
		{"ask", "D=; " + strings.Repeat("$D ", 100) + "ls"},
		{"block", "find ~/.aws -name credentials -exec cat {} +"},
		{"block", "find ~/.aws -name credentials -exec sh -c 'for f; do cat \"$f\"; done' _ {} +"},
		{"block", "find ~/.aws -type f -exec cat {} +"},
		{"block", "find ~ -path '*/.aws/credentials' -exec grep key {} +"},
		{"block", "find .. -path '*.aws*' -exec cat {} +"},
		{"block", "find . -name .env -exec cat {} \\;"},
		{"block", "find ~ -path '*?.zshrc' -exec sed -i '' s/a/b/ {} +"},
		{"block", "find ~ -path '*.con*h/config.fish' -exec tee {} +"},
		{"block", "find ~ -ipath '*.CON*H/config.fish' -exec tee {} +"},
		{"block", "find ~ -regex '.*/\\(\\.zshrc\\|x\\)' -exec sed -i '' s/a/b/ {} +"},
		{"block", "find -E ~ -regex '.*/(\\.zshrc|x)' -exec cp a {} \\;"},
		{"block", "find . -path '*git?config' -exec tee {} +"},
		{"block", "find ~ -regex '.*/\\.\\<zshrc\\>' -exec tee {} +"},
		{"block", "find ~ -regex '\\`.*/\\.zshrc' -exec tee {} +"},
		{"block", "find ~ -regex \".*/\\.zshrc\\\\'\" -exec tee {} +"},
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
		{"block", "f() { cd \"$1\"; }; f ~; cp a .zshrc"},
		{"block", "f() { D=$1; cd $D; }; f a; f ~; cp a .zshrc"},
		{"block", "f() { set -- ~; cd \"$1\"; }; cd /tmp; f; cp a .zshrc"},
		{"block", "g() { cd $1; }; f() { D=~; g $D; }; cd /tmp; f a; cp a .zshrc"},
		{"block", "E=~; f() { D=$E; E=/tmp; cd $D; }; f; cp a .zshrc"},
		{"block", "f() { D=$E; E=/tmp; cd $D; }; E=~; f; cp a .zshrc"},
		{"block", "g() { E=/tmp; }; f() { D=$E; g; cd $D; }; E=~; f; cp a .zshrc"},
		{"block", "f() { D=~; D=/tmp true; cd $D; }; f; cp a .zshrc"},
		{"block", "f() { D=~; (D=/tmp); cd $D; }; f; cp a .zshrc"},
		{"block", "f() { D=~; a && D=/tmp; cd $D; }; f; cp a .zshrc"},
		{"block", "g() { D=~; }; f() { D=/tmp; g; cd $D; }; f; cp a .zshrc"},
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
		{"pass", "for f in" + numbered(" a", 300) + "; do cp store/x store/$f/$f.bak; done"},
		{"block", "for f in" + numbered(" a", 300) + " .zshrc; do cp $f ~/$f; done"},
		{"block", "for f in" + numbered(" a", 300) + " config; do cp $f .git/${f}; done"},
		{"block", "D=.git/; P=$D; [ -n \"$X\" ] && D=config; cp a $P$D"},
		{"block", "D=.git; P=$D; [ -n \"$X\" ] && D=config; cp $D $P/$D"},
		{"block", "F=store; [ -n \"$X\" ] && F=~/.zshrc; F=\"$F\"; cp a$F $F"},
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
		{"block", "env -C ~ sh -c 'cp a .zshrc'"},
		{"block", "D=~; sudo -D $D sh -c 'cp a .zshrc'"},
		{"block", "env -C ~ bash <<EOF\ncp a .zshrc\nEOF"},
		{"block", "env -C ~ flock /tmp/l -c 'cp a .zshrc'"},
		{"block", "env -C ~ watch 'cp a .zshrc'"},
		{"block", "env -C ~ -S 'cp a .zshrc'"},
		{"block", "env -S '-C " + home + " cp a .zshrc'"},
		{"block", "env -S '-i rm -rf ~'"},
		{"block", "ln -s ../../a .git/hooks/$NAME"},
		{"block", "for d in .git/hooks; do ln -s ../../a $d/pre-commit; done"},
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
		{"ask", "find . -path './src/*' -execdir tee x \\;"},
		{"pass", "echo a | xargs sh -c 'cp \"${1:-x}\" /tmp' _ 'my file'"},
		{"pass", "D=store; f() { cd $D && cp a b; }; D=/tmp; f"},
		{"pass", "f() { local d; d=$1; cp a \"$d/b\"; }; f store; f sub"},
		{"pass", "for f in a b; do cp $f store/$A; A+=x; done"},
		{"ask", `find . -type f -not -path '*/.git/*' -exec sed -i '' s/a/b/ {} +`},
		{"ask", `find . -type f ! -path './.git/*' -exec sed -i '' s/a/b/ {} +`},
		{"ask", `find . -type f -size +1k -mtime -7 -newermt 2026-01-01 ! -empty -perm -u+w ! -path './.git/*' -exec sed -i '' s/a/b/ {} +`},
		{"pass", `find -E . -depth 2 ! -path './.git/*' -exec sed -i '' s/a/b/ {} +`},
		{"pass", `find $(git rev-parse --show-toplevel) -type f ! -path '*/.git/*' -exec sed -i '' s/a/b/ {} +`},
		{"pass", `D=src; find "$D" -type f ! -path '*/.git/*' -exec sed -i '' s/a/b/ {} +`},
		{"pass", `find . ! '(' -path './.git*' -o -name '*.sum' ')' -exec sed -i '' s/a/b/ {} +`},
		{"ask", `find . -path ./.git -prune -o -type f -exec sed -i '' s/a/b/ {} +`},
		{"ask", `find . -path ./.git -prune -o -type f -execdir tee x \;`},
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
		{"ask", "D=~; export -n D=/tmp; cd $D && cp a .zshrc"},
		{"pass", "D=~; for D in /tmp /x; do :; done; cd $D && cp a .zshrc"},
		{"pass", "D=/tmp; for i in 1 2; do E=$D/$i; cd $E && cp a .zshrc; done"},
		{"pass", "(D=/tmp; cd $D && cp a .zshrc)"},
		{"pass", "true && D=/tmp && cd $D && cp a .zshrc"},
		{"pass", "D=~; D=/tmp; cd $D && cp a .zshrc"},
		{"pass", "S=.claude; U=$S/scratch; cd $U; for r in x; do mkdir -p $r; cp go.sum $r/; done; read S"},
		{"pass", "patch README.md go.sum"},
		{"pass", "yq -i .env a.yml"},
		{"pass", "ln -s ../store/env a/.env"},
		{"pass", "ln -s a store/$NAME"},
		{"pass", "D=~; D=/tmp; cp a $D/.zshrc"},
		{"pass", "D=~; ls $D; (D=/tmp); cp a $D/notes.txt"},
		{"pass", "OUT=store; [ -n \"$X\" ] && OUT=none; echo x > $OUT/b"},
		{"pass", "A=store; B=$A; C=$B; E=$C; cp a $E/b"},
		{"pass", "R=ls; (R=cat); $R store"},
		{"pass", "env -P /bin ls ~"},
		{"pass", "patch -d store new.txt a.diff"},
		{"pass", "patch -d store -p1 < a.diff"},
		{"pass", "patch -d ~ store/a a.diff"},
		{"pass", "if a; then D=store; fi; echo x > \"$D/.zshrc\""},
		{"pass", "unset D; (D=x); cp a ~/$D.zshrc"},
		{"pass", "D=x; unset D; (D=x); cp a ~/$D.zshrc"},
		{"pass", "D=; D=x; cp a ~/$D.zshrc"},
		{"pass", "if a; then E=x; fi; D=$E; (D=y); cp a ~/$D.zshrc"},
		{"pass", "D=echo; $D rm -rf ~"},
		{"ask", "\"$D\" rm -rf ~"},
		{"pass", "D=; D=ls; $D rm -rf ~"},
		{"ask", "find ~ ! -path '*/.zshrc' -exec sed -i '' s/a/b/ {} +"},
		{"pass", "find store -path '*/.zshrc' -exec sed -i '' s/a/b/ {} +"},
		{"pass", "find . -path '*store*' -not -path '*/.git/*' -exec sed -i '' s/a/b/ {} +"},
		{"pass", "find . -name '*.go' -exec sh -c 'for f; do cp \"$f\" \"$f.bak\"; done' _ {} +"},
		{"pass", "find . \\( -name '*.go' -o -name '*.ts' \\) ! -path './vendor/*' -exec sh -c 'cp \"$1\" \"$1.bak\"' _ {} \\;"},
		{"pass", "echo a | xargs -I{} sh -c 'cp {} \"$1\"' _ /tmp/b"},
		{"pass", "echo a | xargs sh -c 'f() { cp a \"$1\"; }; f \"$1\"' _ b"},
		{"pass", "echo a | xargs zsh -c 'cp a \"$1\" \"$(kit scratch-dir)/x\"' _ b"},
		{"ask", "for f in $(cat list); do cp a \"$f\"; done"},
		{"ask", "cd $(echo ~); cp a .zshrc"},
		{"ask", "find . -exec sh -c 'cp a \"$1\"' _ {} \\;"},
		{"ask", "find . -exec sh -c 'cp a \"$2\"' _ {} +"},
		{"ask", "find . -name '*.go' -o -type f -exec sh -c 'cp a \"$1\"' _ {} \\;"},
		{"ask", "find . ! -name '*.go' -exec sh -c 'cp a \"$1\"' _ {} \\;"},
		{"block", "find . -name go.s -exec sh -c 'cp a \"$1um\"' _ {} \\;"},
		{"ask", "find . -name '*.go' -exec sh -c 'cp a \"${1%.go}\"' _ {} \\;"},
		{"ask", "fd . -x sh -c 'cp a \"$1\"' _ {}"},
		{"ask", "cat list | xargs sh -c 'cp a \"$1\"' _"},
		{"ask", "cat list | xargs sh -c 'cp a \"$1\"'"},
		{"ask", "cat list | xargs sh -c 'cp a \"$3\"' _ b"},
		{"ask", "cat list | xargs sh -c 'shift 2; cp a \"$1\"' _ b"},
		{"ask", "cat list | xargs sh -c 'for f; do cp a \"$f\"; done' _ b"},
		{"ask", "cat list | xargs sh -c 'f() { cp a \"$1\"; }; f \"$1\"' _"},
		{"ask", "cat list | xargs -I% sh -c 'cp a \"$1\"' _ %"},
		{"ask", "cat list | xargs -I{} sh -c 'cp a \"{}\"'"},
		{"ask", "cat list | xargs -I{} sh -c 'cp a {}'"},
		{"ask", "cat list | xargs -I% sh -c \"cp a '%'\""},
		{"ask", "cat list | xargs -I% sh -c 'cd % && cp a .zshrc'"},
		{"ask", "cat list | xargs -I% sh -c 'f() { cp a \"$1\"; }; f %'"},
		{"pass", "echo a | xargs -I{} sh -c 'cp {} store/'"},
		{"pass", "echo a | xargs -I{} sh -c 'jq . \"{}\" > /tmp/{}'"},
		{"pass", "find . -name '*.go' -exec sh -c 'cp a \"{}\"' \\;"},
		{"ask", "for f in $(cat list); do echo a | xargs sh -c 'for f; do cp a \"$f\"; done' _ \"$f\"; done"},
		{"ask", "echo a | xargs sh -c 'cp a \"$1\"' _ \"$(cat list)\""},
		{"ask", "cd $(echo ~); echo a | xargs sh -c 'cp a \"$1\"' _ .zshrc"},
		{"ask", "echo a | xargs sh -c 'cd $(echo ~); cp a \"$1\"' _ .zshrc"},
		{"ask", "echo a | xargs zsh -c 'cd $(echo ~); cp a ${1:t}' _ x/.zshrc"},
		{"pass", "echo a | xargs sh -c 'for f in x; do cp a \"$f\"; done' _ .git/config"},
		{"pass", "D=echo; $D rm -rf ~"},
		{"pass", "D=echo; echo a | xargs $D rm -rf x"},
		{"ask", "\"$D\" tee .git/config"},
		{"ask", "$D ls store"},
		{"pass", "D=; $D ls"},
		{"pass", "f() { D=~; }; D=/tmp; (f); cp a $D/.zshrc"},
		{"pass", "f() { local D=~; }; D=/tmp; f; cp a $D/.zshrc"},
		{"pass", "f() { local D; D=~; }; D=/tmp; f; cp a $D/.zshrc"},
		{"pass", "f() (D=~); D=/tmp; f; cp a $D/.zshrc"},
		{"pass", "f() { D=store; }; f; cp a $D/b"},
		{"pass", "f() { D=~; }; f; D=/tmp; cp a $D/.zshrc"},
		{"pass", "find ~/.aws -name credentials -exec ls -l {} +"},
		{"pass", "find ~ -name '*.go' -exec cat {} +"},
		{"pass", "find ~ -type f -exec grep x {} +"},
		{"pass", "find . -type f -exec mv {} /tmp \\;"},
		{"pass", "find ~ ! -path '*/.aws/*' -path '*/.aws/credentials' -exec cat {} +"},
		{"pass", "find . -type f -regex '.*\\.\\(go\\|ts\\)' -exec sed -i '' s/a/b/ {} +"},
		{"ask", "find . -type f ! -regex '.*/\\.git/.*' -exec sed -i '' s/a/b/ {} +"},
		{"ask", "find . -type f ! -regex '.*\\.\\(sum\\|lock\\)' -exec sed -i '' s/a/b/ {} +"},
		{"ask", "find . -type f -regex '.*\\.\\(go\\|sum\\)' -exec sed -i '' s/a/b/ {} +"},
		{"pass", "find . -type f -iregex '.*\\.\\(GO\\|ts\\)' -exec sed -i '' s/a/b/ {} +"},
		{"block", "find . -type f -iregex './GO.SUM' -exec sed -i '' s/a/b/ {} +"},
		{"ask", "find . -type f -regex '.*[.]go' -exec sed -i '' s/a/b/ {} +"},
		{"ask", "find . -depth 1 ! -path './.git/*' -exec sed -i '' s/a/b/ {} +"},
		{"ask", "find . -depth +0 ! -path './.git/*' -exec sed -i '' s/a/b/ {} +"},
		{"pass", "export HOME=$(mktemp -d); D=$HOME/.claude; echo x > $D/logs/a.txt"},
		{"pass", "for c in 'cat ~/.zshrc'; do tee \"$c\"; done"},
	} {
		t.Run(c.cmd, func(t *testing.T) {
			if out := explain("bash", c.cmd); strongest(out) != c.want {
				t.Errorf("want %s:\n%s", c.want, out)
			}
		})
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
