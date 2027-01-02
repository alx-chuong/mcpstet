//go:build winhunt

// TestWordLCS is an offline measurement, run as described in
// docs/win-hunt/word-lcs. It never prints the words.
package main

import (
	"encoding/json/v2"
	"fmt"
	"os"
	"reflect"
	"runtime"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/alx-chuong/mcpstet/internal/ability"
	"github.com/alx-chuong/mcpstet/internal/catalog"
	"github.com/alx-chuong/mcpstet/internal/diff"
	"github.com/alx-chuong/mcpstet/internal/words"
)

type sampleWords struct {
	source, index, rows, cols int
	old, new                  string
	long                      bool
}

func wordInputs(t *testing.T) []sampleWords {
	var from source
	if err := json.Unmarshal(snapshot, &from); err != nil {
		t.Fatal(err)
	}
	d, err := load(os.Getenv("HISTOR"), from)
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("loaded %d changes, unread %d", len(d.changes), d.unread)
	read := func(digest string) *catalog.Catalog {
		raw, err := d.list(digest)
		if err != nil {
			return nil
		}
		c, _ := parse(raw)
		return c
	}
	var samples []sampleWords
	var servers, failed, texts, textServers, longCases, longServers, shortServers int
	for _, ch := range d.changes {
		if !ch.latest {
			continue
		}
		servers++
		a, b := read(ch.From), read(ch.To)
		if a == nil || b == nil {
			failed++
			continue
		}
		var short, long, anyText bool
		for i, field := range diff.Compare(a, b).Changes {
			if field.Before.Kind() != '"' || field.After.Kind() != '"' {
				continue
			}
			left, right := catalog.Text(field.Before), catalog.Text(field.After)
			key := field.Path.LastToken()
			if !ability.CountsAsText(key, left) && !ability.CountsAsText(key, right) {
				continue
			}
			texts++
			anyText = true
			x, y := words.Split(left), words.Split(right)
			for len(x) > 0 && len(y) > 0 && x[0] == y[0] {
				x = x[1:]
				y = y[1:]
			}
			for len(x) > 0 && len(y) > 0 && x[len(x)-1] == y[len(y)-1] {
				x = x[:len(x)-1]
				y = y[:len(y)-1]
			}
			size := int64(len(x)+1) * int64(len(y)+1)
			large := len(x) >= 256 && len(y) >= 256 && size >= 262144 && size <= 4_000_000
			if large {
				longCases++
				long = true
			} else if short || size > 4_000_000 {
				continue
			} else {
				short = true
			}
			samples = append(samples, sampleWords{servers, i, len(x), len(y), left, right, large})
		}
		if anyText {
			textServers++
		}
		if long {
			longServers++
		}
		if short {
			shortServers++
		}
	}
	t.Logf("latest=%d failed=%d textServers=%d texts=%d longCases=%d longServers=%d shortServers=%d", servers, failed, textServers, texts, longCases, longServers, shortServers)
	return samples
}

type wordCall func() ([][]words.Edit, int)

// Include cases where reconstruction alone would be insufficient: two
// different alignments can both reproduce the text.
func TestWordLCSEdges(t *testing.T) {
	check := func(ref *reference, b *words.Budget, x, y string) {
		t.Helper()
		want := ref.DiffParts(x, y)
		got := b.DiffParts(x, y)
		if !reflect.DeepEqual(want, got) || int(reflect.ValueOf(*b).FieldByName("spent").Int()) != ref.spent {
			t.Fatalf("edits or spending differ at %d x %d bytes", len(x), len(y))
		}
	}
	for _, n := range []int{0, 1, 31, 32, 33, 63, 64, 65, 255, 256, 257, 999, 1000, 1001, 32770} {
		x := "head \xff\t" + strings.Repeat("a\tb\r\n", n) + "x tail"
		y := "head b\r\n" + strings.Repeat("b\r\na\t", n) + "y tail"
		check(new(reference), new(words.Budget), x, y)
	}
	x := "x " + strings.Repeat("a ", 998) + "t"
	y := "y " + strings.Repeat("b ", 998) + "u"
	ref, b := new(reference), new(words.Budget)
	for range 15 {
		check(ref, b, x, y)
	}
	check(ref, b, "a", "b")
	check(ref, b, x, y)
	check(ref, b, "a x b c d e f", "a y b c d e g")
}

// Calibrate separately from the six measurements. A 100us sample alone
// can be shorter than a Windows timer tick.
func wordTime(f wordCall, n *int, target time.Duration) float64 {
	for {
		start := time.Now()
		for range *n {
			f()
		}
		elapsed := time.Since(start)
		if elapsed >= target {
			return float64(elapsed) / float64(*n)
		}
		*n *= 2
	}
}

func TestWordLCS(t *testing.T) {
	cases := wordInputs(t)
	defer runtime.GOMAXPROCS(runtime.GOMAXPROCS(1))
	runtime.GC()
	file, err := os.Create(os.Getenv("WORD_TIMES"))
	if err != nil {
		t.Fatal(err)
	}
	fmt.Fprintln(file, "source,index,rows,cols,long,stock_ns,scalar_ns,packed_ns")
	var reuse scratch
	for _, c := range cases {
		var packedBudget words.Budget
		calls := []wordCall{
			func() ([][]words.Edit, int) {
				var b reference
				parts := b.DiffParts(c.old, c.new)
				return parts, b.spent
			},
			func() ([][]words.Edit, int) {
				b := reference{fast: &reuse}
				parts := b.DiffParts(c.old, c.new)
				return parts, b.spent
			},
			func() ([][]words.Edit, int) {
				packedBudget = words.Budget{}
				return packedBudget.DiffParts(c.old, c.new), 0
			},
		}
		want, spent := calls[0]()
		for i, call := range calls[1:] {
			got, cost := call()
			if i == 1 {
				cost = int(reflect.ValueOf(packedBudget).FieldByName("spent").Int())
			}
			if cost != spent || !reflect.DeepEqual(got, want) {
				t.Fatalf("different edits or budget on %d/%d", c.source, c.index)
			}
		}
		var ns [3][6]float64
		reps := [3]int{1, 1, 1}
		target := time.Millisecond
		if c.long {
			target = 5 * time.Millisecond
		}
		for i, f := range calls {
			wordTime(f, &reps[i], target)
		}
		for r := range 6 {
			for k := range calls {
				i := (r + k) % len(calls)
				ns[i][r] = wordTime(calls[i], &reps[i], 100*time.Microsecond)
			}
		}
		fmt.Fprintf(file, "%d,%d,%d,%d,%t", c.source, c.index, c.rows, c.cols, c.long)
		for _, times := range ns {
			slices.Sort(times[:])
			fmt.Fprintf(file, ",%.3f", (times[2]+times[3])/2)
		}
		if _, err := fmt.Fprintln(file); err != nil {
			t.Fatal(err)
		}
	}
	if err := file.Close(); err != nil {
		t.Fatal(err)
	}
}

// The scalar challenger interns tokens and keeps compact scratch across
// calls. The LCS length fits in uint16 under the four-million-cell limit.
type scratch struct {
	tokens   map[string]int
	ids      []int
	table    []uint16
	old, new []string
}

// Give the challenger reusable split buffers as well as the DP scratch.
func splitWords(s string, list []string) []string {
	list = list[:0]
	blank := func(b byte) bool { return b == ' ' || b == '\t' || b == '\n' || b == '\r' }
	start := 0
	for i := 1; i < len(s); i++ {
		if blank(s[i]) != blank(s[i-1]) {
			list = append(list, s[start:i])
			start = i
		}
	}
	if start < len(s) {
		list = append(list, s[start:])
	}
	return list
}

func (s *scratch) fill(x, y []string) []uint16 {
	if s.tokens == nil {
		s.tokens = map[string]int{}
	}
	clear(s.tokens)
	s.ids = slices.Grow(s.ids[:0], len(x)+len(y))[:len(x)+len(y)]
	for i, v := range x {
		id := s.tokens[v]
		if id == 0 {
			id = len(s.tokens) + 1
			s.tokens[v] = id
		}
		s.ids[i] = id
	}
	a, b := s.ids[:len(x)], s.ids[len(x):]
	for j, v := range y {
		b[j] = s.tokens[v]
	}
	width := len(b) + 1
	size := (len(a) + 1) * width
	s.table = slices.Grow(s.table[:0], size)[:size]
	clear(s.table[len(a)*width:])
	for i, v := range slices.Backward(a) {
		row := s.table[i*width:][:width]
		next := s.table[(i+1)*width:][:width]
		row[len(b)] = 0
		for j := len(b) - 1; j >= 0; j-- {
			if v == b[j] {
				row[j] = next[j+1] + 1
			} else {
				row[j] = max(next[j], row[j+1])
			}
		}
	}
	return s.table
}

type reference struct {
	spent int
	fast  *scratch
}
type Edit = words.Edit

// Keep the original token offsets, scalar recurrence and traceback from
// edb133d. Both scalar paths use the production splitter and joiner.
const (
	// maxCells bounds the comparison of one pair of texts. Larger edits become
	// one change.
	maxCells = 4_000_000
	// maxTotal bounds it for a whole review, so an export full of long strings
	// cannot stall the review. Once it is spent, every further changed string
	// shows as one change.
	maxTotal = 64_000_000
	// joinGap is how many unchanged tokens may sit between two edits that are
	// still easier to read as one: a space, a word and a space.
	joinGap = 3
)

// DiffParts is Diff with the parts of each edit, which have a few unchanged
// words between them.
func (b *reference) DiffParts(before, after string) [][]Edit {
	var old, new []string
	if b.fast != nil {
		old, new = splitWords(before, b.fast.old), splitWords(after, b.fast.new)
		b.fast.old, b.fast.new = old, new
	} else {
		old, new = words.Split(before), words.Split(after)
	}
	edits := b.diff(old, new)
	// The edits count tokens and are in order, so one pass gives the bytes.
	o, n := offsets{list: old}, offsets{list: new}
	for _, parts := range edits {
		for i, e := range parts {
			parts[i] = Edit{OldStart: o.at(e.OldStart), OldEnd: o.at(e.OldEnd), NewStart: n.at(e.NewStart), NewEnd: n.at(e.NewEnd)}
		}
	}
	return edits
}

// offsets turns growing token positions into byte positions.
type offsets struct {
	list        []string
	token, byte int
}

func (o *offsets) at(token int) int {
	for ; o.token < token; o.token++ {
		o.byte += len(o.list[o.token])
	}
	return o.byte
}

// diff compares two token lists and returns the parts of each edit in tokens.
func (b *reference) diff(before, after []string) [][]Edit {
	start := 0
	for start < len(before) && start < len(after) && before[start] == after[start] {
		start++
	}
	oldEnd, newEnd := len(before), len(after)
	for oldEnd > start && newEnd > start && before[oldEnd-1] == after[newEnd-1] {
		oldEnd--
		newEnd--
	}
	if start == oldEnd && start == newEnd {
		return nil
	}
	rows, cols := oldEnd-start, newEnd-start
	// In 64 bits, because the product overflows a 32-bit int.
	need := int64(rows+1) * int64(cols+1)
	if rows == 0 || cols == 0 || need > maxCells || need > int64(maxTotal-b.spent) {
		return [][]Edit{{{OldStart: start, OldEnd: oldEnd, NewStart: start, NewEnd: newEnd}}}
	}
	b.spent += int(need)

	// common[i][j] is the longest common subsequence of before[i:] and after[j:].
	width := cols + 1
	var common []int32
	var compact []uint16
	if b.fast != nil {
		compact = b.fast.fill(before[start:oldEnd], after[start:newEnd])
	} else {
		common = make([]int32, (rows+1)*width)
		for i := rows - 1; i >= 0; i-- {
			for j := cols - 1; j >= 0; j-- {
				if before[start+i] == after[start+j] {
					common[i*width+j] = common[(i+1)*width+j+1] + 1
				} else {
					common[i*width+j] = max(common[(i+1)*width+j], common[i*width+j+1])
				}
			}
		}

	}
	var edits [][]Edit
	for i, j := 0, 0; i < rows || j < cols; {
		if i < rows && j < cols && before[start+i] == after[start+j] {
			i++
			j++
			continue
		}
		e := Edit{OldStart: start + i, OldEnd: start + i, NewStart: start + j, NewEnd: start + j}
		for i < rows || j < cols {
			if i < rows && j < cols && before[start+i] == after[start+j] {
				break
			}
			if j == cols || i < rows && (compact == nil && common[(i+1)*width+j] >= common[i*width+j+1] || compact != nil && compact[(i+1)*width+j] >= compact[i*width+j+1]) {
				i++
			} else {
				j++
			}
		}
		e.OldEnd, e.NewEnd = start+i, start+j
		if n := len(edits); n > 0 && e.OldStart-words.Joined(edits[n-1]).OldEnd <= joinGap {
			edits[n-1] = append(edits[n-1], e)
		} else {
			edits = append(edits, []Edit{e})
		}
	}
	return edits
}
