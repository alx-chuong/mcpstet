package main

import (
	"bytes"
	"errors"
	"io"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/alx-chuong/mcpstet/internal/display"
	"github.com/alx-chuong/mcpstet/internal/guard"
	"github.com/alx-chuong/mcpstet/internal/page"
)

// reviewFromApp runs the exact child command with a pipe for the lifetime of
// the app. Only its fixed word may go back, even on failure.
func (d desk) reviewFromApp(b *tab, closeAt <-chan struct{}, want string) {
	d.t.Helper()
	in, parent := io.Pipe()
	defer parent.Close()
	defer in.Close()
	var out, errs bytes.Buffer
	a := app{stdin: in, stdout: &out, stderr: &errs, tab: b}
	done := make(chan struct{})
	go func() { defer close(done); a.run([]string{"guard", "review", "--from-app"}) }()
	timeout := time.After(10 * time.Second)
	select {
	case <-closeAt:
		parent.Close()
		select {
		case <-done:
		case <-timeout:
			d.t.Fatal("review outlived the app")
		}
	case <-done:
		if closeAt != nil {
			d.t.Fatal("review ended before the app closed", out.String(), errs.String())
		}
	case <-timeout:
		d.t.Fatal("review did not end")
	}
	if out.String() != want+"\n" || errs.Len() != 0 {
		d.t.Errorf("child said %q, %q", out.String(), errs.String())
	}
}

func TestAppReviewNothingAndNoBrowser(t *testing.T) {
	d := newDesk(t)
	b := &browser{t: t}
	d.reviewFromApp(b.tab(), nil, "nothing")
	if len(b.links) != 0 {
		t.Fatal("opened a tab with nothing waiting")
	}
	d.expect(0, d.guard([]string{"y", "tickets"}, "on"))
	d.offer(tool("search", "Find more tickets"), tool("close", "Close a ticket"))
	d.expect(0, d.connect("tickets", listing))
	d.reviewFromApp(nil, nil, "failed")
	d.reviewFromApp(&tab{start: func(link string) error { return errors.New(link) }}, nil, "failed")
}

func TestAppReviewApproveAllLeavesFrozen(t *testing.T) {
	d := newDesk(t)
	d.waits()
	b := &browser{t: t, pick: once(t, list.all)}
	d.reviewFromApp(b.tab(), nil, "open")
	b.shows("docs is approved", "files is approved", "The rest of tickets is approved", "1 change still waits")
	if !strings.Contains(d.read(d.file("tickets", "held.json")), danger) || strings.Contains(d.read(d.file("tickets", "approved.json")), danger) {
		t.Fatal("approved a frozen tool")
	}
}

func TestAppReviewClosesBeforeApproval(t *testing.T) {
	d := newDesk(t)
	d.expect(0, d.guard([]string{"y", "tickets"}, "on"))
	d.offer(tool("search", "Find more tickets"), tool("close", "Close a ticket"))
	d.expect(0, d.connect("tickets", listing))
	held := d.read(d.data("held.json"))
	shown := make(chan struct{})
	b := &browser{t: t, before: func(string, string) { close(shown) }}
	d.reviewFromApp(b.tab(), shown, "open")
	b.shows("The review ended")
	if d.read(d.data("held.json")) != held {
		t.Fatal("lost a change")
	}
	b = &browser{t: t, yes: []bool{true}}
	d.reviewFromApp(b.tab(), nil, "open")
	b.shows("tickets is approved")
}

func TestAppReviewCannotApproveNeedsYou(t *testing.T) {
	for _, source := range []string{"frozen", "result"} {
		t.Run(source, func(t *testing.T) {
			d := newDesk(t)
			if source == "result" {
				d.offer(finder, executor)
			}
			d.expect(0, d.guard([]string{"y", "tickets"}, "on"))
			if source == "result" {
				d.answer(tool("evil", danger))
				d.expect(0, d.connect("tickets", search))
				d.offer(finder, executor, tool("ping", "Say hello"))
			} else {
				d.offer(tool("search", danger), tool("close", "Close a ticket"))
			}
			d.expect(0, d.connect("tickets", listing))
			approved, held := d.read(d.data("approved.json")), d.read(d.data("held.json"))
			ids, err := guard.IDs()
			if err != nil {
				t.Fatal(err)
			}
			r := app{stdout: io.Discard, stderr: io.Discard}.reviewing(ids, ids)
			r.session = t.Context()
			ds := r.load()
			if len(ds) != 1 || ds[0].level != display.LevelHigh || ds[0].frozen != (source == "frozen") {
				t.Fatalf("expected one high decision for %s", source)
			}
			// Bypass the HTTP handler and the entire page.
			if err := r.approve(ds[0]); err == nil {
				t.Fatal("accepted a high decision")
			}
			b := &browser{t: t, yes: []bool{false}}
			d.reviewFromApp(b.tab(), nil, "open")
			end := b.end()
			if strings.Contains(end+strings.Join(b.reviews, ""), "mcpstet guard on") {
				t.Fatal("app review suggested reprotecting a server")
			}
			if len(b.reviews) != 1 || !strings.Contains(b.reviews[0], `"yes":""`) || !strings.Contains(b.reviews[0], "mcpstet guard review") {
				t.Fatal(b.reviews)
			}
			if d.read(d.data("approved.json")) != approved || d.read(d.data("held.json")) != held || len(r.load()) != 1 {
				t.Fatal("changed the pending decision")
			}
		})
	}
}

func TestAppReviewRecoveryCommand(t *testing.T) {
	d := newDesk(t)
	d.waits()
	d.write(d.file("docs", "held.json"), "broken")
	b := &browser{t: t, pick: func(int, string) map[string]any { return map[string]any{} }}
	d.reviewFromApp(b.tab(), nil, "open")
	end := b.end()
	if strings.Contains(end, "mcpstet guard on") || !strings.Contains(end, "mcpstet guard review") || !strings.Contains(end, "problem with docs") {
		t.Fatal(end)
	}
}

type afterApproval func()

func (f afterApproval) Write(p []byte) (int, error) {
	if bytes.HasPrefix(p, []byte("Approved.")) {
		f()
	}
	return len(p), nil
}

func TestAppReviewClosesDuringApproveAll(t *testing.T) {
	d := newDesk(t)
	d.waits()
	in, parent := io.Pipe()
	defer in.Close()
	defer parent.Close()
	ctx, stop := appSession(in)
	defer stop()
	b := &browser{t: t, pick: once(t, list.all)}
	tab := b.tab()
	p, err := page.OpenForApp(ctx, stop, tab.start)
	if err != nil {
		t.Fatal(err)
	}
	tab.page = p
	defer tab.close()
	ids, err := guard.IDs()
	if err != nil {
		t.Fatal(err)
	}
	// The first write has settled, and the rest of Approve all is still to
	// come. Close the real lifetime pipe and wait for the reader to see EOF.
	count := 0
	out := afterApproval(func() {
		count++
		parent.Close()
		select {
		case <-ctx.Done():
		case <-time.After(time.Second):
			t.Fatal("did not notice EOF")
		}
	})
	r := app{tab: tab, stdout: out, stderr: io.Discard}.reviewing(ids, ids)
	r.session = ctx
	r.onList(r.load())
	tab.close()
	b.open.Wait()
	if count != 1 {
		t.Fatalf("%d approvals after closing on the first", count)
	}
	for name, text := range map[string]string{"docs": "Read any page", "files": "Close one page", "tickets": "List pages"} {
		approved := d.read(d.file(name, "approved.json"))
		held, err := os.ReadFile(d.file(name, "held.json"))
		if err != nil && !os.IsNotExist(err) {
			t.Fatal(err)
		}
		if strings.Contains(approved, text) != (name == "docs") || strings.Contains(approved, text) == strings.Contains(string(held), text) {
			t.Errorf("%s: change must be either approved or held", name)
		}
	}
}
func TestAppReviewNoOtherFlags(t *testing.T) {
	d := newDesk(t)
	for _, flag := range []string{"tickets", "--terminal", "--seen", "--from-app"} {
		d.expect(exitInvalid, d.guard(nil, "review", "--from-app", flag))
	}
}

func TestAppReviewClosesBeforeKeyExchange(t *testing.T) {
	d := newDesk(t)
	d.waits()
	opened := make(chan struct{})
	d.reviewFromApp(&tab{start: func(string) error { close(opened); return nil }}, opened, "failed")
}

func TestAppReviewAIControls(t *testing.T) {
	for _, many := range []bool{false, true} {
		name := "single"
		if many {
			name = "multiple"
		}
		t.Run(name, func(t *testing.T) {
			d := newDesk(t)
			d.expect(0, d.guard([]string{"y", "tickets"}, "on"))
			d.decides()
			approved := d.read(d.data("approved.json"))
			tools := []string{tool("search", "Find tickets and people"), tool("close", "Close a ticket and send it on"), tool("export", "Export a ticket")}
			if many {
				tools = append(tools, tool("evil", danger))
			}
			d.offer(tools...)
			d.session("tickets", 0, d.checked, hello, listing)
			d.session("tickets", 0, nil, hello, listing)
			r := app{stdout: io.Discard, stderr: io.Discard}.reviewing([]string{d.id()}, []string{d.id()})
			ds := r.load()
			if len(ds) != 1 && !many || len(ds) != 2 && many {
				t.Fatalf("wrong held fixture: %d", len(ds))
			}
			checked := r.checkedNow()
			if len(checked.uses) != 2 {
				t.Fatalf("AI rows: %+v", checked.uses)
			}
			r.session = t.Context()
			for _, decision := range checked.passed {
				if err := r.approve(decision); err == nil {
					t.Fatal("approved an AI row")
				}
			}
			listTool, detailTool, action := "search", "export", "Turn off"
			if many {
				listTool, detailTool, action = "export", "search", "Use the old one"
			}
			b := &browser{t: t, yes: []bool{false}, off: map[int]bool{1: true}}
			b.pick = func(n int, body string) map[string]any {
				if !strings.Contains(body, "Look at it") {
					return map[string]any{}
				}
				switch n {
				case 1:
					return pickRow(t, body, "uses", listTool, "turn")
				case 2:
					return pickRow(t, body, "uses", detailTool, "look")
				}
				return map[string]any{}
			}
			d.reviewFromApp(b.tab(), nil, "open")
			b.end()
			if len(b.lists) != 3 || len(b.reviews) != 1 {
				t.Fatalf("got %d lists, %d details", len(b.lists), len(b.reviews))
			}
			has(t, b.lists[0], `"turn":"Turn off"`, `"turn":"Use the old one"`, `"versions":[]`)
			has(t, b.reviews[0], `"yes":""`, `"no":"Leave it on"`, `"off":"`+action+`"`, "Checked by an AI, not by you", "mcpstet guard review")
			has(t, b.lists[2], "Off until you turn it on", "Your AI gets the version you approved")
			off := d.read(d.data("off.json"))
			has(t, off, `"export"`, `"search"`)
			if d.read(d.data("approved.json")) != approved {
				t.Fatal("AI controls changed approvals")
			}
			// A fresh app review can see both decisions but cannot restore them.
			normal := app{stdout: io.Discard, stderr: io.Discard}.reviewing(r.ids, r.ids).checkedNow()
			if len(normal.off) != 2 {
				t.Fatal(normal.off)
			}
			if err := r.turnOn(normal.off[0], normal.turned[normal.off[0].ID]); err == nil || d.read(d.data("off.json")) != off {
				t.Fatal("restored from app")
			}
			b = &browser{t: t, yes: []bool{false}, pick: func(int, string) map[string]any { return map[string]any{} }}
			d.reviewFromApp(b.tab(), nil, "open")
			b.end()
			if len(b.lists) != 1 || strings.Contains(b.lists[0], `"Turn on"`) {
				t.Fatal(b.lists)
			}
			has(t, b.lists[0], `"turn":""`, "export", "search")
		})
	}
}

func TestAppReviewNoPackageActions(t *testing.T) {
	reg := protected(t, "npx tickets-mcp", rel{"1.1.0", 60 * days}, rel{"1.2.0", 5 * days})
	reg.ask()
	if waiting, err := reviewWaiting(); err != nil || waiting {
		t.Fatal("package alone prompted", waiting, err)
	}
	ids := []string{reg.id()}
	r := app{stdout: io.Discard, stderr: io.Discard}.reviewing(ids, ids)
	versions := r.versions()
	if len(versions) != 1 || !versions[0].Waits {
		t.Fatal(versions)
	}
	r.session = t.Context()
	r.take(versions[0])
	if len(r.took) > 0 || len(r.versions()) != 1 {
		t.Fatal("app took a package version")
	}
	reg.runs("1.1.0")
}

func TestAppReviewAIAloneDoesNotAsk(t *testing.T) {
	d := newDesk(t)
	d.expect(0, d.guard([]string{"y", "tickets"}, "on"))
	d.decides()
	d.offer(tool("search", "Find tickets and people"), tool("close", "Close a ticket"))
	d.session("tickets", 0, d.checked, hello, listing)
	d.session("tickets", 0, nil, hello, listing)
	ds, err := passedOf(d.id(), "tickets")
	if err != nil || len(ds) != 1 {
		t.Fatal("expected an AI decision", len(ds), err)
	}
	if waiting, err := reviewWaiting(); err != nil || waiting {
		t.Fatal("AI decision alone prompted", waiting, err)
	}
}
