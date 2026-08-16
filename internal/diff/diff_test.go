package diff

import (
	"reflect"
	"testing"
)

func TestDiff_Equal(t *testing.T) {
	a := []string{"x", "y", "z"}
	edits := Diff(a, a)
	if len(edits) != 3 {
		t.Fatalf("want 3 equal edits, got %d", len(edits))
	}
	for _, e := range edits {
		if e.Op != Equal {
			t.Fatalf("expected Equal, got %c", e.Op)
		}
	}
}

func TestDiff_InsertDelete(t *testing.T) {
	a := []string{"a", "b", "c"}
	b := []string{"a", "X", "c"}
	edits := Diff(a, b)
	want := []Edit{
		{Equal, "a", 1, 1},
		{Delete, "b", 2, 0},
		{Insert, "X", 0, 2},
		{Equal, "c", 3, 3},
	}
	if !reflect.DeepEqual(edits, want) {
		t.Fatalf("diff mismatch:\n got %+v\nwant %+v", edits, want)
	}
}

func TestDiff_Subsequence(t *testing.T) {
	a := []string{"a", "b", "c", "d", "e"}
	b := []string{"a", "c", "e", "f"}
	edits := Diff(a, b)
	var dels, ins int
	for _, e := range edits {
		if e.Op == Delete {
			dels++
		}
		if e.Op == Insert {
			ins++
		}
	}
	if dels != 2 || ins != 1 {
		t.Fatalf("want 2 deletes and 1 insert, got %d/%d", dels, ins)
	}
}
