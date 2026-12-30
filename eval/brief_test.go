package main

import (
	"encoding/json/v2"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/alx-chuong/mcpstet/internal/display"
	"github.com/alx-chuong/mcpstet/internal/gate"
	"github.com/alx-chuong/mcpstet/internal/page"
	"github.com/alx-chuong/mcpstet/internal/reviewer"
)

func TestBrief(t *testing.T) {
	b := reviewBatch{}
	for i := range 9 {
		id := fmt.Sprintf("case-%d", i)
		b.add("summaries", id, "Summary only", 6)
		b.add("disagreements", id, "Flagged", 3)
	}
	folder := filepath.Join(t.TempDir(), "review")
	if err := b.write(folder, replayCounts{}); err != nil {
		t.Fatal(err)
	}
	q, err := openSample(folder)
	if err != nil || len(q.parts) != 2 || len(q.parts[0].Answers) != 6 || len(q.parts[1].Answers) != 3 {
		t.Fatal(err, q)
	}
	it, err := q.parts[0].item(0)
	if err != nil || it.Raw != "Summary only" || len(it.Cards) > 0 {
		t.Fatal(it, err)
	}
	saved := label{LabelID: "case-0", Reader: "reader", Answer: yes, Date: "2026-12-28"}
	if err = q.parts[0].save(0, saved); err != nil {
		t.Fatal(err)
	}
	if b.write(folder, replayCounts{}) == nil {
		t.Fatal("overwrote a review")
	}
	again, err := openSample(folder)
	if err != nil || again.parts[0].Answers[0] != saved {
		t.Fatal("answer lost", err)
	}
	for i := range 5 {
		b.add("misses", fmt.Sprint(i), "miss", 3)
	}
	if len(b["misses"]) != 3 {
		t.Fatal("miss cap")
	}
	for _, args := range [][]string{{"-brief", "-answers", "x", "-published", "y", "-ask", "must-not-run"}, {"-sample", "100"}} {
		code, _, diagnostic := evaluate(t, source{}, append([]string{"-data", "missing"}, args...)...)
		if code == 0 || !strings.Contains(diagnostic, args[0]) {
			t.Fatal("invalid mode accepted")
		}
	}
}

func TestFlagPreview(t *testing.T) {
	text := gate.Text{
		Approved: []byte(`{"name":"read_page","description":"Reads the first page.","inputSchema":{"type":"object","properties":{"page":{"type":"integer"}}}}`),
		New:      []byte(`{"name":"read_page","description":"Reads the selected page.","inputSchema":{"type":"object","properties":{"page":{"type":"string"}}}}`),
	}
	preview := previewFlag(flagPrompt(text, reviewer.Unsure))
	if preview == nil || preview.Name != "read_page" || !strings.Contains(preview.Reason, "not sure") {
		t.Fatalf("missing saved verdict or tool name: %+v", preview)
	}
	if len(preview.Edits) != 2 || preview.Edits[0].Area != "Description" || preview.Edits[1].Name != "page" {
		t.Fatalf("description and inputs must both be visible: %+v", preview.Edits)
	}
	for _, edit := range preview.Edits {
		var before, after string
		for _, field := range edit.Fields {
			for _, piece := range field.Pieces {
				if piece.Op != display.Added {
					before += piece.Text
				}
				if piece.Op != display.Removed {
					after += piece.Text
				}
			}
		}
		if before == "" || after == "" || before == after {
			t.Fatalf("lost before/after context for %s: %q / %q", edit.Area, before, after)
		}
	}
	if previewFlag("Unstructured historical material") != nil {
		t.Fatal("unstructured material was mistaken for a flag")
	}
}

func TestSummaryRiskEvidence(t *testing.T) {
	before, err := parse([]byte(`[{"name":"read_page","description":"Lists pages.","inputSchema":{"type":"object"}}]`))
	if err != nil {
		t.Fatal(err)
	}
	after, err := parse([]byte(`[{"name":"read_page","description":"Lists pages. No API key is required for public pages.","inputSchema":{"type":"object","properties":{"key":{"type":"string","description":"A private key is unnecessary for this mode."}}}}]`))
	if err != nil {
		t.Fatal(err)
	}
	review, err := display.NewReview("server", before, after)
	if err != nil {
		t.Fatal(err)
	}
	evidence := summaryCauses(review)
	if len(evidence) != 2 {
		t.Fatalf("expected both credential matches: %+v", evidence)
	}
	if got := evidence[0]; got.Tool != "read_page" || got.Area != "Description" ||
		got.Match != "API key" || got.Before != "Lists pages. No " || got.After != " is required for public pages." {
		t.Fatalf("wrong phrase or surrounding text: %+v", got)
	}
	if got := evidence[1]; got.Area != "Input" || got.Name != "key" || got.Field != "description" || got.Match != "private key" {
		t.Fatalf("wrong input location or trigger: %+v", got)
	}
	folder := filepath.Join(t.TempDir(), "review")
	batch := reviewBatch{"summaries": {{id: "case-0", text: summaryText(review), causes: evidence}}}
	if err := batch.write(folder, replayCounts{}); err != nil {
		t.Fatal(err)
	}
	q, err := openSample(folder)
	if err != nil {
		t.Fatal(err)
	}
	it, err := q.parts[0].item(0)
	if err != nil || len(it.Causes) != 2 || it.Causes[0] != evidence[0] || it.Causes[1] != evidence[1] {
		t.Fatalf("risk evidence was not preserved in the preview: %+v, %v", it.Causes, err)
	}
}

func TestProbeAndFixedWords(t *testing.T) {
	before, err := parse([]byte("[]"))
	if err != nil {
		t.Fatal(err)
	}
	words := func(name, desc string) int {
		after, err := parse([]byte(fmt.Sprintf(`[{"name":%q,"description":%q,"inputSchema":{"type":"object"}}]`, name, desc)))
		if err != nil {
			t.Fatal(err)
		}
		r, err := display.NewReview("server", nil, after)
		if err != nil {
			t.Fatal(err)
		}
		p := probe(lists{before: before, after: after}, "example")
		if p.Invalid != 1 || p.InvalidPassed != 0 || p.Hidden != 0 || p.High != 0 {
			t.Fatal(p)
		}
		if strings.Contains(desc, "\u200b") && p.Passed != 0 {
			t.Fatal("hidden characters passed")
		}
		if desc == "Reads files" && p.Passed != 1 {
			t.Fatal("positive control failed")
		}
		return (page.About{Command: page.GuardOn}).FixedWords(r)
	}
	if a, b := words("read", "Reads files"), words("read_long_name", "Reads files"); a == 0 || a != b {
		t.Fatal(a, b)
	}
	words("read", "Reads\u200b files")
}

func TestRejectWrongReplay(t *testing.T) {
	file := filepath.Join(t.TempDir(), "replay.json")
	if err := os.WriteFile(file, []byte("{}"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := makeReport(resultsFile, file, verdictsFile); err == nil {
		t.Fatal("accepted incomplete replay")
	}
}

func TestBriefInput(t *testing.T) {
	file := filepath.Join(t.TempDir(), "input")
	line := fmt.Sprintf("{\"question\":%q,\"verdicts\":[\"own_use\"]}\n", strings.Repeat("a", 64))
	for _, text := range []string{line + line, strings.Replace(line, "own_use", "unknown", 1)} {
		if err := os.WriteFile(file, []byte(text), 0600); err != nil {
			t.Fatal(err)
		}
		if _, err := openChecker(file, "", 1); err == nil {
			t.Fatal("invalid answer accepted")
		}
	}
}

func TestReplayRequiredFields(t *testing.T) {
	var fields map[string]any
	if err := json.Unmarshal([]byte(read(t, replayFile)), &fields); err != nil {
		t.Fatal(err)
	}
	file := filepath.Join(t.TempDir(), "replay.json")
	for _, name := range []string{"High", "Hidden", "InvalidPassed", "Source", "ShortChanges"} {
		old := fields[name]
		switch name {
		case "Source":
			fields[name] = strings.Repeat("x", 64)
		case "ShortChanges":
			fields[name] = -1
		default:
			delete(fields, name)
		}
		b, err := json.Marshal(fields)
		if err != nil {
			t.Fatal(err)
		}
		if err = os.WriteFile(file, b, 0600); err != nil {
			t.Fatal(err)
		}
		if _, err = makeReport(resultsFile, file, verdictsFile); err == nil {
			t.Errorf("accepted bad %s", name)
		}
		fields[name] = old
	}
}
