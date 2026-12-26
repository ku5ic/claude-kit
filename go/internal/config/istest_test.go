package config_test

import (
	"testing"

	"github.com/ku5ic/claude-kit/go/internal/testutil"
)

func TestIsTestTellsATestInEveryLanguage(t *testing.T) {
	t.Parallel()
	cfg := testutil.KitConfig(t)
	for file, want := range map[string]bool{
		"go/a_test.go": true, "web/a.spec.ts": true, "py/test_a.py": true, "lib/a_test.dart": true, "spec/a_spec.rb": true,
		"tests/util.rs": true, "crates/a/tests/it.rs": true, "crates/a/src/tests.rs": false,
		"Tests/AppTests/Helpers.swift": true, "ios/AppTests/A.swift": true, "Sources/App/Latest.swift": false,
		"src/test/scala/a/Support.scala": true, "core/src/test/java/a/Fixture.java": true, "app/src/androidTest/kotlin/Util.kt": true,
		"src/main/scala/a/Spec.scala": false, "src/main/java/a/test/Contest.java": false,
		"tests/Acme.UnitTests/Usings.cs": true, "test/Acme.Test/Usings.cs": true, "src/Core/UserByIdSpec.cs": false,
		"tests/bootstrap.php": true, "mod/tests/Cart.php": true, "src/Testing/Seed.php": false,
		"test/support/case.exs": true, "lib/app/test.ex": false,
		"__tests__/sum.js": true, "src/__tests__/deep/Sum.tsx": true, "src/__tests__/a.mts": true, "src/__tests__/data.json": false, "src/tests__/a.js": false,
	} {
		if got := cfg.IsTest(file); got != want {
			t.Errorf("IsTest(%q) = %v, want %v", file, got, want)
		}
	}
}
