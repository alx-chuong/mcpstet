package main

import (
	"strings"
	"testing"
)

func TestReviewCountsServersGoneFromSettings(t *testing.T) {
	d := newDesk(t)
	d.expect(0, d.guard([]string{"y", "", "tickets"}, "on"))
	if waiting, err := reviewWaiting(); err != nil || waiting {
		t.Fatal("nothing waits yet")
	}
	d.offer(tool("search", "Find changed tickets"))
	d.expect(0, d.connect("tickets", hello, listing))
	d.write(d.settings, `{}`)
	before := d.written()
	if waiting, err := reviewWaiting(); err != nil || !waiting || d.written() != before {
		t.Fatal("the stored change must count without writing")
	}
}

func TestAgentWarnsBeforeEnablingReview(t *testing.T) {
	d := newDesk(t)
	got := d.expect(4, d.guard([]string{"n"}, "agent", "on"), "open the review", "a hook", "control your browser")
	if strings.Index(got.stdout, "control your browser") > strings.Index(got.stdout, "Continue? [y/N]") {
		t.Fatal("warning after choice")
	}
}

func TestReviewDamagedStoreGivesCommand(t *testing.T) {
	d := newDesk(t)
	d.expect(0, d.guard([]string{"y", "", "tickets"}, "on"))
	d.expect(0, d.guard([]string{"y"}, "agent", "on"))
	d.offer(tool("search", "Find changed tickets"))
	d.expect(0, d.connect("tickets", hello, listing))
	d.write(d.data("held.json"), "broken-secret")
	got := d.asAgent([2]string{"mcpstet_review", "{}"})
	if len(got) != 1 || got[0] != "MCPstet could not read what waits. The user can run mcpstet guard review in their terminal." {
		t.Fatal(got)
	}
}
