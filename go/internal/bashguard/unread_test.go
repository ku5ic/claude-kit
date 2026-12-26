package bashguard

import (
	"slices"
	"testing"

	"github.com/ku5ic/claude-kit/go/internal/config"
	"github.com/ku5ic/claude-kit/go/internal/hook"
)

// atCopy is the guard's state as it checks the last cp in cmd, and the words of
// the command that runs it.
func atCopy(t *testing.T, cmd string) (*state, []Word) {
	t.Helper()
	k := newSandbox(t)
	segs, _ := parseAll(cmd, "bash")
	st := &state{dirs: dirs{home: k.home, cwd: k.home}, h: &hook.Hook{Paths: k.paths(), Home: k.home}, cfg: &config.Config{}}
	st.begin(cmd, segs)
	for at, seg := range slices.Backward(segs) {
		for _, call := range seg.Calls {
			if slices.Contains(values(call.Words), "cp") {
				st.reach(at)
				return st, call.Words
			}
		}
	}
	t.Fatalf("no cp in %s", cmd)
	return nil, nil
}

// A rule reads each value a variable may hold. It has to know when one of
// them is missing, or a literal beside it passes for all there is.
func TestUnreadSaysWhenAValueIsMissing(t *testing.T) {
	t.Parallel()
	for want, cmds := range map[bool][]string{
		true: {
			// Nothing in the command sets it.
			`cp a $D`,
			`cp a "$D/x"`,
			`cp a ${D}x`,
			`E=/tmp; cp a $D`,
			`D=$E; cp a $D`,
			`D=$E; E=/tmp; cp a $D`,
			`D=$D/x; cp a $D`,
			// A command's output, alone or beside a value it can read.
			`cp a $(echo ~)`,
			"cp a `echo ~`",
			`cp a "x$(echo ~)"`,
			`D=$(echo ~); cp a $D`,
			`D=/tmp; [ -n "$X" ] && D=$(echo ~); cp a $D`,
			`D=/tmp; if x; then D=$(echo ~); fi; cp a $D`,
			`D=$(echo ~); E=$D/x; cp a $E`,
			`for D in /tmp $(echo ~); do cp a $D; done`,
			`for i in 1 2; do cp a $D; D=$(echo ~); done`,
			`f() { D=$(echo ~); }; D=/tmp; f; cp a $D`,
			`D=/tmp; D+=$(echo x); cp a $D`,
			// A form that prints more than the folder it seems to.
			`cp a $(mktemp -d; echo ~)`,
			`cp a $(mktemp -d $(echo ~))`,
			`cp a $(pwd; echo ~)`,
			"cp a $(mktemp\necho /etc)",
			"cp a $(pwd\necho /etc)",
			`cp a $(which -a ls)`,
			`cp a $(command -v $X)`,
			`cp a "$(/tmp/kit scratch-dir)"`,
			// A builtin sets it from what the command doesn't show.
			`read D; cp a $D`,
			`D=/tmp; read D; cp a $D`,
			`D=/tmp; read D < f; cp a $D`,
			`D=/tmp; read -r D <<< x; cp a $D`,
			`D=/tmp; read -p 'where? ' -r E D; cp a $D`,
			`D=/tmp; IFS= read -r D; cp a $D`,
			`D=/tmp; builtin read D; cp a $D`,
			`D=/tmp; read; cp a $REPLY`,
			`D=/tmp; printf -v D %s x; cp a $D`,
			`D=/tmp; printf -vD %s x; cp a $D`,
			`D=/tmp; mapfile D < f; cp a $D`,
			`D=/tmp; readarray -t D < f; cp a $D`,
			`D=/tmp; getopts ab D; cp a $D`,
			`D=/tmp; wait -p D; cp a $D`,
			`D=/tmp; read "$N"; cp a $D`,
			`D=/tmp; printf -v "$N" x; cp a $D`,
			`D=/tmp; while read D; do cp a $D; done`,
			`D=/tmp; for i in 1 2; do cp a $D; read D; done`,
			`D=/tmp; f() { read D; }; f; cp a $D`,
			`D=/tmp; E=$D; read D; E=$D; cp a $E`,
			`D=/tmp; read D; D+=/x; cp a $D`,
			`E=/tmp; read E; D=$E; cp a $D/x`,
			`E=/tmp; read E; for D in $E; do cp a $D; done`,
			`E=/tmp; read E; D=$E; F=$D/x; cp a $F`,
			`D=/tmp; read D; [ -n "$X" ] && D=/var; cp a $D`,
			`D=; : ${D:=$(echo ~)}; cp a $D/x`,
			`D=/tmp; declare -n D=E; cp a $D`,
			`select D in $(ls); do cp a $D; done`,
			`D=(~ /tmp); cp a ${D[0]}`,
			`D=(~); cp a $D`,
			"D=/tmp\nD=(~)\ncp a $D",
			"D=/tmp\n: ${D:=~}\ncp a $D",
			`D=/tmp; D[0]=$(echo ~); cp a $D`,
			`D=/tmp; { read D; } < f; cp a $D`,
			`D=/tmp; echo ~ | read D; cp a $D`,
			`D=/tmp; command read D; cp a $D`,
			`D=/tmp; (read D; cp a $D)`,
			`D=/tmp; if read D; then cp a $D; fi`,
			`D=/tmp; until read D; do :; done; cp a $D`,
			`D=/tmp; read D && D=/x; cp a $D`,
			`D=/tmp; case x in a) D=$(echo ~) ;; esac; cp a $D`,
			`export D=$(echo ~); cp a $D`,
			`D=/tmp; readonly D=$(echo ~); cp a $D`,
			`S=$(mktemp -d); D=$(dirname $S); cp a $D`,
			`D=/tmp; cp a {$X,b}`,
			// A parameter of the shell or a function.
			`cp a $1`,
			`cp a "$@"`,
			`cp a "$*"`,
			`cp a ${1}`,
			`cp a ${10}`,
			`f() { cp a "$1"; }`,
			`for D; do cp a $D; done`,
			`for D in "$@"; do cp a $D; done`,
			`D=$1; cp a $D`,
			// A form that gives another text than the variable's.
			`cp a ${D:-~}`,
			`D=/tmp; cp a ${D%p}`,
			`D=/tmp; cp a ${D/tmp/etc}`,
			`N=D; D=/tmp; cp a ${!N}`,
			`D=${X:-~}; cp a $D`,
			`HOME=$X; cp a $HOME/x`,
			`cp a $OLDPWD/x`,
			// Growth over passes the guard can't count.
			`D=/; for i in *; do D=$D/x; done; cp a $D`,
		},
		false: {
			`cp a b`,
			`cp a *.go`,
			`cp a '$D'`,
			`cp a \$D`,
			"cp a '`echo x`'",
			`cp a "cost: 5$"`,
			`D=/tmp; cp a $D`,
			`D=/tmp; cp a "$D/x"`,
			`D=/tmp; cp a ${D}x`,
			`D=/tmp; cp a "${D:?}/x"`,
			`D=/tmp; E=$D/x; cp a $E`,
			`D=/tmp; if x; then D=/var; fi; cp a $D`,
			`for D in a b; do cp a $D; done`,
			`D=/a; D=$D/x; cp a $D`,
			`D=/a; D+=/x; cp a $D`,
			`D=; cp a $D/x`,
			`D=/tmp; unset D; cp a $D/x`,
			`f() { D=/x; }; D=/tmp; f; cp a $D`,
			// The guard knows what each of these prints.
			`cp a $HOME/x`,
			`cp a ${HOME}/x`,
			`cp a "$PWD/x"`,
			`cp a "$(pwd)/x"`,
			"cp a \"`pwd`/x\"",
			`cp a "$(pwd -P)/x"`,
			`cp a "$(mktemp -d)/x"`,
			`cp a "$(mktemp)"`,
			`S=$(mktemp -d); cp a "$S/x"`,
			`S=$(mktemp -d /tmp/x.XXXX); T=$S/y; cp a "$T/x"`,
			`S=$(mktemp -d); T=$(cd "$S" && pwd -P); cp a "$T/x"`,
			`cp a "$(kit scratch-dir)/x"`,
			`cp a "$(kit scratch-dir review a-b)"`,
			`O=$(kit scratch-dir review a-b); cp a "$O"`,
			`cp a "$(git rev-parse --show-toplevel)/x"`,
			`cp a "$(command -v python3)"`,
			`cp a "$(which python3)"`,
			// A number names nothing a rule protects.
			`cp a $?`,
			`cp a x$$`,
			`cp a $#`,
			`cp a ${#D}`,
			`cp a $((1 + 2))`,
			`D=/tmp; cp a "$D/$((i + 1))"`,
			// A builtin that ran before the command set it again.
			`read D; D=/tmp; cp a $D`,
			`read E; D=/tmp; cp a $D`,
			`D=/tmp; printf '%s' D; cp a $D`,
			`D=/tmp; echo read D; cp a $D`,
			`while read D; do D=/tmp; cp a $D; done`,
			`read E; D=$E; D=/tmp; cp a $D`,
			`D=/tmp; read D; if x; then D=/y; cp a $D; fi`,
			`s=/tmp; pages=(a b); cp a $s`,
			`s=/tmp; : ${pages:=a}; cp a $s`,
			`D=$(echo ~); D=/tmp; cp a $D`,
			`D=~; cp a $D`,
		},
	} {
		for _, cmd := range cmds {
			t.Run(cmd, func(t *testing.T) {
				t.Parallel()
				st, words := atCopy(t, cmd)
				if got := st.unread(words[len(words)-1]); got != want {
					t.Errorf("unread %v, want %v", got, want)
				}
			})
		}
	}
}

// A command another one runs takes over what its parent couldn't read.
func TestUnreadReachesACommandAnotherOneRuns(t *testing.T) {
	t.Parallel()
	for cmd, want := range map[string]bool{
		`D=/tmp; read D; ls | xargs cp a $D`:                     true,
		`D=/tmp; [ -n "$X" ] && D=$(echo ~); ls | xargs cp a $D`: true,
		`D=/tmp; ls | xargs cp a $D`:                             false,
	} {
		st, words := atCopy(t, cmd)
		words = words[1:]
		child := st.child(false)
		inner, p, _ := reparse(words, "bash", func(vars *shellVars, cmd string, segs []Segment) { vars.inherit(&st.shellVars, cmd, segs, nil) })
		child.inherit(&st.shellVars, inner, p.segs, nil)
		if got := child.unread(words[len(words)-1]); got != want {
			t.Errorf("unread %v, want %v: %s", got, want, cmd)
		}
	}
}

// A command's name can be put together from parts. Every value it may have is
// checked, and one the guard can't read asks.
func TestCommandNameBuiltFromParts(t *testing.T) {
	t.Parallel()
	for want, cmds := range map[string][]string{
		"block": {
			`R=r; ${R}m -rf ~`,
			`R=r; "${R}m" -rf ~`,
			`R=m; r$R -rf ~`,
			`A=r; B=m; $A$B -rf ~`,
			`A=r; B=m; "$A$B" -rf ~`,
			`D=/bin; $D/rm -rf ~`,
			`D=/bin/r; ${D}m -rf ~`,
			`X="rm -rf"; $X/ ~`,
			`X=rm; ${X:?} -rf ~`,
			`R=ls; [ -n "$X" ] && R=r; ${R}m -rf ~`,
			`for R in l r; do ${R}m -rf ~; done`,
			`f() { R=r; }; f; ${R}m -rf ~`,
			`R=r; sudo ${R}m -rf ~`,
			`G=gi; ${G}t push --force origin x`,
			`RM=$(command -v rm); $RM -rf ~`,
			`RM=$(which rm); "$RM" -rf ~`,
			"RM=`command -v rm`; $RM -rf ~",
			`RM=$(echo x); RM=rm; $RM -rf ~`,
			`RM=rm; [ -n "$X" ] && RM=$(echo x); $RM -rf ~`,
			// However the call that finds the program is spelled.
			`RM=$(command  -v rm); $RM -rf ~`,
			`RM=$( command -v rm ); $RM -rf ~`,
			`RM=$(command -v /bin/rm); $RM -rf ~`,
			`RM=$(which  rm); $RM -rf ~`,
			"RM=$(command -v\trm); $RM -rf ~",
			`RM=$(command -v rm); ${RM:?} -rf ~`,
			`RM=$(command -v rm); "${RM:?no rm}" -rf ~`,
			`RM=$(command -v rm); X="$RM -rf"; $X ~`,
			`X="$(command -v rm) -rf"; $X ~`,
			`RM=$(command -v rm); sudo ${RM} -rf ~`,
			`R=$(command -v r); ${R}m -rf ~`,
		},
		"ask": {
			`RM=$(echo rm); $RM -rf ~`,
			`RM=$(echo rm); /bin/$RM -rf ~`,
			`R=$(echo r); ${R}m -rf ~`,
			`R=ls; [ -n "$X" ] && R=$(echo rm); $R -rf ~`,
			`read R; $R -rf ~`,
			`R=ls; read R < f; $R -rf ~`,
			`R=ls; printf -v R %s rm; $R -rf ~`,
			`R=ls; mapfile -t R < f; $R x`,
			`R=(rm -rf); "${R[@]}" ~`,
			"R=ls\nR=(rm -rf)\n\"${R}\" ~",
			"R=ls\nR+=(rm)\n$R -rf ~",
			"R=ls\n\tR=(rm)\n$R -rf ~",
			`R=$(command -v -p rm); $R -rf ~`,
			`R=$(which -a rm); $R -rf ~`,
			`R=$(command -v $X); $R -rf ~`,
			"R=$(command -v ls\necho rm); $R -rf ~",
			`R=rxm; ${R/x/} -rf ~`,
			`R=rx; ${R/x/m} -rf ~`,
			`R=xrm; ${R#x} -rf ~`,
			`R=RM; ${R,,} -rf ~`,
			`${R:-rm} -rf ~`,
			`N=R; R=rm; ${!N} -rf ~`,
			`$EDITOR notes.txt`,
			`"$EDITOR" notes.txt`,
			`sudo $EDITOR notes.txt`,
			`env A=b $EDITOR notes.txt`,
			`"${PYTHON:-python3}" x.py`,
			`$1 -rf ~`,
			`"$@"`,
			`f() { $EDITOR x; }; f`,
			`(cd /tmp && $EDITOR x)`,
			`ls | $PAGER`,
		},
		"pass": {
			`K=bin/kit; $K version`,
			`K=bin/kit; "$K" version`,
			`S=/tmp; $S/run.sh a`,
			`$S/run.sh a`,
			`"$S/run.sh" a`,
			`PY=$(command -v python3); $PY x.py`,
			`PY=$(which python3); "$PY" x.py`,
			`S=$(mktemp -d); "$S/tool" a`,
			`for t in ls pwd; do $t; done`,
			`R=l; ${R}s -la`,
			`echo $EDITOR`,
			`S="/my dir"; "$S/tool" a`,
		},
	} {
		for _, cmd := range cmds {
			t.Run(cmd, func(t *testing.T) {
				t.Parallel()
				if got := newSandbox(t).hook("", t.TempDir(), cmd).verdict(); got != want {
					t.Errorf("got %s, want %s", got, want)
				}
			})
		}
	}
}
