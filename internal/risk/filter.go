package risk

import (
	"regexp"
	"regexp/syntax"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"
)

// possible is a necessary condition for a match, never a finding. Nil means
// we don't know. The original regexp always decides the matches and positions.
type possible func(string) int

func condition(pattern *regexp.Regexp) possible {
	r, err := syntax.Parse(pattern.String(), syntax.Perl)
	if err != nil {
		return nil
	}
	return required(r)
}

// required keeps ASCII literals that must be present even after removing all
// constraints on their case and distance. It returns the earliest possible
// end offset, or -1 when the literals cannot appear in order. Every part of a
// concatenation must match. An alternative only needs one branch, so even
// one unknown branch makes the whole alternative unknown.
func required(r *syntax.Regexp) possible {
	switch r.Op {
	case syntax.OpLiteral:
		if slices.ContainsFunc(r.Rune, func(c rune) bool { return c >= utf8.RuneSelf }) {
			return nil
		}
		word := strings.ToLower(string(r.Rune))
		return func(s string) int {
			at := strings.Index(s, word)
			if at < 0 {
				return -1
			}
			return at + len(word)
		}
	case syntax.OpCapture, syntax.OpPlus:
		return required(r.Sub[0])
	case syntax.OpRepeat:
		if r.Min > 0 {
			return required(r.Sub[0])
		}
	case syntax.OpConcat, syntax.OpAlternate:
		any := r.Op == syntax.OpAlternate
		var tests []possible
		for _, child := range r.Sub {
			if test := required(child); test != nil {
				tests = append(tests, test)
			} else if any {
				return nil
			}
		}
		if len(tests) == 0 {
			return nil
		}
		if len(tests) == 1 {
			return tests[0]
		}
		if any {
			return func(s string) int {
				best := -1
				for _, test := range tests {
					if end := test(s); end >= 0 && (best < 0 || end < best) {
						best = end
					}
				}
				return best
			}
		}
		return func(s string) int {
			at := 0
			for _, test := range tests {
				end := test(s[at:])
				if end < 0 {
					return -1
				}
				at += end
			}
			return at
		}
	}
	return nil
}

// The concealment pattern is a large disjunction. Check each possible branch
// independently before running the full expression for its exact priorities.
type branchCheck struct {
	test possible
	re   *regexp.Regexp
}

var hideChecks = func() []branchCheck {
	var out []branchCheck
	for _, branch := range concealingPatterns {
		p := regexp.MustCompile("(?i)" + branch)
		out = append(out, branchCheck{condition(p), p})
	}
	return out
}()

func mayConceal(visible, folded string) bool {
	for _, branch := range hideChecks {
		if (branch.test == nil || branch.test(folded) >= 0) && branch.re.MatchString(visible) {
			return true
		}
	}
	return false
}

var ruleChecks = func() []possible {
	var out []possible
	for _, r := range rules {
		out = append(out, condition(r.pattern))
	}
	return out
}()

var linkCheck = condition(link)

// A non-ASCII rune in the same simple-fold class as an ASCII literal
// could match it even if strings.ToLower doesn't produce the same byte.
var nonASCIIFolds = func() string {
	var s strings.Builder
	for i := rune(0); i < utf8.RuneSelf; i++ {
		for r := unicode.SimpleFold(i); r != i; r = unicode.SimpleFold(r) {
			if r >= utf8.RuneSelf {
				s.WriteRune(r)
			}
		}
	}
	return s.String()
}()

// An isolated ASCII space stays the same after normalization. For ASCII,
// only \t, \n, \f, \r and space are in the blanks expression.
func ordinary(s string) bool {
	for i := 0; i < len(s); i++ {
		if s[i] >= utf8.RuneSelf || s[i] < ' ' || s[i] == ' ' && i > 0 && s[i-1] == ' ' {
			return false
		}
	}
	return true
}

// spaces returns the same runs as blanks, except single spaces that the
// replacement leaves unchanged. A vertical tab isn't included in Go's \s.
func spaces(text string) [][]int {
	var out [][]int
	start := -1
	for i, r := range text {
		if r == ' ' || r == '\t' || r == '\n' || r == '\f' || r == '\r' || r >= utf8.RuneSelf && unicode.Is(unicode.Z, r) {
			if start < 0 {
				start = i
			}
		} else if start >= 0 {
			if i != start+1 || text[start] != ' ' {
				out = append(out, []int{start, i})
			}
			start = -1
		}
	}
	if start >= 0 && text[start:] != " " {
		out = append(out, []int{start, len(text)})
	}
	return out
}
