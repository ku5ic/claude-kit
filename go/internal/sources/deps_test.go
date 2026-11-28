package sources

import (
	"path/filepath"
	"slices"
	"testing"

	"github.com/ku5ic/claude-kit/go/internal/testutil"
)

func TestGoModDeclaresNamesTheBinaryBeforeAMajorSuffix(t *testing.T) {
	dir := t.TempDir()
	testutil.Put(t, dir, "go.mod", "module x\n\ntool example.com/foo/v2\n")
	if !GoModDeclares(filepath.Join(dir, "go.mod"), "foo") {
		t.Error("example.com/foo/v2 should provide foo")
	}
}

func TestPythonDepsReadsEveryDeclarationForm(t *testing.T) {
	dir := t.TempDir()
	testutil.Put(t, dir, "pyproject.toml", `
[project]
dependencies = ["Django>=5", "psycopg[binary]==3.2"]
[project.optional-dependencies]
docs = ["mkdocs"]
[dependency-groups]
dev = ["ruff==0.15", {include-group = "test"}]
test = ["pytest"]
[tool.poetry.dependencies]
python = "^3.12"
Black = "*"
[tool.poetry.group.lint.dependencies]
my_py = "*"
`)
	testutil.Put(t, dir, "requirements-dev.txt", "# comment\n-r requirements.txt\npyright==1.1\n")
	deps := PythonDeps(dir)
	for _, want := range []string{"django", "psycopg", "mkdocs", "ruff", "pytest", "black", "my-py", "pyright"} {
		if !deps[want] {
			t.Errorf("missing %s in %v", want, deps)
		}
	}
	if deps["python"] {
		t.Error("poetry's python constraint is not a dependency")
	}
}

func TestRubyDepsFromGemfileLock(t *testing.T) {
	dir := t.TempDir()
	testutil.Put(t, dir, "Gemfile.lock", "GEM\n  remote: https://rubygems.org/\n  specs:\n    rubocop (1.66.0)\n      json (~> 2.3)\n")
	deps := RubyDeps(dir)
	if !deps["rubocop"] || deps["json"] {
		t.Errorf("deps = %v: want rubocop, not the nested json requirement", deps)
	}
}

func TestMavenDepsFromPom(t *testing.T) {
	dir := t.TempDir()
	testutil.Put(t, dir, "pom.xml", `<project>
  <parent><groupId>org.springframework.boot</groupId><artifactId>spring-boot-starter-parent</artifactId></parent>
  <dependencies>
    <dependency>
      <groupId>org.springframework.boot</groupId>
      <artifactId>spring-boot-starter-web</artifactId>
    </dependency>
    <dependency><groupId>org.junit.jupiter</groupId><artifactId>junit-jupiter</artifactId><scope>test</scope></dependency>
  </dependencies>
</project>
`)
	deps := MavenDeps(dir)
	for _, want := range []string{"org.springframework.boot:spring-boot-starter-parent", "org.springframework.boot:spring-boot-starter-web", "org.junit.jupiter:junit-jupiter"} {
		if !deps[want] {
			t.Errorf("deps = %v: want %s", deps, want)
		}
	}
}

func TestGradleDepsFromBuildScriptsAndTheVersionCatalog(t *testing.T) {
	dir := t.TempDir()
	testutil.Put(t, dir, "build.gradle.kts", "dependencies {\n    implementation(\"com.google.guava:guava:33.0.0-jre\")\n    testImplementation(libs.junit)\n}\n")
	testutil.Put(t, dir, "build.gradle", "dependencies {\n    compileOnly 'org.projectlombok:lombok:1.18.30'\n}\n")
	testutil.Put(t, dir, "gradle/libs.versions.toml", "[libraries]\njunit = { module = \"org.junit.jupiter:junit-jupiter\", version = \"5.10.0\" }\nboot = { group = \"org.springframework.boot\", name = \"spring-boot-starter-web\" }\ncommons = \"org.apache.commons:commons-lang3:3.14.0\"\n")
	deps := GradleDeps(dir)
	for _, want := range []string{"com.google.guava:guava", "org.projectlombok:lombok", "org.junit.jupiter:junit-jupiter", "org.springframework.boot:spring-boot-starter-web", "org.apache.commons:commons-lang3"} {
		if !deps[want] {
			t.Errorf("deps = %v: want %s", deps, want)
		}
	}
}

func TestEveryGradleBuildFileAnchorsAProject(t *testing.T) {
	anchors := Anchors()
	for _, want := range []string{"pom.xml", "build.gradle", "build.gradle.kts", "settings.gradle", "settings.gradle.kts", "go.mod"} {
		if !slices.Contains(anchors, want) {
			t.Errorf("Anchors() = %v, missing %s", anchors, want)
		}
	}
	if slices.Contains(anchors, "requirements.txt") {
		t.Errorf("Anchors() = %v: only Python's first manifest anchors", anchors)
	}
}
