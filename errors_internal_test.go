package agentsmdbystack

import (
	"errors"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

func TestErrorTruncatesLongMessages(t *testing.T) {
	long := strings.Repeat("x", 300)
	cause := errors.New("root cause")

	e := newError(ErrCodeIO, long, cause)
	if len(e.Message) != 200 {
		t.Fatalf("newError kept %d chars, want 200", len(e.Message))
	}
	if !errors.Is(e, cause) {
		t.Fatal("newError lost its cause")
	}

	raw := &Error{Code: ErrCodeUsage, Message: long}
	if got := raw.Error(); got != string(ErrCodeUsage)+": "+strings.Repeat("x", 200) {
		t.Fatalf("Error() = %q, want the message cut to 200 chars", got)
	}
}

func TestSortFindingsOrdersByFileLineRuleMessage(t *testing.T) {
	findings := []Finding{
		{RuleID: "R2", File: "b.md", Line: 1, Message: "z"},
		{RuleID: "R1", File: "a.md", Line: 5, Message: "b"},
		{RuleID: "R1", File: "a.md", Line: 5, Message: "a"},
		{RuleID: "R2", File: "a.md", Line: 2, Message: "x"},
		{RuleID: "R1", File: "a.md", Line: 2, Message: "y"},
	}
	sortFindings(findings)
	want := []string{"a.md:2:R1:y", "a.md:2:R2:x", "a.md:5:R1:a", "a.md:5:R1:b", "b.md:1:R2:z"}
	for i, f := range findings {
		got := f.File + ":" + strconv.Itoa(f.Line) + ":" + f.RuleID + ":" + f.Message
		if got != want[i] {
			t.Fatalf("position %d = %s, want %s", i, got, want[i])
		}
	}
}

func TestSourceExistsInRepoReadsAndCachesFiles(t *testing.T) {
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "Makefile.txt"), []byte("a\nb\nc\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	state := &repoState{root: root, fileLines: map[string][]string{}}
	if !sourceExistsInRepo(state, "Makefile.txt", 3) {
		t.Fatal("line 3 should exist")
	}
	if _, ok := state.fileLines["Makefile.txt"]; !ok {
		t.Fatal("file lines were not cached")
	}
	if sourceExistsInRepo(state, "Makefile.txt", 99) {
		t.Fatal("line 99 should not exist (cached path)")
	}
	if sourceExistsInRepo(state, "missing.txt", 1) {
		t.Fatal("a missing file should not count as a source")
	}
}
