package slop

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/ku5ic/claude-kit/go/internal/config"
)

var usage = "usage: kit slop [--surface " + strings.Join(config.SlopSurfaces, "|") + "] <file...|->"

// Run is `kit slop`: every hit in each file, or stdin, one line each. It
// exits 1 when any hit blocks, 2 on a usage error.
func Run(cfg *config.Config, args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	if slices.Contains(args, "-h") || slices.Contains(args, "--help") {
		fmt.Fprintln(stdout, usage)
		return 0
	}
	surface, paths, err := parseArgs(args)
	if err != nil {
		fmt.Fprintf(stderr, "kit slop: %v\n%s\n", err, usage)
		return 2
	}
	d := New(cfg)
	blocked := false
	for _, path := range paths {
		data, skip, err := read(cfg, path, stdin)
		if err != nil {
			fmt.Fprintln(stderr, "kit slop:", err)
			return 2
		}
		if skip {
			fmt.Fprintf(stderr, "%s: skipped (slop.skip)\n", path)
			continue
		}
		blocked = printHits(d, cfg, path, surface, data, stdout, stderr) || blocked
	}
	if blocked {
		return 1
	}
	return 0
}

// read is path's bytes, stdin's for "-", or skip when slop.skip covers path.
func read(cfg *config.Config, path string, stdin io.Reader) (data []byte, skip bool, err error) {
	if path == "-" {
		data, err = io.ReadAll(stdin)
		return data, false, err
	}
	if abs, _ := filepath.Abs(path); Skips(cfg, abs) {
		return nil, true, nil
	}
	data, err = os.ReadFile(path)
	return data, false, err
}

// printHits prints data's allow markers, hits, and density as path's, and
// reports whether a hit blocks.
func printHits(d *Detector, cfg *config.Config, path, surface string, data []byte, stdout, stderr io.Writer) bool {
	name, on := path, surface
	// Stdin has no extension to mark it as UI code, so read it as a UI file.
	if path == "-" && surface == "ui" {
		name, on = "-.tsx", "file"
	}
	segs, allows, ok := Segments(name, "", string(data))
	if !ok {
		fmt.Fprintf(stderr, "%s: not scanned (no reader for this file type)\n", path)
		return false
	}
	for _, a := range allows {
		fmt.Fprintf(stdout, "%s:%d: allow %q\n", path, a.Line, a.Reason)
	}
	res := d.Scan(segs, on)
	blocked := false
	for _, h := range res.Hits {
		line := fmt.Sprintf("%s:%d: T%d %s %q", path, h.Line, h.Tier, h.Rule, h.Match)
		if h.Fix != "" {
			line += " -> " + h.Fix
		}
		fmt.Fprintln(stdout, line)
		blocked = blocked || d.Blocks(h)
	}
	if res.Dense {
		fmt.Fprintf(stdout, "%s: tier 3 density %.1f per %d words\n", path, res.Score, cfg.Slop.Density.PerWords)
	}
	return blocked
}

func parseArgs(args []string) (surface string, paths []string, err error) {
	surface = "file"
	explicit := false
	for i := 0; i < len(args); i++ {
		switch a := args[i]; {
		case a == "--surface":
			if i+1 == len(args) {
				return "", nil, errors.New("--surface needs a value")
			}
			i++
			surface, explicit = args[i], true
		case strings.HasPrefix(a, "--surface="):
			surface, explicit = strings.TrimPrefix(a, "--surface="), true
		case a != "-" && strings.HasPrefix(a, "-"):
			return "", nil, fmt.Errorf("unknown flag %s", a)
		default:
			paths = append(paths, a)
		}
	}
	switch {
	case len(paths) == 0:
		return "", nil, errors.New("no file")
	case !slices.Contains(config.SlopSurfaces, surface):
		return "", nil, fmt.Errorf("%q is no surface", surface)
	case slices.Contains(paths, "-") && !explicit:
		return "", nil, errors.New("stdin needs --surface")
	}
	return surface, paths, nil
}
