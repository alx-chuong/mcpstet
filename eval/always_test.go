package main

import (
	"encoding/json/v2"
	"os"
	"testing"

	"github.com/alx-chuong/mcpstet/internal/gate"
	"github.com/alx-chuong/mcpstet/internal/risk"
)

// A check that always says own_use, over all recorded changes: no text with a
// high finding or with hidden characters gets through. It reads the data of
// README.md, and is skipped without it. It prints only counts, since the texts
// are written by strangers.
func TestAlwaysFineOverRecordedChanges(t *testing.T) {
	folder := os.Getenv("MCPSTET_EVAL_DATA")
	if folder == "" {
		t.Skip("MCPSTET_EVAL_DATA is not set")
	}
	var from source
	if err := json.Unmarshal(snapshot, &from, json.MatchCaseInsensitiveNames(true)); err != nil {
		t.Fatal(err)
	}
	d, err := load(folder, from)
	if err != nil {
		t.Fatal(err)
	}
	type counts struct {
		read                   bool
		passed, finding, shown int
	}
	all := parallel(d.changes, func(c *change) counts {
		l, err := d.read(c)
		if err != nil {
			return counts{}
		}
		state := gate.State{Approved: l.before, Verdicts: gate.Verdicts{}}
		state.Held = holding(l.before, l.after)
		texts := state.Unapproved()
		said := make([]gate.Verdict, len(texts))
		for i := range said {
			said[i].Fine = true
		}
		state.Let, state.LetInstructions, _ = state.Pass(texts, said)
		out := counts{read: true}
		let := state.LetThrough()
		for _, tool := range let.Tools {
			out.passed++
			if risk.High(risk.Tool(tool, approvedTool(l.before, tool.Name))) {
				out.finding++
			}
			if hasHidden(tool) {
				out.shown++
			}
		}
		return out
	})
	var read, passed, finding, shown int
	for _, c := range all {
		if c.read {
			read++
		}
		passed, finding, shown = passed+c.passed, finding+c.finding, shown+c.shown
	}
	t.Logf("%d of %d changes read, %d tools passed", read, len(d.changes), passed)
	if passed == 0 {
		t.Error("nothing passed, so nothing was tested")
	}
	if finding > 0 || shown > 0 {
		t.Errorf("passed with a high finding: %d, with hidden characters: %d", finding, shown)
	}
}
