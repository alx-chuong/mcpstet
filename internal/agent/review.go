package agent

import (
	"context"
	"encoding/json/jsontext"
	jsonv2 "encoding/json/v2"
	"fmt"
	"io"
	"sync"
	"time"

	"github.com/alx-chuong/mcpstet/internal/display"
)

const (
	reviewTool = "mcpstet_review"
	question   = "Changes wait for your decision. Open the review in your browser? Nothing is approved before you decide there."
	command    = "The user can run mcpstet guard review in their terminal."
	notOpened  = "Nothing was opened. " + command
	noForms    = "This app did not say that it can show the question. " + command
	noScreen   = "MCPstet found no screen for a browser. " + command
	tooSoon    = "MCPstet asked less than 5 minutes ago. " + command
	unreadable = "MCPstet could not read what waits. " + command
	nothing    = "No changes are waiting."
	busy       = "A question or review is already open."
	opened     = "The review is open in the user's browser. Only the user can decide there."
)

// One session per input stream. Only starting the browser can run alongside
// the reader. Keep reading so a slow start cannot prevent cancellation.
type session struct {
	Service
	mu      sync.Mutex
	out     io.Writer
	err     error
	forms   bool
	last    time.Time
	number  int
	request string             // id of our unanswered elicitation
	call    *reply             // app call awaiting the form or browser
	stop    context.CancelFunc // non-nil from launch until exit
	worker  sync.WaitGroup
}

func (s *session) receive(line []byte) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.err == nil {
		s.send(s.handle(line))
	}
	return s.err
}

func (s *session) send(v any) {
	if v == nil {
		return
	}
	data, err := display.Marshal(v, maxMessage)
	if err == nil {
		_, err = s.out.Write(data)
	}
	s.err = err
}

func (s *session) close() {
	s.mu.Lock()
	s.call = nil
	if s.stop != nil {
		s.stop()
	}
	s.mu.Unlock()
	s.worker.Wait()
}

func supportsForms(raw jsontext.Value, version string) bool {
	var p struct {
		Capabilities struct {
			Elicitation map[string]jsontext.Value `json:"elicitation"`
		} `json:"capabilities"`
	}
	if version != "2025-11-25" && version != "2025-06-18" || jsonv2.Unmarshal(raw, &p) != nil {
		return false
	}
	caps := p.Capabilities.Elicitation
	return caps != nil && (len(caps) == 0 || caps["form"].Kind() == '{')
}

func say(call *reply, text string) *reply {
	call.Result = callResult{Content: []content{{Type: "text", Text: text}}}
	return call
}

func (s *session) ask(call *reply) any {
	if s.call != nil || s.stop != nil {
		return say(call, busy)
	}
	if s.Waiting == nil {
		return say(call, unreadable)
	}
	waiting, err := s.Waiting()
	switch {
	case err != nil:
		return say(call, unreadable)
	case !waiting:
		return say(call, nothing)
	case !s.forms:
		return say(call, noForms)
	case !s.Screen || s.StartReview == nil:
		return say(call, noScreen)
	case time.Since(s.last) < 5*time.Minute:
		return say(call, tooSoon)
	}
	s.last = time.Now()
	s.number++
	s.request = fmt.Sprintf("review-%d", s.number)
	s.call = call
	// Form is the default mode. Omitting mode also works with 2025-06-18.
	return map[string]any{"jsonrpc": "2.0", "id": s.request, "method": "elicitation/create", "params": map[string]any{
		"message": question, "requestedSchema": jsontext.Value(`{"type":"object","properties":{}}`),
	}}
}

func (s *session) cancelCall(params jsontext.Value) any {
	var p struct {
		ID jsontext.Value `json:"requestId"`
	}
	if s.call == nil || jsonv2.Unmarshal(params, &p) != nil || !sameID(p.ID, s.call.ID) {
		return nil
	}
	s.call = nil
	if s.stop != nil {
		s.stop()
		return nil
	}
	id := s.request
	s.request = ""
	return map[string]any{"jsonrpc": "2.0", "method": "notifications/cancelled", "params": map[string]string{"requestId": id}}
}

func sameID(a, b jsontext.Value) bool {
	if a.Kind() != '"' {
		return string(a) == string(b)
	}
	var x, y string
	return jsonv2.Unmarshal(a, &x) == nil && jsonv2.Unmarshal(b, &y) == nil && x == y
}

func (s *session) answerForm(m message, line []byte) any {
	var id string
	if s.request == "" || jsonv2.Unmarshal(m.ID, &id) != nil || id != s.request {
		return nil
	}
	var envelope map[string]jsontext.Value
	if jsonv2.Unmarshal(line, &envelope) != nil || envelope["method"] != nil || m.Params != nil {
		return nil
	}
	s.request = ""
	var result struct {
		Action  string                    `json:"action"`
		Content map[string]jsontext.Value `json:"content"`
	}
	if m.Error != nil || jsonv2.Unmarshal(m.Result, &result) != nil || result.Action != "accept" || len(result.Content) != 0 {
		call := s.call
		s.call = nil
		return say(call, notOpened)
	}
	ctx, stop := context.WithCancel(context.Background())
	s.stop = stop
	s.worker.Go(func() {
		defer stop()
		word, done := s.StartReview(ctx)
		s.mu.Lock()
		if s.call != nil && s.err == nil {
			text := notOpened
			switch word {
			case "open":
				text = opened
			case "nothing":
				text = nothing
			}
			s.send(say(s.call, text))
			s.call = nil
		}
		if s.err != nil {
			stop()
		}
		s.mu.Unlock()
		// Even after cancellation the child can still be finishing a decision.
		if done != nil {
			<-done
		}
		s.mu.Lock()
		s.stop = nil
		s.mu.Unlock()
	})
	return nil
}
