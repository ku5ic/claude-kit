package hooks

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/ku5ic/claude-kit/go/internal/kitlog"
	"github.com/ku5ic/claude-kit/go/internal/testutil"
)

func TestGuardWeaken(t *testing.T) {
	t.Parallel()
	const test = "package a\n\nfunc TestA(t *testing.T) {\n\tif got != 1 {\n\t\tt.Errorf(\"got %d\", got)\n\t}\n}\n"
	edit := func(path, old, repl string) map[string]any {
		p := editPayload("Edit", path, "s", filepath.Dir(path))
		p["tool_input"].(map[string]any)["old_string"] = old
		p["tool_input"].(map[string]any)["new_string"] = repl
		return p
	}
	setup := func(t *testing.T) (*sandbox, string) {
		k := newSandbox(t)
		dir := repo(t, filepath.Join(k.home, "proj"))
		path := filepath.Join(dir, "pkg", "a_test.go")
		testutil.Write(t, path, test)
		return k, path
	}
	const skip = "\tt.Skip(\"flaky\")\n\tif got"
	t.Run("an added skip asks, naming no marker for Claude to write", func(t *testing.T) {
		t.Parallel()
		k, path := setup(t)
		r := k.run("guard-dispatch", edit(path, "\tif got", skip))
		r.Want(t, 0)
		r.Has(t, `"permissionDecision":"ask"`, "weakens a check in a_test.go", "skip")
		r.Lacks(t, "kit: allow")
	})
	t.Run("an added skip blocks with weakened_checks.block, as the strict preset sets", func(t *testing.T) {
		t.Parallel()
		k, path := setup(t)
		k.overlay("weakened_checks:\n  block: true\n")
		r := k.run("guard-dispatch", edit(path, "\tif got", skip))
		r.Want(t, 2)
		r.Has(t, "weakens a check in a_test.go", "skip", "kit: allow <reason>")
	})
	const assertion = "\t\tt.Errorf(\"got %d\", got)\n"
	for name, change := range map[string][2]string{
		"an added skip":       {"\tif got", skip},
		"a deleted assertion": {assertion, ""},
	} {
		t.Run(name+" goes through quietly with weaken disabled", func(t *testing.T) {
			t.Parallel()
			k, path := setup(t)
			k.overlay("disabled_rules: [weaken]\n")
			k.run("guard-dispatch", edit(path, change[0], change[1])).Empty(t)
		})
	}
	t.Run("an added skip with kit: allow goes through and is logged", func(t *testing.T) {
		t.Parallel()
		k, path := setup(t)
		k.run("guard-dispatch", edit(path, "\tif got", "\t// kit: allow needs docker\n\tt.Skip(\"no docker\")\n\tif got")).Empty(t)
		if log := read(t, k.paths.LogFile(kitlog.Guards)); !strings.Contains(log, "weaken-allow") || !strings.Contains(log, "needs docker") {
			t.Errorf("guards log lacks the allow:\n%s", log)
		}
	})
	t.Run("a deleted assertion asks", func(t *testing.T) {
		t.Parallel()
		k, path := setup(t)
		r := k.run("guard-dispatch", edit(path, assertion, ""))
		r.Want(t, 0)
		r.Has(t, `"permissionDecision":"ask"`, "1 fewer assertion line")
	})
	// JUnit and PHPUnit name their assertions assertX and skip with an
	// annotation or a markTest call, and RSpec and Minitest call theirs
	// without parentheses, none of which the Go, JS, or Python forms match.
	for _, tc := range []struct{ name, file, body, old, repl, want string }{
		{"a deleted JUnit assertion asks", "src/test/java/FooTest.java",
			"class FooTest {\n  @Test\n  void t() {\n    assertEquals(1, got);\n  }\n}\n",
			"    assertEquals(1, got);\n", "", "1 fewer assertion line"},
		{"a deleted PHPUnit assertion asks", "tests/FooTest.php",
			"<?php\nclass FooTest {\n  public function testX() {\n    $this->assertSame(1, $got);\n  }\n}\n",
			"    $this->assertSame(1, $got);\n", "", "1 fewer assertion line"},
		{"a JUnit @Disabled asks", "src/test/java/FooTest.java",
			"class FooTest {\n  @Test\n  void t() {}\n}\n",
			"  @Test\n", "  @Disabled\n  @Test\n", "skip"},
		{"a JUnit 4 @Ignore asks", "src/test/java/FooTest.java",
			"class FooTest {\n  @Test\n  void t() {}\n}\n",
			"  @Test\n", "  @Ignore\n  @Test\n", "skip"},
		{"a JUnit 5 conditional disable asks", "src/test/java/FooTest.java",
			"class FooTest {\n  @Test\n  void t() {}\n}\n",
			"  @Test\n", "  @DisabledOnOs(OS.LINUX)\n  @Test\n", "skip"},
		{"an ExUnit @tag :skip asks", "test/foo_test.exs",
			"defmodule FooTest do\n  test \"x\" do\n  end\nend\n",
			"  test \"x\" do\n", "  @tag :skip\n  test \"x\" do\n", "skip"},
		{"a Dart skip flag asks", "test/foo_test.dart",
			"void main() {\n  test('x', () {});\n}\n",
			"  test('x', () {});\n", "  test('x', () {}, skip: true);\n", "skip"},
		{"a busted pending asks", "spec/foo_spec.lua",
			"describe('x', function()\n  it('y', function() end)\nend)\n",
			"  it('y', function() end)\n", "  pending('y')\n", "skip"},
		{"a PHPUnit markTestSkipped asks", "tests/FooTest.php",
			"<?php\nclass FooTest {\n  public function testX() {\n  }\n}\n",
			"  public function testX() {\n", "  public function testX() {\n    $this->markTestSkipped('flaky');\n", "skip"},
		{"an RSpec xit asks", "spec/foo_spec.rb",
			"describe Foo do\n  it \"x\" do\n  end\nend\n",
			"  it \"x\" do\n", "  xit \"x\" do\n", "skip"},
		{"an RSpec fdescribe asks", "spec/foo_spec.rb",
			"describe Foo do\n  it \"x\" do\n  end\nend\n",
			"describe Foo do\n", "fdescribe Foo do\n", "skip"},
		{"RSpec focus metadata asks", "spec/foo_spec.rb",
			"describe Foo do\n  it \"x\" do\n  end\nend\n",
			"  it \"x\" do\n", "  it \"x\", focus: true do\n", "skip"},
		{"RSpec hash-rocket skip metadata asks", "spec/foo_spec.rb",
			"describe Foo do\n  it \"x\" do\n  end\nend\n",
			"  it \"x\" do\n", "  it \"x\", :skip => true do\n", "skip"},
		{"an RSpec pending without parentheses asks", "spec/foo_spec.rb",
			"describe Foo do\n  it \"x\" do\n  end\nend\n",
			"  it \"x\" do\n", "  it \"x\" do\n    pending \"not built\"\n", "skip"},
		{"a Minitest skip asks", "test/foo_test.rb",
			"class FooTest < Minitest::Test\n  def test_x\n  end\nend\n",
			"  def test_x\n", "  def test_x\n    skip \"later\"\n", "skip"},
		{"a deleted Minitest assertion asks", "test/foo_test.rb",
			"class FooTest < Minitest::Test\n  def test_x\n    assert_equal 1, got\n  end\nend\n",
			"    assert_equal 1, got\n", "", "1 fewer assertion line"},
		{"a deleted RSpec is_expected asks", "spec/foo_spec.rb",
			"describe Foo do\n  it { is_expected.to be_valid }\nend\n",
			"  it { is_expected.to be_valid }\n", "", "1 fewer assertion line"},
		{"a RuboCop disable asks", "lib/foo.rb",
			"x = 1\n",
			"x = 1\n", "x = 1 # rubocop:disable Style/Foo\n", "suppression"},
		{"a Kotest xshould asks", "src/test/kotlin/FooTest.kt",
			"class FooTest : ShouldSpec({\n  should(\"x\") {\n  }\n})\n",
			"  should(\"x\") {\n", "  xshould(\"x\") {\n", "skip"},
		{"a Kotest xgiven asks", "src/test/kotlin/FooTest.kt",
			"class FooTest : BehaviorSpec({\n  given(\"x\") {\n  }\n})\n",
			"  given(\"x\") {\n", "  xgiven(\"x\") {\n", "skip"},
		{"a Kotest bang prefix asks", "src/test/kotlin/FooTest.kt",
			"class FooTest : FreeSpec({\n  \"x\" {\n  }\n})\n",
			"  \"x\" {\n", "  \"!x\" {\n", "skip"},
		{"a Kotest focus prefix asks", "src/test/kotlin/FooTest.kt",
			"class FooTest : FunSpec({\n  test(\"x\") {\n  }\n})\n",
			"  test(\"x\") {\n", "  test(\"f: x\") {\n", "skip"},
		{"a Kotest enabled = false asks", "src/test/kotlin/FooTest.kt",
			"class FooTest : StringSpec({\n  \"x\" {\n  }\n})\n",
			"  \"x\" {\n", "  \"x\".config(enabled = false) {\n", "skip"},
		{"a Kotest @Ignored spec asks", "src/test/kotlin/FooTest.kt",
			"class FooTest : FunSpec({\n})\n",
			"class FooTest : FunSpec({\n", "@Ignored\nclass FooTest : FunSpec({\n", "skip"},
		{"a deleted Kotest shouldBe asks", "src/test/kotlin/FooTest.kt",
			"class FooTest : FunSpec({\n  test(\"x\") {\n    got shouldBe 1\n  }\n})\n",
			"    got shouldBe 1\n", "", "1 fewer assertion line"},
		{"a deleted assertFailsWith asks", "src/test/kotlin/FooTest.kt",
			"class FooTest {\n  @Test\n  fun t() {\n    assertFailsWith<IllegalStateException> { run() }\n  }\n}\n",
			"    assertFailsWith<IllegalStateException> { run() }\n", "", "1 fewer assertion line"},
		{"a deleted MockK verify asks", "src/test/kotlin/FooTest.kt",
			"class FooTest {\n  @Test\n  fun t() {\n    verify(exactly = 1) { repo.save(any()) }\n  }\n}\n",
			"    verify(exactly = 1) { repo.save(any()) }\n", "", "1 fewer assertion line"},
		{"a Kotlin @Suppress asks", "src/main/kotlin/Foo.kt",
			"fun f() = 1\n",
			"fun f() = 1\n", "@Suppress(\"MagicNumber\")\nfun f() = 1\n", "suppression"},
		{"an xUnit Skip asks", "Api.Tests/FooShould.cs",
			"public class FooShould {\n  [Fact]\n  public void X() {}\n}\n",
			"  [Fact]\n", "  [Fact(Skip = \"flaky\")]\n", "skip"},
		{"an xUnit v3 Assert.Skip asks", "Api.Tests/FooShould.cs",
			"public class FooShould {\n  [Fact]\n  public void X() {\n  }\n}\n",
			"  public void X() {\n", "  public void X() {\n    Assert.Skip(\"later\");\n", "skip"},
		{"an NUnit Ignore beside Test asks", "Api.Tests/FooTests.cs",
			"public class FooTests {\n  [Test]\n  public void X() {}\n}\n",
			"  [Test]\n", "  [Test, Ignore(\"flaky\")]\n", "skip"},
		{"an NUnit Explicit asks", "Api.Tests/FooTests.cs",
			"public class FooTests {\n  [Test]\n  public void X() {}\n}\n",
			"  [Test]\n", "  [Explicit]\n  [Test]\n", "skip"},
		{"an NUnit Assert.Inconclusive asks", "Api.Tests/FooTests.cs",
			"public class FooTests {\n  [Test]\n  public void X() {\n  }\n}\n",
			"  public void X() {\n", "  public void X() {\n    Assert.Inconclusive();\n", "skip"},
		{"an MSTest DataRow IgnoreMessage asks", "Api.Tests/FooTests.cs",
			"public class FooTests {\n  [DataRow(1)]\n  public void X(int n) {}\n}\n",
			"  [DataRow(1)]\n", "  [DataRow(1, IgnoreMessage = \"flaky\")]\n", "skip"},
		{"a deleted xUnit Assert.Equal asks", "Api.Tests/FooShould.cs",
			"public class FooShould {\n  [Fact]\n  public void X() {\n    Assert.Equal(1, got);\n  }\n}\n",
			"    Assert.Equal(1, got);\n", "", "1 fewer assertion line"},
		{"a deleted NUnit ClassicAssert asks", "Api.Tests/FooTests.cs",
			"public class FooTests {\n  [Test]\n  public void X() {\n    ClassicAssert.AreEqual(1, got);\n  }\n}\n",
			"    ClassicAssert.AreEqual(1, got);\n", "", "1 fewer assertion line"},
		{"a deleted AwesomeAssertions Should asks", "Api.Tests/FooTests.cs",
			"public class FooTests {\n  [Test]\n  public void X() {\n    got.Should().Be(1);\n  }\n}\n",
			"    got.Should().Be(1);\n", "", "1 fewer assertion line"},
		{"a deleted Shouldly ShouldBe asks", "Api.Tests/FooTests.cs",
			"public class FooTests {\n  [Test]\n  public void X() {\n    got.ShouldBe(1);\n  }\n}\n",
			"    got.ShouldBe(1);\n", "", "1 fewer assertion line"},
		{"a C# pragma warning disable asks", "src/Api/Foo.cs",
			"class Foo {}\n",
			"class Foo {}\n", "#pragma warning disable CA2200\nclass Foo {}\n", "suppression"},
		{"a C# SuppressMessage asks", "src/Api/Foo.cs",
			"class Foo {}\n",
			"class Foo {}\n", "[SuppressMessage(\"Usage\", \"CA2200\")]\nclass Foo {}\n", "suppression"},
		{"a ReSharper disable comment asks", "src/Api/Foo.cs",
			"class Foo {}\n",
			"class Foo {}\n", "// ReSharper disable once UnusedMember.Global\nclass Foo {}\n", "suppression"},
		{"a NoWarn in a project file asks", "src/Api/Api.csproj",
			"<Project>\n  <PropertyGroup>\n  </PropertyGroup>\n</Project>\n",
			"  <PropertyGroup>\n", "  <PropertyGroup>\n    <NoWarn>$(NoWarn);CS0028</NoWarn>\n", "suppression"},
		{"an editorconfig severity none asks", "src/.editorconfig",
			"[*.cs]\n",
			"[*.cs]\n", "[*.cs]\ndotnet_diagnostic.CA2200.severity = none\n", "suppression"},
		{"a GoogleTest GTEST_SKIP asks", "src/foo_test.cc",
			"TEST(Foo, Bar) {\n}\n",
			"TEST(Foo, Bar) {\n", "TEST(Foo, Bar) {\n  GTEST_SKIP() << \"flaky\";\n", "skip"},
		{"a GoogleTest DISABLED_ prefix asks", "src/foo_test.cc",
			"TEST(Foo, Bar) {\n}\n",
			"TEST(Foo, Bar) {\n", "TEST(Foo, DISABLED_Bar) {\n", "skip"},
		{"a Catch2 hidden tag asks", "tests/Foo.tests.cpp",
			"TEST_CASE(\"foo\", \"[foo]\") {\n}\n",
			"TEST_CASE(\"foo\", \"[foo]\") {\n", "TEST_CASE(\"foo\", \"[.][foo]\") {\n", "skip"},
		{"a Catch2 mayfail tag asks", "tests/Foo.tests.cpp",
			"TEST_CASE(\"foo\", \"[foo]\") {\n}\n",
			"TEST_CASE(\"foo\", \"[foo]\") {\n", "TEST_CASE(\"foo\", \"[foo][!mayfail]\") {\n", "skip"},
		{"a Catch2 SKIP asks", "tests/Foo.tests.cpp",
			"TEST_CASE(\"foo\") {\n}\n",
			"TEST_CASE(\"foo\") {\n", "TEST_CASE(\"foo\") {\n  SKIP(\"later\");\n", "skip"},
		{"a Unity TEST_IGNORE asks", "test/test_foo.c",
			"void test_foo(void) {\n}\n",
			"void test_foo(void) {\n", "void test_foo(void) {\n  TEST_IGNORE();\n", "skip"},
		{"a cmocka skip asks", "test/test_foo.c",
			"static void foo(void **state) {\n}\n",
			"static void foo(void **state) {\n", "static void foo(void **state) {\n  skip();\n", "skip"},
		{"a deleted GoogleTest EXPECT_EQ asks", "src/foo_test.cc",
			"TEST(Foo, Bar) {\n  EXPECT_EQ(Factorial(0), 1);\n}\n",
			"  EXPECT_EQ(Factorial(0), 1);\n", "", "1 fewer assertion line"},
		{"a deleted Catch2 REQUIRE asks", "tests/Foo.tests.cpp",
			"TEST_CASE(\"foo\") {\n  REQUIRE(f() == 1);\n}\n",
			"  REQUIRE(f() == 1);\n", "", "1 fewer assertion line"},
		{"a deleted Unity assertion asks", "test/test_foo.c",
			"void test_foo(void) {\n  TEST_ASSERT_EQUAL_INT(1, f());\n}\n",
			"  TEST_ASSERT_EQUAL_INT(1, f());\n", "", "1 fewer assertion line"},
		{"a clang-tidy NOLINTNEXTLINE asks", "src/foo.cpp",
			"int f();\n",
			"int f();\n", "// NOLINTNEXTLINE(readability-*)\nint f();\n", "suppression"},
		{"a GCC diagnostic ignored asks", "src/foo.c",
			"int f(void);\n",
			"int f(void);\n", "#pragma GCC diagnostic ignored \"-Wformat\"\nint f(void);\n", "suppression"},
		{"an MSVC warning disable asks", "src/foo.cpp",
			"int f();\n",
			"int f();\n", "#pragma warning(disable : 4507)\nint f();\n", "suppression"},
		{"a cppcheck-suppress asks", "src/foo.c",
			"int f(void);\n",
			"int f(void);\n", "// cppcheck-suppress memleak\nint f(void);\n", "suppression"},
		{"a Rust #[ignore] asks", "tests/parse.rs",
			"#[test]\nfn parses() {}\n",
			"#[test]\n", "#[test]\n#[ignore = \"flaky\"]\n", "skip"},
		{"a deleted Rust assert_eq! asks", "tests/parse.rs",
			"#[test]\nfn parses() {\n    assert_eq!(parse(\"1\"), 1);\n}\n",
			"    assert_eq!(parse(\"1\"), 1);\n", "", "1 fewer assertion line"},
		{"a Rust #[allow] asks", "src/lib.rs",
			"fn f() {}\n",
			"fn f() {}\n", "#[allow(clippy::needless_return)]\nfn f() {}\n", "suppression"},
		{"a crate-level Rust #![expect] asks", "src/lib.rs",
			"fn f() {}\n",
			"fn f() {}\n", "#![expect(dead_code, reason = \"wip\")]\nfn f() {}\n", "suppression"},
		{"a file-level ktlint suppression asks", "src/main/kotlin/Foo.kt",
			"package foo\n",
			"package foo\n", "@file:Suppress(\"ktlint:standard:no-wildcard-imports\")\npackage foo\n", "suppression"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			k := newSandbox(t)
			path := filepath.Join(repo(t, filepath.Join(k.home, "proj")), tc.file)
			testutil.Write(t, path, tc.body)
			r := k.run("guard-dispatch", edit(path, tc.old, tc.repl))
			r.Want(t, 0)
			r.Has(t, `"permissionDecision":"ask"`, tc.want)
		})
	}
	t.Run("a Kotlin string starting with ! outside a test name goes through quietly", func(t *testing.T) {
		t.Parallel()
		k := newSandbox(t)
		path := filepath.Join(repo(t, filepath.Join(k.home, "proj")), "src/test/kotlin/FooTest.kt")
		testutil.Write(t, path, "class FooTest {\n  @Test\n  fun t() {\n  }\n}\n")
		k.run("guard-dispatch", edit(path, "  fun t() {\n", "  fun t() {\n    assertEquals(\"!\", bang())\n")).Empty(t)
	})
	t.Run("Kotest withData folds its assertions", func(t *testing.T) {
		t.Parallel()
		k := newSandbox(t)
		path := filepath.Join(repo(t, filepath.Join(k.home, "proj")), "src/test/kotlin/FooTest.kt")
		testutil.Write(t, path, "class FooTest : FunSpec({\n  test(\"1\") { add(1) shouldBe 2 }\n  test(\"2\") { add(2) shouldBe 3 }\n})\n")
		k.run("guard-dispatch", edit(path,
			"  test(\"1\") { add(1) shouldBe 2 }\n  test(\"2\") { add(2) shouldBe 3 }\n",
			"  withData(1 to 2, 2 to 3) { (n, want) ->\n    add(n) shouldBe want\n  }\n")).Empty(t)
	})
	t.Run("xUnit InlineData folds its assertions", func(t *testing.T) {
		t.Parallel()
		k := newSandbox(t)
		path := filepath.Join(repo(t, filepath.Join(k.home, "proj")), "Api.Tests/AddShould.cs")
		testutil.Write(t, path, "public class AddShould {\n  [Fact] public void One() { Assert.Equal(2, Add(1)); }\n  [Fact] public void Two() { Assert.Equal(3, Add(2)); }\n}\n")
		k.run("guard-dispatch", edit(path,
			"  [Fact] public void One() { Assert.Equal(2, Add(1)); }\n  [Fact] public void Two() { Assert.Equal(3, Add(2)); }\n",
			"  [Theory]\n  [InlineData(1, 2)]\n  [InlineData(2, 3)]\n  public void Adds(int n, int want) { Assert.Equal(want, Add(n)); }\n")).Empty(t)
	})
	t.Run("GoogleTest TEST_P folds its assertions", func(t *testing.T) {
		t.Parallel()
		k := newSandbox(t)
		path := filepath.Join(repo(t, filepath.Join(k.home, "proj")), "src/add_test.cc")
		testutil.Write(t, path, "TEST(Add, One) { EXPECT_EQ(Add(1), 2); }\nTEST(Add, Two) { EXPECT_EQ(Add(2), 3); }\n")
		k.run("guard-dispatch", edit(path,
			"TEST(Add, One) { EXPECT_EQ(Add(1), 2); }\nTEST(Add, Two) { EXPECT_EQ(Add(2), 3); }\n",
			"TEST_P(AddTest, Adds) { EXPECT_EQ(Add(GetParam().n), GetParam().want); }\nINSTANTIATE_TEST_SUITE_P(Rows, AddTest, testing::Values(Row{1, 2}, Row{2, 3}));\n")).Empty(t)
	})
	t.Run("rstest cases fold their assertions", func(t *testing.T) {
		t.Parallel()
		k := newSandbox(t)
		path := filepath.Join(repo(t, filepath.Join(k.home, "proj")), "tests/add.rs")
		testutil.Write(t, path, "#[test]\nfn one() { assert_eq!(add(1), 2); }\n#[test]\nfn two() { assert_eq!(add(2), 3); }\n")
		k.run("guard-dispatch", edit(path,
			"#[test]\nfn one() { assert_eq!(add(1), 2); }\n#[test]\nfn two() { assert_eq!(add(2), 3); }\n",
			"#[rstest]\n#[case(1, 2)]\n#[case(2, 3)]\nfn adds(#[case] n: i32, #[case] want: i32) { assert_eq!(add(n), want); }\n")).Empty(t)
	})
	t.Run("an ordinary edit goes through quietly", func(t *testing.T) {
		t.Parallel()
		k, path := setup(t)
		k.run("guard-dispatch", edit(path, "got != 1", "got != 2")).Empty(t)
	})
	// snapshot sets up a repo holding a snapshot, starts a turn as a prompt
	// would, and runs code, which may change files mid-turn, before the edit.
	snapshot := func(t *testing.T, overlay string, code func(dir string)) result {
		k := newSandbox(t)
		k.overlay(overlay)
		dir := repo(t, filepath.Join(k.home, "proj"))
		snap := filepath.Join(dir, "src", "__snapshots__", "a.test.ts.snap")
		testutil.Write(t, snap, "exports[`a`] = `1`;\n")
		testutil.Write(t, filepath.Join(dir, "src", "a.ts"), "export const a = 1\n")
		k.run("turn-tree", map[string]any{"hook_event_name": "UserPromptSubmit", "session_id": "s", "cwd": dir}).Want(t, 0)
		code(dir)
		return k.run("guard-dispatch", edit(snap, "`1`", "`2`"))
	}
	t.Run("a snapshot rewritten in a turn that changed no code asks", func(t *testing.T) {
		t.Parallel()
		r := snapshot(t, "", func(string) {})
		r.Want(t, 0)
		r.Has(t, `"permissionDecision":"ask"`, "rewrites the snapshot a.test.ts.snap")
	})
	t.Run("a snapshot rewritten with weaken disabled goes through quietly", func(t *testing.T) {
		t.Parallel()
		snapshot(t, "disabled_rules: [weaken]\n", func(string) {}).Empty(t)
	})
	t.Run("a snapshot rewritten after a test-only change asks", func(t *testing.T) {
		t.Parallel()
		r := snapshot(t, "", func(dir string) { testutil.Write(t, filepath.Join(dir, "src", "a.test.ts"), "test('a')\n") })
		r.Has(t, `"permissionDecision":"ask"`)
	})
	t.Run("a new snapshot goes through", func(t *testing.T) {
		t.Parallel()
		k := newSandbox(t)
		dir := repo(t, filepath.Join(k.home, "proj"))
		k.run("turn-tree", map[string]any{"hook_event_name": "UserPromptSubmit", "session_id": "s", "cwd": dir}).Want(t, 0)
		snap := filepath.Join(dir, "src", "__snapshots__", "b.test.ts.snap")
		call := toolCall("Write", map[string]any{"file_path": snap, "content": "exports[`b`] = `1`;\n"})
		call["cwd"] = dir
		k.run("guard-dispatch", call).Empty(t)
	})
	// In a repo the turn has no record of, the turn's own Edit and Write
	// calls say whether it changed code there.
	elsewhere := func(t *testing.T, edited func(other string) []string) result {
		k := newSandbox(t)
		cwd := repo(t, filepath.Join(k.home, "proj"))
		other := repo(t, filepath.Join(k.home, "other"))
		snap := filepath.Join(other, "src", "__snapshots__", "a.test.ts.snap")
		testutil.Write(t, snap, "exports[`a`] = `1`;\n")
		k.run("turn-tree", map[string]any{"hook_event_name": "UserPromptSubmit", "session_id": "s", "cwd": cwd}).Want(t, 0)
		session := filepath.Join(k.home, "session.jsonl")
		turnIn(t, session, edited(other)...)
		call := edit(snap, "`1`", "`2`")
		call["cwd"], call["transcript_path"] = cwd, session
		return k.run("guard-dispatch", call)
	}
	t.Run("a snapshot in an unrecorded repo, after the turn edited its code, goes through", func(t *testing.T) {
		t.Parallel()
		elsewhere(t, func(other string) []string { return []string{filepath.Join(other, "src", "a.ts")} }).Empty(t)
	})
	t.Run("a snapshot in an unrecorded repo, with no code edit there this turn, asks", func(t *testing.T) {
		t.Parallel()
		r := elsewhere(t, func(string) []string { return []string{"/elsewhere/b.ts"} })
		r.Has(t, `"permissionDecision":"ask"`, "rewrites the snapshot a.test.ts.snap")
	})
	t.Run("a snapshot rewritten after a code change goes through", func(t *testing.T) {
		t.Parallel()
		snapshot(t, "", func(dir string) { testutil.Write(t, filepath.Join(dir, "src", "a.ts"), "export const a = 2\n") }).Empty(t)
	})
}
