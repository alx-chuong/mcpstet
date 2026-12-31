package main

import (
	"context"
	"fmt"
	"io"

	"github.com/alx-chuong/mcpstet/internal/page"
)

// reviewFromApp owns the child process. Its only output is a single status
// word to the parent. No terminal question, diagnostics or browser link.
func (a app) reviewFromApp(ids []string, err error) int {
	out := a.stdout
	a.stdout, a.stderr = io.Discard, io.Discard
	fail := func() int {
		fmt.Fprintln(out, "failed")
		return exitFailed
	}
	if err != nil || a.tab == nil || a.tab.start == nil {
		return fail()
	}

	ctx, stop := appSession(a.stdin)
	defer stop()
	r := a.reviewing(ids, ids)
	r.session = ctx
	ds := r.load()
	if ctx.Err() != nil {
		return fail()
	}
	if len(ds) == 0 {
		if r.code != exitOK {
			return fail()
		}
		fmt.Fprintln(out, "nothing")
		return exitOK
	}
	p, err := page.OpenForApp(ctx, stop, a.tab.start)
	if err != nil {
		return fail()
	}
	a.tab.page = p
	if ctx.Err() != nil {
		return fail()
	}
	if _, err := fmt.Fprintln(out, "open"); err != nil {
		return exitFailed
	}
	for _, m := range a.tab.early {
		p.Say(m)
	}
	if len(ds) == 1 && !r.hasCheckedRows() {
		r.inTurn(ds)
	} else {
		r.onList(ds)
	}
	if ctx.Err() != nil {
		a.tab.last = page.Message{Title: "The review ended", Lines: []string{"Changes you did not decide on are still waiting. Run mcpstet guard review in a terminal to continue."}}
	}
	return r.code
}

// The parent never sends data. Closing this pipe also covers a crash.
func appSession(in io.Reader) (context.Context, context.CancelFunc) {
	ctx, stop := context.WithCancel(context.Background())
	go func() {
		var b [1]byte
		in.Read(b[:])
		stop()
	}()
	return ctx, stop
}
