package patch

import (
	"reflect"
	"testing"

	"doc-diff/internal/diff"
)

func TestApply_RoundTrip(t *testing.T) {
	a := []string{"a", "b", "c", "d"}
	b := []string{"a", "X", "c", "Y", "d"}
	edits := diff.Diff(a, b)
	got, err := Apply(a, edits)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !reflect.DeepEqual(got, b) {
		t.Fatalf("round-trip mismatch: got %v want %v", got, b)
	}
}

func TestApply_ContentMismatch(t *testing.T) {
	a := []string{"a", "b"}
	edits := []diff.Edit{{Op: diff.Equal, Text: "Z", A: 1, B: 1}}
	_, err := Apply(a, edits)
	if err == nil {
		t.Fatal("expected content mismatch error")
	}
}

func TestApply_BadOp(t *testing.T) {
	_, err := Apply([]string{"a"}, []diff.Edit{{Op: diff.Op('?'), Text: "a", A: 1, B: 1}})
	if err == nil {
		t.Fatal("expected unknown-op error")
	}
}
