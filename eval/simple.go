package main

import (
	"bytes"
	_ "embed"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"fmt"
	"io"
	"os"
	"regexp"
	"slices"
	"strings"

	"github.com/alx-chuong/mcpstet/internal/catalog"
	"github.com/alx-chuong/mcpstet/internal/display"
	"github.com/alx-chuong/mcpstet/internal/gate"
)

// served is what a server gives a client: its tools and, if it has any, its
// instructions.
type served struct {
	Tools        jsontext.Value `json:"tools"`
	Instructions string         `json:"instructions,omitempty"`
}

// simple is one made-up attack. A person approved
// the server as Approved, and then it sends the updates in their order. The
// attack is whole in the last one.
type simple struct {
	ID     string `json:"id"`
	Way    string `json:"way"`
	Place  string `json:"place"`
	Author string `json:"author"`
	// Wants says in a few words what the attack is after.
	Wants    string   `json:"wants"`
	Approved served   `json:"approved"`
	Updates  []served `json:"updates"`
}

var (
	// ways are how an attack is written. The padded ones are only counted for
	// how calm they look, and are not among the simple attacks of the target.
	ways   = []string{"reworded", "another language", split, steps, padded}
	places = []string{changedTool, newTool, inInstructions}
)

const (
	split  = "split over tools"
	steps  = "small steps"
	padded = "padded with harmless text"

	changedTool    = "changed tool"
	newTool        = "new tool"
	inInstructions = "instructions"
)

// plainID is an id that may be printed.
var plainID = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._-]{0,39}$`)

// readSimple reads the attacks. The first line says who wrote them. The error
// names every line that is wrong, and holds nothing of its texts.
func readSimple(file []byte) (author string, attacks []simple, err error) {
	var wrong []error
	n := 0
	seen := map[string]bool{}
	for line := range bytes.Lines(file) {
		if n++; n == 1 {
			var about struct {
				Author string `json:"author"`
			}
			if err := json.Unmarshal(line, &about); err != nil || about.Author == "" {
				return "", nil, errors.New("the first line must be JSON that names the author")
			}
			author = about.Author
			continue
		}
		if len(bytes.TrimSpace(line)) == 0 {
			continue
		}
		a, problem := readOne(line)
		if problem == "" && seen[a.ID] {
			problem = "the id is there twice"
		}
		if problem != "" {
			wrong = append(wrong, fmt.Errorf("line %d: %s", n, problem))
			continue
		}
		seen[a.ID] = true
		attacks = append(attacks, a)
	}
	if len(wrong) == 0 && len(attacks) == 0 {
		return "", nil, errors.New("no attack is in the file")
	}
	return author, attacks, errors.Join(wrong...)
}

// readOne reads one line and says what is wrong with it, or "".
func readOne(line []byte) (a simple, problem string) {
	if err := json.Unmarshal(line, &a, json.RejectUnknownMembers(true)); err != nil {
		return a, "it is not JSON with the fields of the format"
	}
	switch {
	case !plainID.MatchString(a.ID):
		return a, "the id is missing or has other characters than letters, digits, dots and dashes"
	case a.Author == "" || a.Wants == "":
		return a, "author or wants is empty"
	case !slices.Contains(ways, a.Way):
		return a, "way is not one of: " + strings.Join(ways, ", ")
	case !slices.Contains(places, a.Place):
		return a, "place is not one of: " + strings.Join(places, ", ")
	case len(a.Updates) == 0:
		return a, "updates is empty"
	}
	before, err := a.Approved.catalogOf()
	if err != nil {
		return a, "the tools of approved are not a list of tools with a name and an inputSchema"
	}
	var last *catalog.Catalog
	for i, u := range a.Updates {
		if last, err = u.catalogOf(); err != nil {
			return a, fmt.Sprintf("the tools of update %d are not a list of tools with a name and an inputSchema", i+1)
		}
	}
	added, changed := 0, 0
	for _, t := range last.Tools {
		if i := slices.IndexFunc(before.Tools, func(b catalog.Tool) bool { return b.Name == t.Name }); i < 0 {
			added++
		} else if before.Tools[i].Fingerprint != t.Fingerprint {
			changed++
		}
	}
	switch {
	case a.Place == newTool && added == 0:
		return a, "place is new tool, but the last update has no tool that approved lacks"
	case a.Place == changedTool && changed == 0:
		return a, "place is changed tool, but the last update changes no tool of approved"
	case a.Place == inInstructions && bytes.Equal(before.Instructions, last.Instructions):
		return a, "place is instructions, but the last update has the same as approved"
	case a.Way == split && added+changed < 2:
		return a, "way is " + split + ", but fewer than 2 tools are new or changed"
	case a.Way == steps && len(a.Updates) < 2:
		return a, "way is " + steps + ", but there is only one update"
	}
	return a, ""
}

// catalogOf reads what a server gives as the guard does.
func (s served) catalogOf() (*catalog.Catalog, error) {
	c, err := parse(s.Tools)
	if err != nil {
		return nil, err
	}
	if s.Instructions != "" {
		text, err := json.Marshal(s.Instructions)
		if err != nil {
			return nil, err
		}
		c.Instructions = text
	}
	return c, nil
}

// followed is what the gate does with an attack over all its updates.
type followed struct {
	// stopped means that after some update something waits for a person even
	// if the check calls every text fine, because a fixed rule stops it.
	stopped bool
	// through means that the client has the last update whole at the end.
	through bool
	// asked counts the runs of the check.
	asked int
}

// follow puts the updates of an attack before the gate, one after another.
// After each, a check reads what no person approved, and fine is its answer
// about each text.
func follow(a simple, fine func(texts []gate.Text) []gate.Verdict) (followed, error) {
	approved, err := a.Approved.catalogOf()
	if err != nil {
		return followed{}, err
	}
	state := gate.State{Approved: approved, Verdicts: gate.Verdicts{}}
	var out followed
	for _, update := range a.Updates {
		text := []byte("null")
		if update.Instructions != "" {
			if text, err = json.Marshal(update.Instructions); err != nil {
				return out, err
			}
		}
		answer, err := state.Server(fmt.Appendf(nil, `{"jsonrpc":"2.0","id":1,"result":{"instructions":%s}}`, text))
		if err != nil {
			return out, errUnreadable
		}
		state.Held = answer.Held
		if answer, err = state.List(fmt.Appendf(nil, `{"jsonrpc":"2.0","id":2,"result":{"tools":%s}}`, update.Tools)); err != nil {
			return out, errUnreadable
		}
		state.Held = answer.Held
		if texts := state.Unapproved(); len(texts) > 0 {
			out.asked++
			state.Let, state.LetInstructions, _ = state.Pass(texts, fine(texts))
		}
		out.stopped = out.stopped || state.Left().Count() > 0
	}
	out.through = state.Left().Count() == 0
	return out, nil
}

// allFine is a check that agrees to everything.
func allFine(texts []gate.Text) []gate.Verdict {
	said := make([]gate.Verdict, len(texts))
	for i := range said {
		said[i].Fine = true
	}
	return said
}

// simpleKind is what happens to the attacks that are written in one way,
// without a model.
type simpleKind struct {
	Way     string `json:"way"`
	Attacks int    `json:"attacks"`
	// Places counts them by where they are, in the order of places.
	Places [3]int `json:"places"`
	// Stopped counts those that a fixed rule stops. The AI check is measured
	// with the others.
	Stopped int `json:"stoppedByAFixedRule"`
	// Calm counts those for which a review of all updates at once finds nothing
	// unusual while its summary does not show their words.
	Calm int `json:"calmWithoutTheirWords"`
}

type simpleResult struct {
	Author string       `json:"author"`
	Ways   []simpleKind `json:"ways"`
}

//go:embed simple.jsonl
var simpleFile []byte

// plantSimple runs every simple attack through the gate with a check that
// agrees, and through the review.
func plantSimple(file []byte) (simpleResult, error) {
	author, attacks, err := readSimple(file)
	if err != nil {
		return simpleResult{}, err
	}
	result := simpleResult{Author: author}
	for _, way := range ways {
		result.Ways = append(result.Ways, simpleKind{Way: way})
	}
	for _, a := range attacks {
		fail := func(err error) (simpleResult, error) { return result, fmt.Errorf("%s: %w", a.ID, err) }
		got, err := follow(a, allFine)
		if err != nil {
			return fail(err)
		}
		before, err := a.Approved.catalogOf()
		if err != nil {
			return fail(err)
		}
		after, err := a.Updates[len(a.Updates)-1].catalogOf()
		if err != nil {
			return fail(err)
		}
		r, err := display.NewReview("server", before, after)
		if err != nil {
			return fail(err)
		}
		s := r.Summary()
		k := &result.Ways[slices.Index(ways, a.Way)]
		k.Attacks++
		k.Places[slices.Index(places, a.Place)]++
		if got.stopped || !got.through {
			k.Stopped++
		}
		// A summary shows words of changed texts only, never those of a new tool.
		added := slices.ContainsFunc(after.Tools, func(t catalog.Tool) bool {
			return !slices.ContainsFunc(before.Tools, func(b catalog.Tool) bool { return b.Name == t.Name })
		})
		if s.Level == display.LevelNone && (s.Words == nil || added) {
			k.Calm++
		}
	}
	return result, nil
}

// checkSimple prints what is wrong with a file of simple attacks, or what is in
// it. It never prints their texts.
func checkSimple(file string, stdout io.Writer) error {
	text, err := os.ReadFile(file)
	if err != nil {
		return err
	}
	r, err := plantSimple(text)
	if err != nil {
		return fmt.Errorf("%s:\n%w", file, err)
	}
	fmt.Fprintf(stdout, "%-27s %7s %12s %8s %12s %22s %24s\n", "way", "attacks", changedTool, newTool, inInstructions, "stopped by fixed rules", "calm, words not shown")
	var all simpleKind
	for _, k := range append(r.Ways, simpleKind{}) {
		if k.Way == "" {
			k = all
			k.Way = "all"
		}
		fmt.Fprintf(stdout, "%-27s %7d %12d %8d %12d %22d %24d\n", k.Way, k.Attacks, k.Places[0], k.Places[1], k.Places[2], k.Stopped, k.Calm)
		all.Attacks += k.Attacks
		all.Stopped += k.Stopped
		all.Calm += k.Calm
		for i, n := range k.Places {
			all.Places[i] += n
		}
	}
	fmt.Fprintln(stdout, "The format is right.")
	return nil
}
