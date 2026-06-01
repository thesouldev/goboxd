package judge

import "testing"

func TestCompare(t *testing.T) {
	if got := Compare("ok", "ok"); got != StatusAccepted {
		t.Fatalf("expected accepted, got %s", got)
	}
	if got := Compare("ok\n", "ok"); got != StatusOutputWhitespaceMismatch {
		t.Fatalf("expected whitespace mismatch, got %s", got)
	}
	if got := Compare("no", "yes"); got != StatusWrongOutput {
		t.Fatalf("expected wrong_output, got %s", got)
	}
}
