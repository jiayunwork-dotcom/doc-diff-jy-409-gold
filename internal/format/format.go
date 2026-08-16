package format

import (
	"fmt"
	"strings"

	"doc-diff/internal/diff"
)

// RenderUnified returns a unified-diff view of edits, showing `ctx` lines of
// unchanged context around each change. It errors when ctx is negative.
func RenderUnified(edits []diff.Edit, ctx int) (string, error) {
	if ctx < 0 {
		return "", fmt.Errorf("context must be >= 0")
	}
	var b strings.Builder
	near := make([]bool, len(edits))
	for i, e := range edits {
		if e.Op != diff.Equal {
			for d := -ctx; d <= ctx; d++ {
				k := i + d
				if k >= 0 && k < len(edits) {
					near[k] = true
				}
			}
		}
	}
	hunk := false
	flush := func() {
		if hunk {
			b.WriteString("@@\n")
			hunk = false
		}
	}
	for i, e := range edits {
		if e.Op == diff.Equal {
			if !near[i] {
				flush()
				continue
			}
			if !hunk {
				b.WriteString("@@\n")
				hunk = true
			}
			b.WriteString("  " + e.Text + "\n")
			continue
		}
		if !hunk {
			b.WriteString("@@\n")
			hunk = true
		}
		b.WriteString(string(e.Op) + " " + e.Text + "\n")
	}
	flush()
	return b.String(), nil
}
