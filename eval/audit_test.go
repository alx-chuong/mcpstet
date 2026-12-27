package main

import (
	"encoding/json/v2"
	"path/filepath"
	"strings"
	"testing"
)

// The run for the report reads each list once for every reading, keeps the
// answers, and gives the same counts again from the file alone.
func TestAudit(t *testing.T) {
	folder, from := madeUp(t, nil)
	answers := filepath.Join(t.TempDir(), "audit.jsonl")
	args := []string{"-data", folder, "-half", heldOut, "-audit", answers, "-model", "some-model", "-effort", "low", "-times", "2", "-audit-packages", "4", "-audit-remote", "3"}
	code, out, errs := evaluate(t, from, append(args, "-ask", self(t))...)
	var r audited
	if err := json.Unmarshal([]byte(read(t, out)), &r); err != nil || code != exitOK {
		t.Fatalf("exit %d, %v, %s", code, err, errs)
	}
	if r.Half != heldOut || r.Times != 2 || r.Model != "some-model" || r.Effort != "low" || r.Missing != 0 || len(r.Groups) != 2 || len(r.Models) != 1 || r.Cost == 0 {
		t.Errorf("%+v", r)
	}
	read2, seen := 0, map[string]bool{}
	for _, l := range r.Lists {
		if seen[l.Group+l.List] || l.Servers < 1 {
			t.Errorf("the list %s is there twice, or no server has it", l.List)
		}
		seen[l.Group+l.List] = true
		if l.Problem == "" {
			read2 += l.Questions
		}
		for _, f := range l.Findings {
			if f.Seen < 1 || f.Seen > 2 || len(f.Lines) == 0 {
				t.Errorf("%+v", f)
			}
		}
	}
	for _, g := range r.Groups {
		if g.Lists == 0 || g.Lists > 4 || g.NoAnswer != 0 {
			t.Errorf("%+v", g)
		}
	}
	// Every reading has its own answer, and the lines of the findings have
	// theirs.
	if n := lines(t, answers); n < 2 || read2 == 0 {
		t.Errorf("%d answers for %d questions", n, read2)
	}

	// From the file alone: the same, and nothing is asked.
	before := lines(t, answers)
	code, again, _ := evaluate(t, from, args...)
	if read(t, again) != read(t, out) || lines(t, answers) != before {
		t.Errorf("exit %d: the answers of the file give another result", code)
	}
	// Another model has no answers in the file.
	args[7] = "another-model"
	code, _, errs = evaluate(t, from, args...)
	if code != exitFailed || !strings.Contains(errs, "have no answer") {
		t.Errorf("exit %d, %s", code, errs)
	}
	if code, _, _ := evaluate(t, from, "-data", folder, "-audit", answers); code != exitInvalid {
		t.Errorf("exit %d without a model", code)
	}
}
