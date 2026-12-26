package pkgcheck

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/ku5ic/claude-kit/go/internal/cache"
	"github.com/ku5ic/claude-kit/go/internal/config"
	"github.com/ku5ic/claude-kit/go/internal/testutil"
)

func TestUndeclaredGo(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	testutil.Write(t, filepath.Join(root, "go.mod"), "module example.com/app\n\ngo 1.26\n\nrequire (\n\tgithub.com/known/lib v1.0.0\n\tgolang.org/x/sync v0.1.0 // indirect\n)\n\nreplace github.com/old/thing => ../thing\n")
	path := filepath.Join(root, "cmd", "main.go")
	src := func(imports ...string) string {
		var b strings.Builder
		b.WriteString("package main\n\nimport (\n")
		for _, i := range imports {
			fmt.Fprintf(&b, "\t%q\n", i)
		}
		b.WriteString(")\n")
		return b.String()
	}
	for _, tc := range []struct {
		name          string
		before, after string
		want          []string
	}{
		{"an undeclared module", src("fmt"), src("fmt", "github.com/made/up/pkg"), []string{"github.com/made/up/pkg"}},
		{"the stdlib, a requirement, its subpackage, our module, a replace", src(), src("net/http", "github.com/known/lib", "github.com/known/lib/sub", "golang.org/x/sync/errgroup", "example.com/app/internal/x", "github.com/old/thing"), nil},
		{"an import that was already there", src("github.com/made/up/pkg"), src("github.com/made/up/pkg", "fmt"), nil},
		{"a file that doesn't parse", src(), "package main\nimport (\n\t\"github.com/made/up/pkg\"\n", nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			if got := Undeclared(nil, path, tc.before, tc.after); !slices.Equal(got, tc.want) {
				t.Errorf("Undeclared = %q, want %q", got, tc.want)
			}
		})
	}
	t.Run("a go.work module", func(t *testing.T) {
		t.Parallel()
		ws := t.TempDir()
		testutil.Write(t, filepath.Join(ws, "go.work"), "go 1.26\n\nuse (\n\t./app\n\t./shared\n\t\"./with space\"\n)\n")
		testutil.Write(t, filepath.Join(ws, "app", "go.mod"), "module example.com/app\n")
		testutil.Write(t, filepath.Join(ws, "shared", "go.mod"), "module example.com/shared\n")
		testutil.Write(t, filepath.Join(ws, "with space", "go.mod"), "module example.com/spaced\n")
		if got := Undeclared(nil, filepath.Join(ws, "app", "main.go"), src(), src("example.com/shared/x", "example.com/spaced/x")); got != nil {
			t.Errorf("Undeclared = %q, want none", got)
		}
	})
	t.Run("no go.mod: nothing to check against", func(t *testing.T) {
		t.Parallel()
		if got := Undeclared(nil, filepath.Join(t.TempDir(), "main.go"), src(), src("github.com/made/up/pkg")); got != nil {
			t.Errorf("Undeclared = %q, want none", got)
		}
	})
}

func TestUndeclaredRust(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	testutil.Write(t, filepath.Join(root, "Cargo.toml"), "[workspace]\nmembers = [\"app\"]\n\n[workspace.dependencies]\nserde = \"1\"\nunused-here = \"1\"\n")
	app := filepath.Join(root, "app")
	testutil.Write(t, filepath.Join(app, "Cargo.toml"), `[package]
name = "my-app"
edition = "2024"

[lib]
name = "app_core"

[dependencies]
serde = { workspace = true }
serde-json = "1"
shared = { path = "../shared" }
redox-syscall = "0.5"
md-5 = "0.10"
rng = { package = "rand", version = "0.9" }

[dev-dependencies]
proptest = "1"

[target.'cfg(unix)'.dependencies]
nix = "0.29"
`)
	testutil.Write(t, filepath.Join(app, "src", "config.rs"), "")
	testutil.Write(t, filepath.Join(app, "src", "net", "mod.rs"), "")
	path := filepath.Join(app, "src", "main.rs")
	for _, tc := range []struct {
		name, before, after string
		want                []string
	}{
		{"undeclared crates", "", "use made_up::Thing;\npub use another_one as x;\nextern crate third_one;\nuse ::fourth_one::{a, b};\nuse {fifth_one::a, std::fmt};\nuse made_up::Other;",
			[]string{"made_up", "another_one", "third_one", "fourth_one", "fifth_one"}},
		{"a workspace dependency this crate doesn't take", "", "use unused_here::X;", []string{"unused_here"}},
		{"declared, a dash as an underscore, path, renamed, dev, and target", "", "use serde::Serialize;\nuse serde_json::{json, Value};\nuse shared::x;\nuse rng::Rng;\nuse proptest::prelude::*;\nuse nix::unistd;", nil},
		{"the language's own and this crate's", "", "use std::fs;\nuse core::mem;\nuse alloc::vec;\nextern crate proc_macro;\nuse crate::a;\nuse self::b;\nuse super::c;\nuse my_app::d;\nuse app_core::e;", nil},
		{"modules of this crate", "", "mod inline { pub fn f() {} }\nuse inline::f;\nuse config::Config;\nuse net::Conn;\nuse std::collections::hash_map;\nuse hash_map::Entry;\nuse std::{io::{self, prelude}, fmt as f2};\nuse prelude::*;\nuse f2::Debug;", nil},
		{"a library its package names otherwise", "", "use syscall::flag;\nuse md5::Digest;", nil},
		{"the compiler's own crates, and a raw identifier", "", "extern crate rustc_ast;\nuse r#serde::A;", nil},
		{"beside a glob from the crate", "", "use super::*;\nuse made_up::A;", []string{"made_up"}},
		{"an enum's variants", "", "enum Color { Red }\nuse Color::*;", nil},
		{"in a comment, a doc example, or a string", "", "/// use made_up::A;\n// use made_up::B;\n/*\nuse made_up::C;\n*/\nconst S: &str = r#\"\nuse made_up::D;\n\"#;", nil},
		{"already there", "use made_up::A;", "use made_up::A;\nuse std::fs;", nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			if got := Undeclared(nil, path, tc.before, tc.after); !slices.Equal(got, tc.want) {
				t.Errorf("Undeclared = %q, want %q", got, tc.want)
			}
		})
	}
	t.Run("a proc-macro crate, and the 2015 edition", func(t *testing.T) {
		t.Parallel()
		for manifest, src := range map[string]string{
			"[package]\nname = \"d\"\nedition = \"2024\"\n[lib]\nproc-macro = true\n": "use made_up::A;",
			"[package]\nname = \"o\"\n": "use made_up::A;",
		} {
			dir := t.TempDir()
			testutil.Write(t, filepath.Join(dir, "Cargo.toml"), manifest)
			if got := Undeclared(nil, filepath.Join(dir, "src", "a.rs"), "", src); got != nil {
				t.Errorf("%q: Undeclared = %q, want none", manifest, got)
			}
		}
	})
	t.Run("a parent module's name", func(t *testing.T) {
		t.Parallel()
		if got := Undeclared(nil, filepath.Join(app, "src", "net", "x86", "sse.rs"), "", "use x86::a;"); len(got) != 0 {
			t.Errorf("Undeclared = %q, want none", got)
		}
	})
	t.Run("no Cargo.toml, or one that doesn't parse", func(t *testing.T) {
		t.Parallel()
		dir := t.TempDir()
		if got := Undeclared(nil, filepath.Join(dir, "a.rs"), "", "use made_up::A;"); got != nil {
			t.Errorf("Undeclared = %q, want none", got)
		}
		testutil.Write(t, filepath.Join(dir, "Cargo.toml"), "[package\n")
		if got := Undeclared(nil, filepath.Join(dir, "a.rs"), "", "use made_up::A;"); got != nil {
			t.Errorf("Undeclared = %q, want none", got)
		}
	})
}

func TestUndeclaredDart(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	testutil.Write(t, filepath.Join(root, "pubspec.yaml"), "name: my_app\ndependencies:\n  flutter:\n    sdk: flutter\n  http: ^1.0.0\n  shared:\n    path: ../shared\ndev_dependencies:\n  test: any\ndependency_overrides:\n  meta: 1.0.0\n")
	path := filepath.Join(root, "lib", "main.dart")
	for _, tc := range []struct {
		name, after string
		want        []string
	}{
		{"undeclared packages", "import 'package:made_up/made_up.dart';\nexport \"package:another_one/a.dart\" show A;\nimport 'package:made_up/b.dart' as b;", []string{"made_up", "another_one"}},
		{"declared, own, dart:, and relative", "import 'package:flutter/material.dart';\nimport 'package:http/http.dart' as http;\nimport 'package:shared/s.dart';\nimport 'package:test/test.dart';\nimport 'package:meta/meta.dart';\nimport 'package:my_app/a.dart';\nimport 'dart:io';\nimport 'src/a.dart';", nil},
		{"in a comment or a multi-line string", "// import 'package:made_up/a.dart';\nconst s = '''\nimport 'package:made_up/a.dart';\n''';", nil},
		{"in a block comment", "/*\nimport 'package:made_up/a.dart';\n*/\n/**\nimport 'package:made_up/b.dart';\n*/", nil},
		{"in a nested block comment", "/* a /* b */\nimport 'package:made_up/a.dart';\n*/", nil},
		{"in a comment that never closes", "/*\nimport 'package:made_up/a.dart';", nil},
		{"after a comment", "/* a /* b */ c */\nimport 'package:made_up/a.dart';", []string{"made_up"}},
		{"after a quote in a comment", "// it's\n/* don't */\nimport 'package:made_up/a.dart';", []string{"made_up"}},
		{"after a string that holds a comment's start", "import 'a/*b.dart';\nimport \"c//d.dart\";\nconst s = 'it\\'s /*', r = r'\\';\nimport 'package:made_up/a.dart';", []string{"made_up"}},
		{"after a string that holds three quotes", "const s = \"'''\";\nimport 'package:made_up/a.dart';", []string{"made_up"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			if got := Undeclared(nil, path, "", tc.after); !slices.Equal(got, tc.want) {
				t.Errorf("Undeclared = %q, want %q", got, tc.want)
			}
		})
	}
	t.Run("a template", func(t *testing.T) {
		t.Parallel()
		if got := Undeclared(nil, filepath.Join(root, "{{name}}", "a.dart"), "", "import 'package:made_up/a.dart';"); got != nil {
			t.Errorf("Undeclared = %q, want none", got)
		}
	})
	t.Run("no pubspec.yaml", func(t *testing.T) {
		t.Parallel()
		if got := Undeclared(nil, filepath.Join(t.TempDir(), "a.dart"), "", "import 'package:made_up/a.dart';"); got != nil {
			t.Errorf("Undeclared = %q, want none", got)
		}
	})
}

func TestUndeclaredJS(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	testutil.Write(t, filepath.Join(root, "package.json"), `{"name":"root","devDependencies":{"vitest":"^3"}}`)
	app := filepath.Join(root, "packages", "app")
	testutil.Write(t, filepath.Join(app, "package.json"), `{"name":"@acme/app","dependencies":{"react":"^19","@tanstack/react-query":"^5"}}`)
	testutil.Mkdir(t, filepath.Join(app, "src", "components"))
	testutil.Write(t, filepath.Join(app, "tsconfig.json"), `{"compilerOptions": {"paths": {"@ui/*": ["src/ui/*"]}}}`)
	testutil.Write(t, filepath.Join(root, "vite.config.ts"), "export default { resolve: { alias: { 'shared': '/src/shared' } } }")
	path := filepath.Join(app, "src", "App.tsx")
	for _, tc := range []struct {
		name, before, after string
		want                []string
	}{
		{"an undeclared package, scoped and not", "", "import x from 'made-up-lib'\nimport { y } from \"@made/up/sub\"\nconst z = require('another-one')\nconst w = await import('made-up-lib/deep')",
			[]string{"made-up-lib", "@made/up", "another-one"}},
		{"declared, hoisted, builtin, relative, aliased", "", "import React from 'react'\nimport { useQuery } from '@tanstack/react-query'\nimport { test } from 'vitest'\nimport fs from 'node:fs'\nimport path from 'path'\nimport a from './a'\nimport b from '@/lib/b'\nimport c from '~/c'\nimport Button from 'components/Button'\nimport self from '@acme/app/x'\nimport v from 'virtual:icons'\nimport { Card } from '@ui/Card'\nimport s from 'shared/s'",
			nil},
		{"an import already there", "import x from 'made-up-lib'", "import x from 'made-up-lib'\nconst a = 1", nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			if got := Undeclared(nil, path, tc.before, tc.after); !slices.Equal(got, tc.want) {
				t.Errorf("Undeclared = %q, want %q", got, tc.want)
			}
		})
	}
	t.Run("an astro component", func(t *testing.T) {
		t.Parallel()
		if got := Undeclared(nil, filepath.Join(app, "src", "Page.astro"), "", "---\nimport x from 'made-up-lib'\n---"); !slices.Equal(got, []string{"made-up-lib"}) {
			t.Errorf("Undeclared = %q, want [made-up-lib]", got)
		}
	})
	t.Run("claude-code is Claude Code's own, in a plugin alone", func(t *testing.T) {
		t.Parallel()
		plugin := t.TempDir()
		testutil.Write(t, filepath.Join(plugin, ".claude-plugin", "plugin.json"), `{"name":"p"}`)
		testutil.Write(t, filepath.Join(plugin, "mods", "package.json"), `{"private":true}`)
		testutil.Git(t, plugin, "init", "-q")
		nested := filepath.Join(plugin, "scratch", "app")
		testutil.Write(t, filepath.Join(nested, "package.json"), `{"private":true}`)
		testutil.Git(t, nested, "init", "-q")
		mod := "import type { On } from 'claude-code'\nimport { test } from 'claude-code/testing'"
		for _, tc := range []struct {
			path, src string
			want      []string
		}{
			{filepath.Join(plugin, "mods", "a", "index.ts"), mod, nil},
			{filepath.Join(plugin, "mods", "a", "index.ts"), mod + "\nimport x from 'claude-code-extra'", []string{"claude-code-extra"}},
			{path, mod, []string{"claude-code"}},
			{filepath.Join(nested, "src", "x.ts"), mod, []string{"claude-code"}},
		} {
			if got := Undeclared(nil, tc.path, "", tc.src); !slices.Equal(got, tc.want) {
				t.Errorf("Undeclared(%s) = %q, want %q", tc.path, got, tc.want)
			}
		}
	})
	t.Run("a skipped directory", func(t *testing.T) {
		t.Parallel()
		if got := Undeclared([]string{"node_modules"}, filepath.Join(app, "node_modules", "x", "i.js"), "", "import 'made-up-lib'"); got != nil {
			t.Errorf("Undeclared = %q, want none", got)
		}
	})
}

// registry is a lookup command answering from names: found when the name
// is in exists, else the npm 404 text, or other text when it's "offline".
func registry(t *testing.T, exists ...string) []string {
	t.Helper()
	dir := t.TempDir()
	stub := filepath.Join(dir, "lookup")
	var script strings.Builder
	script.WriteString(`case "$1" in`)
	for _, e := range exists {
		fmt.Fprintf(&script, "\n  %q) echo found; exit 0;;", e)
	}
	script.WriteString("\n  offline*) echo 'getaddrinfo ENOTFOUND registry'; exit 1;;\n  slow*) sleep 5; exit 0;;\n  *) echo 'npm error code E404'; echo 'no matching versions'; exit 1;;\nesac")
	testutil.FakeTool(t, stub, filepath.Join(dir, "calls"), script.String())
	return []string{stub, "{pkg}"}
}

func TestLookupsMissing(t *testing.T) {
	t.Parallel()
	conf := func(cmd []string) config.PackageLookups {
		return config.PackageLookups{Timeout: 2, Ecosystems: map[string]config.PackageLookup{
			"npm": {Managers: []string{"npm", "pnpm"}, Name: `^(@[a-z0-9][\w.-]*/)?[a-z0-9][\w.-]*$`, Cmd: cmd, Missing: `\bE404\b`},
			"go":  {Managers: []string{"go"}, Name: `^[a-z0-9.-]+\.[a-z]{2,}(/[\w.~-]+)+$`, Cmd: cmd, Missing: `no matching versions`, Parents: true},
		}}
	}
	cmd := registry(t, "react", "@types/node", "golang.org/x/tools")
	for _, tc := range []struct {
		manager, operand string
		want             bool
	}{
		{"pnpm", "react", false},
		{"pnpm", "react@19.1.0", false},
		{"pnpm", "@types/node@22", false},
		{"pnpm", "made-up-lib", true},
		{"pnpm", "offline-lib", false},                   // a failure that isn't a 404
		{"pnpm", "./local-dir", false},                   // a path, not a name
		{"pnpm", "github:user/repo", false},              // a protocol spec
		{"pnpm", "user/repo", false},                     // not an npm name
		{"go", "golang.org/x/tools/cmd/stringer", false}, // a package inside a module
		{"go", "github.com/made/up/pkg@v1.2.0", true},
		{"pip", "made-up-lib", false}, // no ecosystem covers pip
	} {
		t.Run(tc.manager+" "+tc.operand, func(t *testing.T) {
			t.Parallel()
			if got := NewLookups(conf(cmd), t.TempDir(), t.TempDir()).Missing(tc.manager, tc.operand); got != tc.want {
				t.Errorf("Missing = %v, want %v", got, tc.want)
			}
		})
	}
	t.Run("a timeout is not missing", func(t *testing.T) {
		t.Parallel()
		c := conf(cmd)
		c.Timeout = 1
		if NewLookups(c, t.TempDir(), t.TempDir()).Missing("pnpm", "slow-lib") {
			t.Error("a lookup that timed out counted as missing")
		}
	})
	t.Run("timeout 0 turns lookups off", func(t *testing.T) {
		t.Parallel()
		c := conf(cmd)
		c.Timeout = 0
		if NewLookups(c, t.TempDir(), t.TempDir()).Missing("pnpm", "made-up-lib") {
			t.Error("a lookup ran with timeout 0")
		}
	})
	t.Run("a workspace package is never looked up", func(t *testing.T) {
		t.Parallel()
		root := testutil.Physical(t, t.TempDir())
		testutil.Git(t, root, "init", "-q")
		testutil.Write(t, filepath.Join(root, "apps", "web", "package.json"), `{"name":"my-app"}`)
		if NewLookups(conf(cmd), root, root).Missing("pnpm", "my-app") {
			t.Error("a workspace package counted as missing")
		}
		// An overlay may name the JS ecosystem otherwise.
		node := config.PackageLookups{Timeout: 2, Ecosystems: map[string]config.PackageLookup{
			"node": {Managers: []string{"pnpm"}, Name: `^(@[a-z0-9][\w.-]*/)?[a-z0-9][\w.-]*$`, Cmd: cmd, Missing: `\bE404\b`},
		}}
		if NewLookups(node, root, root).Missing("pnpm", "my-app") {
			t.Error("a workspace package counted as missing under another ecosystem key")
		}
	})
	// The shipped private patterns, from the root's file or the command's dir.
	shipped, _, err := config.Load(config.Paths{Base: "../../../kit.yml", Overlay: filepath.Join(t.TempDir(), "none.yml")})
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		file, body string
		missing    map[string]bool // operand -> Missing
	}{
		{".npmrc", "# private\n@acme:registry = https://npm.acme.dev\n", map[string]bool{"@acme/ui": false, "@other/ui": true, "made-up-lib": true}},
		{".npmrc", "registry=https://npm.acme.dev\n", map[string]bool{"made-up-lib": false}},
		{".yarnrc.yml", "npmScopes:\n  acme:\n    npmRegistryServer: https://npm.acme.dev\n", map[string]bool{"@acme/ui": false, "@other/ui": true, "made-up-lib": true}},
		{".yarnrc.yml", "npmRegistryServer: \"https://npm.acme.dev\"\n", map[string]bool{"made-up-lib": false}},
		{"bunfig.toml", "[install.scopes]\nacme = { url = \"https://npm.acme.dev\" }\n", map[string]bool{"@acme/ui": false, "@other/ui": true, "made-up-lib": true}},
		{"bunfig.toml", "[install]\nregistry = \"https://npm.acme.dev\"\n", map[string]bool{"made-up-lib": false}},
	} {
		t.Run("a package "+tc.file+" sends to another registry is never looked up: "+tc.body, func(t *testing.T) {
			t.Parallel()
			c := conf(cmd)
			npm := c.Ecosystems["npm"]
			npm.Private = shipped.PackageLookups.Ecosystems["npm"].Private
			c.Ecosystems["npm"] = npm
			root := t.TempDir()
			dir := filepath.Join(root, "apps", "web")
			testutil.Mkdir(t, dir)
			for _, at := range []string{root, dir} {
				file := filepath.Join(at, tc.file)
				testutil.Write(t, file, tc.body)
				for operand, want := range tc.missing {
					if got := NewLookups(c, dir, root).Missing("pnpm", operand); got != want {
						t.Errorf("%s: Missing(%s) = %v, want %v", file, operand, got, want)
					}
				}
				// Left in place, the root's file would answer for the next one.
				if err := os.Remove(file); err != nil {
					t.Fatal(err)
				}
			}
		})
	}
	t.Run("a module a private_cmd glob matches is never looked up", func(t *testing.T) {
		t.Parallel()
		c := conf(cmd)
		goEco := c.Ecosystems["go"]
		goEco.PrivateCmd = []string{"sh", "-c", `printf '%s\n' 'git.acme.dev,*.corp.example/team' ''`}
		c.Ecosystems["go"] = goEco
		for operand, want := range map[string]bool{
			"git.acme.dev/x/y":            false,
			"src.corp.example/team/lib":   false,
			"src.corp.example/other/lib":  true,
			"github.com/made/up/pkg@v1.0": true,
		} {
			if got := NewLookups(c, t.TempDir(), t.TempDir()).Missing("go", operand); got != want {
				t.Errorf("Missing(%s) = %v, want %v", operand, got, want)
			}
		}
	})
}

// The shipped RubyGems lookup, its command swapped for a stub that prints
// what gem specification --remote prints for a gem that exists and one
// that doesn't.
func TestShippedRubyGemsLookup(t *testing.T) {
	t.Parallel()
	shipped, _, err := config.Load(config.Paths{Base: "../../../kit.yml", Overlay: filepath.Join(t.TempDir(), "none.yml")})
	if err != nil {
		t.Fatal(err)
	}
	gems, ok := shipped.PackageLookups.Ecosystems["rubygems"]
	if !ok || len(gems.Cmd) == 0 {
		t.Fatal("kit.yml has no rubygems lookup")
	}
	dir := t.TempDir()
	stub := filepath.Join(dir, "gem")
	testutil.FakeTool(t, stub, filepath.Join(dir, "calls"), `case "$*" in
  *" rails "*|*" net-http-digest_auth "*) echo "--- rails"; exit 0;;
  *) echo "ERROR:  No gem matching '$3 (>= 0)' found"; exit 1;;
esac`)
	gems.Cmd = append([]string{stub}, gems.Cmd[1:]...)
	c := config.PackageLookups{Timeout: 2, Ecosystems: map[string]config.PackageLookup{"rubygems": gems}}
	for operand, want := range map[string]bool{
		"rails":                  false,
		"net-http-digest_auth":   false,
		"made_up_gem":            true,
		"./vendor/gems/local":    false, // a path, not a name
		"https://acme.dev/x.git": false,
	} {
		if got := NewLookups(c, t.TempDir(), t.TempDir()).Missing("bundle", operand); got != want {
			t.Errorf("Missing(bundle, %s) = %v, want %v", operand, got, want)
		}
	}
	for name, tc := range map[string]struct {
		gemfile string
		missing bool
	}{
		"rubygems.org alone":         {"source \"https://rubygems.org\"\ngem \"rails\"\n", true},
		"rubygems.org with a slash":  {"source 'https://rubygems.org/'\n", true},
		"a source block":             {"source \"https://rubygems.org\"\n\nsource \"https://gems.acme.dev\" do\n  gem \"acme-ui\"\nend\n", false},
		"another host":               {"source \"https://gems.acme.dev\"\n", false},
		"GitHub Packages":            {"source \"https://rubygems.pkg.github.com/acme\"\n", false},
		"a host rubygems starts":     {"source \"https://rubygems.acme.dev\"\n", false},
		"a host rubygems.org starts": {"source \"https://rubygems.org.acme.dev\"\n", false},
		"a computed source":          {"source ENV[\"GEM_SOURCE\"]\n", false},
		"a gem's own source":         {"source \"https://rubygems.org\"\ngem \"acme-ui\", source: \"https://gems.acme.dev\"\n", false},
	} {
		t.Run("Gemfile with "+name, func(t *testing.T) {
			t.Parallel()
			root := t.TempDir()
			testutil.Write(t, filepath.Join(root, "Gemfile"), tc.gemfile)
			if got := NewLookups(c, root, root).Missing("bundle", "made_up_gem"); got != tc.missing {
				t.Errorf("Missing = %v, want %v", got, tc.missing)
			}
		})
	}
}

// The shipped Packagist lookup, its command swapped for a stub that prints
// what composer show --available prints for a package it can't find.
func TestShippedPackagistLookup(t *testing.T) {
	t.Parallel()
	shipped, _, err := config.Load(config.Paths{Base: "../../../kit.yml", Overlay: filepath.Join(t.TempDir(), "none.yml")})
	if err != nil {
		t.Fatal(err)
	}
	packagist, ok := shipped.PackageLookups.Ecosystems["packagist"]
	if !ok || len(packagist.Cmd) == 0 {
		t.Fatal("kit.yml has no packagist lookup")
	}
	dir := t.TempDir()
	stub := filepath.Join(dir, "composer")
	testutil.FakeTool(t, stub, filepath.Join(dir, "calls"), `case "$*" in
  *" laravel/framework"*) echo "name     : laravel/framework"; exit 0;;
  *) echo "In ShowCommand.php line 1:"; echo "  Package \"$3\" not found."; exit 1;;
esac`)
	packagist.Cmd = append([]string{stub}, packagist.Cmd[1:]...)
	c := config.PackageLookups{Timeout: 2, Ecosystems: map[string]config.PackageLookup{"packagist": packagist}}
	for operand, want := range map[string]bool{
		"laravel/framework":    false,
		"made-up/package":      true,
		"made-up/package:^2.0": false, // a constraint makes it no plain name
		"ext-json":             false, // a platform package, never on Packagist
		"Made-Up/Package":      false, // Composer names are lowercase
	} {
		if got := NewLookups(c, t.TempDir(), t.TempDir()).Missing("composer", operand); got != want {
			t.Errorf("Missing(composer, %s) = %v, want %v", operand, got, want)
		}
	}
	t.Run("a composer.json with its own repositories is never looked up", func(t *testing.T) {
		t.Parallel()
		root := t.TempDir()
		testutil.Write(t, filepath.Join(root, "composer.json"), `{"repositories": [{"type": "vcs", "url": "git@github.com:acme/ui.git"}]}`)
		if NewLookups(c, root, root).Missing("composer", "made-up/package") {
			t.Error("a package was looked up on Packagist with a private repository in composer.json")
		}
	})
}

// The shipped crates.io lookup, its command swapped for a stub that prints
// what cargo info prints for a crate no registry has.
func TestShippedCratesLookup(t *testing.T) {
	t.Parallel()
	shipped, _, err := config.Load(config.Paths{Base: "../../../kit.yml", Overlay: filepath.Join(t.TempDir(), "none.yml")})
	if err != nil {
		t.Fatal(err)
	}
	crates, ok := shipped.PackageLookups.Ecosystems["crates"]
	if !ok || len(crates.Cmd) == 0 {
		t.Fatal("kit.yml has no crates lookup")
	}
	dir := t.TempDir()
	stub := filepath.Join(dir, "cargo")
	testutil.FakeTool(t, stub, filepath.Join(dir, "calls"), "case \"$*\" in\n"+
		"  *\" serde\"*) echo \"serde #serde #serialization\"; exit 0;;\n"+
		"  *) echo 'error: could not find `'\"$2\"'` in registry `https://github.com/rust-lang/crates.io-index`'; exit 101;;\n"+
		"esac")
	crates.Cmd = append([]string{stub}, crates.Cmd[1:]...)
	c := config.PackageLookups{Timeout: 2, Ecosystems: map[string]config.PackageLookup{"crates": crates}}
	for operand, want := range map[string]bool{
		"serde":         false,
		"serde@1.0":     false,
		"made-up-crate": true,
		"9lives":        false, // a crates.io name starts with a letter
	} {
		if got := NewLookups(c, t.TempDir(), t.TempDir()).Missing("cargo", operand); got != want {
			t.Errorf("Missing(cargo, %s) = %v, want %v", operand, got, want)
		}
	}
	t.Run("a project with its own registry or source replacement is never looked up", func(t *testing.T) {
		t.Parallel()
		root := t.TempDir()
		testutil.Write(t, filepath.Join(root, ".cargo", "config.toml"), "[source.crates-io]\nreplace-with = \"vendored\"\n")
		if NewLookups(c, root, root).Missing("cargo", "made-up-crate") {
			t.Error("a crate was looked up on crates.io with a source replacement in .cargo/config.toml")
		}
	})
}

// A package the registry found is remembered per manager for a day: a
// second command adding it runs no lookup. A miss is asked again.
func TestAFoundPackageIsCachedAndAMissIsNot(t *testing.T) {
	t.Parallel()
	cmd := registry(t, "react")
	c := config.PackageLookups{Timeout: 2, Ecosystems: map[string]config.PackageLookup{
		"npm": {Managers: []string{"pnpm"}, Name: `^[a-z0-9][\w.-]*$`, Cmd: cmd, Missing: `\bE404\b`},
	}}
	cacheDir := t.TempDir()
	for range 2 {
		l := NewLookups(c, t.TempDir(), t.TempDir())
		l.CacheDir = cacheDir
		if l.Missing("pnpm", "react") || !l.Missing("pnpm", "made-up-lib") {
			t.Fatal("wrong verdicts")
		}
	}
	calls := strings.Count(testutil.Read(t, filepath.Join(filepath.Dir(cmd[0]), "calls")), "\n")
	if calls != 3 {
		t.Errorf("%d lookups, want react once and made-up-lib twice", calls)
	}
}

// FirstMissing looks every operand up at once and names the first missing
// one in operand order.
func TestFirstMissingNamesTheFirstInOrder(t *testing.T) {
	t.Parallel()
	cmd := registry(t, "react", "vue")
	c := config.PackageLookups{Timeout: 2, Ecosystems: map[string]config.PackageLookup{
		"npm": {Managers: []string{"pnpm"}, Name: `^[a-z0-9][\w.-]*$`, Cmd: cmd, Missing: `\bE404\b`},
	}}
	l := NewLookups(c, t.TempDir(), t.TempDir())
	l.CacheDir = t.TempDir()
	if got := l.FirstMissing("pnpm", []string{"react", "made-up-a", "vue", "made-up-b"}); got != "made-up-a" {
		t.Errorf("FirstMissing = %q, want made-up-a", got)
	}
	if got := l.FirstMissing("pnpm", []string{"react", "vue"}); got != "" {
		t.Errorf("FirstMissing = %q, want none", got)
	}
}

// Many names look up a few at a time, never one request per name at once.
func TestFirstMissingBoundsItsLookups(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	running, peaks := filepath.Join(dir, "running"), filepath.Join(dir, "peaks")
	testutil.Mkdir(t, running)
	stub := filepath.Join(dir, "lookup")
	testutil.FakeTool(t, stub, filepath.Join(dir, "calls"), fmt.Sprintf(
		"mkdir %[1]s/$$; sleep 0.3; ls %[1]s | wc -l >> %[2]s; rmdir %[1]s/$$; echo found", running, peaks))
	c := config.PackageLookups{Timeout: 5, Ecosystems: map[string]config.PackageLookup{
		"npm": {Managers: []string{"pnpm"}, Name: `^[a-z0-9][\w.-]*$`, Cmd: []string{stub, "{pkg}"}, Missing: `\bE404\b`},
	}}
	names := make([]string, 24)
	for i := range names {
		names[i] = fmt.Sprintf("pkg-%d", i)
	}
	NewLookups(c, t.TempDir(), t.TempDir()).FirstMissing("pnpm", names)
	for field := range strings.FieldsSeq(testutil.Read(t, peaks)) {
		if n, _ := strconv.Atoi(field); n > maxLookups {
			t.Fatalf("%d lookups ran at once, want at most %d", n, maxLookups)
		}
	}
}

// A panic in a lookup's goroutine fails open: it names nothing missing,
// since the hook's own recover can't reach that goroutine.
func TestFirstMissingFailsOpenOnAPanic(t *testing.T) {
	t.Parallel()
	var l *Lookups // Missing dereferences it, inside the goroutine
	if got := l.FirstMissing("pnpm", []string{"react"}); got != "" {
		t.Errorf("FirstMissing = %q, want none", got)
	}
}

// A lookup runs in an empty dir under the kit's cache, never the shared
// temp dir, where a go.mod or .npmrc anyone left would be read.
func TestALookupRunsInADirOfItsOwn(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	stub, where := filepath.Join(dir, "lookup"), filepath.Join(dir, "cwd")
	testutil.FakeTool(t, stub, filepath.Join(dir, "calls"), "pwd -P > "+where+"; echo found")
	c := config.PackageLookups{Timeout: 2, Ecosystems: map[string]config.PackageLookup{
		"npm": {Managers: []string{"pnpm"}, Name: `^[a-z0-9][\w.-]*$`, Cmd: []string{stub, "{pkg}"}, Missing: `\bE404\b`},
	}}
	l := NewLookups(c, t.TempDir(), t.TempDir())
	l.CacheDir = testutil.Physical(t, t.TempDir())
	l.Missing("pnpm", "react")
	if got := strings.TrimSpace(testutil.Read(t, where)); !strings.HasPrefix(got, l.CacheDir+string(filepath.Separator)) {
		t.Errorf("the lookup ran in %s, want a dir under %s", got, l.CacheDir)
	}
}

// A found package is looked up again once its day is up.
func TestAFoundPackageIsLookedUpAgainAfterADay(t *testing.T) {
	t.Parallel()
	cmd := registry(t, "react")
	c := config.PackageLookups{Timeout: 2, Ecosystems: map[string]config.PackageLookup{
		"npm": {Managers: []string{"pnpm"}, Name: `^[a-z0-9][\w.-]*$`, Cmd: cmd, Missing: `\bE404\b`},
	}}
	cacheDir := t.TempDir()
	stale := time.Now().Add(-25 * time.Hour).Format(time.RFC3339Nano)
	testutil.Write(t, filepath.Join(cacheDir, cache.Packages, "pnpm.json"), `{"react":"`+stale+`"}`)
	l := NewLookups(c, t.TempDir(), t.TempDir())
	l.CacheDir = cacheDir
	l.Missing("pnpm", "react")
	if calls := strings.Count(testutil.Read(t, filepath.Join(filepath.Dir(cmd[0]), "calls")), "\n"); calls != 1 {
		t.Errorf("%d lookups, want the stale entry looked up again", calls)
	}
}
