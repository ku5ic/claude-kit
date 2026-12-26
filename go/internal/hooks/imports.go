package hooks

import (
	"path/filepath"
	"strings"

	"github.com/ku5ic/claude-kit/go/internal/fsx"
	"github.com/ku5ic/claude-kit/go/internal/hook"
	"github.com/ku5ic/claude-kit/go/internal/layout"
	"github.com/ku5ic/claude-kit/go/internal/pkgcheck"
)

// GuardImports blocks an edit that adds an import of a package no manifest
// declares, so a package that may not exist is confirmed on its registry
// and added with the project's package manager first. In Python and Ruby it
// blocks an import nothing installed provides and the registry has no
// package for.
// PreToolUse for Edit, Write, and MultiEdit, inside guard-dispatch.
func GuardImports(h *hook.Hook) error {
	if h.Payload.Err != nil {
		return h.Payload.Err
	}
	path, cfg := h.Payload.FilePath(), h.Config()
	if path == "" || cfg == nil {
		return nil
	}
	before, after, ok := written(h.Payload, path)
	if !ok {
		return nil
	}
	missing := pkgcheck.Undeclared(cfg.SkipDirs, path, before, after)
	if len(missing) > 0 {
		return h.Block("this edit imports "+strings.Join(missing, ", ")+", which no manifest declares\n"+
			layout.KV("do", "confirm each exists on its registry, then add it with the project's package manager before importing it"), "pkg-undeclared")
	}
	if h.RuleDisabled("pkg-undeclared") {
		return nil // no lookup for a block that won't happen
	}
	physical := fsx.ResolvedParent(path)
	lookups := pkgcheck.NewLookups(cfg.PackageLookups, filepath.Dir(physical), fsx.RepoRoot(physical))
	lookups.CacheDir = h.Paths.CacheDir()
	unknown := lookups.Unknown(cfg.SkipDirs, physical, before, after)
	if len(unknown) == 0 {
		return nil
	}
	return h.Block("this edit imports "+strings.Join(unknown, ", ")+", which isn't installed, and its registry has no package by that name\n"+
		layout.KV("do", "check the name, or add the package that provides it before importing it"), "pkg-undeclared")
}
