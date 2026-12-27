package audit

import (
	"cmp"
	"encoding/json/jsontext"
	"slices"
	"strings"

	"github.com/alx-chuong/mcpstet/internal/catalog"
)

// minRepeat is the shortest line, in bytes, that counts as text that repeats.
// Below it are words such as the name of an input, which every tool needs.
const minRepeat = 40

// Size is how much text a server gives an AI.
type Size struct {
	// Bytes is everything, Instructions the instructions, and Tools each tool
	// in the order of the list.
	Bytes, Instructions int
	Tools               []int
	// Repeated are lines that several tools have, the most costly first.
	Repeated []Repeat
}

// Repeat is a line that several tools have.
type Repeat struct {
	Text  string
	Tools int
	// Extra is what it takes beyond the first time.
	Extra int
}

// Tokens is an estimate. A model has its own way to count them.
func Tokens(bytes int) int { return (bytes + 3) / 4 }

// Measure counts a tool list as the server gives it. An app can leave parts
// of it out of what the AI gets.
func Measure(list *catalog.Catalog) Size {
	s := Size{Instructions: len(list.Instructions), Bytes: len(list.Instructions)}
	type use struct{ times, tools, last int }
	uses := map[string]*use{}
	for i, t := range list.Tools {
		s.Tools = append(s.Tools, len(t.Definition))
		s.Bytes += len(t.Definition)
		catalog.Walk(t.Definition, func(_ []string, v jsontext.Value) {
			if v.Kind() != '"' {
				return
			}
			for line := range strings.Lines(catalog.Text(v)) {
				line = strings.TrimSpace(line)
				if len(line) < minRepeat {
					continue
				}
				u := uses[line]
				if u == nil {
					u = &use{last: -1}
					uses[line] = u
				}
				u.times++
				if u.last != i {
					u.tools, u.last = u.tools+1, i
				}
			}
		})
	}
	for line, u := range uses {
		if u.tools > 1 {
			s.Repeated = append(s.Repeated, Repeat{clean(line, maxLine), u.tools, (u.times - 1) * len(line)})
		}
	}
	slices.SortFunc(s.Repeated, func(a, b Repeat) int {
		return cmp.Or(cmp.Compare(b.Extra, a.Extra), strings.Compare(a.Text, b.Text))
	})
	return s
}
