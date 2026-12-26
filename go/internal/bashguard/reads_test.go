package bashguard

import (
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"testing"

	"github.com/ku5ic/claude-kit/go/internal/testutil"
)

func TestReadTargets(t *testing.T) {
	t.Parallel()
	dir, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	file := filepath.Join(dir, "run.sh")
	testutil.Write(t, file, "echo hi\n")
	for _, tc := range []struct {
		name, cmd string
		want      []string
	}{
		{"cat reads its file", "cat run.sh", []string{file}},
		{"a flag's value before the file is skipped", "head -n 5 run.sh | wc -l", []string{file}},
		{"sed -n's script is skipped", "sed -n 1,20p run.sh", []string{file}},
		{"rg's -g glob joins the directory", "rg -g '*.sh' hi", []string{filepath.Join(dir, "*.sh")}},
		{"a negated -g glob excludes, so it reads nothing", "rg -g '!*.sh' hi", nil},
		{"grep's --include= glob joins the directory", "grep -r --include=*.sh hi .", []string{filepath.Join(dir, "*.sh")}},
		{"an attached -g glob's braces expand", "rg -g*.{sh,go} hi", []string{filepath.Join(dir, "*.sh"), filepath.Join(dir, "*.go")}},
		{"a reader after cd reads from the new directory", "cd / && cat " + file, []string{file}},
		{"awk reads its file, past the script", "awk '{print}' run.sh", []string{file}},
		{"any command naming the file reads it", "python3 run.sh", []string{file}},
		{"a < redirect reads its file", "sort < run.sh", []string{file}},
		{"git show's path reads it", "git show HEAD:run.sh", []string{file}},
		{"a file that doesn't exist is nothing", "cat missing.sh", nil},
		{"a command that only names the file is nothing", "echo run.sh", nil},
		{"a metadata command is nothing", "wc -l run.sh && ls run.sh", nil},
		{"a directory is nothing", "rg hi " + dir, nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			if got := ReadTargets(tc.cmd, "/home/nobody", dir, ""); !slices.Equal(got, tc.want) {
				t.Errorf("ReadTargets(%q) = %q, want %q", tc.cmd, got, tc.want)
			}
		})
	}
}

func TestOnlyReads(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		cmd  string
		want bool
	}{
		{"cat a.go | head -5", true},
		{"rg -n foo 2>/dev/null && git -C /repo log -3", true},
		{"git diff --stat 2>&1 | tail -3", true},
		{"kit scratch-dir", true},
		{"cat a > b", false},
		{"sed -i '' s/x/y/ a.go", false},
		{"git commit -m x", false},
		{"FOO=1 cat a", false},
		{"echo $(touch x)", false},
		{"go test ./...", false},
		{"rg --pre ./x.sh foo", false},
		{"rg --hostname-bin=./x.sh foo", false},
		{"./test x", false},
		{"scripts/diff a b", false},
		{"git annotate a.go", true},
		{"git diff --output=x.patch", false},
		{"git log -O order --oneline", false},
		{"rg -o foo a.go", true},
		{"cat a &> b.go", false},
		{"cat a &>> b.go", false},
		{"cat a >& b.go", false},
		{"cat a >&2", true},
		{"cat a 2>&-", true},
	} {
		t.Run(tc.cmd, func(t *testing.T) {
			t.Parallel()
			segs, _ := parseAll(tc.cmd, "")
			if got := onlyReads(segs); got != tc.want {
				t.Errorf("onlyReads(%q) = %v, want %v", tc.cmd, got, tc.want)
			}
		})
	}
}

func TestWriteTargets(t *testing.T) {
	t.Parallel()
	dir, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	at := func(name string) string { return filepath.Join(dir, name) }
	testutil.Mkdir(t, at("wf"))
	for _, tc := range []struct {
		name, cmd string
		want      []string
	}{
		{"a > target", "echo K=1 > .env", []string{at(".env")}},
		{"a >> target, ~ expanded", "echo k >> ~/.ssh/authorized_keys", []string{"/home/nobody/.ssh/authorized_keys"}},
		{"a pinned HOME moves $HOME", "export HOME=/s/h; printf x > \"$HOME/.k.yml\"", []string{"/s/h/.k.yml"}},
		{"a pinned variable is its path", "V=/s; cd $V && echo x > $V/a", []string{"/s/a"}},
		{"a HOME set twice isn't pinned", "HOME=/s/h; HOME=/t; echo x > ~/.k.yml", []string{"/home/nobody/.k.yml"}},
		{"a redirect alone", "> .env", []string{at(".env")}},
		{"a compound command's redirect", "{ echo x; } > ci.yml", []string{at("ci.yml")}},
		{"an fd duplication is no file", "echo x >&2", nil},
		{"tee's files", "echo x | tee -a a.txt b.txt", []string{at("a.txt"), at("b.txt")}},
		{"cp's destination, not its source", "cp hook .git/hooks/pre-commit", []string{at(".git/hooks/pre-commit")}},
		{"mv's and install's destination", "mv a b && install -m 755 c d", []string{at("b"), at("d")}},
		{"cp into a directory named with a slash", "cp /tmp/deploy.yml .github/workflows/", []string{at(".github/workflows/deploy.yml")}},
		{"cp into a directory that exists", "cp /tmp/deploy.yml wf", []string{at("wf/deploy.yml")}},
		{"cp -t's directory, each source in it", "cp -t .github/workflows a.yml b.yml", []string{at(".github/workflows/a.yml"), at(".github/workflows/b.yml")}},
		{"mv --target-directory=", "mv --target-directory=.github/workflows a.yml", []string{at(".github/workflows/a.yml")}},
		{"sed -i's files, not its script", "sed -i 's/a/b/' go.sum", []string{at("go.sum")}},
		{"sed without -i writes nothing", "sed 's/a/b/' go.sum", nil},
		{"sed -e's script is no file", "sed -i -e 's/yarn.lock/package-lock.json/' README.md", []string{at("README.md")}},
		{"BSD sed -i's empty suffix is no file", "sed -i '' 's/a/b/' go.sum", []string{at("go.sum")}},
		{"BSD sed's empty suffix after a flag cluster", "sed -Ei '' 's/a/b/' go.sum", []string{at("go.sum")}},
		{"BSD sed -I edits in place too", "sed -I '' 's/a/b/' go.sum", []string{at("go.sum")}},
		{"sed -f's script file is no write", "sed -i -e s/a/b/ -f fix.sed a.txt b.txt", []string{at("a.txt"), at("b.txt")}},
		{"sed --expression= is no file", "sed -i --expression=s/a/b/ a.txt", []string{at("a.txt")}},
		{"a write after cd lands in the new directory", "cd / && echo x > /tmp/w", []string{"/tmp/w"}},
		{"a cd in a subshell moves the rest of it", "(cd wf && echo x > a)", []string{at("wf/a")}},
		{"a subshell's cd ends with it", "(cd wf); echo x > a", []string{at("a")}},
		{"a nested subshell's cd ends before its parent's write", "(cd wf; (cd /tmp); echo x > a)", []string{at("wf/a")}},
		{"a backgrounded cd moves nothing after it", "cd wf & echo x > a", []string{at("a")}},
		{"a cd ending a pipeline moves zsh, not bash: both count", "echo | cd wf; echo x > a", []string{at("a"), at("wf/a")}},
		{"cp's words come from a variable", `T="a .git/config"; cp $T`, []string{at(".git/config")}},
		{"cp's option comes from a variable", `T="-t wf"; cp $T a.yml`, []string{at("a.yml"), at("wf/a.yml")}},
		{"cp's folder comes from a variable", `D=wf; cp a.yml "$D"`, []string{at("wf"), at("wf/a.yml")}},
		{"a quoted variable is one word", `T="a .git/config"; cp "$T"`, nil},
		{"sed's flag comes from a variable", `F=-i; sed $F s/a/b/ go.sum`, []string{at("go.sum")}},
		{"a function's file is the one its call names", `f() { cp a "$1"; }; f .git/config`, []string{at("$1"), at(".git/config")}},
		{"a function writes where its call sends it, among each folder it may be in", `f() { cd "$1" && cp a go.sum; }; f wf`,
			[]string{at("go.sum"), at("$1/go.sum"), at("wf/go.sum"), at("$1/wf/go.sum")}},
		{"a function named by a variable", `f() { echo x > "$1"; }; F=f; $F b`, []string{at("$1"), at("b")}},
		{"a function that calls another", `g() { tee "$1"; }; f() { g "$1"; }; f b`, []string{at("$1"), at("b")}},
		{"a function that calls itself ends", `f() { echo x > "$1"; f "$1"; }; f b`, []string{at("$1"), at("b")}},
		{"a reader writes nothing", "cat .env.example", nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			if got := WriteTargets(tc.cmd, "/home/nobody", dir, ""); !slices.Equal(got, tc.want) {
				t.Errorf("WriteTargets(%q) = %q, want %q", tc.cmd, got, tc.want)
			}
		})
	}
}

// A credential is read however the command names it: a glob, a variable the
// command set, or the folder that holds it.
func TestCredentialReadsByFolderGlobAndVariable(t *testing.T) {
	t.Parallel()
	k := newSandbox(t)
	for _, f := range []string{".aws/credentials", ".ssh/id_rsa", ".dotfiles/gh/hosts.yml", "notes/a.txt", ".cargo/env", ".kube/x"} {
		testutil.Put(t, k.home, f, "x\n")
	}
	testutil.Mkdir(t, filepath.Join(k.home, ".config"))
	if err := os.Symlink(filepath.Join(k.home, ".dotfiles/gh"), filepath.Join(k.home, ".config/gh")); err != nil {
		t.Fatal(err)
	}
	for want, cmds := range map[string][]string{
		"block": {
			`cat ~/.aws/*`,
			`cat $HOME/.aws/c*`,
			`cat "$HOME"/.aws/c*`,
			`cat ~/.aws/{credentials,x}`,
			`cd "$X" && cat ~/.aws/*`,
			`sort < ~/.aws/cred*`,
			`x=$(< ~/.aws/cred*)`,
			`K=~/.ssh/id_rsa; cat $K`,
			`K=~/.ssh/id_rsa; cat "$K"`,
			`K=~/.ssh/id_rsa && cat "${K}"`,
			`K=~/.ssh/id_rsa; sort < $K`,
			`K="a ~/.ssh/id_rsa"; cat $K`,
			`D=~/.aws; cat "$D/credentials"`,
			`D=$HOME/.aws; cat $D/cred*`,
			`D=~/.aws; cat "$D"/*`,
			`D=~/.aws; cat "$D"/c*`,
			`A=$HOME/.aws; B=$A/credentials; cat "$B"`,
			`A=~/.aws; B=$A; C=$B; cat "$C/credentials"`,
			`egrep -r x ~/.aws`,
			`fgrep -r x ~/.aws`,
			`grep -d recurse x ~/.aws`,
			`grep --directories=recurse x ~/.aws`,
			`git grep --no-index x ~/.aws`,
			`ditto ~/.aws /tmp/x`,
			`gtar czf x.tgz ~/.aws`,
			`for f in .env; do cat $f; done`,
			`for d in a ~/.aws; do cat "$d/credentials"; done`,
			`rg x ~/.aws`,
			`rg x ~/.aws/`,
			`rg -l x "$HOME/.aws"`,
			`D=~/.aws; rg x $D`,
			`rg x ~/.config/gh`,
			`rg x ~/.dotfiles/gh`,
			`grep -r x ~/.aws`,
			`grep -Rn x ~/.aws`,
			`cp -r ~/.aws /tmp/x`,
			`cp -rt /tmp/x ~/.aws`,
			`mv ~/.config/gh dotfiles/gh`,
			`rsync -a ~/.aws /tmp/x`,
			`rsync -at ~/.aws/ /tmp/x`,
			`tar czf x.tgz ~/.aws`,
			`tar czf x.tgz -C ~/.aws .`,
			`tar czf x.tgz -C ~ .aws`,
			`tar -C ~ -czf x.tgz .aws`,
			`tar czf x.tgz --directory=$HOME .aws`,
			`tar czf x.tgz --directory "$HOME" .aws`,
			`tar -zcC ~ -f x.tgz .aws`,
			`tar czf x.tgz -C / a -C ~ .aws`,
			`D=.aws; tar czf x.tgz -C ~ "$D"`,
			`tar czf x.tgz -C ~ .aws/credentials`,
			`tar czf x.tgz -C ~/.aws credentials`,
			`zip -r /tmp/x.zip ~/.aws`,
			// In each folder the shell may be in.
			`(cd ~; cat .aws/credentials)`,
			`(cd ~ && cat .aws/credentials)`,
			`sh -c 'cd ~; cat .aws/credentials'`,
			`env -C ~ sh -c 'cat .aws/credentials'`,
			`x=$(cd ~; cat .aws/credentials)`,
			`pushd ~; cat .aws/credentials`,
			`D=~; cd $D; cat .aws/credentials`,
			`cd ~; false && cd /tmp; cat .aws/credentials`,
			`(cd ~; sort < .aws/credentials)`,
			`(cd ~; x=$(<.aws/credentials))`,
			`(cd ~; cat .aws/cred*)`,
			`cd ~/notes/a.txt; cd ~; false && cd notes/a.txt; cat .aws/cred*`,
			`(cd ~/.aws; cat *)`,
			`(cd ~; grep -r x .aws)`,
			`(cd ~; tar czf /tmp/x.tgz .aws)`,
			`(cd ~; tar czf /tmp/x.tgz -C .aws credentials)`,
			`(cd ~; cp -r .aws /tmp/x)`,
			`(cd ~; dd if=.aws/credentials)`,
		},
		"ask": {`cat ~other/*`, `rg x ~`, `rg x ~/.config`},
		"pass": {
			`K=~/.ssh/id_rsa; cat '$K'`,
			`K=~/.ssh/id_rsa; ls -l "$K"`,
			`K=$(ls .env*); cat "$K"`,
			`for f in .env; do [ -f $f ] && echo $f; done`,
			`ls ~/.aws`,
			`ls ~/.aws/*`,
			`(cd ~; ls .aws/credentials)`,
			`(cd ~; cat notes/a.txt)`,
			`(cd ~/notes; cat *)`,
			`cd ~; (cd /tmp; cat .aws/credentials)`,
			`rg --files ~/.aws`,
			`grep x ~/.aws`,
			`cp config ~/.aws`,
			`rsync -a config ~/.aws`,
			`tar tzf x.tgz -C ~/.aws`,
			`tar czf x.tgz -C ~ notes`,
			`tar czf x.tgz .aws -C ~`,
			`rg x ~/.dotfiles`,
			`rg x ~/.cargo`,
			`rg x ~/.kube`,
			`D=/tmp; while read l; do echo "$l"; done < <(jq -r ".x | .key" "$D/a.json")`,
			`D=/tmp; diff <(jq -r ".x | .key" "$D/a.json") b`,
			`for c in 'cat .env' 'cat x.pem'; do jq -n --arg c "$c" '$c'; done`,
			`M="renew the x.pem"; gh issue create --title "$M"`,
			`cat ~/notes/*`,
			`D=~/notes; cat "$D"/*`,
			`P=a; P=$P:b; cat "$P"`,
			`ditto config ~/.aws`,
			`git grep x ~/.aws`,
			`cat ~/nosuch/*`,
			`while read l; do echo "$l"; done < <(ls *.pem)`,
		},
	} {
		for _, cmd := range cmds {
			if got := k.hook("", t.TempDir(), cmd).verdict(); got != want {
				t.Errorf("got %s want %s: %s", got, want, cmd)
			}
		}
	}
}

// #, ^, and an inner ~ are zsh glob operators only where the command spells
// them unquoted: zsh leaves a variable's value and a quoted word alone.
func TestZshOperatorsCountOnlyUnquotedInTheSource(t *testing.T) {
	t.Parallel()
	k := newSandbox(t)
	repo := gitRepo(t, filepath.Join(k.home, "repo"), "feat")
	testutil.Put(t, repo, ".env", "K=1\n")
	for cmd, want := range map[string]string{
		`T="#123"; gh issue view "$T"`:     "pass",
		`REF="HEAD~1"; git diff "$REF"`:    "pass",
		`BASE=HEAD~3; git log $BASE..HEAD`: "pass",
		`C='#fff'; mytool "$C"`:            "pass",
		`git diff "HEAD~1"`:                "pass",
		`gh issue view '#123'`:             "pass",
		`D=.; cat $D/^x`:                   "block",
		`D=.; cat "$D"/.e#nv`:              "block",
		`cat ".env"~x`:                     "block",
		`F=.e*; cat $F`:                    "block",
	} {
		if got := k.hook("", repo, cmd).verdict(); got != want {
			t.Errorf("got %s want %s: %s", got, want, cmd)
		}
	}
}

// A wildcard folder, the folder a search runs in, and an mv reach a credential
// as its own path does, and a search from further up asks.
func TestRoundaboutCredentialReads(t *testing.T) {
	t.Parallel()
	k := newSandbox(t)
	for _, f := range []string{
		".aws/credentials", ".ssh/id_rsa", ".ssh/known_hosts", ".config/gh/hosts.yml", ".config/kit/a.txt", ".dotfiles/nvim/init.lua",
		".kube/x", "notes/a.txt", "notes/sub/b.txt",
	} {
		testutil.Put(t, k.home, f, "x\n")
	}
	if err := os.Symlink(filepath.Join(k.home, ".dotfiles/nvim"), filepath.Join(k.home, ".config/nvim")); err != nil {
		t.Fatal(err)
	}
	// Only macOS reads a name in another letter case.
	otherCase := "pass"
	if runtime.GOOS == "darwin" {
		otherCase = "block"
	}
	if got := k.hook("", t.TempDir(), `cat ~/.A*/CREDENTIALS`).verdict(); got != otherCase {
		t.Errorf("got %s want %s in another letter case", got, otherCase)
	}
	for want, cmds := range map[string][]string{
		"block": {
			`cat ~/.a*/credentials`,
			`cat ~/.a?s/cred*`,
			`cat ~/.[a]ws/credentials`,
			`cat ~/.aws/[c]redentials`,
			`cat ~/.a**/credentials`,
			`cat ~/.{a*,b}/credentials`,
			`cat $HOME/.a*/credentials`,
			`cat ~/.c*/g*/hosts.yml`,
			`cd ~ && cat .a*/credentials`,
			`D=~/.a*; cat $D/credentials`,
			`sort < ~/.a*/credentials`,
			`tar czf x.tgz ~/.a*/credentials`,
			`rg x ~/.a*/`,
			`rg x ~/.a*`,
			`rg x ~/{.aws,notes}/`,
			`rg x ~/.s*/`,
			`grep -r x ~/.a*`,
			`cp -R ~/.a* /tmp/x`,
			`tar czf x.tgz ~/.a*`,
			`ag x ~/.aws`,
			`cd ~/.aws && rg x`,
			`cd ~/.aws && rg -A 3 x`,
			`cd ~/.aws && rg -tyaml -e x`,
			`cd ~/.aws && rg x 2>/dev/null | head -5`,
			`cd ~/.aws && rg x < /dev/null`,
			`cd ~/.aws && rg x 3< a`,
			`cd ~/.aws; R='rg x'; X=1 | $R`,
			`cd ~/.aws && { rg x; } > /tmp/out`,
			`cd ~/.aws && grep -r x`,
			`cd ~/.aws && grep -rn --include '*' x`,
			`cd ~/.aws && git grep --no-index x`,
			`git -C ~/.aws grep --no-index x`,
			`cd ~/.aws && ag x`,
			`cd ~/.ssh && rg x`,
			`(cd ~/.aws; rg x)`,
			`env -C ~/.aws rg x`,
			`cd ~/.aws && echo a | xargs -I{} rg {}`,
			`cd ~/.aws && echo a | xargs sh -c 'rg x'`,
			`mv ~/.aws /tmp/x`,
			`mv ~/.aws/ /tmp/x`,
			`mv -t /tmp/x ~/.aws`,
			`mv ~/.a* /tmp/x`,
			`cd ~ && mv .aws /tmp/x`,
		},
		"ask": {
			`rg region ~/.config`,
			`rg region ~/.config/`,
			`rg region ~/.con*`,
			`D=~/.config; rg region "$D"`,
			`rg -A 3 region ~/.config`,
			`grep -r region ~/.config`,
			`ag region ~/.config`,
			`rg x ~`,
			`rg x /`,
			`cd ~ && rg x`,
			`cd ~/.config && grep -r x`,
			`rg x ~/.config -g '*.yml'`,
			`rg x ~/.config -g '*.{lua,yml}'`,
			`rg x ~/.config -g '**/gh/*'`,
			`rg x ~/.config -g '.config/gh/**'`,
			`rg x ~/.config -g '!*.lua'`,
			`rg x ~/.config -g "$G"`,
			`rg x ~/.config -tyaml`,
			`rg x ~/.config --type-add 'k:*.yml' -tk`,
			`rg x ~/.config -Tlua`,
			`grep -r --include='*.yml' x ~/.config`,
		},
		"pass": {
			`cd ~ && ls | rg foo`,
			`cd ~ && ls | (rg foo)`,
			`cd ~ && ls | while read -r f; do rg foo; done`,
			`cd ~/.aws && ls | rg foo`,
			`cd ~ && rg foo < notes/a.txt`,
			`cd ~ && rg foo <<< bar`,
			`cd ~ && { rg foo; } < notes/a.txt`,
			`cd ~ && fd txt | xargs rg foo`,
			`cd ~ && rg foo notes`,
			`cd ~ && rg --files`,
			`cd ~ && rg --version`,
			`cd ~ && rg --type-list`,
			`cd ~/notes && rg foo`,
			`rg x ~/.config/nvim`,
			`cd ~/.config/nvim && rg x`,
			`rg x ~/.dotfiles`,
			`rg x ~/.kube`,
			`rg --files ~/.config`,
			`ag -g x ~/.config`,
			`ls -R ~/.config`,
			`fd x ~/.config`,
			`find ~/.config -name x`,
			`rg x ~/.config -g '*.lua'`,
			`rg x ~/.config --glob='**/*.lua'`,
			`rg x ~/.config -g '!gh'`,
			`rg x ~/.config -g '!hosts.yml'`,
			`rg x ~/.config -tlua`,
			`rg -nt lua x ~/.config`,
			`rg x ~/.config -Tyaml`,
			`grep -r --include='*.lua' x ~/.config`,
			`grep -r --exclude-dir=gh x ~/.config`,
			`cat ~/n*/a.txt`,
			`cat ~/n*/*`,
			`rg x ~/n*/`,
			`mv ~/.kube /tmp/x`,
			`mv ~/notes /tmp/x`,
			`mv config ~/.aws`,
		},
	} {
		for _, cmd := range cmds {
			if got := k.hook("", t.TempDir(), cmd).verdict(); got != want {
				t.Errorf("got %s want %s: %s", got, want, cmd)
			}
		}
	}
}

// A search inside the session's project never asks, wherever the project is.
func TestAWideSearchInTheProjectPasses(t *testing.T) {
	t.Parallel()
	k := newSandbox(t)
	testutil.Put(t, k.home, ".config/gh/hosts.yml", "x\n")
	project := gitRepo(t, filepath.Join(k.home, ".config"), "feat")
	testutil.Mkdir(t, filepath.Join(project, "nvim"))
	other := gitRepo(t, filepath.Join(k.home, "other"), "feat")
	for _, c := range []struct{ cwd, cmd, want string }{
		{project, `grep -r x .`, "pass"},
		{project, `grep -r x`, "pass"},
		{filepath.Join(project, "nvim"), `grep -r x ..`, "pass"},
		{project, `grep -r x ~`, "ask"},
		{other, `grep -r x`, "pass"},
		{other, `grep -r x ~/.config`, "ask"},
		{other, `cd ~/.config && grep -r x`, "ask"},
	} {
		if got := k.hook("", c.cwd, c.cmd).verdict(); got != c.want {
			t.Errorf("got %s want %s in %s: %s", got, c.want, c.cwd, c.cmd)
		}
	}
}
