package agentsmdbystack

import (
	"errors"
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
