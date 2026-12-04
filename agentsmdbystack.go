package agentsmdbystack

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
)

// Rule identifiers defined by the sk024 specification.
const (
	RuleUnverifiedCommand = "SK024-R01"
	RuleMissingSource     = "SK024-R02"
	RuleGenericFiller     = "SK024-R03"
	RuleMaxLinesExceeded  = "SK024-R04"
	RuleStackAmbiguous    = "SK024-R05"
	RuleUnsafeCommand     = "SK024-R06"
)

// Supported stack identifiers.
const (
	StackGo     = "go"
	StackRust   = "rust"
	StackJVM    = "jvm"
	StackDotNet = "dotnet"
)

// Default limits.
const (
	DefaultMaxLines     = 40
	MaxInputBytes       = 1 << 20 // 1 MiB
	MaxScannedRepoFiles = 512
)

// ErrorCode is a stable machine-readable error code.
type ErrorCode string

const (
	ErrCodeUsage      ErrorCode = "USAGE_ERROR"
	ErrCodeInputLimit ErrorCode = "INPUT_LIMIT_EXCEEDED"
	ErrCodeIO         ErrorCode = "IO_ERROR"
)

// Error is the base structured error type for agentsmdbystack.
type Error struct {
	Code    ErrorCode
	Message string
	Cause   error
}

func (e *Error) Error() string {
	msg := e.Message
	if len(msg) > 200 {
		msg = msg[:200]
	}
	return fmt.Sprintf("%s: %s", e.Code, msg)
}

func (e *Error) Unwrap() error {
	return e.Cause
}

// Sentinel errors for errors.Is checks.
var (
	ErrUsage      = &Error{Code: ErrCodeUsage, Message: "invalid usage"}
	ErrInputLimit = &Error{Code: ErrCodeInputLimit, Message: "input exceeds size limit"}
)

func newError(code ErrorCode, msg string, cause error) *Error {
	if len(msg) > 200 {
		msg = msg[:200]
	}
	return &Error{Code: code, Message: msg, Cause: cause}
}

// Is asks whether target matches this ErrorCode.
func (e *Error) Is(target error) bool {
	t, ok := target.(*Error)
	if !ok {
		return false
	}
	return e.Code == t.Code
}

// SourceRef points to a 1-based line in a repository-relative file.
type SourceRef struct {
	File string `json:"file"`
	Line int    `json:"line"`
}

func (s SourceRef) String() string {
	return fmt.Sprintf("%s:%d", s.File, s.Line)
}

// CommandFact is a real build, test, or lint command discovered in the repository.
type CommandFact struct {
	Kind    string    `json:"kind"`
	Command string    `json:"command"`
	Source  SourceRef `json:"source"`
}

// Finding represents a single rule violation.
type Finding struct {
	RuleID   string `json:"rule_id"`
	Severity string `json:"severity"`
	File     string `json:"file"`
	Line     int    `json:"line"`
	Message  string `json:"message"`
}

// Report holds the result of detect, gen, or verify.
type Report struct {
	Action    string        `json:"action"`
	Repo      string        `json:"repo"`
	Stack     string        `json:"stack,omitempty"`
	Stacks    []string      `json:"stacks"`
	Manifests []SourceRef   `json:"manifests"`
	Commands  []CommandFact `json:"commands"`
	Generated string        `json:"generated,omitempty"`
	Findings  []Finding     `json:"findings"`
}

// Options configures Detect, Generate, and Verify.
type Options struct {
	Stack    string
	MaxLines int
	File     string
	OutFile  string
}

// Detect analyses a repository directory to identify its stack, manifests, and commands.
func Detect(repoPath string, opts Options) (*Report, error) {
	cleanRepo, err := validateRepoDir(repoPath)
	if err != nil {
		return nil, err
	}

	state, err := scanRepository(cleanRepo, opts.Stack)
	if err != nil {
		return nil, err
	}

	rep := &Report{
		Action:    "detect",
		Repo:      filepath.ToSlash(cleanRepo),
		Stack:     state.chosenStack,
		Stacks:    state.stacks,
		Manifests: state.manifests,
		Commands:  state.commands,
		Findings:  state.findings,
	}
	sortFindings(rep.Findings)
	return rep, nil
}

// Generate composes a minimal AGENTS.md draft from verified facts in the repository.
func Generate(repoPath string, opts Options) (*Report, error) {
	maxLines := opts.MaxLines
	if maxLines == 0 {
		maxLines = DefaultMaxLines
	}
	if maxLines < 1 {
		return nil, newError(ErrCodeUsage, "--max-lines must be at least 1", ErrUsage)
	}

	cleanRepo, err := validateRepoDir(repoPath)
	if err != nil {
		return nil, err
	}

	state, err := scanRepository(cleanRepo, opts.Stack)
	if err != nil {
		return nil, err
	}

	rep := &Report{
		Action:    "gen",
		Repo:      filepath.ToSlash(cleanRepo),
		Stack:     state.chosenStack,
		Stacks:    state.stacks,
		Manifests: state.manifests,
		Commands:  state.commands,
		Findings:  append([]Finding(nil), state.findings...),
	}

	if state.chosenStack == "" {
		sortFindings(rep.Findings)
		return rep, nil
	}

	content := renderAgentsMD(state)
	rep.Generated = content

	targetName := "AGENTS.md"
	if opts.OutFile != "" {
		targetName = filepath.ToSlash(opts.OutFile)
	}

	lines := splitLines(content)
	if len(lines) > maxLines {
		rep.Findings = append(rep.Findings, Finding{
			RuleID:   RuleMaxLinesExceeded,
			Severity: "error",
			File:     targetName,
			Line:     maxLines + 1,
			Message:  fmt.Sprintf("generated file has %d lines, exceeding max limit of %d", len(lines), maxLines),
		})
	}

	if opts.OutFile != "" {
		outPath := opts.OutFile
		if !filepath.IsAbs(outPath) {
			outPath = filepath.Join(cleanRepo, outPath)
		}
		if err := os.WriteFile(outPath, []byte(content), 0o644); err != nil {
			return nil, newError(ErrCodeIO, fmt.Sprintf("failed to write output file: %v", err), err)
		}
	}

	sortFindings(rep.Findings)
	return rep, nil
}

// Verify checks an AGENTS.md (or CLAUDE.md) file against the repository facts and rules SK024-R01..R06.
func Verify(repoPath string, opts Options) (*Report, error) {
	maxLines := opts.MaxLines
	if maxLines == 0 {
		maxLines = DefaultMaxLines
	}
	if maxLines < 1 {
		return nil, newError(ErrCodeUsage, "--max-lines must be at least 1", ErrUsage)
	}

	cleanRepo, err := validateRepoDir(repoPath)
	if err != nil {
		return nil, err
	}

	state, err := scanRepository(cleanRepo, opts.Stack)
	if err != nil {
		return nil, err
	}

	rep := &Report{
		Action:    "verify",
		Repo:      filepath.ToSlash(cleanRepo),
		Stack:     state.chosenStack,
		Stacks:    state.stacks,
		Manifests: state.manifests,
		Commands:  state.commands,
		Findings:  append([]Finding(nil), state.findings...),
	}

	agentsRel, agentsFull, err := resolveAgentsFile(cleanRepo, opts.File)
	if err != nil {
		return nil, err
	}

	raw, err := readBoundedFile(agentsFull)
	if err != nil {
		return nil, err
	}

	fileFindings := verifyAgentsContent(agentsRel, string(raw), maxLines, state)
	rep.Findings = append(rep.Findings, fileFindings...)
	sortFindings(rep.Findings)
	return rep, nil
}

// FormatReport serializes a Report as "json" or "md".
func FormatReport(rep *Report, format string) (string, error) {
	if rep == nil {
		return "", newError(ErrCodeUsage, "nil report", ErrUsage)
	}
	switch strings.ToLower(strings.TrimSpace(format)) {
	case "", "json":
		var buf bytes.Buffer
		enc := json.NewEncoder(&buf)
		enc.SetEscapeHTML(false)
		enc.SetIndent("", "  ")
		if err := enc.Encode(rep); err != nil {
			return "", newError(ErrCodeIO, err.Error(), err)
		}
		return buf.String(), nil
	case "md", "markdown":
		return formatMarkdownReport(rep), nil
	default:
		return "", newError(ErrCodeUsage, fmt.Sprintf("unsupported format %q (want json or md)", format), ErrUsage)
	}
}

func formatMarkdownReport(rep *Report) string {
	var b strings.Builder
	b.WriteString(fmt.Sprintf("# Report: %s\n\n", rep.Action))
	b.WriteString(fmt.Sprintf("- **Repo**: `%s`\n", rep.Repo))
	if rep.Stack != "" {
		b.WriteString(fmt.Sprintf("- **Stack**: `%s`\n", rep.Stack))
	} else {
		b.WriteString("- **Stack**: `none`\n")
	}
	if len(rep.Stacks) > 0 {
		b.WriteString(fmt.Sprintf("- **Detected stacks**: `%s`\n", strings.Join(rep.Stacks, ", ")))
	}
	b.WriteString(fmt.Sprintf("- **Findings**: %d\n", len(rep.Findings)))

	if len(rep.Manifests) > 0 {
		b.WriteString("\n## Manifests\n\n")
		for _, m := range rep.Manifests {
			b.WriteString(fmt.Sprintf("- `%s:%d`\n", m.File, m.Line))
		}
	}

	if len(rep.Commands) > 0 {
		b.WriteString("\n## Verified Commands\n\n")
		for _, c := range rep.Commands {
			b.WriteString(fmt.Sprintf("- **%s**: `%s` (source: `%s:%d`)\n", c.Kind, c.Command, c.Source.File, c.Source.Line))
		}
	}

	if rep.Generated != "" {
		b.WriteString("\n## Generated AGENTS.md\n\n```markdown\n")
		b.WriteString(rep.Generated)
		if !strings.HasSuffix(rep.Generated, "\n") {
			b.WriteString("\n")
		}
		b.WriteString("```\n")
	}

	if len(rep.Findings) > 0 {
		b.WriteString("\n## Findings\n\n")
		for _, f := range rep.Findings {
			b.WriteString(fmt.Sprintf("- `%s:%d`: **%s** (%s) %s\n", f.File, f.Line, f.RuleID, f.Severity, f.Message))
		}
	}
	return b.String()
}

type repoState struct {
	root        string
	stacks      []string
	chosenStack string
	manifests   []SourceRef
	commands    []CommandFact
	findings    []Finding
	fileLines   map[string][]string
	allCommands map[string]SourceRef
}

func validateRepoDir(repoPath string) (string, error) {
	if strings.TrimSpace(repoPath) == "" {
		return "", newError(ErrCodeUsage, "repository path is required", ErrUsage)
	}
	info, err := os.Stat(repoPath)
	if err != nil {
		return "", newError(ErrCodeUsage, fmt.Sprintf("cannot access repository %q: %v", repoPath, err), ErrUsage)
	}
	if !info.IsDir() {
		return "", newError(ErrCodeUsage, fmt.Sprintf("path %q is not a directory", repoPath), ErrUsage)
	}
	return filepath.Clean(repoPath), nil
}

func readBoundedFile(path string) ([]byte, error) {
	info, err := os.Stat(path)
	if err != nil {
		return nil, newError(ErrCodeIO, fmt.Sprintf("cannot stat %q: %v", path, err), err)
	}
	if info.Size() > MaxInputBytes {
		return nil, newError(ErrCodeInputLimit, fmt.Sprintf("file %q size %d exceeds limit %d", path, info.Size(), MaxInputBytes), ErrInputLimit)
	}
	f, err := os.Open(path)
	if err != nil {
		return nil, newError(ErrCodeIO, fmt.Sprintf("cannot open %q: %v", path, err), err)
	}
	defer f.Close()
	data, err := io.ReadAll(io.LimitReader(f, MaxInputBytes+1))
	if err != nil {
		return nil, newError(ErrCodeIO, fmt.Sprintf("cannot read %q: %v", path, err), err)
	}
	if len(data) > MaxInputBytes {
		return nil, newError(ErrCodeInputLimit, fmt.Sprintf("file %q exceeds limit %d", path, MaxInputBytes), ErrInputLimit)
	}
	return data, nil
}

func scanRepository(root string, requestedStack string) (*repoState, error) {
	if requestedStack != "" {
		switch requestedStack {
		case StackGo, StackRust, StackJVM, StackDotNet:
		default:
			return nil, newError(ErrCodeUsage, fmt.Sprintf("unsupported stack %q (want go, rust, jvm, or dotnet)", requestedStack), ErrUsage)
		}
	}

	state := &repoState{
		root:        root,
		manifests:   []SourceRef{},
		commands:    []CommandFact{},
		findings:    []Finding{},
		fileLines:   make(map[string][]string),
		allCommands: make(map[string]SourceRef),
	}

	stackSet := make(map[string]bool)
	var relFiles []string

	err := filepath.WalkDir(root, func(p string, d fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		rel, err := filepath.Rel(root, p)
		if err != nil {
			return err
		}
		rel = filepath.ToSlash(rel)
		if rel == "." {
			return nil
		}
		depth := strings.Count(rel, "/")
		if d.IsDir() {
			base := d.Name()
			if base == ".git" || base == "vendor" || base == "node_modules" || base == "target" || base == "bin" || base == "obj" || base == "testdata" {
				return filepath.SkipDir
			}
			if depth >= 3 {
				return filepath.SkipDir
			}
			return nil
		}
		if len(relFiles) >= MaxScannedRepoFiles {
			return nil
		}
		relFiles = append(relFiles, rel)
		return nil
	})
	if err != nil {
		return nil, newError(ErrCodeIO, fmt.Sprintf("failed scanning repository: %v", err), err)
	}

	sort.Strings(relFiles)

	hasGradleWrapper := false
	hasMavenWrapper := false

	for _, rel := range relFiles {
		base := filepath.Base(rel)
		full := filepath.Join(root, filepath.FromSlash(rel))
		if isInspectableFile(rel, base) {
			data, err := readBoundedFile(full)
			if err != nil {
				return nil, err
			}
			state.fileLines[rel] = splitLines(string(data))
		}

		switch {
		case base == "go.mod":
			stackSet[StackGo] = true
			state.manifests = append(state.manifests, SourceRef{File: rel, Line: 1})
		case base == "Cargo.toml":
			stackSet[StackRust] = true
			state.manifests = append(state.manifests, SourceRef{File: rel, Line: 1})
		case base == "pom.xml" || base == "build.gradle" || base == "build.gradle.kts" || base == "settings.gradle" || base == "settings.gradle.kts":
			stackSet[StackJVM] = true
			state.manifests = append(state.manifests, SourceRef{File: rel, Line: 1})
		case strings.HasSuffix(base, ".csproj") || strings.HasSuffix(base, ".sln") || base == "Directory.Build.props":
			stackSet[StackDotNet] = true
			state.manifests = append(state.manifests, SourceRef{File: rel, Line: 1})
		case rel == "gradlew":
			hasGradleWrapper = true
		case rel == "mvnw":
			hasMavenWrapper = true
		}
	}

	for s := range stackSet {
		state.stacks = append(state.stacks, s)
	}
	sort.Strings(state.stacks)

	switch {
	case len(state.stacks) == 0:
		state.findings = append(state.findings, Finding{
			RuleID:   RuleStackAmbiguous,
			Severity: "error",
			File:     ".",
			Line:     1,
			Message:  "no supported stack detected (expected Go, Rust, JVM, or .NET manifest)",
		})
	case len(state.stacks) > 1 && requestedStack == "":
		state.findings = append(state.findings, Finding{
			RuleID:   RuleStackAmbiguous,
			Severity: "error",
			File:     ".",
			Line:     1,
			Message:  fmt.Sprintf("multiple stacks detected (%s); specify --stack to choose one", strings.Join(state.stacks, ", ")),
		})
	case requestedStack != "":
		if !stackSet[requestedStack] {
			state.findings = append(state.findings, Finding{
				RuleID:   RuleStackAmbiguous,
				Severity: "error",
				File:     ".",
				Line:     1,
				Message:  fmt.Sprintf("requested stack %q not found in repository (detected: %s)", requestedStack, strings.Join(state.stacks, ", ")),
			})
		} else {
			state.chosenStack = requestedStack
		}
	default:
		state.chosenStack = state.stacks[0]
	}

	extractRepoCommands(state, relFiles, hasGradleWrapper, hasMavenWrapper)
	return state, nil
}

func isInspectableFile(rel, base string) bool {
	if base == "go.mod" || base == "Cargo.toml" || base == "pom.xml" ||
		base == "build.gradle" || base == "build.gradle.kts" ||
		base == "settings.gradle" || base == "settings.gradle.kts" ||
		strings.HasSuffix(base, ".csproj") || strings.HasSuffix(base, ".sln") ||
		base == "Directory.Build.props" || base == "Makefile" || base == "GNUmakefile" ||
		rel == "gradlew" || rel == "mvnw" || base == "AGENTS.md" || base == "CLAUDE.md" {
		return true
	}
	if strings.HasPrefix(rel, ".github/workflows/") && (strings.HasSuffix(rel, ".yml") || strings.HasSuffix(rel, ".yaml")) {
		return true
	}
	if strings.HasPrefix(rel, "scripts/") && (strings.HasSuffix(rel, ".sh") || strings.HasSuffix(rel, ".go")) {
		return true
	}
	return false
}

var makeTargetRe = regexp.MustCompile(`^([A-Za-z0-9_.-]+)\s*:([^=]|$)`)

func extractRepoCommands(state *repoState, relFiles []string, hasGradleWrapper, hasMavenWrapper bool) {
	addCmd := func(kind, cmd string, ref SourceRef) {
		cmd = strings.TrimSpace(cmd)
		if cmd == "" {
			return
		}
		if _, exists := state.allCommands[cmd]; !exists {
			state.allCommands[cmd] = ref
		}
		for _, existing := range state.commands {
			if existing.Command == cmd {
				return
			}
		}
		state.commands = append(state.commands, CommandFact{
			Kind:    kind,
			Command: cmd,
			Source:  ref,
		})
	}

	// 1. Parse Makefiles for explicit commands and targets.
	for _, rel := range relFiles {
		base := filepath.Base(rel)
		if base != "Makefile" && base != "GNUmakefile" {
			continue
		}
		lines := state.fileLines[rel]
		currentTarget := ""
		for idx, rawLine := range lines {
			lineNum := idx + 1
			trimmed := strings.TrimSpace(rawLine)
			if trimmed == "" || strings.HasPrefix(trimmed, "#") {
				continue
			}
			if m := makeTargetRe.FindStringSubmatch(rawLine); m != nil && !strings.HasPrefix(rawLine, "\t") {
				target := m[1]
				if !strings.HasPrefix(target, ".") {
					currentTarget = target
					kind := classifyKind(target)
					addCmd(kind, "make "+target, SourceRef{File: rel, Line: lineNum})
				}
				continue
			}
			if strings.HasPrefix(rawLine, "\t") || strings.HasPrefix(rawLine, "  ") {
				recipe := strings.TrimSpace(strings.TrimPrefix(trimmed, "@"))
				if isRecognizedToolCommand(recipe) {
					kind := classifyKind(currentTarget + " " + recipe)
					addCmd(kind, recipe, SourceRef{File: rel, Line: lineNum})
				}
			}
		}
	}

	// 2. Parse CI workflow files.
	for _, rel := range relFiles {
		if !strings.HasPrefix(rel, ".github/workflows/") {
			continue
		}
		lines := state.fileLines[rel]
		for idx, rawLine := range lines {
			lineNum := idx + 1
			trimmed := strings.TrimSpace(rawLine)
			if strings.HasPrefix(trimmed, "#") || trimmed == "" {
				continue
			}
			cmd := extractCIRunCommand(trimmed)
			if cmd != "" && isRecognizedToolCommand(cmd) {
				addCmd(classifyKind(cmd), cmd, SourceRef{File: rel, Line: lineNum})
			}
		}
	}

	// 3. Parse scripts/
	for _, rel := range relFiles {
		if !strings.HasPrefix(rel, "scripts/") {
			continue
		}
		lines := state.fileLines[rel]
		for idx, rawLine := range lines {
			lineNum := idx + 1
			trimmed := strings.TrimSpace(rawLine)
			if isRecognizedToolCommand(trimmed) {
				addCmd(classifyKind(trimmed), trimmed, SourceRef{File: rel, Line: lineNum})
			}
		}
	}

	// 4. Derive canonical manifest-backed commands for the detected stack(s).
	for _, m := range state.manifests {
		base := filepath.Base(m.File)
		switch {
		case base == "go.mod":
			if state.chosenStack == "" || state.chosenStack == StackGo {
				addCmd("build", "go build ./...", m)
				addCmd("test", "go test ./...", m)
				addCmd("lint", "go vet ./...", m)
			}
		case base == "Cargo.toml":
			if state.chosenStack == "" || state.chosenStack == StackRust {
				addCmd("build", "cargo build", m)
				addCmd("test", "cargo test", m)
			}
		case base == "build.gradle" || base == "build.gradle.kts" || base == "settings.gradle" || base == "settings.gradle.kts":
			if state.chosenStack == "" || state.chosenStack == StackJVM {
				if hasGradleWrapper {
					wrapRef := SourceRef{File: "gradlew", Line: 1}
					addCmd("build", "./gradlew build", wrapRef)
					addCmd("test", "./gradlew test", wrapRef)
					addCmd("lint", "./gradlew check", wrapRef)
				} else {
					addCmd("build", "gradle build", m)
					addCmd("test", "gradle test", m)
					addCmd("lint", "gradle check", m)
				}
			}
		case base == "pom.xml":
			if state.chosenStack == "" || state.chosenStack == StackJVM {
				if hasMavenWrapper {
					wrapRef := SourceRef{File: "mvnw", Line: 1}
					addCmd("build", "./mvnw compile", wrapRef)
					addCmd("test", "./mvnw test", wrapRef)
				} else {
					addCmd("build", "mvn compile", m)
					addCmd("test", "mvn test", m)
				}
			}
		case strings.HasSuffix(base, ".csproj") || strings.HasSuffix(base, ".sln") || base == "Directory.Build.props":
			if state.chosenStack == "" || state.chosenStack == StackDotNet {
				addCmd("build", "dotnet build", m)
				addCmd("test", "dotnet test", m)
			}
		}
	}
}

func extractCIRunCommand(trimmed string) string {
	lower := strings.ToLower(trimmed)
	if strings.HasPrefix(lower, "- run:") {
		val := strings.TrimSpace(trimmed[len("- run:"):])
		val = strings.Trim(val, `"'`)
		if val != "|" && val != ">" {
			return val
		}
		return ""
	}
	if strings.HasPrefix(lower, "run:") {
		val := strings.TrimSpace(trimmed[len("run:"):])
		val = strings.Trim(val, `"'`)
		if val != "|" && val != ">" {
			return val
		}
		return ""
	}
	if isRecognizedToolCommand(trimmed) {
		return trimmed
	}
	return ""
}

func isRecognizedToolCommand(cmd string) bool {
	prefixes := []string{
		"go build", "go test", "go vet", "go run", "golangci-lint",
		"cargo build", "cargo test", "cargo clippy", "cargo fmt", "cargo check",
		"./gradlew", "gradle ", "./mvnw", "mvn ",
		"dotnet build", "dotnet test", "dotnet format", "dotnet restore",
		"make ",
	}
	for _, p := range prefixes {
		if cmd == strings.TrimSpace(p) || strings.HasPrefix(cmd, p) {
			return true
		}
	}
	return false
}

func classifyKind(text string) string {
	lower := strings.ToLower(text)
	switch {
	case strings.Contains(lower, "lint") || strings.Contains(lower, "clippy") || strings.Contains(lower, "vet") || strings.Contains(lower, "fmt") || strings.Contains(lower, "format") || strings.Contains(lower, "check"):
		return "lint"
	case strings.Contains(lower, "test"):
		return "test"
	default:
		return "build"
	}
}

func renderAgentsMD(state *repoState) string {
	var b strings.Builder
	primaryManifest := SourceRef{File: "go.mod", Line: 1}
	if len(state.manifests) > 0 {
		primaryManifest = state.manifests[0]
	}

	b.WriteString(fmt.Sprintf("# AGENTS.md <!-- source: %s -->\n", primaryManifest.String()))
	b.WriteString(fmt.Sprintf("- Stack: `%s` <!-- source: %s -->\n", state.chosenStack, primaryManifest.String()))

	for _, m := range state.manifests {
		b.WriteString(fmt.Sprintf("- Manifest: `%s` <!-- source: %s -->\n", m.File, m.String()))
	}

	b.WriteString(fmt.Sprintf("## Commands <!-- source: %s -->\n", primaryManifest.String()))
	for _, c := range state.commands {
		b.WriteString(fmt.Sprintf("- %s: `%s` <!-- source: %s -->\n", titleKind(c.Kind), c.Command, c.Source.String()))
	}
	return b.String()
}

func titleKind(kind string) string {
	switch kind {
	case "build":
		return "Build"
	case "test":
		return "Test"
	case "lint":
		return "Lint"
	default:
		return "Command"
	}
}

func resolveAgentsFile(cleanRepo, requested string) (string, string, error) {
	if requested != "" {
		full := requested
		rel := requested
		if !filepath.IsAbs(requested) {
			full = filepath.Join(cleanRepo, requested)
		} else if r, err := filepath.Rel(cleanRepo, requested); err == nil {
			rel = r
		}
		if _, err := os.Stat(full); err != nil {
			return "", "", newError(ErrCodeUsage, fmt.Sprintf("cannot find target file %q", requested), ErrUsage)
		}
		return filepath.ToSlash(rel), full, nil
	}
	for _, candidate := range []string{"AGENTS.md", "CLAUDE.md"} {
		full := filepath.Join(cleanRepo, candidate)
		if info, err := os.Stat(full); err == nil && !info.IsDir() {
			return candidate, full, nil
		}
	}
	return "", "", newError(ErrCodeUsage, "neither AGENTS.md nor CLAUDE.md found in repository", ErrUsage)
}

var (
	sourceCommentRe = regexp.MustCompile(`(?:<!--\s*source:\s*([^>\s]+?):(\d+)\s*-->|\(source:\s*([^)\s]+?):(\d+)\))`)
	inlineCodeRe    = regexp.MustCompile("`([^`]+)`")
)

var genericPhrases = []string{
	"write clean code",
	"follow best practices",
	"keep it simple",
	"write maintainable code",
	"adhere to solid principles",
	"always write unit tests for everything",
	"use meaningful variable names",
}

var unsafePatterns = []string{
	"curl ",
	"wget ",
	"rm -rf",
	"git push --force",
	"git reset --hard",
	"docker system prune",
	"DROP DATABASE",
	"drop database",
	"nc ",
	"ssh ",
}

func verifyAgentsContent(fileRel, content string, maxLines int, state *repoState) []Finding {
	var findings []Finding
	lines := splitLines(content)

	if len(lines) > maxLines {
		findings = append(findings, Finding{
			RuleID:   RuleMaxLinesExceeded,
			Severity: "error",
			File:     fileRel,
			Line:     maxLines + 1,
			Message:  fmt.Sprintf("file has %d lines, exceeding max limit of %d", len(lines), maxLines),
		})
	}

	inCodeBlock := false
	for idx, rawLine := range lines {
		lineNum := idx + 1
		trimmed := strings.TrimSpace(rawLine)
		if trimmed == "" {
			continue
		}
		if strings.HasPrefix(trimmed, "```") {
			inCodeBlock = !inCodeBlock
			continue
		}

		// Check SK024-R03: generic filler.
		lowerLine := strings.ToLower(trimmed)
		for _, phrase := range genericPhrases {
			if strings.Contains(lowerLine, phrase) {
				findings = append(findings, Finding{
					RuleID:   RuleGenericFiller,
					Severity: "error",
					File:     fileRel,
					Line:     lineNum,
					Message:  fmt.Sprintf("generic filler phrase detected: %q", phrase),
				})
				break
			}
		}

		// Check SK024-R06: network or destructive command without [UNSAFE: CONFIRMED] marker.
		for _, pat := range unsafePatterns {
			if strings.Contains(rawLine, pat) && !strings.Contains(rawLine, "[UNSAFE: CONFIRMED]") {
				findings = append(findings, Finding{
					RuleID:   RuleUnsafeCommand,
					Severity: "error",
					File:     fileRel,
					Line:     lineNum,
					Message:  fmt.Sprintf("network or destructive command pattern %q included without [UNSAFE: CONFIRMED] marker", strings.TrimSpace(pat)),
				})
				break
			}
		}

		// Check SK024-R02: every non-empty line outside fence markers must carry a verifiable source.
		srcFile, srcLine, hasSource := parseSourceAnnotation(rawLine)
		if !hasSource {
			findings = append(findings, Finding{
				RuleID:   RuleMissingSource,
				Severity: "error",
				File:     fileRel,
				Line:     lineNum,
				Message:  "line is missing a verifiable source reference (expected <!-- source: file:line -->)",
			})
		} else if !sourceExistsInRepo(state, srcFile, srcLine) {
			findings = append(findings, Finding{
				RuleID:   RuleMissingSource,
				Severity: "error",
				File:     fileRel,
				Line:     lineNum,
				Message:  fmt.Sprintf("referenced source %s:%d does not exist in repository", srcFile, srcLine),
			})
		}

		// Check SK024-R01: commands referenced on this line must exist in manifests, Makefile, or CI.
		candidates := extractCandidateCommands(rawLine, inCodeBlock)
		for _, cmd := range candidates {
			if !commandExistsInRepo(cmd, state) {
				findings = append(findings, Finding{
					RuleID:   RuleUnverifiedCommand,
					Severity: "error",
					File:     fileRel,
					Line:     lineNum,
					Message:  fmt.Sprintf("command %q was not found in repository manifests, Makefile, or CI", cmd),
				})
			}
		}
	}

	return findings
}

func parseSourceAnnotation(line string) (string, int, bool) {
	m := sourceCommentRe.FindStringSubmatch(line)
	if m == nil {
		return "", 0, false
	}
	file := m[1]
	numStr := m[2]
	if file == "" {
		file = m[3]
		numStr = m[4]
	}
	var lineNum int
	for i := 0; i < len(numStr); i++ {
		lineNum = lineNum*10 + int(numStr[i]-'0')
	}
	if file == "" || lineNum < 1 {
		return "", 0, false
	}
	return filepath.ToSlash(file), lineNum, true
}

func sourceExistsInRepo(state *repoState, relFile string, lineNum int) bool {
	if lines, ok := state.fileLines[relFile]; ok {
		return lineNum >= 1 && lineNum <= len(lines)
	}
	full := filepath.Join(state.root, filepath.FromSlash(relFile))
	data, err := readBoundedFile(full)
	if err != nil {
		return false
	}
	lines := splitLines(string(data))
	state.fileLines[relFile] = lines
	return lineNum >= 1 && lineNum <= len(lines)
}

func extractCandidateCommands(rawLine string, inCodeBlock bool) []string {
	var out []string
	if inCodeBlock {
		cleaned := sourceCommentRe.ReplaceAllString(rawLine, "")
		cleaned = strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(cleaned), "$"))
		if looksLikeShellCommand(cleaned) {
			out = append(out, cleaned)
		}
		return out
	}
	matches := inlineCodeRe.FindAllStringSubmatch(rawLine, -1)
	for _, m := range matches {
		candidate := strings.TrimSpace(m[1])
		if looksLikeShellCommand(candidate) {
			out = append(out, candidate)
		}
	}
	return out
}

func looksLikeShellCommand(s string) bool {
	if s == "" || !strings.Contains(s, " ") {
		return false
	}
	first := strings.Fields(s)[0]
	cmdStarters := map[string]bool{
		"go": true, "cargo": true, "mvn": true, "./mvnw": true,
		"gradle": true, "./gradlew": true, "dotnet": true, "make": true,
		"npm": true, "yarn": true, "pnpm": true, "pytest": true,
		"golangci-lint": true, "rustup": true, "bazel": true, "cmake": true,
	}
	return cmdStarters[first]
}

func commandExistsInRepo(cmd string, state *repoState) bool {
	if _, ok := state.allCommands[cmd]; ok {
		return true
	}
	for rel, lines := range state.fileLines {
		if rel == "AGENTS.md" || rel == "CLAUDE.md" {
			continue
		}
		for _, l := range lines {
			if strings.Contains(l, cmd) {
				return true
			}
		}
	}
	return false
}

func splitLines(s string) []string {
	if s == "" {
		return nil
	}
	s = strings.ReplaceAll(s, "\r\n", "\n")
	s = strings.TrimSuffix(s, "\n")
	if s == "" {
		return nil
	}
	return strings.Split(s, "\n")
}

func sortFindings(findings []Finding) {
	sort.Slice(findings, func(i, j int) bool {
		if findings[i].File != findings[j].File {
			return findings[i].File < findings[j].File
		}
		if findings[i].Line != findings[j].Line {
			return findings[i].Line < findings[j].Line
		}
		if findings[i].RuleID != findings[j].RuleID {
			return findings[i].RuleID < findings[j].RuleID
		}
		return findings[i].Message < findings[j].Message
	})
}

// RunCLI executes the command-line interface (`detect`, `gen`, `verify`) and returns
// exit code 0 (no findings), 1 (findings reported), or 2 (usage/input error).
func RunCLI(args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		printUsage(stderr)
		return 2
	}

	sub := args[0]
	if sub == "-h" || sub == "--help" || sub == "help" {
		printUsage(stdout)
		return 0
	}

	switch sub {
	case "detect", "gen", "verify":
	default:
		fmt.Fprintf(stderr, "unknown subcommand %q\n", sub)
		printUsage(stderr)
		return 2
	}

	opts := Options{MaxLines: DefaultMaxLines}
	format := "json"
	var positional []string

	rest := args[1:]
	for i := 0; i < len(rest); i++ {
		arg := rest[i]
		switch {
		case arg == "--format":
			if i+1 >= len(rest) {
				fmt.Fprintln(stderr, "missing value for --format")
				return 2
			}
			i++
			format = rest[i]
		case strings.HasPrefix(arg, "--format="):
			format = strings.TrimPrefix(arg, "--format=")
		case arg == "--stack":
			if i+1 >= len(rest) {
				fmt.Fprintln(stderr, "missing value for --stack")
				return 2
			}
			i++
			opts.Stack = rest[i]
		case strings.HasPrefix(arg, "--stack="):
			opts.Stack = strings.TrimPrefix(arg, "--stack=")
		case arg == "--max-lines":
			if i+1 >= len(rest) {
				fmt.Fprintln(stderr, "missing value for --max-lines")
				return 2
			}
			i++
			n, err := parsePositiveInt(rest[i])
			if err != nil {
				fmt.Fprintf(stderr, "invalid --max-lines value %q\n", rest[i])
				return 2
			}
			opts.MaxLines = n
		case strings.HasPrefix(arg, "--max-lines="):
			val := strings.TrimPrefix(arg, "--max-lines=")
			n, err := parsePositiveInt(val)
			if err != nil {
				fmt.Fprintf(stderr, "invalid --max-lines value %q\n", val)
				return 2
			}
			opts.MaxLines = n
		case arg == "--out":
			if i+1 >= len(rest) {
				fmt.Fprintln(stderr, "missing value for --out")
				return 2
			}
			i++
			opts.OutFile = rest[i]
		case strings.HasPrefix(arg, "--out="):
			opts.OutFile = strings.TrimPrefix(arg, "--out=")
		case arg == "--file":
			if i+1 >= len(rest) {
				fmt.Fprintln(stderr, "missing value for --file")
				return 2
			}
			i++
			opts.File = rest[i]
		case strings.HasPrefix(arg, "--file="):
			opts.File = strings.TrimPrefix(arg, "--file=")
		case strings.HasPrefix(arg, "-"):
			fmt.Fprintf(stderr, "unknown flag %q\n", arg)
			return 2
		default:
			positional = append(positional, arg)
		}
	}

	if len(positional) != 1 {
		fmt.Fprintln(stderr, "expected exactly one <repo> path argument")
		return 2
	}
	repoPath := positional[0]

	var (
		rep *Report
		err error
	)
	switch sub {
	case "detect":
		rep, err = Detect(repoPath, opts)
	case "gen":
		rep, err = Generate(repoPath, opts)
	case "verify":
		rep, err = Verify(repoPath, opts)
	}
	if err != nil {
		fmt.Fprintln(stderr, err.Error())
		return 2
	}

	rendered, err := FormatReport(rep, format)
	if err != nil {
		fmt.Fprintln(stderr, err.Error())
		return 2
	}
	fmt.Fprint(stdout, rendered)
	if len(rep.Findings) > 0 {
		return 1
	}
	return 0
}

func parsePositiveInt(s string) (int, error) {
	if s == "" {
		return 0, errors.New("empty")
	}
	n := 0
	for i := 0; i < len(s); i++ {
		if s[i] < '0' || s[i] > '9' {
			return 0, errors.New("not a positive integer")
		}
		n = n*10 + int(s[i]-'0')
	}
	if n < 1 {
		return 0, errors.New("must be >= 1")
	}
	return n, nil
}

func printUsage(w io.Writer) {
	fmt.Fprintln(w, "Usage:")
	fmt.Fprintln(w, "  amd detect <repo> [--stack go|rust|jvm|dotnet] [--format json|md]")
	fmt.Fprintln(w, "  amd gen <repo> [--max-lines 40] [--out AGENTS.md] [--stack go|rust|jvm|dotnet] [--format json|md]")
	fmt.Fprintln(w, "  amd verify <repo> [--file AGENTS.md] [--max-lines 40] [--stack go|rust|jvm|dotnet] [--format json|md]")
}
