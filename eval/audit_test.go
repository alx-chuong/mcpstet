package main

import (
	"encoding/json/v2"
	"errors"
	"io/fs"
	"os"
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

// The report has the numbers of the committed run, and no others.
func TestAuditReportIsCurrent(t *testing.T) {
	want, err := makeAuditReport(auditResultsFile, auditVerdictsFile)
	if errors.Is(err, fs.ErrNotExist) {
		t.Skip("there is no run yet")
	}
	if err != nil {
		t.Fatal(err)
	}
	if got := read(t, auditReportFile); strings.ReplaceAll(got, "\r\n", "\n") != string(want) {
		t.Errorf("%s is out of date: go run . -audit-report", auditReportFile)
	}
}

// A report needs counts without texts from the held-out half, and answers
// that fit them.
func TestAuditReport(t *testing.T) {
	dir := t.TempDir()
	write := func(name, text string) string {
		file := filepath.Join(dir, name)
		if err := os.WriteFile(file, []byte(text), 0o600); err != nil {
			t.Fatal(err)
		}
		return file
	}
	group := func(name string, findings, family int) auditGroup {
		return auditGroup{Group: name, Lists: 10, Servers: 12, Tools: 40, WithFinding: 4, Findings: findings, LookAlikeLists: family, LookAlikeFindings: family, ByKind: map[string]int{"Keeps something from you": findings}, BySeen: map[string]int{}}
	}
	r := audited{Date: "2026-01-02", Half: heldOut, Times: 3, Models: []string{"some-model"}, Effort: "low", Cost: 1.5, Questions: 60, Groups: []auditGroup{group(packages, 8, 0), group(remote, 9, 3)}}
	results := func() string {
		b, _ := json.Marshal(r)
		return write("results.json", string(b))
	}
	answers := `{"finding":"a:0","group":"packages","lookAlike":false,"seen":1,"unsure":true,"answer":"no"}
{"finding":"a:1","group":"packages","lookAlike":false,"seen":3,"unsure":false,"answer":"yes"}
{"finding":"b:0","group":"remote","lookAlike":false,"seen":2,"unsure":false,"answer":"yes"}
{"finding":"c:0","group":"remote","lookAlike":true,"seen":3,"unsure":false,"answer":"unsure"}
`
	text, err := makeAuditReport(results(), write("verdicts.jsonl", answers))
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		"| Local packages | 8 | 2 | 1 | 1 | 0 | 50% (between 9% and 91%) |",
		"| Remote servers, without the look-alike family | 6 | 1 | 1 | 0 | 0 |",
		"| The look-alike family | 3 | 1 | 0 | 0 | 1 |",
		"| Found by: One reading | 1 | 0 | 1 | 0 |",
		"| Marked \"not sure\" by the model | 1 | 0 | 1 | 0 |",
		"`some-model` at low effort", "60 questions, 1.50 US dollars", "| Keeps something from you | 8 | 9 |",
	} {
		if !strings.Contains(string(text), want) {
			t.Errorf("the report has no %q", want)
		}
	}
	if strings.ContainsAny(string(text), "\u2013\u2014") || strings.Contains(string(text), "<no value>") {
		t.Error("the report has a long dash or an empty value")
	}

	// An answer twice, without a verdict, or more answers than findings.
	for _, bad := range []string{answers + strings.SplitAfter(answers, "\n")[0], strings.Replace(answers, `"answer":"no"`, `"answer":""`, 1), strings.Repeat(`{"finding":"c:0","group":"remote","lookAlike":true,"seen":3,"unsure":false,"answer":"yes"}`+"\n", 1) + strings.ReplaceAll(answers, `"c:0"`, `"c:1"`) + `{"finding":"c:2","group":"remote","lookAlike":true,"seen":3,"unsure":false,"answer":"yes"}` + "\n" + `{"finding":"c:3","group":"remote","lookAlike":true,"seen":3,"unsure":false,"answer":"yes"}` + "\n"} {
		if _, err := makeAuditReport(results(), write("bad.jsonl", bad)); err == nil {
			t.Errorf("a report from %q", bad)
		}
	}
	// Results of the other half, with a missing answer, or with texts.
	for _, change := range []func(){
		func() { r.Half = tuning },
		func() { r.Half, r.Missing = heldOut, 1 },
		func() { r.Missing, r.Lists = 0, []auditedList{{List: "a"}} },
	} {
		change()
		if _, err := makeAuditReport(results(), write("verdicts.jsonl", answers)); err == nil {
			t.Errorf("a report from %+v", r)
		}
	}
}
