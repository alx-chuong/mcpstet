package words

import (
	"math/rand/v2"
	"strings"
	"testing"
)

// At equal tokens the caller consumes both. At unequal tokens every
// deletion, including each tie, must match the old suffix table.
func TestPackedDeletions(t *testing.T) {
	rng := rand.New(rand.NewPCG(12, 37))
	tokens := func(n int) []string {
		values := []string{"a", "b", " ", "a", " ", "a", "\t", "\r\n", "\xff", "中"}
		out := make([]string, n)
		for i := range out {
			out[i] = values[rng.IntN(len(values))]
		}
		return out
	}
	for _, rows := range []int{1, 2, 31, 63, 64, 65, 127, 128, 129, 255, 256, 257, 511, 512, 513, 1999} {
		for _, cols := range []int{1, 2, 63, 64, 65, 257, 511, 1999} {
			a, b := tokens(rows), tokens(cols)
			b[cols/2] = "absent"
			drop := new(workspace).packedDeletions(a, b)
			next, row := make([]int, cols+1), make([]int, cols+1)
			for i := rows - 1; i >= 0; i-- {
				for j := cols - 1; j >= 0; j-- {
					if a[i] == b[j] {
						row[j] = next[j+1] + 1
						continue
					}
					row[j] = max(next[j], row[j+1])
					if got, want := drop(i, j), next[j] >= row[j+1]; got != want {
						t.Fatalf("%d x %d at %d,%d: drop = %v, want %v", rows, cols, i, j, got, want)
					}
				}
				row, next = next, row
			}
		}
	}
}

func TestPackedBudget(t *testing.T) {
	for _, n := range []int{256, 1000, 1001} {
		// Each text has 2*n-1 tokens. Equal spaces tie between changes.
		before := "left " + strings.Repeat("\xff\t", n-2) + "old"
		after := "right " + strings.Repeat("other\t", n-2) + "new"
		need := 4 * n * n
		for _, left := range []int{need - 1, need, maxTotal} {
			b := Budget{spent: maxTotal - left}
			edits := b.Diff(before, after)
			want := maxTotal - left
			if need <= left && need <= maxCells {
				want += need
			}
			if b.spent != want || apply(before, after, edits) != after {
				t.Fatalf("n=%d left=%d spent %d, want %d or text changed", n, left, b.spent, want)
			}
		}
	}
}
