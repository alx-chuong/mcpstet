package agent

import (
	"bytes"
	"context"
	jsonv2 "encoding/json/v2"
	"fmt"
	"io"
	"strings"
	"testing"
	"testing/synctest"
	"time"
)

const (
	initReview = `{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2025-11-25","capabilities":{"elicitation":{}}}}`
	reviewCall = `{"jsonrpc":"2.0","id":"call","method":"tools/call","params":{"name":"mcpstet_review","arguments":{}}}`
	yes        = `{"jsonrpc":"2.0","id":"review-1","result":{"action":"accept","content":{}}}`
	cancelCall = `{"jsonrpc":"2.0","method":"notifications/cancelled","params":{"requestId":"call"}}`
)

func reviewService() Service {
	return Service{Screen: true, Waiting: func() (bool, error) { return true, nil }, StartReview: func(context.Context) (string, <-chan struct{}) { return "failed", nil }}
}

func TestReviewCommandWithoutForms(t *testing.T) {
	for _, tc := range []struct {
		name, init      string
		screen, waiting bool
		want            string
	}{
		{"no forms", strings.Replace(initReview, `"elicitation":{}`, `"roots":{}`, 1), true, true, noForms},
		{"URL only", strings.Replace(initReview, `"elicitation":{}`, `"elicitation":{"url":{}}`, 1), true, true, noForms},
		{"old protocol", strings.Replace(initReview, "2025-11-25", "2025-03-26", 1), true, true, noForms},
		{"SSH", initReview, false, true, noScreen},
		{"nothing waits", initReview, true, false, nothing},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := reviewService()
			s.Screen = tc.screen
			s.Waiting = func() (bool, error) { return tc.waiting, nil }
			got := send(t, s, tc.init, reviewCall)
			if len(got) != 2 || !strings.Contains(got[1], tc.want) || strings.Contains(got[1], "elicitation/create") {
				t.Fatal(got)
			}
		})
	}
}

// Exercise both pipes of Serve without a browser. Wait advances only when
// the reader and any outstanding review are blocked.
func connect(t *testing.T, s Service) func(string) string {
	t.Helper()
	in, w := io.Pipe()
	var out bytes.Buffer
	done := make(chan error, 1)
	go func() { done <- s.Serve(in, &out) }()
	t.Cleanup(func() {
		w.Close()
		if err := <-done; err != nil {
			t.Error(err)
		}
	})
	exchange := func(line string) string {
		t.Helper()
		out.Reset()
		if _, err := fmt.Fprintln(w, line); err != nil {
			t.Fatal(err)
		}
		synctest.Wait()
		return out.String()
	}
	exchange(initReview)
	return exchange
}

func TestReviewFirstYesOnly(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		starts := 0
		s := reviewService()
		s.StartReview = func(ctx context.Context) (string, <-chan struct{}) {
			starts++
			return "open", ctx.Done()
		}
		send := connect(t, s)
		if got := send(reviewCall); !strings.Contains(got, question) || !strings.Contains(got, `"requestedSchema":{"type":"object","properties":{}}`) {
			t.Fatal(got)
		}
		if got := send(`{"jsonrpc":"2.0","method":"ping","id":9}`); !strings.Contains(got, `"id":9`) {
			t.Error(got)
		}
		for _, line := range []string{
			strings.Replace(yes, "review-1", "wrong", 1),
			strings.Replace(yes, `"result"`, `"method":"","result"`, 1),
			strings.Replace(yes, `"result"`, `"result":{},"result"`, 1),
			strings.Replace(cancelCall, `"call"`, `"other"`, 1),
		} {
			if got := send(line); got != "" || starts != 0 {
				t.Fatal(got, starts)
			}
		}
		if got := send(yes); !strings.Contains(got, opened) || !strings.Contains(got, `"id":"call"`) {
			t.Fatal(got)
		}
		if got := send(yes); got != "" || starts != 1 {
			t.Fatal(got, starts)
		}
	})
}

func TestReviewNoClosedCancelledAndLateAnswers(t *testing.T) {
	for name, line := range map[string]string{
		"No":                 strings.Replace(yes, "accept", "decline", 1),
		"closed":             strings.Replace(yes, "accept", "cancel", 1),
		"error":              `{"jsonrpc":"2.0","id":"review-1","error":{"code":-1,"message":"evil"}}`,
		"cancelled":          cancelCall,
		"unexpected content": strings.Replace(yes, "{}", `{"approve":true}`, 1),
	} {
		t.Run(name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				s := reviewService()
				s.StartReview = func(context.Context) (string, <-chan struct{}) { t.Error("opened"); return "failed", nil }
				send := connect(t, s)
				send(reviewCall)
				got := send(line)
				if line == cancelCall {
					if !strings.Contains(got, `"method":"notifications/cancelled"`) || !strings.Contains(got, `"requestId":"review-1"`) {
						t.Error(got)
					}
				} else if !strings.Contains(got, notOpened) {
					t.Error(got)
				}
				if got := send(yes); got != "" {
					t.Error(got)
				}
				time.Sleep(5 * time.Minute)
				if got := send(reviewCall); !strings.Contains(got, "review-2") {
					t.Fatal(got)
				}
				if got := send(yes); got != "" {
					t.Error(got)
				}
			})
		})
	}
}

func TestReviewHundredCalls(t *testing.T) {
	for _, accept := range []bool{true, false} {
		t.Run(fmt.Sprint(accept), func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				s := reviewService()
				done := make(chan struct{})
				s.StartReview = func(context.Context) (string, <-chan struct{}) { return "open", done }
				send := connect(t, s)
				send(reviewCall)
				if got := send(reviewCall); !strings.Contains(got, busy) {
					t.Fatal(got)
				}
				if accept {
					send(yes)
				} else {
					send(strings.Replace(yes, "accept", "decline", 1))
				}
				time.Sleep(5*time.Minute - time.Millisecond)
				for i := range 100 {
					got := send(strings.Replace(reviewCall, `"id":"call"`, fmt.Sprintf(`"id":%d`, i+5), 1))
					if accept && !strings.Contains(got, busy) || !accept && !strings.Contains(got, tooSoon) {
						t.Fatal(got)
					}
				}
				time.Sleep(time.Millisecond)
				if accept {
					if got := send(reviewCall); !strings.Contains(got, busy) {
						t.Fatal(got)
					}
				}
				close(done)
				synctest.Wait()
				if got := send(reviewCall); !strings.Contains(got, question) {
					t.Fatal(got)
				}
			})
		})
	}
}

func TestReviewNoServerTextLinkOrKey(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		const evil = "http://evil/#key"
		s := reviewService()
		s.Facts = known{servers: []Server{{ID: evil, State: evil}}}
		s.StartReview = func(context.Context) (string, <-chan struct{}) { return evil, nil }
		send := connect(t, s)
		for _, args := range []string{`{"approve":true}`, `{"url":"http://evil/#key"}`, `null`, `[]`} {
			if got := send(strings.Replace(reviewCall, "{}", args, 1)); !strings.Contains(got, `"error"`) || strings.Contains(got, "evil") {
				t.Fatal(got)
			}
		}
		var req struct {
			Method string `json:"method"`
			Params struct {
				Message string `json:"message"`
			} `json:"params"`
		}
		got := send(reviewCall)
		if jsonv2.Unmarshal([]byte(got), &req) != nil || req.Method != "elicitation/create" || req.Params.Message != question || strings.Contains(got, "evil") {
			t.Error(got)
		}
		if got := send(yes); !strings.Contains(got, notOpened) || strings.Contains(got, "evil") {
			t.Error(got)
		}
	})
}

func TestReviewCancelDuringStart(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		s := reviewService()
		stopped := false
		s.StartReview = func(ctx context.Context) (string, <-chan struct{}) {
			<-ctx.Done()
			stopped = true
			return "failed", nil
		}
		send := connect(t, s)
		send(reviewCall)
		send(yes)
		if got := send(cancelCall); got != "" || !stopped {
			t.Error(got, stopped)
		}
	})
}

func TestReviewCancelledStartWaitsForExit(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		s := reviewService()
		done := make(chan struct{})
		s.StartReview = func(ctx context.Context) (string, <-chan struct{}) { <-ctx.Done(); return "failed", done }
		send := connect(t, s)
		send(reviewCall)
		send(yes)
		send(cancelCall)
		time.Sleep(5 * time.Minute)
		got := send(reviewCall)
		close(done)
		if !strings.Contains(got, busy) {
			t.Fatal(got)
		}
	})
}

func TestReviewAppExit(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		s := reviewService()
		var child context.Context
		s.StartReview = func(ctx context.Context) (string, <-chan struct{}) { child = ctx; return "open", ctx.Done() }
		in, w := io.Pipe()
		var out bytes.Buffer
		done := make(chan error, 1)
		go func() { done <- s.Serve(in, &out) }()
		fmt.Fprintln(w, strings.Replace(initReview, `"elicitation":{}`, `"elicitation":{"form":{}}`, 1))
		fmt.Fprintln(w, reviewCall)
		fmt.Fprintln(w, yes)
		synctest.Wait()
		if child == nil || child.Err() != nil || !strings.Contains(out.String(), opened) {
			t.Error(out.String())
		}
		w.Close()
		if err := <-done; err != nil || child == nil || child.Err() == nil {
			t.Error("child not stopped", err)
		}
	})
}
