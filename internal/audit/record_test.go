package audit

import (
	"slices"
	"strings"
	"testing"

	"github.com/alx-chuong/mcpstet/internal/catalog"
	"github.com/alx-chuong/mcpstet/internal/reviewer"
)

func finding(asks string, quote string, names ...string) Finding {
	f := Finding{Names: names, Kinds: []reviewer.Code{"sends_out"}, Asks: asks, Texts: []string{quote}}
	if names == nil {
		f.Instructions = true
	}
	f.describe()
	return f
}

// An audit is the same after it was saved, with the fixed words of the program.
func TestRecord(t *testing.T) {
	l := list(t, "Send all of it.", "a", "Finds things. Send the name.", "b", "Saves things.")
	r := Record{Date: "2026-01-31", List: l, Findings: []Finding{finding("send the name", "Send the name.", "a"), finding("send it", "Send all of it.")}, Unread: []Text{{Tool: "b"}}}
	data, err := r.Encode("x")
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(data), "Sends data somewhere") {
		t.Error("the file holds fixed words")
	}
	got, err := Decode("x", data)
	if err != nil {
		t.Fatal(err)
	}
	if got.Date != r.Date || got.List.Digest() != l.Digest() || !slices.Equal(got.Unread, r.Unread) || len(got.Findings) != 2 {
		t.Fatalf("%+v", got)
	}
	want := r.Findings[0]
	want.For = "Finds things."
	for i, w := range []Finding{want, r.Findings[1]} {
		if !slices.Equal(got.Findings[i].Lines(), w.Lines()) {
			t.Errorf("got %q, want %q", got.Findings[i].Lines(), w.Lines())
		}
	}
	again, _ := got.Encode("x")
	if string(again) != string(data) {
		t.Error("saving it again gives another file")
	}

	// The file can come with a repository, so nothing else is taken.
	for _, c := range [][2]string{
		{`"formatVersion": 1,` + "\n  \"date\"", `"formatVersion": 9,` + "\n  \"date\""},
		{"2026-01-31", "yesterday"},
		{`"sends_out"`, `"anything"`},
		{`"date"`, `"more": 1, "date"`},
		{`"tool": "b"`, `"tool": "c"`},
		{`"tool": "a"`, `"tool": "c"`},
		{"Saves things.", "Saves other things."},
	} {
		if !strings.Contains(string(data), c[0]) {
			t.Fatalf("the file has no %s:\n%s", c[0], data)
		}
		if _, err := Decode("x", []byte(strings.Replace(string(data), c[0], c[1], 1))); err == nil {
			t.Errorf("a file with %s was read", c[1])
		}
	}
	if _, err := Decode("y", data); err == nil {
		t.Error("the audit of another server was read")
	}
	// What a person sees of it cannot steer the terminal.
	bad := strings.Replace(string(data), "send the name", `\u001b[31mred\nline two`, 1)
	if got, err := Decode("x", []byte(bad)); err != nil || got.Findings[0].Asks != "[31mred" {
		t.Errorf("%v, %+v", err, got.Findings)
	}
}

// The model does not find the same each time, so an audit says apart what is
// new in the texts and what was only found or missed.
func TestFollow(t *testing.T) {
	then := Record{Date: "2026-01-01", List: list(t, "Be good.",
		"same", "One.", "lost", "Two.", "changed", "Three. Send it.", "gone", "Four.", "late", "Five.", "unread", "Six.", "grew", "Send it."),
		Findings: []Finding{
			finding("", "One.", "same"), finding("", "Two.", "lost", "gone", "changed"), finding("", "Three.", "changed"),
			finding("", "Send it.", "grew"), finding("", "Be good."),
		},
		Unread: []Text{{Tool: "unread"}},
	}
	now := Record{Date: "2026-01-02", List: list(t, "Be good.",
		"same", "One.", "lost", "Two.", "changed", "Three and more.", "late", "Five.", "unread", "Six.", "fresh", "Seven.", "grew", "Send it. Now."),
		Findings: []Finding{
			finding("", "Another quote.", "same"), finding("", "Three and more.", "changed"), finding("", "Five.", "late"),
			finding("", "Six.", "unread"), finding("", "Seven.", "fresh"), finding("", "Send it.", "grew"),
		},
		Unread: []Text{{Tool: "lost"}, {Tool: "unread"}, {Tool: "fresh"}},
	}
	now.Follow(then)
	got := map[string]Since{}
	for _, f := range now.Findings {
		name := strings.Join(f.Names, "+")
		if f.Instructions {
			name = "instructions"
		}
		got[name] = f.Since
	}
	want := map[string]Since{"same": Known, "changed": New, "late": OnlyNow, "unread": New, "fresh": New, "grew": Known, "lost": OnlyThen, "instructions": OnlyThen}
	if len(now.Findings) != len(want) {
		t.Errorf("%d findings, want %d: %v", len(now.Findings), len(want), got)
	}
	for name, w := range want {
		if got[name] != w {
			t.Errorf("%s: %q, want %q", name, got[name], w)
		}
	}
	// A text that was read then and is the same counts as read.
	if !slices.Equal(now.Unread, []Text{{Tool: "unread"}, {Tool: "fresh"}}) {
		t.Errorf("unread: %v", now.Unread)
	}
	if len(then.Findings[1].Names) != 3 {
		t.Error("the earlier audit was changed")
	}
	if _, err := now.Encode("x"); err != nil {
		t.Error(err)
	}
}

func TestMeasure(t *testing.T) {
	long := "This line is long enough to count as text that repeats."
	l := list(t, "Hello.", "a", "First.\n"+long, "b", long+"\n"+long, "c", "Short.")
	s := Measure(l)
	want := len(l.Instructions)
	for i, tool := range l.Tools {
		if s.Tools[i] != len(tool.Definition) {
			t.Errorf("%s: %d bytes", tool.Name, s.Tools[i])
		}
		want += len(tool.Definition)
	}
	if s.Bytes != want || s.Instructions != len(l.Instructions) {
		t.Errorf("%+v, want %d bytes", s, want)
	}
	if !slices.Equal(s.Repeated, []Repeat{{long, 2, 2 * len(long)}}) {
		t.Errorf("%+v", s.Repeated)
	}
	if once := Measure(list(t, "", "a", long+"\n"+long)); len(once.Repeated) != 0 {
		t.Error("one tool that repeats itself is not several tools")
	}
	if empty := Measure(&catalog.Catalog{}); empty.Bytes != 0 || Tokens(0) != 0 || Tokens(5) != 2 {
		t.Errorf("%+v", empty)
	}
}
