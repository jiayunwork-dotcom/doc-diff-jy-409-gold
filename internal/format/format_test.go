package format

import (
	"strings"
	"testing"

	"doc-diff/internal/diff"
)

func TestRenderUnified_Basic(t *testing.T) {
	a := []string{"a", "b", "c"}
	b := []string{"a", "X", "c"}
	edits := diff.Diff(a, b)
	out, err := RenderUnified(edits, 1)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !strings.Contains(out, "- b") || !strings.Contains(out, "+ X") {
		t.Fatalf("missing change lines:\n%s", out)
	}
	if !strings.Contains(out, "  a") {
		t.Fatalf("missing context line:\n%s", out)
	}
}

func TestRenderUnified_NegativeCtx(t *testing.T) {
	_, err := RenderUnified(nil, -1)
	if err == nil {
		t.Fatal("expected error for negative context")
	}
}
