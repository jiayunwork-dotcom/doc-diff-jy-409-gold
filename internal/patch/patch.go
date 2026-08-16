package patch

import (
	"fmt"

	"doc-diff/internal/diff"
)

// Apply replays an edit script produced by diff.Diff against the original
// slice a, returning the resulting text. It errors if the script does not
// match a (content or length mismatch), which surfaces corrupted patches.
func Apply(a []string, edits []diff.Edit) ([]string, error) {
	out := make([]string, 0, len(a))
	i := 0
	for _, e := range edits {
		switch e.Op {
		case diff.Equal:
			if i >= len(a) {
				return nil, fmt.Errorf("apply: equal past end at line %d", e.A)
			}
			out = append(out, e.Text)
			i++
		case diff.Delete:
			if i >= len(a) {
				return nil, fmt.Errorf("apply: delete past end at line %d", e.A)
			}
			if a[i] != e.Text {
				return nil, fmt.Errorf("apply: delete mismatch at line %d", e.A)
			}
			i++
		case diff.Insert:
			out = append(out, e.Text)
		default:
			return nil, fmt.Errorf("apply: unknown op %c", e.Op)
		}
	}
	return out, nil
}
