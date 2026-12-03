package sources

import (
	"maps"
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

func TestCSharpDepsFromProjectFilesAndPackagesConfig(t *testing.T) {
	dir := t.TempDir()
	testutil.Put(t, dir, "Api.csproj", `<Project Sdk="Microsoft.NET.Sdk.Web">
  <ItemGroup>
    <PackageReference Include="Swashbuckle.AspNetCore" Version="7.0.0" />
    <PackageReference Include="Serilog" />
  </ItemGroup>
</Project>
`)
	testutil.Put(t, dir, "Worker.csproj", `<Project Sdk="Microsoft.NET.Sdk"><ItemGroup><PackageReference Include="Polly" />
    <FrameworkReference Include="Microsoft.AspNetCore.App" /></ItemGroup></Project>`)
	testutil.Put(t, dir, "packages.config", `<packages><package id="NLog" version="4.3.10" targetFramework="net46" /></packages>`)
	deps := CSharpDeps(dir)
	for _, want := range []string{"Swashbuckle.AspNetCore", "Serilog", "Polly", "NLog",
		"Microsoft.NET.Sdk.Web", "Microsoft.NET.Sdk", "Microsoft.AspNetCore.App"} {
		if !deps[want] {
			t.Errorf("deps = %v: want %s", deps, want)
		}
	}
	if len(deps) != 7 {
		t.Errorf("deps = %v, want 7", deps)
	}
}

func TestPHPDepsAreComposerPackagesNotPlatformEntries(t *testing.T) {
	dir := t.TempDir()
	testutil.Put(t, dir, "composer.json", `{
  "require": {"php": "^8.4", "ext-json": "*", "lib-curl": "*", "php-64bit": "*", "laravel/framework": "^12.0"},
  "require-dev": {"phpunit/phpunit": "^12.0"}
}`)
	want := Deps{"laravel/framework": true, "phpunit/phpunit": true}
	if got := PHPDeps(dir); !maps.Equal(got, want) {
		t.Errorf("PHPDeps = %v, want %v", got, want)
	}
}

func TestRustDepsFromCargoTomlAndLock(t *testing.T) {
	dir := t.TempDir()
	testutil.Put(t, dir, "Cargo.toml", `[package]
name = "app"

[dependencies]
serde = "1"
web = { git = "https://example.com/web.git", package = "axum" }

[dev-dependencies]
rstest = "0.29"

[build-dependencies]
cc = "1"

[target.'cfg(unix)'.dependencies]
nix = "0.29"

[workspace.dependencies]
tokio = "1"
`)
	testutil.Put(t, dir, "Cargo.lock", "version = 4\n\n[[package]]\nname = \"serde_derive\"\nversion = \"1.0.0\"\n")
	want := Deps{"serde": true, "web": true, "axum": true, "rstest": true, "cc": true, "nix": true, "tokio": true, "serde_derive": true}
	if got := RustDeps(dir); !maps.Equal(got, want) {
		t.Errorf("RustDeps = %v, want %v", got, want)
	}
}

func TestVcpkgAndConanDeps(t *testing.T) {
	dir := t.TempDir()
	testutil.Put(t, dir, "vcpkg.json", `{"dependencies": ["fmt", {"name": "boost-asio", "features": ["ssl"]}]}`)
	testutil.Put(t, dir, "conanfile.txt", "[requires]\npoco/1.9.4\nzlib/1.2.13#revision1\n\n[generators]\nCMakeDeps\n")
	testutil.Put(t, dir, "conanfile.py", "class App(ConanFile):\n    requires = \"hello/1.0\", \"otherlib/2.1@otheruser/testing\"\n\n    def requirements(self):\n        self.requires(\"protobuf/1.0\")\n")
	if got, want := VcpkgDeps(dir), (Deps{"fmt": true, "boost-asio": true}); !maps.Equal(got, want) {
		t.Errorf("VcpkgDeps = %v, want %v", got, want)
	}
	want := Deps{"poco": true, "zlib": true, "hello": true, "otherlib": true, "protobuf": true}
	if got := ConanDeps(dir); !maps.Equal(got, want) {
		t.Errorf("ConanDeps = %v, want %v", got, want)
	}
}

func TestCAndCppBuildFilesAnchorAProject(t *testing.T) {
	anchors := Anchors()
	for _, want := range []string{"CMakeLists.txt", "meson.build", "vcpkg.json", "conanfile.txt", "conanfile.py"} {
		if !slices.Contains(anchors, want) {
			t.Errorf("Anchors() = %v, missing %s", anchors, want)
		}
	}
}

func TestAProjectFileByPatternAnchorsAProject(t *testing.T) {
	dir := t.TempDir()
	if HasManifest(dir) {
		t.Fatal("an empty dir holds a manifest")
	}
	testutil.Put(t, dir, "Api.csproj", "<Project />\n")
	if !HasManifest(dir) {
		t.Error("a dir holding Api.csproj holds no manifest")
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
