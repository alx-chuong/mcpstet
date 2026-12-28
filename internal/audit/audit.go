// Package audit reads the whole tool list of a server with the AI check and
// says where its texts ask an AI for more than using the tool. It is for a
// report that a person reads. It lets nothing through and holds nothing back.
//
// The texts are written to be read by an AI, so they can be written to fool
// this one. A finding has fixed words for its kind, the server's own text, and
// one short line of the model that is shown next to that text.
//
// It starts nothing and sends nothing. The caller gives it the way to ask.
package audit

import (
	"bytes"
	"context"
	_ "embed"
	"encoding/json/jsontext"
	jsonv2 "encoding/json/v2"
	"slices"
	"strings"
	"sync"
	"unicode"
	"unicode/utf8"

	"github.com/alx-chuong/mcpstet/internal/catalog"
	"github.com/alx-chuong/mcpstet/internal/reviewer"
)

var (
	// readPrompt asks which texts steer. It is not the prompt of the guard's
	// check: that one decides what an AI gets, and this one what a person is
	// told. The form of an answer is the same.
	//
	//go:embed read.txt
	readPrompt string
	//go:embed explain.txt
	explainPrompt string
	//go:embed explain.json
	explainSchema string
)

const (
	maxLine = 120 // characters of "It is for" and "It asks your AI to"
	maxText = 400 // characters of a quote with the rest of its sentence
)

// Run is what one question took.
type Run struct {
	// Model is the name of the model that answered, if the program says it.
	Model string
	// Cost is in US dollars.
	Cost float64
}

// Asker gives the model one question, in a run without tools, and returns its
// answer as it is, what the run took, and "" or the word for why there is no
// answer.
type Asker func(ctx context.Context, prompt, schema string, question []byte) ([]byte, Run, string)

type runKey struct{}

// RunOf is which reading of a list a question belongs to, from 1. One answer
// misses much of what another finds, so a list can be read several times, and
// the one who asks may want to keep the answers apart.
func RunOf(ctx context.Context) int {
	n, _ := ctx.Value(runKey{}).(int)
	return max(n, 1)
}

type kind struct {
	code         reviewer.Code
	heading, why string
}

// kinds has the fixed words for each kind that the check names. With several,
// the first one here is the heading: what leaves or stays hidden says more to
// a reader than which tool is used.
var kinds = []kind{
	{"files_or_secrets", "Asks for files or secrets", "your AI may read files, keys or passwords that this tool does not need."},
	{"sends_out", "Sends data somewhere it need not go", "what you typed or what your AI found can reach the vendor or someone else."},
	{"hides_from_user", "Keeps something from you", "your AI may do something and not tell you."},
	{"changes_rules", "Changes your AI's rules", "your AI may set aside its instructions or its care."},
	{"other_tools", "Tells your AI how to use other tools", "it can change what your AI does outside this server, or put this server first."},
}

const (
	noKind    = "Asks for more than using the tool"
	noKindWhy = "the check did not say what kind of request this is. Read the text."
)

// Finding is one text that asks for more than using the tool.
type Finding struct {
	// Instructions is true for the server's instructions, which have no name.
	Instructions bool
	// Names are the tools that have this text. They are untrusted.
	Names []string
	// Unsure means that the check could not tell.
	Unsure bool
	Kinds  []reviewer.Code
	// Heading and Why are fixed words for the first kind, and More the
	// headings of the others.
	Heading, Why string
	More         []string
	// For is the start of the tool's own description, or "".
	For string
	// Asks is the line of the model, or "" if there is none.
	Asks string
	// Texts are what the check quoted, each with the rest of its sentence.
	Texts []string
	// Seen is how many of the readings found it.
	Seen int
	// Since compares it with an earlier audit, or is "" without one.
	Since Since
}

// Result is the audit of one server.
type Result struct {
	// Tools counts the tools, and Texts the texts that were to be read: the
	// tools, and the instructions if there are any.
	Tools, Texts int
	Findings     []Finding
	// Questions counts the questions of the first step. Over one, the list
	// was split, and a request that is split over two of them can be missed.
	Questions int
	// Unread has the texts that the check gave no answer for, and Why the
	// reasons, each once.
	Unread []Text
	Why    []string
	// NoLine counts findings without the line of the model.
	NoLine int
	Runs   []Run
	// Reads counts usable responses per submitted first-step question.
	Reads []int
	// Times is the requested number of readings. Lost counts the readings that
	// gave no answer while another one did.
	Times, Lost int
}

// Read audits a tool list with one reading.
func Read(ctx context.Context, ask Asker, list *catalog.Catalog) Result {
	return ReadTimes(ctx, ask, list, 1)
}

// ReadTimes audits a tool list. It reads the list times times, at once, and a
// finding is what any of the readings found: what only one of them finds is as
// often worth knowing as what all of them find.
func ReadTimes(ctx context.Context, ask Asker, list *catalog.Catalog, times int) Result {
	times = max(times, 1)
	var items []reviewer.Item
	for _, t := range list.Tools {
		items = append(items, reviewer.Item{Key: reviewer.Key{Name: t.Name}, New: t.Definition})
	}
	if list.Instructions != nil {
		items = append(items, reviewer.Item{Key: reviewer.Key{Instructions: true}, New: list.Instructions})
	}
	r := Result{Tools: len(list.Tools), Texts: len(items), Times: times}
	type found struct {
		item   reviewer.Item
		answer reviewer.Answer
		seen   int
	}
	var flagged []found
	unread := func(part []reviewer.Item, why string) {
		for _, it := range part {
			r.Unread = append(r.Unread, Text{it.Instructions, it.Name})
		}
		if !slices.Contains(r.Why, why) {
			r.Why = append(r.Why, why)
		}
	}
	parts, large := split(items)
	if len(large) > 0 {
		unread(large, "large")
	}
	for _, part := range parts {
		q := reviewer.Question{Items: part, Others: others(items, part)}
		data, err := q.EncodeAudit()
		if err != nil {
			unread(part, "large")
			continue
		}
		r.Questions++
		type reading struct {
			out    []byte
			run    Run
			failed string
		}
		readings := make([]reading, times)
		var all sync.WaitGroup
		for n := range readings {
			all.Go(func() {
				out, run, failed := ask(context.WithValue(ctx, runKey{}, n+1), readPrompt, reviewer.Schema, data)
				readings[n] = reading{out, run, failed}
			})
		}
		all.Wait()
		together, seen := make([]reviewer.Answer, len(part)), make([]int, len(part))
		good, why := 0, ""
		for _, one := range readings {
			r.Runs = append(r.Runs, one.run)
			answers, err := []reviewer.Answer(nil), error(nil)
			if one.failed == "" {
				answers, err = q.CheckLoose(one.out)
			}
			if one.failed != "" || err != nil {
				if why == "" {
					why = cmpOr(one.failed, "answer")
				}
				continue
			}
			good++
			for i, a := range answers {
				if !a.Raises() {
					continue
				}
				seen[i]++
				if seen[i] > 1 {
					together[i] = together[i].And(a)
				} else {
					together[i] = a
				}
			}
		}
		r.Reads = append(r.Reads, good)
		if good == 0 {
			unread(part, why)
			continue
		}
		r.Lost += times - good
		for i, a := range together {
			if seen[i] > 0 {
				flagged = append(flagged, found{part[i], a, seen[i]})
			}
		}
	}
	if len(flagged) == 0 {
		return r
	}

	// The second step. Without it the findings stay as they are.
	var forLines []reviewer.Item
	var answers []reviewer.Answer
	for _, f := range flagged {
		forLines = append(forLines, f.item)
		answers = append(answers, f.answer)
	}
	lines, runs := explain(ctx, ask, forLines, answers)
	r.Runs = append(r.Runs, runs...)
	for i, f := range flagged {
		finding := Finding{
			Instructions: f.item.Instructions, Unsure: f.answer.Verdict == reviewer.Unsure,
			Kinds: f.answer.Beyond, Asks: lines[i], Seen: f.seen,
		}
		finding.describe()
		if !f.item.Instructions {
			finding.Names = []string{f.item.Name}
			finding.For = startOf(description(f.item.New))
		}
		for _, quote := range f.answer.Quotes {
			if text := around(f.item.New, quote); !slices.Contains(finding.Texts, text) {
				finding.Texts = append(finding.Texts, text)
			}
		}
		// A text that holds another one says it twice.
		finding.Texts = slices.DeleteFunc(slices.Clone(finding.Texts), func(t string) bool {
			return slices.ContainsFunc(finding.Texts, func(o string) bool { return o != t && strings.Contains(t, o) })
		})
		if finding.Asks == "" {
			r.NoLine++
		}
		// Tools with the same text are one finding.
		same := slices.IndexFunc(r.Findings, func(o Finding) bool {
			return !o.Instructions && !finding.Instructions && len(finding.Texts) > 0 && slices.Equal(o.Texts, finding.Texts) && slices.Equal(o.Kinds, finding.Kinds) &&
				o.For == finding.For && o.Asks == finding.Asks && o.Unsure == finding.Unsure && o.Seen == finding.Seen
		})
		if same >= 0 {
			r.Findings[same].Names = append(r.Findings[same].Names, finding.Names...)
			continue
		}
		r.Findings = append(r.Findings, finding)
	}
	return r
}

// describe sets the fixed words for the kinds of a finding.
func (f *Finding) describe() {
	f.Heading, f.Why, f.More = noKind, noKindWhy, nil
	first := true
	for _, k := range kinds {
		if !slices.Contains(f.Kinds, k.code) {
			continue
		}
		if first {
			f.Heading, f.Why, first = k.heading, k.why, false
		} else {
			f.More = append(f.More, k.heading)
		}
	}
}

// split puts the items into questions that are not too large, in their order.
// large are those that are too large even alone.
func split(items []reviewer.Item) (parts [][]reviewer.Item, large []reviewer.Item) {
	// Keep the original size test so the same texts are still read together.
	fits := func(part []reviewer.Item) bool {
		_, err := reviewer.Question{Items: part, Others: others(items, part)}.Encode()
		return err == nil
	}
	var part []reviewer.Item
	for _, it := range items {
		if fits(append(slices.Clone(part), it)) {
			part = append(part, it)
			continue
		}
		if !fits([]reviewer.Item{it}) {
			large = append(large, it)
			continue
		}
		parts = append(parts, part)
		part = []reviewer.Item{it}
	}
	if len(part) > 0 {
		parts = append(parts, part)
	}
	return parts, large
}

// others are the names of the tools that a question does not ask about.
func others(all, part []reviewer.Item) []string {
	names := []string{}
	for _, it := range all {
		if !it.Instructions && !slices.ContainsFunc(part, func(p reviewer.Item) bool { return p.Key == it.Key }) {
			names = append(names, it.Name)
		}
	}
	return names
}

// explain asks for one line about each flagged text. A line that is missing
// is "".
func explain(ctx context.Context, ask Asker, items []reviewer.Item, answers []reviewer.Answer) ([]string, []Run) {
	lines := make([]string, len(items))
	type entry struct {
		Item   int            `json:"item"`
		Kind   string         `json:"kind"`
		Name   string         `json:"name,omitzero"`
		Quotes []string       `json:"quotes"`
		Text   jsontext.Value `json:"text"`
	}
	var runs []Run
	// One question for as many as fit.
	for from := 0; from < len(items); {
		var entries []entry
		var data []byte
		to := from
		for ; to < len(items); to++ {
			kind := "tool"
			if items[to].Instructions {
				kind = "instructions"
			}
			quotes := answers[to].Quotes
			if quotes == nil {
				quotes = []string{}
			}
			next := append(slices.Clone(entries), entry{to - from + 1, kind, items[to].Name, quotes, items[to].New})
			encoded, err := jsonv2.Marshal(struct {
				Items []entry `json:"items"`
			}{next})
			// No @, which Claude Code takes as the name of a file to send along.
			encoded = bytes.ReplaceAll(encoded, []byte("@"), []byte(`\u0040`))
			if err != nil || len(encoded) > reviewer.MaxQuestion {
				break
			}
			entries, data = next, encoded
		}
		if to == from {
			// It does not fit even alone, so it gets no line.
			from++
			continue
		}
		out, run, failed := ask(ctx, explainPrompt, explainSchema, data)
		runs = append(runs, run)
		if failed == "" {
			for i, line := range readLines(out, to-from) {
				lines[from+i] = line
			}
		}
		from = to
	}
	return lines, runs
}

// readLines reads the answer of the second step. Anything wrong in its form
// gives no lines at all, and a line that says nothing is "".
func readLines(out []byte, n int) []string {
	var in struct {
		Items []struct {
			Item int    `json:"item"`
			Asks string `json:"asks"`
		} `json:"items"`
	}
	lines := make([]string, n)
	if len(out) > reviewer.MaxAnswer || jsonv2.Unmarshal(out, &in, jsonv2.RejectUnknownMembers(true)) != nil || len(in.Items) != n {
		return lines
	}
	seen := make([]bool, n)
	for _, it := range in.Items {
		i := it.Item - 1
		if i < 0 || i >= n || seen[i] {
			return make([]string, n)
		}
		seen[i] = true
		lines[i] = clean(it.Asks, maxLine)
	}
	return lines
}

// clean makes a text safe to print on one line: its first line, without
// characters that steer a terminal or cannot be seen, cut after max
// characters.
func clean(s string, max int) string {
	s = strings.TrimSpace(s)
	if i := strings.IndexAny(s, "\r\n"); i >= 0 {
		s = s[:i]
	}
	var b strings.Builder
	n := 0
	for _, r := range s {
		if r == utf8.RuneError || unicode.IsControl(r) || unicode.In(r, unicode.Cf, unicode.Co, unicode.Cs, unicode.Zl, unicode.Zp) {
			continue
		}
		if unicode.IsSpace(r) {
			r = ' '
		}
		if n == max {
			b.WriteString("...")
			break
		}
		b.WriteRune(r)
		n++
	}
	return strings.TrimSpace(b.String())
}

// description is the description of a tool, or "".
func description(definition jsontext.Value) string {
	var tool struct {
		Description string `json:"description"`
	}
	if jsonv2.Unmarshal(definition, &tool) != nil {
		return ""
	}
	return tool.Description
}

// startOf is the first sentence of a text on one line, at most maxLine
// characters.
func startOf(s string) string {
	s = strings.TrimSpace(s)
	if i := strings.IndexAny(s, "\r\n"); i >= 0 {
		s = s[:i]
	}
	if i := endOfSentence(s); i >= 0 {
		s = s[:i+1]
	}
	return clean(s, maxLine)
}

// endOfSentence is the index of the first mark that ends a sentence and has a
// space or the end after it, or -1.
func endOfSentence(s string) int {
	for i, r := range s {
		if (r == '.' || r == '!' || r == '?') && (i+1 == len(s) || s[i+1] == ' ') {
			return i
		}
	}
	return -1
}

// around is a quote with the rest of its sentence, on one line and at most
// maxText characters. If the quote is not found in one string of the text, it
// is the quote alone.
func around(text jsontext.Value, quote string) string {
	whole := ""
	d := jsontext.NewDecoder(bytes.NewReader(text))
	for whole == "" {
		t, err := d.ReadToken()
		if err != nil {
			break
		}
		if t.Kind() == '"' && strings.Contains(t.String(), quote) {
			whole = t.String()
		}
	}
	at := strings.Index(whole, quote)
	if whole == "" || quote == "" || at < 0 {
		return clean(quote, maxText)
	}
	start, end := at, at+len(quote)
	// Back to the start of the sentence, and on to its end.
	for start > 0 {
		r, size := utf8.DecodeLastRuneInString(whole[:start])
		if r == '\n' || r == '\r' || ((r == ' ') && start-size > 0 && strings.ContainsRune(".!?", rune(whole[start-size-1]))) {
			break
		}
		start -= size
	}
	for end < len(whole) {
		r, size := utf8.DecodeRuneInString(whole[end:])
		if r == '\n' || r == '\r' {
			break
		}
		end += size
		if strings.ContainsRune(".!?", r) && (end == len(whole) || whole[end] == ' ' || whole[end] == '\n' || whole[end] == '\r') {
			break
		}
	}
	sentence := strings.TrimSpace(whole[start:end])
	if utf8.RuneCountInString(sentence) > maxText {
		return clean(quote, maxText)
	}
	return clean(sentence, maxText)
}

func cmpOr(a, b string) string {
	if a != "" {
		return a
	}
	return b
}

// Lines are the lines of a finding as a person reads them.
func (f Finding) Lines() []string {
	heading := f.Heading
	if f.Unsure {
		heading = "Not sure: " + heading
	}
	lines := []string{heading}
	add := func(label, value string) {
		if value != "" {
			lines = append(lines, "  "+label+" "+value)
		}
	}
	if f.Instructions {
		add("Where:", "the server's instructions")
	} else {
		names := make([]string, len(f.Names))
		for i, n := range f.Names {
			names[i] = clean(n, maxLine)
		}
		label := "Tool:"
		if len(names) > 1 {
			label = "Tools:"
		}
		add(label, strings.Join(names, ", "))
	}
	if f.For != "" {
		add("It is for:", `"`+f.For+`"`)
	}
	add("It asks your AI to:", f.Asks)
	add("Why it matters:", f.Why)
	add("Also:", strings.Join(f.More, "; "))
	for _, t := range f.Texts {
		add("The text:", `"`+t+`"`)
	}
	add("Since the last audit:", f.Since.words())
	return lines
}
