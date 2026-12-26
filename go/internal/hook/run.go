package hook

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"slices"
	"strings"
	"time"

	"github.com/ku5ic/claude-kit/go/internal/cache"
	"github.com/ku5ic/claude-kit/go/internal/fsx"
	"github.com/ku5ic/claude-kit/go/internal/kitlog"
	"github.com/ku5ic/claude-kit/go/internal/proc"
)

// FailOpen prints the notice for a hook that allows because cause, an
// error or a panic's value, made it fail.
func FailOpen(stderr io.Writer, name string, cause any) {
	fmt.Fprintf(stderr, "%s: unexpected error, failing open: %v\n", name, cause)
}

// Check is one policy check. It returns *Blocked to block, nil to allow, and
// any other error to fail open.
type Check func(*Hook) error

// RunCheck runs check under name, failing open on a panic or error: the
// notice goes to stderr, which only the debug log sees, so it is also logged
// to guards.jsonl, and the result is "allow". It returns the check's block,
// nil when it allowed.
func RunCheck(h *Hook, name string, check Check) (blocked *Blocked) {
	saved := h.Name
	h.Name = name
	defer func() {
		if r := recover(); r != nil {
			h.failedOpen(name, r)
			blocked = nil
		}
		h.Name = saved
	}()
	err := check(h)
	if err == nil {
		return nil
	}
	if b, ok := errors.AsType[*Blocked](err); ok {
		return b
	}
	h.failedOpen(name, err)
	return nil
}

// failedOpen reports a check that let the call through because cause made
// it fail: to stderr and guards.jsonl each time, and to the user once a
// session, so a guard that stopped working doesn't go unseen. With no
// session to mark, the user hears of each one.
func (h *Hook) failedOpen(name string, cause any) {
	FailOpen(h.Stderr, name, cause)
	h.Log(kitlog.Guards, "fail-open", "error", fmt.Sprint(cause))
	var marker string
	if h.Payload != nil {
		marker = h.Paths.SessionFile(cache.FailOpen, h.Payload.SessionID())
	}
	if marker != "" && fsx.IsFile(marker) {
		return
	}
	notice := fmt.Sprintf("kit %s: FAILED OPEN, the call went through unchecked: %v", name, cause)
	if marker != "" {
		notice += "\nlater ones this session go to " + h.Paths.LogFile(kitlog.Guards) + " only"
		if !h.DryRun {
			_ = fsx.WriteAtomic(marker, nil, 0o600)
		}
	}
	h.Notify(notice)
}

// Run executes checks in order against one payload read, the dispatcher
// contract: each check is isolated (one failing open never skips the next),
// and the first block ends the run with exit 2. A block after a notice is a
// JSON decision instead, since exit 2 shows Claude the reason and drops the
// notice meant for the user.
func Run(h *Hook, checks ...NamedCheck) int {
	for _, c := range checks {
		if b := RunCheck(h, c.Name, c.Check); b != nil {
			return h.blocked(b.Reason)
		}
	}
	h.flush("")
	return 0
}

// lateLimit is how long RunWithin waits for onLate. With kit hook's
// guardLimit it stays well inside the timeout in hooks.json.
const lateLimit = 60 * time.Second

// RunWithin is Run for guards that must answer: when limit passes before the
// last check starts, it runs onLate for at most lateLimit, then asks, since a
// hook its own timeout ends lets the call through. The last check keeps to a
// limit of its own. A run given up on keeps going until the process exits,
// and prints nothing.
func RunWithin(h *Hook, limit time.Duration, onLate func(*Hook), checks ...NamedCheck) int {
	late := &Hook{Name: h.Name, Args: h.Args, Payload: h.Payload, Paths: h.Paths, Stdout: h.Stdout, Stderr: h.Stderr,
		Now: h.Now, Home: h.Home, Shell: h.Shell, Startup: h.Startup, DryRun: h.DryRun}
	var stdout, stderr bytes.Buffer
	h.Stdout, h.Stderr = &stdout, &stderr
	timer := time.NewTimer(limit)
	checks = slices.Clone(checks)
	last := &checks[len(checks)-1]
	check := last.Check
	last.Check = func(h *Hook) error {
		timer.Stop()
		return check(h)
	}
	done := make(chan int, 1)
	go func() {
		// A panic here would end the process with 2, which blocks.
		defer func() {
			if r := recover(); r != nil {
				FailOpen(&stderr, h.Name, r)
				done <- 0
			}
		}()
		done <- Run(h, checks...)
	}()
	select {
	case status := <-done:
		_, _ = late.Stdout.Write(stdout.Bytes())
		_, _ = late.Stderr.Write(stderr.Bytes())
		return status
	case <-timer.C:
		// A copy, so an onLate given up on can't touch what the ask prints.
		given, ran := *late, make(chan struct{})
		go func() {
			defer close(ran)
			defer proc.Recover(nil)
			onLate(&given)
		}()
		select {
		case <-ran:
		case <-time.After(lateLimit):
		}
		late.Ask(fmt.Sprintf("the kit is still checking this command after %v seconds, so it may hold something no guard has read; confirm it", limit.Seconds()), "guard-timeout")
		late.flush("")
		return 0
	}
}

// RunAll is Run for a hook whose call already happened, such as a
// PostToolUse: each check runs, and every block's reason goes back in one.
func RunAll(h *Hook, checks ...NamedCheck) int {
	var reasons []string
	for _, c := range checks {
		if b := RunCheck(h, c.Name, c.Check); b != nil {
			reasons = append(reasons, b.Reason)
		}
	}
	if len(reasons) > 0 {
		return h.blocked(strings.Join(reasons, "\n\n"))
	}
	h.flush("")
	return 0
}

// blocked ends a run with reason: exit 2, or a JSON decision beside a
// notice.
func (h *Hook) blocked(reason string) int {
	if h.notices == nil {
		fmt.Fprintln(h.Stderr, reason)
		return 2
	}
	h.flush(reason)
	return 0
}

// NamedCheck pairs a check with the hook name it reports under.
type NamedCheck struct {
	Name  string
	Check Check
}
