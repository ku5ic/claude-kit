package codegraph

import (
	"bytes"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/ku5ic/claude-kit/go/internal/testutil"
)

// remaps are the ways a project gives a file a name its path doesn't spell,
// and who uses file through one. Every scanned language has a row.
var remaps = map[string]struct {
	files  map[string]string
	file   string
	want   []string
	stderr string // what stderr holds; "" for nothing
}{
	"C, an include folder": {
		files: map[string]string{"include/acme/db.h": "", "src/main.c": "#include <acme/db.h>"},
		file:  "include/acme/db.h", want: []string{"src/main.c"},
	},
	"C#, a root namespace": {
		files: map[string]string{"src/Core/Models/User.cs": "namespace Acme.Core.Models;", "src/Web/App.cs": "using Acme.Core.Models;"},
		file:  "src/Core/Models/User.cs", want: []string{"src/Web/App.cs"},
	},
	"Dart, a package": {
		files: map[string]string{"pubspec.yaml": "name: acme", "lib/db.dart": "", "bin/main.dart": "import 'package:acme/db.dart';"},
		file:  "lib/db.dart", want: []string{"bin/main.dart"},
	},
	"Elixir, a module": {
		files: map[string]string{"lib/my_app/db.ex": "defmodule MyApp.Db do\nend", "lib/my_app/web.ex": "defmodule MyApp.Web do\n  alias MyApp.Db\nend"},
		file:  "lib/my_app/db.ex", want: []string{"lib/my_app/web.ex"},
	},
	"Go, a nested module": {
		files: map[string]string{"go.mod": "module ex.com/app", "main.go": "package main\nimport _ \"ex.com/lib/db\"", "third/lib/go.mod": "module ex.com/lib", "third/lib/db/db.go": "package db"},
		file:  "third/lib/db/db.go", want: []string{"main.go"},
	},
	"Go, a replaced module of another name": {
		files: map[string]string{"go.mod": "module ex.com/app\nreplace ex.com/lib => ./fork", "main.go": "package main\nimport _ \"ex.com/lib/db\"", "fork/go.mod": "module ex.com/fork", "fork/db/db.go": "package db"},
		file:  "fork/db/db.go", want: []string{"main.go"},
	},
	"Go, a block of versioned replaces": {
		files: map[string]string{"app/go.mod": "module ex.com/app\nreplace (\n\tex.com/lib v1.2.0 => ../fork // ours\n\tex.com/x => ex.com/y v1.0.0\n)", "app/main.go": "package main\nimport _ \"ex.com/lib/db\"", "fork/db/db.go": "package db"},
		file:  "fork/db/db.go", want: []string{"app/main.go"},
	},
	"Go, a module replaced by a hidden folder": {
		files: map[string]string{"go.mod": "module ex.com/app\nreplace ex.com/lib => ./.tools/lib", "main.go": "package main\nimport _ \"ex.com/lib\"", "cmd/a.go": "package cmd\nimport _ \"ex.com/lib\"", ".tools/lib/lib.go": "package lib"},
		file:  ".tools/lib/lib.go", want: []string{"cmd/a.go", "main.go"},
	},
	"Python, a package in a hidden folder": {
		files: map[string]string{"pyproject.toml": "[tool.setuptools]\npackage-dir = {\"mypkg\" = \".lib/my\"}", ".lib/my/core.py": "", "app/a.py": "from mypkg.core import x"},
		file:  ".lib/my/core.py", want: []string{"app/a.py"},
	},
	"PHP, a class named like a namespace": {
		files: map[string]string{"src/User.php": "<?php\nnamespace App\\Models;\nclass User {}", "src/User/Profile.php": "<?php\nnamespace App\\Models\\User;\nclass Profile {}", "src/C.php": "<?php\nnamespace App;\nuse App\\Models\\User;"},
		file:  "src/User.php", want: []string{"src/C.php"},
	},
	"PHP, a namespace with no class of its name": {
		files: map[string]string{"src/User/Profile.php": "<?php\nnamespace App\\Models\\User;\nclass Profile {}", "src/C.php": "<?php\nnamespace App;\nuse App\\Models\\User;"},
		file:  "src/User/Profile.php", want: []string{"src/C.php"},
	},
	"Python, a module named like another language's keyword": {
		files: map[string]string{"protocol.py": "", "a.py": "from protocol import Msg", "b.py": "import protocol as p"},
		file:  "protocol.py", want: []string{"a.py", "b.py"},
	},
	"Python, a package in the repo root": {
		files: map[string]string{"pyproject.toml": "[tool.setuptools]\npackage-dir = {\"mypkg\" = \".\"}", "__init__.py": "", "tests/__init__.py": "", "tests/test_a.py": "import mypkg"},
		file:  "__init__.py", want: []string{"tests/test_a.py"},
	},
	"Python, a module of a package in the repo root": {
		files: map[string]string{"pyproject.toml": "[tool.setuptools]\npackage-dir = {\"mypkg\" = \".\"}", "__init__.py": "", "core.py": "", "tests/test_a.py": "from mypkg.core import x"},
		file:  "core.py", want: []string{"tests/test_a.py"},
	},
	"Rust, a crate in the repo root": {
		files: map[string]string{"Cargo.toml": "[package]\nname = \"mylib\"", "src/lib.rs": "", "src/net.rs": "", "fuzz/Cargo.toml": "[package]\nname = \"fuzz\"\n[dependencies]\nmylib = { path = \"..\" }", "fuzz/src/main.rs": "use mylib::net::C;"},
		file:  "src/net.rs", want: []string{"fuzz/src/main.rs"},
	},
	"Rust, an item of the binary beside a library": {
		files: map[string]string{"Cargo.toml": "[package]\nname = \"app\"", "src/lib.rs": "pub mod net;", "src/net.rs": "use crate::Lib;", "src/main.rs": "mod cli;\nstruct Opts;\nfn main() {}", "src/cli.rs": "use crate::Opts;", "src/cli/run.rs": "use crate::Opts;"},
		file:  "src/main.rs", want: []string{"src/cli.rs", "src/cli/run.rs"},
	},
	"Rust, an item of the library beside a binary": {
		files: map[string]string{"Cargo.toml": "[package]\nname = \"app\"", "src/lib.rs": "pub mod net;", "src/net.rs": "use crate::Lib;", "src/main.rs": "mod cli;\nuse app::Lib;", "src/cli.rs": "use crate::Opts;"},
		file:  "src/lib.rs", want: []string{"src/main.rs", "src/net.rs"},
	},
	"Swift, a target in the repo root": {
		files: map[string]string{"Package.swift": "Package(targets: [.target(name: \"App\", path: \".\"), .testTarget(name: \"T\", path: \"T\")])", "Sources/In/E.swift": "", "T/t.swift": "import App"},
		file:  "Sources/In/E.swift", want: []string{"T/t.swift"},
	},
	"Swift, a target of all of Sources": {
		files: map[string]string{"Package.swift": "Package(targets: [.target(name: \"App\", path: \"Sources\"), .testTarget(name: \"T\")])", "Sources/Models/E.swift": "", "Tests/T/t.swift": "import App"},
		file:  "Sources/Models/E.swift", want: []string{"Tests/T/t.swift"},
	},
	"Swift, a target that uses a build plugin": {
		files: map[string]string{"Package.swift": "Package(targets: [.target(name: \"App\", plugins: [.plugin(name: \"Lint\", package: \"Lint\"), .plugin(name: \"Own\")]), .testTarget(name: \"T\")])", "Sources/Models/E.swift": "", "Tests/T/t.swift": "import App"},
		file:  "Sources/Models/E.swift", want: []string{"Tests/T/t.swift"},
	},
	"Java, a package": {
		files: map[string]string{"src/main/java/com/acme/db/User.java": "package com.acme.db;", "src/main/java/com/acme/App.java": "import com.acme.db.User;"},
		file:  "src/main/java/com/acme/db/User.java", want: []string{"src/main/java/com/acme/App.java"},
	},
	"JavaScript, package.json imports": {
		files: map[string]string{"package.json": `{"imports": {"#lib/*": {"types": "./dist/*.d.ts", "default": ["./src/core/*.js"]}, "#none": null}}`, "src/core/a.js": "", "lib/a.js": "", "app/user.js": `import "#lib/a"`},
		file:  "src/core/a.js", want: []string{"app/user.js"},
	},
	"JavaScript, package.json imports of built files": {
		files: map[string]string{"package.json": `{"imports": {"#lib/*": "./dist/lib/*.js"}}`, "src/lib/a.js": "", "app/user.js": `import "#lib/a"`},
		file:  "src/lib/a.js", want: []string{"app/user.js"},
	},
	"JavaScript, a package.json below the config": {
		files: map[string]string{"tsconfig.json": `{"compilerOptions": {"paths": {"acme/*": ["./src/*"]}}}`, "app/package.json": `{}`, "src/a.js": "", "app/user.js": `import "acme/a"`},
		file:  "src/a.js", want: []string{"app/user.js"},
	},
	"JavaScript, a broken package.json": {
		files: map[string]string{"package.json": `{"imports": `, "src/a.js": "", "app/user.js": `import "../src/a"; import "#x"`},
		file:  "src/a.js", want: []string{"app/user.js"}, stderr: "skipped manifest: package.json: ",
	},
	"JavaScript, a bundler's alias": {
		files: map[string]string{"vite.config.js": `export default {resolve: {alias: {"$lib": "/src/core"}}}`, "src/core/a.js": "", "app/user.js": `import "$lib/a"`, "app/other.js": `import "@lib/a"`},
		file:  "src/core/a.js", want: []string{"app/user.js"},
	},
	"Kotlin, a folder without the root package": {
		files: map[string]string{"src/main/kotlin/db/User.kt": "package com.acme.db\nclass User", "src/main/kotlin/App.kt": "package com.acme\nimport com.acme.db.User"},
		file:  "src/main/kotlin/db/User.kt", want: []string{"src/main/kotlin/App.kt"},
	},
	"Lua, a lua folder": {
		files: map[string]string{"lua/acme/db.lua": "", "plugin/main.lua": `local d = require("acme.db")`},
		file:  "lua/acme/db.lua", want: []string{"plugin/main.lua"},
	},
	"PHP, a namespace": {
		files: map[string]string{"lib/blog/Post.php": "<?php\nnamespace Acme\\Blog;\nclass Post {}", "web/index.php": "<?php\nuse Acme\\Blog\\Post;"},
		file:  "lib/blog/Post.php", want: []string{"web/index.php"},
	},
	"Python, a src folder": {
		files: map[string]string{"src/acme/__init__.py": "", "src/acme/db.py": "", "tests/test_db.py": "from acme.db import x"},
		file:  "src/acme/db.py", want: []string{"tests/test_db.py"},
	},
	"Python, package-dir": {
		files: map[string]string{"py/pyproject.toml": "[tool.setuptools.package-dir]\nacme = \"lib\"\n\"acme.sub\" = \"other\"", "py/lib/__init__.py": "", "py/lib/db.py": "", "py/lib/sub/db.py": "", "py/other/db.py": "", "tests/a.py": "from acme.db import x", "tests/b.py": "import acme.sub.db", "tests/c.py": "import acmeother.db"},
		file:  "py/lib/db.py", want: []string{"tests/a.py"},
	},
	"Python, package_dir in setup.cfg": {
		files: map[string]string{"setup.cfg": "[options]\npackages = find:\npackage_dir =\n    = src\n    acme = lib\nzip_safe = False", "lib/db.py": "", "tests/a.py": "from acme.db import x"},
		file:  "lib/db.py", want: []string{"tests/a.py"},
	},
	"Ruby, a lib folder": {
		files: map[string]string{"lib/acme/db.rb": "", "app/main.rb": `require "acme/db"`},
		file:  "lib/acme/db.rb", want: []string{"app/main.rb"},
	},
	"Rust, a workspace crate": {
		files: map[string]string{
			"Cargo.toml": "[workspace]\nmembers = [\"crates/*\"]", "crates/core/Cargo.toml": "[package]\nname = \"my-core\"", "crates/core/src/lib.rs": "pub mod net;", "crates/core/src/net.rs": "",
			"crates/app/Cargo.toml": "[package]\nname = \"app\"\n[dependencies]\nmy-core = { path = \"../core\" }", "crates/app/src/main.rs": "use my_core::net::Client;",
			"crates/far/Cargo.toml": "[package]\nname = \"far\"", "crates/far/src/main.rs": "use my_core::net::Client;",
		},
		file: "crates/core/src/net.rs", want: []string{"crates/app/src/main.rs", "crates/core/src/lib.rs"},
	},
	"Rust, a renamed crate from the workspace's table": {
		files: map[string]string{
			"Cargo.toml": "[workspace.dependencies]\nbase = { path = \"core\", package = \"my-core\" }", "core/Cargo.toml": "[package]\nname = \"my-core\"", "core/src/lib.rs": "", "core/src/net.rs": "",
			"app/Cargo.toml": "[package]\nname = \"app\"\n[target.'cfg(unix)'.dev-dependencies]\nbase.workspace = true", "app/src/main.rs": "use base::net::Client;",
		},
		file: "core/src/net.rs", want: []string{"app/src/main.rs"},
	},
	"Rust, an item of a crate's root file": {
		files: map[string]string{
			"core/Cargo.toml": "[package]\nname = \"core-x\"\n[lib]\nname = \"base\"\npath = \"lib/root.rs\"", "core/lib/root.rs": "", "core/lib/net.rs": "use crate::Client;", "core/tests/it.rs": "use base::Client;",
			"app/Cargo.toml": "[dependencies]\nbase = { path = \"../core\", package = \"core-x\" }", "app/src/main.rs": "use base::{Client, net};",
		},
		file: "core/lib/root.rs", want: []string{"app/src/main.rs", "core/lib/net.rs", "core/tests/it.rs"},
	},
	"Scala, a package": {
		files: map[string]string{"src/main/scala/com/acme/db/User.scala": "package com.acme.db", "src/main/scala/com/acme/App.scala": "import com.acme.db.User"},
		file:  "src/main/scala/com/acme/db/User.scala", want: []string{"src/main/scala/com/acme/App.scala"},
	},
	"Swift, a target's folder": {
		files: map[string]string{
			"Package.swift":            "let package = Package(name: \"Acme\", targets: [\n  .target(name: \"Core\"),\n  .target(\n    name: \"App\", dependencies: [.target(name: \"Core\"), \"Core\"], path: \"Lib/App\"),\n  .testTarget(name: \"CoreTests\", dependencies: [\"Core\"]),\n])",
			"Sources/Core/In/Db.swift": "public struct Db {}\nfunc open() {}", "Sources/Core/Use.swift": "let d = Db()", "Sources/Core/Else.swift": "import Foundation",
			"Lib/App/main.swift": "import Core", "Tests/CoreTests/DbTests.swift": "@testable import Core", "Tests/CoreTests/One.swift": "import struct Core.Db", "Tests/CoreTests/Two.swift": "import struct Core.Use",
		},
		file: "Sources/Core/In/Db.swift", want: []string{"Lib/App/main.swift", "Tests/CoreTests/DbTests.swift", "Tests/CoreTests/One.swift", "Sources/Core/Use.swift"},
	},
	"Swift, a target's own path": {
		files: map[string]string{"kit/Package.swift": "Package(targets: [.target(name: \"App\", dependencies: [], path: \"Lib/App\"), .executableTarget(name: \"run\")])", "kit/Lib/App/A.swift": "", "kit/Sources/run/main.swift": "public import App"},
		file:  "kit/Lib/App/A.swift", want: []string{"kit/Sources/run/main.swift"},
	},
	"Swift, a package's only target": {
		files: map[string]string{"Package.swift": "Package(targets: [.target(name: \"Core\"), .testTarget(name: \"T\")])", "Sources/A.swift": "", "Sources/In/B.swift": "", "Tests/T/t.swift": "import Core"},
		file:  "Sources/In/B.swift", want: []string{"Tests/T/t.swift"},
	},
	"Swift, a target the manifest names in code": {
		files: map[string]string{"Package.swift": "let core = \"Core\"\nPackage(targets: [.target(name: core), .target(name: \"App\", path: \"App\")])", "Sources/Core/A.swift": "", "App/main.swift": "import Core"},
		file:  "Sources/Core/A.swift", want: []string{"App/main.swift"},
	},
	"Swift, an Xcode project's folders": {
		files: map[string]string{"ios/App.xcodeproj/project.pbxproj": "", "ios/Core/In/Db.swift": "", "ios/App/main.swift": "import Core"},
		file:  "ios/Core/In/Db.swift", want: []string{"ios/App/main.swift"},
	},
	"TypeScript, paths": {
		files: map[string]string{"tsconfig.json": `{"compilerOptions": {"paths": {"@nuka/*": ["./src/*"]}}}`, "src/a.ts": "", "app/user.ts": `import "@nuka/a"`},
		file:  "src/a.ts", want: []string{"app/user.ts"},
	},
	"TypeScript, a Deno import map": {
		files: map[string]string{"deno.jsonc": "{\n  // ours\n  \"imports\": {\"$lib/\": \"./src/core/\", \"one\": \"./src/one.ts\", \"@std/x\": \"jsr:@std/x\"},\n}", "src/core/a.ts": "", "core/a.ts": "", "app/user.ts": `import "$lib/a.ts"`},
		file:  "src/core/a.ts", want: []string{"app/user.ts"},
	},
	"TypeScript, a Deno import map in its own file": {
		files: map[string]string{"deno.json": `{"importMap": "./maps/imports.json"}`, "maps/imports.json": `{"imports": {"one": "../src/one.ts"}}`, "src/one.ts": "", "app/user.ts": `import "one"`},
		file:  "src/one.ts", want: []string{"app/user.ts"},
	},
	"TypeScript, a Deno workspace package": {
		files: map[string]string{"std/assert/deno.json": `{"name": "@std/assert", "exports": {".": "./mod.ts"}}`, "std/assert/mod.ts": "", "app/user.ts": `import "@std/assert"`},
		file:  "std/assert/mod.ts", want: []string{"app/user.ts"},
	},
	"TypeScript, a broken Deno config": {
		files: map[string]string{"deno.json": `{"imports": 5}`, "src/a.ts": "", "app/user.ts": `import "@/a"`},
		file:  "src/a.ts", want: []string{"app/user.ts"}, stderr: "skipped manifest: deno.json: ",
	},
}

func TestImportersFollowTheNameAProjectMaps(t *testing.T) {
	t.Parallel()
	needsASTGrep(t)
	for name, tt := range remaps {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			var stderr bytes.Buffer
			uses, err := Importers(reachRepo(t, tt.files), tt.file, nil, &stderr)
			if err != nil {
				t.Fatal(err)
			}
			var got []string
			for _, i := range uses.Importers {
				got = append(got, i.File)
			}
			if !slices.Equal(got, tt.want) {
				t.Errorf("importers %q, want %q", got, tt.want)
			}
			if out := stderr.String(); !strings.Contains(out, tt.stderr) || (tt.stderr == "") != (out == "") {
				t.Errorf("stderr %q, want %q", out, tt.stderr)
			}
		})
	}
}

// A language importRules gains needs a row of how its projects name files.
func TestRemapsCoverEveryScannedLanguage(t *testing.T) {
	t.Parallel()
	covered := map[string]bool{}
	for _, r := range remaps {
		covered[family(r.file)] = true
	}
	for _, ext := range Extensions() {
		if !covered[family("x"+ext)] {
			t.Errorf("no remaps row for %s", ext)
		}
	}
}

// A replaced module outside the repo is an external, not a file of it.
func TestDepsKeepsAModuleReplacedFromOutside(t *testing.T) {
	t.Parallel()
	out, _ := deps(t, map[string]string{"go.mod": "module ex.com/app\nreplace ex.com/lib => ../lib\n", "main.go": ""}, "main.go\t\"ex.com/lib/db\"\n", nil)
	if got := testutil.Read(t, filepath.Join(out, "externals.tsv")); got != "1\tex.com/lib/db\tundeclared\n" {
		t.Errorf("externals:\n%s", got)
	}
}
