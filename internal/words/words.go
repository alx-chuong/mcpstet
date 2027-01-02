// Package words compares two texts word by word. It does no I/O.
package words

import (
	"math/bits"
	"slices"
	"sync"
)

// Edit is one changed stretch, as byte ranges in the two texts.
type Edit struct{ OldStart, OldEnd, NewStart, NewEnd int }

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

// Budget limits the comparisons of one review. The zero value is a full one.
type Budget struct{ spent int }

// Diff finds the changed stretches between two texts, in order. It returns
// none if the texts are equal, and one that covers the whole changed stretch
// when a comparison would cost more than the budget has left.
func (b *Budget) Diff(before, after string) []Edit {
	var edits []Edit
	for _, parts := range b.DiffParts(before, after) {
		edits = append(edits, Joined(parts))
	}
	return edits
}

// DiffParts is Diff with the parts of each edit, which have a few unchanged
// words between them.
func (b *Budget) DiffParts(before, after string) [][]Edit {
	var work *workspace
	var old, new []string
	if len(before) >= packedMin && len(after) >= packedMin {
		work = buffers.Get().(*workspace)
		old, new = split(before, work.old[:0]), split(after, work.new[:0])
		work.old, work.new = old, new
		defer work.release()
	} else {
		old, new = Split(before), Split(after)
	}
	edits := b.diff(old, new, work)
	// The edits count tokens and are in order, so one pass gives the bytes.
	o, n := offsets{list: old}, offsets{list: new}
	for _, parts := range edits {
		for i, e := range parts {
			parts[i] = Edit{o.at(e.OldStart), o.at(e.OldEnd), n.at(e.NewStart), n.at(e.NewEnd)}
		}
	}
	return edits
}

// Joined is the edit from the first part to the last.
func Joined(parts []Edit) Edit {
	first, last := parts[0], parts[len(parts)-1]
	return Edit{first.OldStart, last.OldEnd, first.NewStart, last.NewEnd}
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

// Split cuts text into alternating words and blank runs.
func Split(s string) []string { return split(s, nil) }

func split(s string, out []string) []string {
	start := 0
	for i := 1; i < len(s); i++ {
		if isBlank(s[i]) != isBlank(s[i-1]) {
			out = append(out, s[start:i])
			start = i
		}
	}
	if start < len(s) {
		out = append(out, s[start:])
	}
	return out
}

func isBlank(c byte) bool { return c == ' ' || c == '\t' || c == '\n' || c == '\r' }

// diff compares two token lists and returns the parts of each edit in tokens.
func (b *Budget) diff(before, after []string, work *workspace) [][]Edit {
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
		return [][]Edit{{{start, oldEnd, start, newEnd}}}
	}
	b.spent += int(need)
	// For unequal tokens, drop the old token whenever that preserves the
	// longest common subsequence (LCS), including ties. Pack only large
	// comparisons where the masks repay their setup cost.
	var packed func(i, j int) bool
	var common []int32
	width := cols + 1
	if rows >= packedMin && cols >= packedMin && need >= 1<<18 {
		packed = work.packedDeletions(before[start:oldEnd], after[start:newEnd])
	} else {
		common = lengths(before[start:oldEnd], after[start:newEnd])
	}
	drop := func(i, j int) bool {
		if packed != nil {
			return packed(i, j)
		}
		return common[(i+1)*width+j] >= common[i*width+j+1]
	}

	var edits [][]Edit
	for i, j := 0, 0; i < rows || j < cols; {
		if i < rows && j < cols && before[start+i] == after[start+j] {
			i++
			j++
			continue
		}
		e := Edit{start + i, start + i, start + j, start + j}
		for i < rows || j < cols {
			if i < rows && j < cols && before[start+i] == after[start+j] {
				break
			}
			if j == cols || i < rows && drop(i, j) {
				i++
			} else {
				j++
			}
		}
		e.OldEnd, e.NewEnd = start+i, start+j
		if n := len(edits); n > 0 && e.OldStart-Joined(edits[n-1]).OldEnd <= joinGap {
			edits[n-1] = append(edits[n-1], e)
		} else {
			edits = append(edits, []Edit{e})
		}
	}
	return edits
}

func lengths(before, after []string) []int32 {
	rows, cols := len(before), len(after)
	// common[i][j] is the LCS length of before[i:] and after[j:].
	width := cols + 1
	common := make([]int32, (rows+1)*width)
	for i := rows - 1; i >= 0; i-- {
		for j := cols - 1; j >= 0; j-- {
			if before[i] == after[j] {
				common[i*width+j] = common[(i+1)*width+j+1] + 1
			} else {
				common[i*width+j] = max(common[(i+1)*width+j], common[i*width+j+1])
			}
		}
	}
	return common
}

const packedMin = 256

// Reuse storage, never results. A comparison with packedMin tokens on
// either side needs at least that many bytes on that side.
type workspace struct {
	old, new []string
	matches  map[string][]uint64
	bits     []uint64
}

var buffers = sync.Pool{New: func() any { return new(workspace) }}

func (w *workspace) release() {
	// Do not retain a very long text's storage or any input strings.
	if cap(w.old) > 16384 || cap(w.new) > 16384 {
		return
	}
	clear(w.old)
	clear(w.new)
	clear(w.matches)
	buffers.Put(w)
}

// packedDeletions computes one LCS column at a time, starting at the end.
// Bit k of column j is 1 if extending the last k old tokens to k+1
// increases their LCS length with after[j:]. That increase is at most one.
// The budget bounds the columns and match masks to one bit per cell each,
// rounded up to whole words.
func (s *workspace) packedDeletions(before, after []string) func(i, j int) bool {
	width := (len(before) + 63) / 64
	// About half the tokens are blanks and tend to repeat.
	if s.matches == nil {
		s.matches = make(map[string][]uint64, min(len(before), len(after))/2)
	}
	matches := s.matches
	// At most len(after) masks, even when before is much longer.
	if len(before) > len(after) {
		for _, token := range after {
			matches[token] = nil
		}
	}
	n := (len(after) + 1) * width
	total := n + min(len(before), len(after))*width
	s.bits = slices.Grow(s.bits[:0], total)[:total]
	table, masks := s.bits[:n], s.bits[n:]
	clear(table[n-width:])
	for i, token := range before {
		mask, exists := matches[token]
		if !exists && len(before) > len(after) {
			continue
		}
		if mask == nil {
			mask, masks = masks[:width], masks[width:]
			clear(mask)
			matches[token] = mask
		}
		k := len(before) - 1 - i
		mask[k/64] |= 1 << (k % 64)
	}
	for j := len(after) - 1; j >= 0; j-- {
		col := table[j*width:][:width]
		prev := table[(j+1)*width:][:width]
		match := matches[after[j]]
		if match == nil {
			copy(col, prev)
			continue
		}
		// Each increase can move earlier to the first match after the
		// preceding increase. Subtracting (prev << 1 | 1) borrows up to
		// that match or the original increase, clearing its bit. A match
		// beyond the last increase can add one more.
		carry, borrow := uint64(1), uint64(0)
		for w, p := range prev {
			x := match[w] | p
			diff, b := bits.Sub64(x, p<<1|carry, borrow)
			col[w] = x &^ diff
			carry, borrow = p>>63, b
		}
	}
	last := len(before) - 1
	return func(i, j int) bool {
		k := last - i
		return table[j*width+k/64]&(1<<(k%64)) == 0
	}
}
