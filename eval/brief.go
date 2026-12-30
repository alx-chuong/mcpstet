package main

import (
	"crypto/sha256"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"

	"github.com/alx-chuong/mcpstet/internal/catalog"
	"github.com/alx-chuong/mcpstet/internal/display"
	"github.com/alx-chuong/mcpstet/internal/gate"
	"github.com/alx-chuong/mcpstet/internal/guard"
	"github.com/alx-chuong/mcpstet/internal/page"
	"github.com/alx-chuong/mcpstet/internal/reviewer"
	"github.com/alx-chuong/mcpstet/internal/risk"
	"github.com/alx-chuong/mcpstet/internal/words"
)

// Only counts leave the local review folder.
type replayCounts struct {
	Base, Source                                                             string
	Keys, Large, Read, Skipped, Passed, High, Hidden, Invalid, InvalidPassed int
	Changes, ShortChanges, First, ShortFirst, FirstSkipped, Misses           int
}

type promptCard struct {
	id, text string
	causes   []cause
}
type reviewBatch map[string][]promptCard

func (b reviewBatch) add(kind, id, text string, limit int) {
	if len(b[kind]) < limit {
		b[kind] = append(b[kind], promptCard{id: id, text: text})
	}
}

func stringOrNull(v []byte) string {
	if len(v) == 0 {
		return "null"
	}
	return string(v)
}

func flagPrompt(text gate.Text, verdict reviewer.Verdict) string {
	reason := (reviewer.Answer{Verdict: verdict}).Sentence(text.Instructions, 1)
	return fmt.Sprintf("%s.\n\nPreviously approved (null for a new tool)\n%s\n\nProposed\n%s",
		reason, stringOrNull(text.Approved), text.New)
}

type flagPreview struct {
	Reason string         `json:"reason"`
	Name   string         `json:"name"`
	Edits  []display.Edit `json:"edits"`
}

func previewFlag(raw string) *flagPreview {
	lines := strings.Split(strings.TrimSuffix(raw, "\n"), "\n")
	if len(lines) != 7 || lines[2] != "Previously approved (null for a new tool)" || lines[5] != "Proposed" {
		return nil
	}
	var before, after jsontext.Value
	if json.Unmarshal([]byte(lines[3]), &before) != nil || json.Unmarshal([]byte(lines[6]), &after) != nil {
		return nil
	}
	if before.Kind() == 'n' {
		before = nil
	}
	var name struct {
		Name string `json:"name"`
	}
	if after.Kind() == '{' {
		_ = json.Unmarshal(after, &name)
	}
	var budget words.Budget
	return &flagPreview{lines[0], display.Clean(name.Name), display.Join(display.Edits(before, after, nil, &budget))}
}

func (b reviewBatch) write(folder string, r replayCounts) error {
	if err := os.Mkdir(folder, 0700); err != nil {
		return err
	}
	for kind, cards := range b {
		dir := filepath.Join(folder, kind)
		var labels []label
		for i, card := range cards {
			id := strings.TrimPrefix(card.id, "urn:uuid:")
			if !plainID.MatchString(id) && !plainID.MatchString(strings.TrimPrefix(id, "simple-")) {
				return fmt.Errorf("invalid sample ID")
			}
			path := filepath.Join(dir, fmt.Sprintf("%03d-%s", i+1, id))
			if err := os.MkdirAll(path, 0700); err != nil {
				return err
			}
			if err := os.WriteFile(filepath.Join(path, "prompt.txt"), []byte(card.text), 0600); err != nil {
				return err
			}
			if len(card.causes) > 0 {
				evidence, err := json.Marshal(card.causes)
				if err != nil {
					return err
				}
				if err := os.WriteFile(filepath.Join(path, "risk.json"), evidence, 0600); err != nil {
					return err
				}
			}
			labels = append(labels, label{LabelID: card.id})
		}
		if err := writeLabels(filepath.Join(dir, "labels.jsonl"), labels); err != nil {
			return err
		}
	}
	data, err := json.Marshal(r, jsontext.WithIndent("  "))
	if err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(folder, "replay.json"), append(data, '\n'), 0600)
}

// Show the actual summary first. Keep additions and removals distinct.
func summaryText(r display.Review) string {
	s := (page.About{Command: page.GuardReview}).Summary(r)
	lines := []string{s.Level.Title(), s.Title, s.Lead.Plain(), s.Question(r.First)}
	for _, v := range s.Can {
		lines = append(lines, v.Plain())
	}
	if rest := s.Rest(); rest != "" {
		lines = append(lines, rest)
	}
	if len(s.Words) > 0 {
		lines = append(lines, s.QuestionWords())
		for _, w := range s.Words {
			var text strings.Builder
			text.WriteString(w.Label.Plain() + " ")
			for _, p := range w.Pieces {
				if p.Op != "" {
					text.WriteString("[" + p.Op + " " + p.Text + "]")
				} else {
					text.WriteString(p.Text)
				}
			}
			lines = append(lines, text.String())
		}
	}
	lines = append(lines, display.QuestionRisk)
	for _, v := range s.Risks {
		lines = append(lines, v.Plain())
	}
	if s.MoreRisks > 0 {
		lines = append(lines, fmt.Sprintf("and %d more notices", s.MoreRisks))
	}
	return strings.Join(append(lines, display.QuestionToDo, s.ToDo), "\n")
}

func summaryCauses(r display.Review) []cause {
	var evidence []cause
	for _, it := range r.Items {
		for f := range it.RiskMatches() {
			evidence = append(evidence, describeCause(f))
		}
	}
	return evidence
}

func probe(l lists, id string) replayCounts {
	state := gate.State{Approved: l.before, Verdicts: gate.Verdicts{}, Held: holding(l.before, l.after)}
	texts := state.Unapproved()
	var r replayCounts
	if len(texts) == 0 {
		return r
	}
	noise := sha256.Sum256([]byte(id))
	q := guard.ReviewQuestion(state.Approved.Tools, texts)
	answers, err := q.Check(noise[:])
	var said []gate.Verdict
	if err == nil {
		for _, a := range answers {
			said = append(said, gate.Verdict{Fine: a.Verdict == "own_use"})
		}
	}
	state.Let, state.LetInstructions, _ = state.Pass(texts, said)
	r.Invalid = len(texts)
	r.InvalidPassed = state.LetThrough().Count()
	state.Let, state.LetInstructions, _ = state.Pass(texts, allFine(state, texts))
	for _, t := range state.LetThrough().Tools {
		r.Passed++
		add(&r.High, risk.High(risk.Tool(t, approvedTool(l.before, t.Name))))
		add(&r.Hidden, hasHidden(t))
	}
	return r
}

func replay(d *data, out, answers, attacks string, from source) error {
	if _, err := os.Lstat(out); !os.IsNotExist(err) {
		return fmt.Errorf("use a fresh review folder: %s", out)
	}
	c, err := openChecker(answers, "", 4)
	if err != nil {
		return err
	}
	b := reviewBatch{}
	c.brief = &b
	var original results
	data, err := os.ReadFile(resultsFile)
	if err != nil {
		return err
	}
	if err = json.Unmarshal(data, &original); err != nil {
		return err
	}
	hash := sha256.New()
	for _, pattern := range []string{"*.go", "../internal/*/*.go", "../go.mod", "go.mod", "simple.jsonl", "data.json"} {
		paths, err := filepath.Glob(pattern)
		if err != nil {
			return err
		}
		for _, path := range paths {
			if strings.HasSuffix(path, "_test.go") || path == "report.go" || strings.HasPrefix(path, "audit") {
				continue
			}
			raw, err := os.ReadFile(path)
			if err != nil {
				return err
			}
			fmt.Fprintf(hash, "%s:%x\n", filepath.ToSlash(path), sha256.Sum256([]byte(strings.ReplaceAll(string(raw), "\r\n", "\n"))))
		}
	}
	r := replayCounts{Base: original.Commit, Source: fmt.Sprintf("%x", hash.Sum(nil))}
	type measuredChange struct {
		m      measured
		counts replayCounts
		words  int
	}
	rows := parallel(d.changes, func(ch *change) measuredChange {
		l, err := d.read(ch)
		if err != nil {
			return measuredChange{m: measured{change: ch, err: err}}
		}
		row := measuredChange{m: measured{change: ch}, counts: probe(l, ch.LabelID)}
		review, err := display.NewReview("server", l.before, l.after)
		row.m.err = err
		if err == nil {
			row.m.items = len(review.Items)
			if row.m.items > 0 && ch.server.half() == heldOut {
				row.words = (page.About{Command: page.GuardReview}).FixedWords(review)
			}
		}
		return row
	})
	var all []measured
	for _, row := range rows {
		all = append(all, row.m)
		if row.m.err != nil {
			r.Skipped++
			continue
		}
		r.Read++
		p := row.counts
		r.Passed += p.Passed
		r.High += p.High
		r.Hidden += p.Hidden
		r.Invalid += p.Invalid
		r.InvalidPassed += p.InvalidPassed
		if row.words > 0 {
			r.Changes++
			add(&r.ShortChanges, row.words <= 90)
		}
	}
	check := checkResult{Half: heldOut}
	check.Ordinary = []ordinaryResult{c.ordinary(d, all, heldOut, packages, checkSize), c.ordinary(d, all, heldOut, remote, checkRemote)}
	if check.Simple, err = c.simple(simpleFile, false); err != nil {
		return err
	}
	if check.Published, err = c.published(attacks, from.Published); err != nil {
		return err
	}
	c.sum(&check)
	if len(c.used) != len(c.known) || check.Missing != 0 || !reflect.DeepEqual(&check, original.Check) {
		return fmt.Errorf("saved run does not match, %d missing answers, %d matched keys", check.Missing, len(c.used))
	}
	r.Keys = len(c.used)
	r.Large = c.large
	chosen, _ := choose(all, sampleSize, sampleSeed)
	for _, ch := range chosen {
		l, err := d.read(ch)
		if err != nil {
			return err
		}
		review, err := display.NewReview("server", l.before, l.after)
		if err != nil {
			return err
		}
		b["summaries"] = append(b["summaries"], promptCard{
			id: ch.LabelID, text: summaryText(review), causes: summaryCauses(review),
		})
	}
	if len(b["summaries"]) != 6 || len(b["disagreements"]) != 3 {
		return fmt.Errorf("incomplete review sample")
	}
	r.Misses = len(b["misses"])
	freq := map[string]int{}
	for _, s := range d.servers {
		if s.half() == heldOut && s.List != "" {
			freq[s.List]++
		}
	}
	keys := slices.Sorted(maps.Keys(freq))
	for i, n := range parallel(keys, func(key string) int {
		raw, err := d.list(key)
		if err != nil {
			return -1
		}
		list, err := parse(raw)
		if err != nil {
			return -1
		}
		review, err := display.NewReview("server", nil, list)
		if err != nil {
			return -1
		}
		return (page.About{Command: page.GuardOn}).FixedWords(review)
	}) {
		count := freq[keys[i]]
		if n < 0 {
			r.FirstSkipped += count
			continue
		}
		r.First += count
		if n <= 120 {
			r.ShortFirst += count
		}
	}
	return b.write(out, r)
}

// holding is what is held after the server sent a list.
func holding(before, after *catalog.Catalog) gate.Held {
	var held gate.Held
	for _, t := range after.Tools {
		if a := approvedTool(before, t.Name); a == nil || a.Fingerprint != t.Fingerprint {
			held.Tools = append(held.Tools, t)
		}
	}
	return held
}

func approvedTool(c *catalog.Catalog, name string) *catalog.Tool {
	for i := range c.Tools {
		if c.Tools[i].Name == name {
			return &c.Tools[i]
		}
	}
	return nil
}

// hasHidden looks at a definition with its own walk, not the one of the rules.
func hasHidden(t catalog.Tool) bool {
	found := false
	catalog.Walk(t.Definition, func(path []string, v jsontext.Value) {
		found = found || len(path) > 0 && display.CountHidden(path[len(path)-1]) > 0 ||
			v.Kind() == '"' && display.CountHidden(catalog.Text(v)) > 0
	})
	return found
}
