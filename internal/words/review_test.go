package words

import (
	"reflect"
	"strings"
	"testing"
)

func TestReuseWithinBudget(t *testing.T) {
	var b Budget
	for _, pair := range [][2]string{
		{"old " + strings.Repeat("x ", 256) + "a", "new " + strings.Repeat("x ", 243) + "b"},
		{"one three four", "two three five"},
		{"new long text", "old short text"},
		{"old long text", "new"},
		{"new", "old short text"},
		{"one two three four", "two five four six"},
		{"old " + strings.Repeat("x ", 256) + "a", "new " + strings.Repeat("x ", 243) + "b"},
	} {
		fresh := Budget{spent: b.spent}
		got, want := b.DiffParts(pair[0], pair[1]), fresh.DiffParts(pair[0], pair[1])
		if !reflect.DeepEqual(got, want) || b.spent != fresh.spent {
			t.Fatal("previous comparison changed edits or budget")
		}
	}
}
