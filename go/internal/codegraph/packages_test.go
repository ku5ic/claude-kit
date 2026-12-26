package codegraph

import (
	"bytes"
	"fmt"
	"io"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/ku5ic/claude-kit/go/internal/testutil"
)

// Each row asks who uses file, whose package or namespace line gives the name
// others import. Its folder doesn't, unless the row says so.
func TestImportersFollowTheNameAFileDeclares(t *testing.T) {
	t.Parallel()
	needsASTGrep(t)
	for name, tt := range map[string]struct {
		files map[string]string
		file  string
		want  []string // file:line, then the label
	}{
		"Java, a class": {
			files: map[string]string{"db/User.java": "// Users.\npackage com.acme.db;", "db/Other.java": "package com.acme.db;", "app/App.java": "package com.acme;\nimport com.acme.db.User;"},
			file:  "db/User.java", want: []string{"app/App.java:2"},
		},
		"Java, a nested class and a static method": {
			files: map[string]string{"db/User.java": "package com.acme.db;", "a/A.java": "import com.acme.db.User.Id;", "b/B.java": "import static com.acme.db.User.of;", "c/C.java": "import static com.acme.db.User.*;"},
			file:  "db/User.java", want: []string{"a/A.java:1", "b/B.java:1", "c/C.java:1"},
		},
		"Java, a wildcard": {
			files: map[string]string{"db/User.java": "package com.acme.db;", "app/App.java": "import com.acme.db.*;"},
			file:  "db/User.java", want: []string{"app/App.java:1 package-match"},
		},
		"Java, a generated class of the package": {
			files: map[string]string{"db/User.java": "package com.acme.db;", "app/App.java": "import com.acme.db.UserProto;\nimport com.acme.db.gen.User;"},
			file:  "db/User.java",
		},
		"Java, a package line in a text block": {
			files: map[string]string{"gen/Gen.java": "package com.acme.gen;\nclass Gen { String s = \"\"\"\npackage com.acme.db;\n\"\"\"; }", "app/App.java": "import com.acme.db.*;"},
			file:  "gen/Gen.java",
		},
		"Java, a neighbor that names the class": {
			files: map[string]string{"main/User.java": "package com.acme;\npublic class User {}", "test/UserTest.java": "package com.acme;\n\nclass UserTest {\n  User u;\n}", "main/Else.java": "package com.acme;\nclass Else { Users u; }"},
			file:  "main/User.java", want: []string{"test/UserTest.java:4 same-package"},
		},
		"Java, a type after an annotation or a hyphenated word": {
			files: map[string]string{"a/Sq.java": "package a;\n@Table(\"x\") public non-sealed class Sq {}", "a/Use.java": "package a;\nclass Use { Sq s; }"},
			file:  "a/Sq.java", want: []string{"a/Use.java:2 same-package"},
		},
		"Java, an annotation type": {
			files: map[string]string{"a/Mark.java": "package a;\npublic @interface Mark {}", "a/Use.java": "package a;\n@Mark class Use {}"},
			file:  "a/Mark.java", want: []string{"a/Use.java:2 same-package"},
		},
		"C#, a type after an attribute": {
			files: map[string]string{"Money.cs": "namespace Shop;\n[Serializable, Obsolete(\"x\")]public class Money {}", "Pay.cs": "namespace Shop;\nclass Pay { Money m; }"},
			file:  "Money.cs", want: []string{"Pay.cs:2 same-package"},
		},
		"Scala, a type private to a package": {
			files: map[string]string{"a/Db.scala": "package a\nprivate[a] class Db", "a/Use.scala": "package a\nclass Use(db: Db)"},
			file:  "a/Db.scala", want: []string{"a/Use.scala:2 same-package"},
		},
		"Kotlin, a class": {
			files: map[string]string{"src/main/kotlin/db/User.kt": "package com.acme.db\nclass User", "src/main/kotlin/App.kt": "package com.acme\nimport com.acme.db.User as U"},
			file:  "src/main/kotlin/db/User.kt", want: []string{"src/main/kotlin/App.kt:2"},
		},
		"Kotlin, a function in a file of another name": {
			files: map[string]string{"db/Util.kt": "package com.acme.db\n\ninternal fun <T> List<T>.connect() = 1", "db/User.kt": "package com.acme.db\nclass User {\n  fun connect() = 2\n}", "App.kt": "import com.acme.db.connect"},
			file:  "db/Util.kt", want: []string{"App.kt:1", "db/User.kt:3 same-package"},
		},
		"Kotlin, a quoted package": {
			files: map[string]string{"db/User.kt": "package com.acme.`in`.db // users\r\nenum class User", "App.kt": "import com.acme.`in`.db.User"},
			file:  "db/User.kt", want: []string{"App.kt:1"},
		},
		"Kotlin, from Java": {
			files: map[string]string{"db/User.kt": "package com.acme.db\ndata class Account(val id: Int)", "App.java": "import com.acme.db.Account;"},
			file:  "db/User.kt", want: []string{"App.java:1"},
		},
		"Scala, chained packages and a group": {
			files: map[string]string{"db/All.scala": "package com.acme\npackage db\n\ncase class User(id: Int)", "App.scala": "import com.acme.db.{Role, User}"},
			file:  "db/All.scala", want: []string{"App.scala:1"},
		},
		"Scala, a package object": {
			files: map[string]string{"x/package.scala": "package com.acme\n\npackage object db {\n}", "App.scala": "import com.acme.db._"},
			file:  "x/package.scala", want: []string{"App.scala:1 package-match"},
		},
		"C#, a namespace": {
			files: map[string]string{"src/Core/Models/User.cs": "\ufeffnamespace Acme.Core.Models;", "src/Web/App.cs": "using Acme.Core.Models;", "src/Web/Json.cs": "using Acme.Core.Models.Json;"},
			file:  "src/Core/Models/User.cs", want: []string{"src/Web/App.cs:1 package-match"},
		},
		"C#, global, static, and alias": {
			files: map[string]string{"x/User.cs": "namespace Core\r\n{\r\n  public static class User {}\r\n}", "a/A.cs": "global using Core;", "b/B.cs": "using static Core.User;", "c/C.cs": "using U = global::Core.User;"},
			file:  "x/User.cs", want: []string{"a/A.cs:1 package-match", "b/B.cs:1", "c/C.cs:1"},
		},
		"C#, a file with several namespaces, one inside another": {
			files: map[string]string{"x/All.cs": "namespace One\n{\n  namespace Deep\n  {\n  }\n}\nnamespace Two\n{\n}", "a/A.cs": "using One.Deep;", "b/B.cs": "using Two;", "c/C.cs": "using One.Two;"},
			file:  "x/All.cs", want: []string{"a/A.cs:1 package-match", "b/B.cs:1 package-match"},
		},
		"C#, a namespace below sees it": {
			files: map[string]string{"x/User.cs": "namespace Core;\npublic record struct User(int Id);", "t/UserTests.cs": "namespace Core.Tests;\nclass UserTests { User u; }", "y/Y.cs": "namespace CoreOther;\nclass Y { User u; }"},
			file:  "x/User.cs", want: []string{"t/UserTests.cs:2 same-package"},
		},
		"PHP, a class": {
			files: map[string]string{"src/Models/User.php": "<?php\nnamespace App\\Models;\nclass User {}", "web/a.php": "<?php\nuse App\\Models\\User;", "web/b.php": "<?php\nuse App\\Models\\{Role, User as U};", "web/c.php": "<?php\nuse App\\Models;"},
			file:  "src/Models/User.php", want: []string{"web/a.php:2", "web/b.php:2", "web/c.php:2 package-match"},
		},
		"PHP, a namespace on the opening line": {
			files: map[string]string{"src/User.php": "<?php declare(strict_types=1); namespace App;\nclass User {}", "web/a.php": "<?php\nuse App\\User;"},
			file:  "src/User.php", want: []string{"web/a.php:2"},
		},
		"PHP, a function": {
			files: map[string]string{"src/helpers.php": "<?php\nnamespace App;\n\nfunction money() {}", "web/a.php": "<?php\nuse function App\\money;"},
			file:  "src/helpers.php", want: []string{"web/a.php:2"},
		},
		"Elixir, a module its folder doesn't spell": {
			files: map[string]string{"lib/web/controllers/user_controller.ex": "defmodule MyAppWeb.UserController do\n  defmodule Params do\n  end\nend", "lib/a.ex": "defmodule A do\n  alias MyAppWeb.UserController, as: C\nend", "lib/b.ex": "defmodule B do\n  alias MyAppWeb.UserController.Params\nend", "lib/c.ex": "defmodule C do\n  alias MyAppWeb.Other\nend"},
			file:  "lib/web/controllers/user_controller.ex", want: []string{"lib/a.ex:2", "lib/b.ex:2"},
		},
		"no declaration, by its folder": {
			files: map[string]string{"src/com/acme/User.java": "class User {}", "src/App.java": "import com.acme.User;"},
			file:  "src/com/acme/User.java", want: []string{"src/App.java:1"},
		},
		"one name in two modules": {
			files: map[string]string{"one/User.java": "package com.acme;", "two/User.java": "package com.acme;", "app/App.java": "import com.acme.User;"},
			file:  "two/User.java", want: []string{"app/App.java:1"},
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			uses, err := Importers(reachRepo(t, tt.files), tt.file, nil, io.Discard)
			if err != nil {
				t.Fatal(err)
			}
			var got []string
			for _, i := range uses.Importers {
				got = append(got, strings.TrimSpace(fmt.Sprintf("%s:%d %s", i.File, i.Line, i.Label)))
			}
			if !slices.Equal(got, tt.want) {
				t.Errorf("got %q, want %q", got, tt.want)
			}
		})
	}
}

// A wildcard is one import of each module it reaches, whichever number of
// files it reaches there, and an import of Java's own packages is none of the
// repo's, though a folder is called java.
func TestDepsCountsAnImportOfAPackageOnce(t *testing.T) {
	t.Parallel()
	out, _ := deps(t, map[string]string{
		"src/main/java/com/acme/db/A.java": "package com.acme.db;", "src/main/java/com/acme/db/B.java": "package com.acme.db;",
		"gen/C.java": "package com.acme.db;", "app/App.java": "package com.acme.db;",
	}, "app/App.java\timport com.acme.db.*;\napp/App.java\timport java.util.List;\n", nil)
	if got := testutil.Read(t, filepath.Join(out, "deps.tsv")); got != "1\tapp\tgen\n1\tapp\tsrc\n" {
		t.Errorf("deps:\n%s", got)
	}
	if got := testutil.Read(t, filepath.Join(out, "externals.tsv")); got != "1\tjava.util\tundeclared\n" {
		t.Errorf("externals:\n%s", got)
	}
}

// Git lists a file that was deleted but not staged.
func TestImportersPassAFileThatIsGone(t *testing.T) {
	t.Parallel()
	needsASTGrep(t)
	root := reachRepo(t, map[string]string{"a/A.java": "package a;", "b/B.java": "import a.A;"})
	testutil.Git(t, root, "add", "-A")
	testutil.Git(t, root, "update-index", "--add", "--cacheinfo", "100644,e69de29bb2d1d6434b8b29ae775ad8c2e48c5391,a/Gone.java")
	var stderr bytes.Buffer
	uses, err := Importers(root, "a/A.java", nil, &stderr)
	if err != nil || len(uses.Importers) != 1 || stderr.Len() > 0 {
		t.Errorf("got %v, %v, stderr %q", uses.Importers, err, stderr.String())
	}
}
