package remote

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"encoding/json/jsontext"
	jsonv2 "encoding/json/v2"

	"github.com/alx-chuong/mcpstet/internal/gate"
)

type asked struct {
	ID     jsontext.Value
	Method string
	Params struct {
		Cursor string
		Meta   jsontext.Value `json:"_meta"`
	}
}

const tool = `{"name":%q,"description":"Does it.","inputSchema":{"type":"object"}}`

// serve is a server on this computer. Its handler gets each message.
func serve(t *testing.T, answer func(w http.ResponseWriter, r *http.Request, m asked)) *url.URL {
	t.Helper()
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var m asked
		body, _ := io.ReadAll(r.Body)
		jsonv2.Unmarshal(body, &m, jsonv2.MatchCaseInsensitiveNames(true))
		if m.Method != "" && m.Method != "server/discover" && m.Method != "initialize" && m.Method != "notifications/initialized" && m.Method != "tools/list" {
			t.Errorf("it was asked %s", m.Method)
		}
		answer(w, r, m)
	}))
	t.Cleanup(s.Close)
	u, _, err := Check(s.URL + "/mcp?key=secret")
	if err != nil {
		t.Fatal(err)
	}
	return u
}

func reply(w http.ResponseWriter, m asked, body string) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	fmt.Fprintf(w, `{"jsonrpc":"2.0","id":%s,%s}`, m.ID, body)
}

func read(t *testing.T, u *url.URL) (string, error) {
	t.Helper()
	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	defer cancel()
	list, err := Read(ctx, u, "1.2.3")
	if err != nil {
		return "", err
	}
	var names []string
	for _, tool := range list.Tools {
		names = append(names, tool.Name)
	}
	return strings.Join(names, ",") + " " + string(list.Instructions) + " " + list.Version, nil
}

// A server of the older protocol, with a session, pages and events.
func TestOlderServer(t *testing.T) {
	for _, unknown := range []int{200, 400, 404} {
		ended := false
		u := serve(t, func(w http.ResponseWriter, r *http.Request, m asked) {
			if m.Method != "server/discover" && m.Method != "initialize" && (r.Header.Get("Mcp-Session-Id") != "s1" || r.Header.Get("MCP-Protocol-Version") != "2025-06-18") {
				t.Errorf("%s %s has the headers %v", r.Method, m.Method, r.Header)
			}
			switch {
			case r.Method == http.MethodDelete:
				ended = true
			case m.Method == "server/discover" && unknown == 200:
				reply(w, m, `"error":{"code":-32601,"message":"no"}`)
			case m.Method == "server/discover":
				w.WriteHeader(unknown)
			case m.Method == "initialize":
				w.Header().Set("Mcp-Session-Id", "s1")
				reply(w, m, `"result":{"protocolVersion":"2025-06-18","serverInfo":{"name":"x","version":"4.5"},"instructions":"Be kind."}`)
			case m.Method == "notifications/initialized":
				w.WriteHeader(http.StatusAccepted)
			case m.Params.Cursor == "":
				w.Header().Set("Content-Type", "text/event-stream")
				fmt.Fprintf(w, ": hello\r\n\r\nevent: message\r\ndata: {\"jsonrpc\":\"2.0\",\"method\":\"notifications/message\"}\r\n\r\n")
				fmt.Fprintf(w, "data: {\"jsonrpc\":\"2.0\",\"id\":%s,\ndata: \"result\":{\"tools\":["+tool+"],\"nextCursor\":\"2\"}}\n\n", m.ID, "a")
				w.(http.Flusher).Flush()
				<-r.Context().Done() // The stream stays open.
			default:
				reply(w, m, fmt.Sprintf(`"result":{"tools":[`+tool+`]}`, "b"))
			}
		})
		if got, err := read(t, u); got != `a,b "Be kind." 4.5` {
			t.Errorf("%d: %q, %v", unknown, got, err)
		}
		if !ended {
			t.Errorf("%d: the session was left open", unknown)
		}
	}
}

func TestNewerServer(t *testing.T) {
	u := serve(t, func(w http.ResponseWriter, r *http.Request, m asked) {
		if m.Method == "initialize" || r.Header.Get("MCP-Protocol-Version") != gate.ModernVersion || r.Header.Get("Mcp-Method") != m.Method || !strings.Contains(string(m.Params.Meta), `"version":"1.2.3"`) {
			t.Errorf("%s with %v and %s", m.Method, r.Header, m.Params.Meta)
		}
		if m.Method == "server/discover" {
			reply(w, m, `"result":{"supportedVersions":["2026-07-28"],"instructions":"Be kind."}`)
			return
		}
		reply(w, m, fmt.Sprintf(`"result":{"tools":[`+tool+`]}`, "a"))
	})
	if got, err := read(t, u); got != `a "Be kind." ` {
		t.Errorf("%q, %v", got, err)
	}
}

func TestRefusals(t *testing.T) {
	var elsewhere atomic.Int32
	other := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { elsewhere.Add(1) }))
	defer other.Close()
	for name, c := range map[string]struct {
		answer func(w http.ResponseWriter, m asked)
		want   string
	}{
		"sign-in": {func(w http.ResponseWriter, _ asked) { w.WriteHeader(401) }, "wants a sign-in"},
		"redirect": {func(w http.ResponseWriter, _ asked) {
			w.Header().Set("Location", other.URL+"/new?key=secret")
			w.WriteHeader(307)
		}, "does not follow: " + other.URL + "/new"},
		"status":        {func(w http.ResponseWriter, _ asked) { w.WriteHeader(500) }, "HTTP status 500"},
		"a web page":    {func(w http.ResponseWriter, _ asked) { io.WriteString(w, "<html>") }, "no MCP server answered"},
		"another id":    {func(w http.ResponseWriter, _ asked) { reply(w, asked{ID: jsontext.Value(`"x"`)}, `"result":{}`) }, "no MCP server answered"},
		"refused":       {func(w http.ResponseWriter, m asked) { reply(w, m, `"error":{"code":1,"message":"no"}`) }, "refused to start a session"},
		"endless pages": {func(w http.ResponseWriter, m asked) { reply(w, m, `"result":{"tools":[],"nextCursor":"x"}`) }, "more than 200 pages"},
		"no tools":      {func(w http.ResponseWriter, m asked) { reply(w, m, `"result":{}`) }, "cannot read the tool list"},
	} {
		_, err := read(t, serve(t, func(w http.ResponseWriter, _ *http.Request, m asked) { c.answer(w, m) }))
		if err == nil || !strings.Contains(err.Error(), c.want) || strings.Contains(err.Error(), "secret") {
			t.Errorf("%s: %v", name, err)
		}
	}
	if elsewhere.Load() != 0 {
		t.Error("the other address was contacted")
	}
	// An answer that never ends, and one that never comes.
	left := int64(1000)
	if _, err := answerIn(&limited{strings.NewReader(strings.Repeat("data: x\n", 1000)), &left}, `"1"`); !errors.Is(err, errTooLarge) {
		t.Error(err)
	}
	ctx, cancel := context.WithTimeout(t.Context(), 50*time.Millisecond)
	defer cancel()
	if _, err := Read(ctx, serve(t, func(_ http.ResponseWriter, r *http.Request, _ asked) { <-r.Context().Done() }), ""); !errors.Is(err, context.DeadlineExceeded) {
		t.Error(err)
	}
	gone := httptest.NewServer(nil)
	gone.Close()
	u, _, _ := Check(gone.URL + "/?key=secret")
	if _, err := read(t, u); err == nil || !strings.Contains(err.Error(), "cannot reach the server") || strings.Contains(err.Error(), "secret") {
		t.Error(err)
	}
}

func TestCheck(t *testing.T) {
	for text, want := range map[string]string{
		"https://a.example/mcp?key=secret#x": "https://a.example/mcp",
		"http://localhost:8080/mcp":          "http://localhost:8080/mcp",
		"http://127.0.0.1/":                  "http://127.0.0.1/",
		"http://[::1]:1/":                    "http://[::1]:1/",
		"http://a.example/mcp":               "",
		"http://localhost.a.example/":        "",
		"https://me:pass@a.example/":         "",
		"https://":                           "",
		"ftp://a.example/":                   "",
	} {
		if _, shown, err := Check(text); shown != want || (err == nil) != (want != "") {
			t.Errorf("%s: %q, %v", text, shown, err)
		}
	}
	if Is("export.json") || Is(`C:\x.json`) || !Is("HTTPS://a.example") || !Is("http://a.example") {
		t.Error("a file and an address are mixed up")
	}
}
