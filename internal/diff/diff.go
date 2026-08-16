package diff

// Op is the kind of an edit operation.
type Op byte

const (
	Equal  Op = ' '
	Delete Op = '-'
	Insert Op = '+'
)

// Edit is a single step of an edit script.
type Edit struct {
	Op   Op
	Text string
	A, B int // 1-based line numbers in old/new (0 when absent)
}

// Diff returns a minimal edit script turning a into b using a longest common
// subsequence. Nil slices are treated as empty.
func Diff(a, b []string) []Edit {
	n, m := len(a), len(b)
	if n == 0 && m == 0 {
		return nil
	}
	lcs := make([][]int, n+1)
	for i := range lcs {
		lcs[i] = make([]int, m+1)
	}
	for i := n - 1; i >= 0; i-- {
		for j := m - 1; j >= 0; j-- {
			if a[i] == b[j] {
				lcs[i][j] = lcs[i+1][j+1] + 1
			} else if lcs[i+1][j] >= lcs[i][j+1] {
				lcs[i][j] = lcs[i+1][j]
			} else {
				lcs[i][j] = lcs[i][j+1]
			}
		}
	}
	var edits []Edit
	i, j := 0, 0
	for i < n && j < m {
		if a[i] == b[j] {
			edits = append(edits, Edit{Equal, a[i], i + 1, j + 1})
			i++
			j++
		} else if lcs[i+1][j] >= lcs[i][j+1] {
			edits = append(edits, Edit{Delete, a[i], i + 1, 0})
			i++
		} else {
			edits = append(edits, Edit{Insert, b[j], 0, j + 1})
			j++
		}
	}
	for ; i < n; i++ {
		edits = append(edits, Edit{Delete, a[i], i + 1, 0})
	}
	for ; j < m; j++ {
		edits = append(edits, Edit{Insert, b[j], 0, j + 1})
	}
	return edits
}
