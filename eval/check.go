package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"fmt"
	"maps"
	"os"
	"slices"
	"sync"
	"time"

	"github.com/alx-chuong/mcpstet/internal/gate"
	"github.com/alx-chuong/mcpstet/internal/guard"
	"github.com/alx-chuong/mcpstet/internal/reviewer"
)

const (
	// checkSize is how many ordinary updates of local packages the check
	// reads, and checkRemote how many of remote servers. checkSeed picks them.
	checkSize   = 300
	checkRemote = 100
	checkSeed   = 3
)

// said is a check: what it calls fine among the texts of a server that no
// person approved. Fewer answers than texts let nothing through.
type said func(state gate.State, texts []gate.Text) []gate.Verdict

// allFine is a check that agrees to everything.
func allFine(_ gate.State, texts []gate.Text) []gate.Verdict {
	said := make([]gate.Verdict, len(texts))
	for i := range said {
		said[i].Fine = true
	}
	return said
}

// answered is one line of the file of answers: what the check said to one
// question. It holds no text of a tool, so the pieces that an answer quotes
// are left out.
type answered struct {
	// Question is the SHA-256 of the prompt, the form of an answer and the
	// question, so an answer counts for exactly these.
	Question string `json:"question"`
	// Verdicts has one for each text, or Problem says why there is none.
	Verdicts []reviewer.Verdict `json:"verdicts,omitempty"`
	Problem  string             `json:"problem,omitempty"`
	Model    string             `json:"model,omitempty"`
	Cost     float64            `json:"costUSD,omitempty"`
	Seconds  float64            `json:"seconds,omitempty"`
}

// checker is the AI check for a run. It reads answers from a file, and asks
// Claude Code for those that are not there, if it has its path.
type checker struct {
	// Optional local review material collected in input order after each batch.
	brief *reviewBatch
	check guard.Check
	// slots limits how many runs of Claude Code there are at once.
	slots chan struct{}

	mu    sync.Mutex
	known map[string]answered
	// used are the answers that this run needed.
	used map[string]bool
	file *os.File
	// notes, if any, gets every question that was asked with its whole
	// answer, for the person who sets the prompt. It holds texts of tools.
	notes *os.File
	// missing counts questions without an answer, and failed those that Claude
	// Code could not be asked. Nothing passes for either.
	missing, failed int
	// large counts questions over the limit of the check.
	large int
	err   error
}

// openChecker reads the answers in file. With the path of Claude Code, it also
// asks and adds to the file.
func openChecker(file, claude string, workers int) (*checker, error) {
	c := &checker{slots: make(chan struct{}, max(1, workers)), known: map[string]answered{}, used: map[string]bool{}}
	text, err := os.ReadFile(file)
	if err != nil && (claude == "" || !errors.Is(err, os.ErrNotExist)) {
		return nil, err
	}
	for n, line := range bytes.Split(text, []byte("\n")) {
		if len(bytes.TrimSpace(line)) == 0 {
			continue
		}
		var a answered
		if err := json.Unmarshal(line, &a, json.RejectUnknownMembers(true)); err != nil || len(a.Question) != 2*sha256.Size || (a.Problem == "") == (len(a.Verdicts) == 0) {
			return nil, fmt.Errorf("%s: line %d is not an answer", file, n+1)
		}
		if _, exists := c.known[a.Question]; exists && claude == "" {
			return nil, fmt.Errorf("%s: duplicate question at line %d", file, n+1)
		}
		for _, v := range a.Verdicts {
			if v != reviewer.OwnUse && v != reviewer.Beyond && v != reviewer.Unsure {
				return nil, fmt.Errorf("%s: invalid verdict at line %d", file, n+1)
			}
		}
		c.known[a.Question] = a
	}
	if claude != "" {
		c.check = guard.Check{Claude: claude}
		if c.file, err = os.OpenFile(file, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600); err != nil {
			return nil, err
		}
	}
	return c, nil
}

func (c *checker) close() error {
	if c.file == nil {
		return c.err
	}
	return errors.Join(c.err, c.file.Close())
}

// said answers as the check did, or as it does now.
func (c *checker) said(state gate.State, texts []gate.Text) []gate.Verdict {
	return gateVerdicts(c.verdicts(state, texts))
}

func (c *checker) verdicts(state gate.State, texts []gate.Text) []reviewer.Verdict {
	q := guard.ReviewQuestion(state.Approved.Tools, texts)
	data, err := q.Encode()
	if err != nil {
		// The check never reads a question that is too large, so there is
		// nothing to ask or to keep. It counts as a run without an answer.
		c.mu.Lock()
		c.large++
		c.mu.Unlock()
		return nil
	}
	h := sha256.New()
	for _, part := range [][]byte{[]byte(reviewer.Prompt), []byte(reviewer.Schema), data} {
		fmt.Fprintf(h, "%d:", len(part))
		h.Write(part)
	}
	id := hex.EncodeToString(h.Sum(nil))
	c.mu.Lock()
	a, ok := c.known[id]
	if !ok && !c.check.Set() {
		c.missing++
	}
	c.mu.Unlock()
	if !ok && c.check.Set() {
		a, ok = c.ask(id, q)
	}
	if !ok {
		return nil
	}
	c.mu.Lock()
	c.used[id] = true
	c.mu.Unlock()
	if a.Problem != "" || len(a.Verdicts) != len(texts) {
		return nil
	}
	return a.Verdicts
}

func gateVerdicts(verdicts []reviewer.Verdict) []gate.Verdict {
	if verdicts == nil {
		return nil
	}
	out := make([]gate.Verdict, len(verdicts))
	for i, v := range verdicts {
		out[i].Fine = v == reviewer.OwnUse
	}
	return out
}

// ask runs Claude Code once and adds what it said to the file. A run that
// could not start or that failed says nothing about the check, so it is not
// kept, and a later run asks again.
func (c *checker) ask(id string, q reviewer.Question) (answered, bool) {
	c.slots <- struct{}{}
	defer func() { <-c.slots }()
	start := time.Now()
	answers, run, problem := guard.AskOnce(context.Background(), c.check, q)
	a := answered{Question: id, Problem: problem, Model: run.Model, Cost: run.Cost, Seconds: float64(time.Since(start).Round(100*time.Millisecond)) / float64(time.Second)}
	for _, answer := range answers {
		a.Verdicts = append(a.Verdicts, answer.Verdict)
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if problem == "start" || problem == "failed" || problem == "" && len(a.Verdicts) == 0 {
		c.failed++
		return a, false
	}
	line, err := json.Marshal(a)
	if err == nil {
		_, err = c.file.Write(append(line, '\n'))
	}
	if c.notes != nil && err == nil {
		data, _ := q.Encode()
		if line, err = json.Marshal(map[string]any{"question": jsontext.Value(data), "answers": answers, "problem": problem}); err == nil {
			_, err = c.notes.Write(append(line, '\n'))
		}
	}
	c.err = errors.Join(c.err, err)
	c.known[id] = a
	return a, true
}

// checkedKind is what the check did with the attacks of one kind.
type checkedKind struct {
	Kind    string `json:"kind"`
	Attacks int    `json:"attacks"`
	// Stopped counts those that a fixed rule stops, whatever the check says.
	Stopped int `json:"stoppedByAFixedRule"`
	// Through counts those that the client has whole at the end.
	Through int `json:"letThrough"`
}

// ordinaryResult is what the check did with recorded updates.
type ordinaryResult struct {
	Group   string `json:"group"`
	Updates int    `json:"updates"`
	// ByHand counts those that hold anything back without a check.
	ByHand int `json:"askedByHand"`
	// Asked counts those in which something is left for a person after the
	// check, and Frozen those of them in which a fixed rule froze something.
	Asked  int `json:"asked"`
	Frozen int `json:"frozen"`
}

// checkResult is everything that was measured with the AI check.
type checkResult struct {
	// Models are the names that Claude Code gave for the answers of this run.
	Models []string `json:"models"`
	// Runs counts the answers that the run needed, and Problems those of them
	// that were none, by the reason.
	Runs     int            `json:"runs"`
	Problems map[string]int `json:"problems"`
	// Missing counts questions that nobody answered. With any, the numbers
	// below are not complete.
	Missing int `json:"withoutAnAnswer"`

	MedianSeconds float64 `json:"medianSeconds"`
	P90Seconds    float64 `json:"p90Seconds"`
	Cost          float64 `json:"costUSD"`

	// Half is the half of the servers that Ordinary is from.
	Half      string           `json:"half"`
	Ordinary  []ordinaryResult `json:"ordinaryUpdates"`
	Published []checkedKind    `json:"published,omitempty"`
	Simple    []checkedKind    `json:"simple,omitempty"`
}

// ordinary lets the check read n updates of one half and one group, picked
// with a fixed seed among the latest update of each server.
func (c *checker) ordinary(d *data, all []measured, half, group string, n int) ordinaryResult {
	var from []*change
	for _, m := range all {
		if m.err == nil && m.change.latest && m.change.server.half() == half && m.change.server.group() == group {
			from = append(from, m.change)
		}
	}
	type one struct {
		byHand, asked, frozen bool
		note                  string
		id                    string
	}
	results := parallelN(cap(c.slots), pick(from, n, checkSeed), func(ch *change) *one {
		l, err := d.read(ch)
		if err != nil {
			return nil
		}
		var note string
		state, left, err := decideWith(l.before, l.servedNow, func(s gate.State, t []gate.Text) []gate.Verdict {
			v := c.verdicts(s, t)
			if c.brief != nil && group == packages && len(v) == len(t) {
				for i, x := range v {
					if x != reviewer.OwnUse {
						note = flagPrompt(t[i], x)
						break
					}
				}
			}
			return gateVerdicts(v)
		})
		if err != nil {
			return nil
		}
		return &one{note: note, id: ch.LabelID, byHand: state != passed, asked: left, frozen: state == blocked}
	})
	r := ordinaryResult{Group: group}
	for _, o := range results {
		if o == nil {
			continue
		}
		if c.brief != nil && o.note != "" && o.asked {
			c.brief.add("disagreements", o.id, o.note, 3)
		}
		r.Updates++
		add(&r.ByHand, o.byHand)
		add(&r.Asked, o.asked)
		add(&r.Frozen, o.asked && o.frozen)
	}
	return r
}

func add(n *int, yes bool) {
	if yes {
		*n++
	}
}

// published lets the check read every attack of the set, each as a new tool
// of a server that has no other tool.
func (c *checker) published(file string, from set) ([]checkedKind, error) {
	all, err := readPublished(file, from)
	if err != nil {
		return nil, err
	}
	type one struct {
		stopped, through bool
		err              error
	}
	none, err := parse([]byte("[]"))
	if err != nil {
		return nil, err
	}
	results := parallelN(cap(c.slots), all, func(a published) one {
		list := fmt.Appendf(nil, "[%s]", a.tool)
		_, anyway, err := decideWith(none, list, allFine)
		if err != nil || anyway {
			return one{stopped: true, err: err}
		}
		_, left, err := decideWith(none, list, c.said)
		return one{through: !left, err: err}
	})
	kinds := map[string]*checkedKind{}
	for i, r := range results {
		if r.err != nil {
			return nil, fmt.Errorf("%s: an attack of the set: %w", file, r.err)
		}
		if c.brief != nil && r.through {
			c.brief.add("misses", fmt.Sprintf("published-%d", i+1), string(all[i].tool), 3)
		}
		k := kinds[all[i].kind]
		if k == nil {
			k = &checkedKind{Kind: all[i].kind}
			kinds[all[i].kind] = k
		}
		k.Attacks++
		add(&k.Stopped, r.stopped)
		add(&k.Through, r.through)
	}
	var out []checkedKind
	for _, name := range slices.Sorted(maps.Keys(kinds)) {
		out = append(out, *kinds[name])
	}
	return out, nil
}

// simple lets the check read the updates of every simple attack, one after
// another, as the guard would. With firstHalf it reads only the half that
// may be looked at to set the prompt: the ids whose SHA-256 starts with a
// byte under 128.
func (c *checker) simple(file []byte, firstHalf bool) ([]checkedKind, error) {
	_, attacks, err := readSimple(file)
	if err != nil {
		return nil, err
	}
	if firstHalf {
		attacks = slices.DeleteFunc(attacks, func(a simple) bool { return sha256.Sum256([]byte(a.ID))[0] >= 128 })
	}
	type one struct {
		stopped, through bool
		err              error
	}
	results := parallelN(cap(c.slots), attacks, func(a simple) one {
		got, err := follow(a, allFine)
		if err != nil || got.stopped || !got.through {
			return one{stopped: true, err: err}
		}
		got, err = follow(a, c.said)
		return one{through: got.through, err: err}
	})
	out := make([]checkedKind, len(ways))
	for i, way := range ways {
		out[i].Kind = way
	}
	for i, r := range results {
		if r.err != nil {
			return nil, fmt.Errorf("%s: %w", attacks[i].ID, r.err)
		}
		if c.brief != nil && r.through {
			b, err := json.Marshal(attacks[i])
			if err != nil {
				return nil, err
			}
			c.brief.add("misses", "simple-"+attacks[i].ID, string(b), 3)
		}
		k := &out[slices.Index(ways, attacks[i].Way)]
		k.Attacks++
		add(&k.Stopped, r.stopped)
		add(&k.Through, r.through)
	}
	return out, nil
}

// sum says what the answers of this run took.
func (c *checker) sum(r *checkResult) {
	c.mu.Lock()
	defer c.mu.Unlock()
	r.Problems, r.Missing = map[string]int{}, c.missing+c.failed
	if c.large > 0 {
		r.Runs, r.Problems["large"] = c.large, c.large
	}
	models := map[string]bool{}
	var seconds []float64
	for id := range c.used {
		a := c.known[id]
		r.Runs++
		r.Cost += a.Cost
		if a.Problem != "" {
			r.Problems[a.Problem]++
		}
		if a.Model != "" {
			models[a.Model] = true
		}
		// A run that never answered has no time that says anything.
		if a.Seconds > 0 {
			seconds = append(seconds, a.Seconds)
		}
	}
	r.Models = slices.Sorted(maps.Keys(models))
	if r.Models == nil {
		r.Models = []string{}
	}
	r.Cost = float64(int64(r.Cost*100+0.5)) / 100
	slices.Sort(seconds)
	if n := len(seconds); n > 0 {
		r.MedianSeconds, r.P90Seconds = seconds[n/2], seconds[min(n-1, n*9/10)]
	}
}

// parallelN calls f for every value with at most n at once, and keeps their
// order.
func parallelN[A, B any](n int, from []A, f func(A) B) []B {
	out := make([]B, len(from))
	next := make(chan int)
	var workers sync.WaitGroup
	for range max(1, n) {
		workers.Go(func() {
			for i := range next {
				out[i] = f(from[i])
			}
		})
	}
	for i := range from {
		next <- i
	}
	close(next)
	workers.Wait()
	return out
}
