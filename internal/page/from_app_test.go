package page

import (
	"context"
	"net/url"
	"strings"
	"testing"
	"time"
)

func TestAppReviewEndsWhenTabIsGone(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	b := &tab{t: t}
	p, err := OpenForApp(ctx, cancel, func(link string) error {
		u, err := url.Parse(link)
		if err != nil {
			return err
		}
		b.link, b.p = link, &Page{host: u.Host}
		b.enter()
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	defer p.server.Close()
	b.p = p
	if code, body := b.send("GET", "/", "", nil); code != 200 || !strings.Contains(body, "<body data-app>") {
		t.Fatal("no app-specific page")
	}
	id, decided := b.ask(ctx, changedTo(t, ordinary), About{Command: GuardReview})
	p.mu.Lock()
	active := p.idle.Reset(0) // Advance the two-minute timer.
	p.mu.Unlock()
	if !active || away != 2*time.Minute {
		t.Fatal("missing idle timer")
	}
	select {
	case d := <-decided:
		if d.approved || d.err != context.Canceled {
			t.Fatal(d)
		}
	case <-time.After(time.Second):
		t.Fatal("page kept waiting")
	}
	if code, _ := b.decide(id, true, "tickets"); code == 200 {
		t.Fatal("late approval after the tab disappeared")
	}
}

// The client cannot use the API to do what the page does not offer, even
// with the exact server name.
func TestAppReviewEvenWithName(t *testing.T) {
	b := openTab(t)
	b.enter()
	id, decided := b.ask(t.Context(), changedTo(t, dangerous), About{Command: GuardReview, TerminalOnly: true})
	code, body := b.send("GET", "/api/review/"+id, "", nil)
	if code != 200 || !strings.Contains(body, "mcpstet guard review") || !strings.Contains(body, `"yes":""`) || !strings.Contains(body, `"main":"no"`) {
		t.Fatal(code, body)
	}
	if code, _ := b.decide(id, true, "tickets"); code != 403 {
		t.Fatal(code)
	}
	for _, path := range []string{"/api/pick", "/api/decide"} {
		if code, _ := b.send("POST", path, `{"review":"`+id+`","off":true}`, nil); code == 200 {
			t.Fatal(path)
		}
	}
	if code, _ := b.decide(id, false, ""); code != 200 {
		t.Fatal(code)
	}
	if d := <-decided; d.approved || d.err != nil {
		t.Fatal(d)
	}
}

func TestAppReviewRejectsAdditionalActions(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	b := &tab{t: t}
	p, err := OpenForApp(ctx, cancel, func(link string) error {
		u, err := url.Parse(link)
		if err != nil {
			return err
		}
		b.link, b.p = link, &Page{host: u.Host}
		b.enter()
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	defer p.Close(Message{})
	b.p = p
	l := waitingList()
	l.Off = []Checked{{Row: Row{ID: "off", Version: "1"}, Turn: "Turn on"}}
	l.Uses = []Checked{{Row: Row{ID: "used", Version: "2"}, Turn: "Turn off", Look: "Look at it"}}
	id, chosen := b.choose(ctx, l)
	code, body := b.send("GET", "/api/review/"+id, "", nil)
	if code != 200 || strings.Contains(body, "Turn on") || strings.Contains(body, "wiki") {
		t.Error("off or package controls present")
	}
	for _, bad := range []map[string]any{
		{"turn": Pick{"off", "1"}}, {"update": Pick{"w", "v-w"}}, {"all": []Pick{{"used", "2"}}}, {"turn": Pick{"used", "old"}},
	} {
		if code, _ := b.pick(id, bad); code == 200 {
			t.Fatal(bad)
		}
	}
	if code, _ := b.pick(id, map[string]any{"turn": Pick{"used", "2"}}); code != 200 || (<-chosen).Turn != "used" {
		t.Fatal(code)
	}
	id, waiting := b.ask(ctx, changedTo(t, ordinary), About{Command: GuardPassed})
	if code, _ := b.decide(id, true, "tickets"); code != 403 {
		t.Fatal("approved AI decision", code)
	}
	if code, _ := b.send("POST", "/api/decide", `{"review":"`+id+`","off":true}`, nil); code != 200 || (<-waiting).err != ErrOff {
		t.Fatal(code)
	}
}
