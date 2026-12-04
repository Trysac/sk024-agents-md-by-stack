package agentsmdbystack_test

import (
	"bytes"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Trysac/sk024-agents-md-by-stack"
)

var restoredManifestNames = map[string]string{
	"Cargo.toml.txt":            "Cargo.toml",
	"go.mod.txt":                "go.mod",
	"go.sum.txt":                "go.sum",
	"pom.xml.txt":               "pom.xml",
	"package.json.txt":          "package.json",
	"pyproject.toml.txt":        "pyproject.toml",
	"build.gradle.txt":          "build.gradle",
	"settings.gradle.kts.txt":   "settings.gradle.kts",
	"Directory.Build.props.txt": "Directory.Build.props",
	"Makefile.txt":              "Makefile",
	"gradlew.txt":               "gradlew",
	"App.sln.txt":               "App.sln",
}

var restoredDirNames = map[string]string{
	"scripts.dir":  "scripts",
	".github.dir":  ".github",
	".git.dir":     ".git",
	".husky.dir":   ".husky",
	".vscode.dir":  ".vscode",
	".semgrep.dir": ".semgrep",
}

// materializeFixture copies a fixture directory under testdata/fixtures/<name>
// into a temporary directory, restoring .txt suffixes on build manifests and .dir
// suffixes on special directories.
func materializeFixture(t *testing.T, fixtureName string) string {
	t.Helper()
	srcRoot := filepath.Join("testdata", "fixtures", fixtureName)
	dstRoot := t.TempDir()

	err := filepath.WalkDir(srcRoot, func(p string, d fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		rel, err := filepath.Rel(srcRoot, p)
		if err != nil {
			return err
		}
		if rel == "." {
			return nil
		}

		parts := strings.Split(filepath.ToSlash(rel), "/")
		for i, part := range parts {
			if restored, ok := restoredDirNames[part]; ok {
				parts[i] = restored
			}
		}
		last := parts[len(parts)-1]
		if !d.IsDir() {
			if restored, ok := restoredManifestNames[last]; ok {
				parts[len(parts)-1] = restored
			} else if strings.HasSuffix(last, ".yml.txt") {
				parts[len(parts)-1] = strings.TrimSuffix(last, ".txt")
			} else if strings.HasSuffix(last, ".csproj.txt") {
				parts[len(parts)-1] = strings.TrimSuffix(last, ".txt")
			}
		}

		dstPath := filepath.Join(dstRoot, filepath.FromSlash(strings.Join(parts, "/")))
		if d.IsDir() {
			return os.MkdirAll(dstPath, 0o755)
		}
		if err := os.MkdirAll(filepath.Dir(dstPath), 0o755); err != nil {
			return err
		}
		data, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		return os.WriteFile(dstPath, data, 0o644)
	})
	if err != nil {
		t.Fatalf("materializeFixture(%q) failed: %v", fixtureName, err)
	}
	return dstRoot
}

func hasFinding(findings []agentsmdbystack.Finding, ruleID string) bool {
	for _, f := range findings {
		if f.RuleID == ruleID {
			return true
		}
	}
	return false
}

func TestStacksAndMinimumCases(t *testing.T) {
	t.Run("1_go_with_makefile", func(t *testing.T) {
		repo := materializeFixture(t, "go_makefile")
		rep, err := agentsmdbystack.Detect(repo, agentsmdbystack.Options{})
		if err != nil {
			t.Fatalf("Detect error: %v", err)
		}
		if rep.Stack != agentsmdbystack.StackGo {
			t.Fatalf("Stack = %q, want %q", rep.Stack, agentsmdbystack.StackGo)
		}
		foundTest := false
		foundLint := false
		for _, c := range rep.Commands {
			if c.Command == "go test ./..." {
				foundTest = true
			}
			if c.Command == "make lint" || c.Command == "golangci-lint run" {
				foundLint = true
			}
		}
		if !foundTest || !foundLint {
			t.Fatalf("expected go test ./... and lint target, got %+v", rep.Commands)
		}
	})

	t.Run("2_rust_ci", func(t *testing.T) {
		repo := materializeFixture(t, "rust_ci")
		rep, err := agentsmdbystack.Detect(repo, agentsmdbystack.Options{})
		if err != nil {
			t.Fatalf("Detect error: %v", err)
		}
		if rep.Stack != agentsmdbystack.StackRust {
			t.Fatalf("Stack = %q, want %q", rep.Stack, agentsmdbystack.StackRust)
		}
		foundTest := false
		foundClippy := false
		for _, c := range rep.Commands {
			if c.Command == "cargo test" {
				foundTest = true
			}
			if c.Command == "cargo clippy -- -D warnings" {
				foundClippy = true
			}
		}
		if !foundTest || !foundClippy {
			t.Fatalf("expected cargo test and cargo clippy, got %+v", rep.Commands)
		}
	})

	t.Run("3_gradle_wrapper", func(t *testing.T) {
		repo := materializeFixture(t, "gradle_wrapper")
		rep, err := agentsmdbystack.Detect(repo, agentsmdbystack.Options{})
		if err != nil {
			t.Fatalf("Detect error: %v", err)
		}
		if rep.Stack != agentsmdbystack.StackJVM {
			t.Fatalf("Stack = %q, want %q", rep.Stack, agentsmdbystack.StackJVM)
		}
		foundWrapper := false
		for _, c := range rep.Commands {
			if strings.HasPrefix(c.Command, "./gradlew ") {
				foundWrapper = true
			}
		}
		if !foundWrapper {
			t.Fatalf("expected ./gradlew commands, got %+v", rep.Commands)
		}
	})

	t.Run("4_dotnet_solution_two_projects", func(t *testing.T) {
		repo := materializeFixture(t, "dotnet_multi")
		rep, err := agentsmdbystack.Detect(repo, agentsmdbystack.Options{})
		if err != nil {
			t.Fatalf("Detect error: %v", err)
		}
		if rep.Stack != agentsmdbystack.StackDotNet {
			t.Fatalf("Stack = %q, want %q", rep.Stack, agentsmdbystack.StackDotNet)
		}
		foundDotnetTest := false
		for _, c := range rep.Commands {
			if c.Command == "dotnet test" {
				foundDotnetTest = true
			}
		}
		if !foundDotnetTest {
			t.Fatalf("expected dotnet test at root, got %+v", rep.Commands)
		}
	})
}

func TestAllRulesPositiveAndNegativeFixtures(t *testing.T) {
	tests := []struct {
		name      string
		fixture   string
		action    string
		wantRule  string
		wantClean bool
	}{
		{name: "R01_positive_invented_command", fixture: "r01_positive", action: "verify", wantRule: agentsmdbystack.RuleUnverifiedCommand},
		{name: "R01_negative_verified_commands", fixture: "go_makefile", action: "verify", wantRule: agentsmdbystack.RuleUnverifiedCommand, wantClean: true},
		{name: "R02_positive_missing_source", fixture: "r02_positive", action: "verify", wantRule: agentsmdbystack.RuleMissingSource},
		{name: "R02_negative_sourced_lines", fixture: "go_makefile", action: "verify", wantRule: agentsmdbystack.RuleMissingSource, wantClean: true},
		{name: "R03_positive_generic_filler", fixture: "r03_positive", action: "verify", wantRule: agentsmdbystack.RuleGenericFiller},
		{name: "R03_negative_concise_facts", fixture: "go_makefile", action: "verify", wantRule: agentsmdbystack.RuleGenericFiller, wantClean: true},
		{name: "R04_positive_over_40_lines", fixture: "r04_positive", action: "verify", wantRule: agentsmdbystack.RuleMaxLinesExceeded},
		{name: "R04_negative_within_40_lines", fixture: "go_makefile", action: "verify", wantRule: agentsmdbystack.RuleMaxLinesExceeded, wantClean: true},
		{name: "R05_positive_no_manifests", fixture: "r05_empty", action: "detect", wantRule: agentsmdbystack.RuleStackAmbiguous},
		{name: "R05_positive_multi_stack", fixture: "r05_multistack", action: "detect", wantRule: agentsmdbystack.RuleStackAmbiguous},
		{name: "R05_negative_single_stack", fixture: "go_makefile", action: "detect", wantRule: agentsmdbystack.RuleStackAmbiguous, wantClean: true},
		{name: "R06_positive_unsafe_command", fixture: "r06_positive", action: "verify", wantRule: agentsmdbystack.RuleUnsafeCommand},
		{name: "R06_negative_marked_unsafe", fixture: "r06_negative", action: "verify", wantRule: agentsmdbystack.RuleUnsafeCommand, wantClean: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := materializeFixture(t, tt.fixture)
			var (
				rep *agentsmdbystack.Report
				err error
			)
			if tt.action == "detect" {
				rep, err = agentsmdbystack.Detect(repo, agentsmdbystack.Options{})
			} else {
				rep, err = agentsmdbystack.Verify(repo, agentsmdbystack.Options{})
			}
			if err != nil {
				t.Fatalf("%s error: %v", tt.action, err)
			}
			gotRule := hasFinding(rep.Findings, tt.wantRule)
			if tt.wantClean && gotRule {
				t.Fatalf("expected no %s finding, got %+v", tt.wantRule, rep.Findings)
			}
			if !tt.wantClean && !gotRule {
				t.Fatalf("expected finding %s, got %+v", tt.wantRule, rep.Findings)
			}
		})
	}
}

func TestGenerateAndVerifyRoundTripAndDeterminism(t *testing.T) {
	repo := materializeFixture(t, "rust_ci")
	outPath := filepath.Join(repo, "AGENTS.md")

	var out1, err1 bytes.Buffer
	code1 := agentsmdbystack.RunCLI([]string{"gen", repo, "--out", outPath, "--format", "json"}, &out1, &err1)
	if code1 != 0 {
		t.Fatalf("RunCLI gen exit = %d, stderr = %s", code1, err1.String())
	}

	var out2, err2 bytes.Buffer
	code2 := agentsmdbystack.RunCLI([]string{"gen", repo, "--out", outPath, "--format", "json"}, &out2, &err2)
	if code2 != 0 {
		t.Fatalf("RunCLI second gen exit = %d, stderr = %s", code2, err2.String())
	}
	if out1.String() != out2.String() {
		t.Fatalf("non-deterministic JSON output across 2 runs:\nrun1: %s\nrun2: %s", out1.String(), out2.String())
	}

	var vOut1, vOut2, vErr bytes.Buffer
	vCode1 := agentsmdbystack.RunCLI([]string{"verify", repo, "--format", "md"}, &vOut1, &vErr)
	vCode2 := agentsmdbystack.RunCLI([]string{"verify", repo, "--format", "md"}, &vOut2, &vErr)
	if vCode1 != 0 || vCode2 != 0 {
		t.Fatalf("verify generated AGENTS.md failed with codes %d, %d: %s", vCode1, vCode2, vErr.String())
	}
	if vOut1.String() != vOut2.String() {
		t.Fatalf("non-deterministic Markdown output across 2 runs")
	}
}

func TestCLIExitCodesAndErrorPaths(t *testing.T) {
	repoClean := materializeFixture(t, "go_makefile")
	repoFindings := materializeFixture(t, "r01_positive")

	var stdout, stderr bytes.Buffer
	if code := agentsmdbystack.RunCLI([]string{"verify", repoClean, "--format", "json"}, &stdout, &stderr); code != 0 {
		t.Fatalf("expected exit code 0, got %d (%s)", code, stderr.String())
	}

	stdout.Reset()
	stderr.Reset()
	if code := agentsmdbystack.RunCLI([]string{"verify", repoFindings, "--format", "md"}, &stdout, &stderr); code != 1 {
		t.Fatalf("expected exit code 1 on findings, got %d", code)
	}

	usageCases := [][]string{
		{},
		{"unknown", repoClean},
		{"detect"},
		{"detect", repoClean, "--unknown-flag"},
		{"detect", repoClean, "--format", "xml"},
		{"detect", repoClean, "--stack", "python"},
		{"gen", repoClean, "--max-lines", "0"},
		{"gen", repoClean, "--max-lines=abc"},
		{"verify", repoClean, "--file", "nonexistent.md"},
		{"detect", filepath.Join(repoClean, "does-not-exist")},
	}
	for _, args := range usageCases {
		stdout.Reset()
		stderr.Reset()
		if code := agentsmdbystack.RunCLI(args, &stdout, &stderr); code != 2 {
			t.Fatalf("RunCLI(%v) = %d, want 2", args, code)
		}
	}

	stdout.Reset()
	stderr.Reset()
	if code := agentsmdbystack.RunCLI([]string{"--help"}, &stdout, &stderr); code != 0 {
		t.Fatalf("RunCLI(--help) = %d, want 0", code)
	}

	// Check gen exceeding max-lines triggers SK024-R04 and exit 1.
	stdout.Reset()
	stderr.Reset()
	if code := agentsmdbystack.RunCLI([]string{"gen", repoClean, "--max-lines=2", "--format=md"}, &stdout, &stderr); code != 1 {
		t.Fatalf("RunCLI(gen --max-lines=2) = %d, want 1", code)
	}

	// Check errors.Is on library Error type.
	_, err := agentsmdbystack.Detect("", agentsmdbystack.Options{})
	if !errors.Is(err, agentsmdbystack.ErrUsage) {
		t.Fatalf("expected ErrUsage, got %v", err)
	}
}

func TestLiteSkillScriptsWithoutCLI(t *testing.T) {
	shPath, err := exec.LookPath("sh")
	if err != nil {
		t.Skip("POSIX sh not found")
	}

	detectScript, err := filepath.Abs(filepath.Join("skill", "agents-md-by-stack", "scripts", "detect.sh"))
	if err != nil {
		t.Fatal(err)
	}
	verifyScript, err := filepath.Abs(filepath.Join("skill", "agents-md-by-stack", "scripts", "verify.sh"))
	if err != nil {
		t.Fatal(err)
	}

	goRepo := materializeFixture(t, "go_makefile")
	cmd := exec.Command(shPath, detectScript, goRepo)
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("detect.sh failed on go_makefile: %v\n%s", err, string(out))
	}
	if !strings.Contains(string(out), "stack: go") {
		t.Fatalf("detect.sh output missing 'stack: go': %s", string(out))
	}

	emptyRepo := materializeFixture(t, "r05_empty")
	cmdEmpty := exec.Command(shPath, detectScript, emptyRepo)
	outEmpty, errEmpty := cmdEmpty.CombinedOutput()
	if errEmpty == nil {
		t.Fatalf("expected detect.sh to exit 1 on empty repo, got 0: %s", string(outEmpty))
	}
	if !strings.Contains(string(outEmpty), "SK024-R05") {
		t.Fatalf("expected SK024-R05 from detect.sh, got: %s", string(outEmpty))
	}

	cmdVerifyClean := exec.Command(shPath, verifyScript, goRepo)
	if outClean, errClean := cmdVerifyClean.CombinedOutput(); errClean != nil {
		t.Fatalf("verify.sh failed on clean repo: %v\n%s", errClean, string(outClean))
	}

	r01Repo := materializeFixture(t, "r01_positive")
	cmdVerifyR01 := exec.Command(shPath, verifyScript, r01Repo)
	outR01, errR01 := cmdVerifyR01.CombinedOutput()
	if errR01 == nil || !strings.Contains(string(outR01), "SK024-R01") {
		t.Fatalf("expected SK024-R01 from verify.sh, got err=%v, out=%s", errR01, string(outR01))
	}
}

func ExampleDetect() {
	tmp, err := os.MkdirTemp("", "amd-example-*")
	if err != nil {
		return
	}
	defer os.RemoveAll(tmp)

	_ = os.WriteFile(filepath.Join(tmp, "go.mod"), []byte("module example.com/demo\n\ngo 1.23\n"), 0o644)
	rep, err := agentsmdbystack.Detect(tmp, agentsmdbystack.Options{})
	if err != nil {
		return
	}
	fmt.Println(rep.Stack, len(rep.Findings))
	// Output:
	// go 0
}
