// Package remote reads the tools and instructions of an MCP server at a web
// address. It asks for the tool list and calls no tool. It never signs in, and
// it goes only to the address it is given.
package remote

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json/jsontext"
	jsonv2 "encoding/json/v2"
	"errors"
	"fmt"
	"io"
	"mime"
	"net"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/alx-chuong/mcpstet/internal/catalog"
	"github.com/alx-chuong/mcpstet/internal/gate"
)

const (
	// maxAnswers is the size of everything a server may send.
	maxAnswers = 64 << 20
	// maxPages ends a list that never does.
	maxPages = 200
)

// ErrSignIn means that the server lists its tools only for someone who has
// signed in.
var ErrSignIn = errors.New("the server wants a sign-in before it lists its tools, and MCPstet does not sign in")

// Is reports whether a text is meant as a web address.
func Is(text string) bool {
	scheme, _, found := strings.Cut(strings.ToLower(text), "://")
	return found && (scheme == "http" || scheme == "https")
}

// Check returns the address, and the form of it to show. That one is without
// the part after "?", which can hold a key.
func Check(text string) (address *url.URL, shown string, err error) {
	u, err := url.Parse(text)
	if err != nil || u.Host == "" {
		return nil, "", errors.New("the web address is not valid")
	}
	if u.User != nil {
		return nil, "", errors.New("the web address has a name or password in it, which MCPstet does not send")
	}
	if u.Scheme != "https" && !(u.Scheme == "http" && isLocal(u.Hostname())) {
		return nil, "", errors.New("the web address must start with https://, except for one on this computer")
	}
	u.Fragment, u.RawFragment = "", ""
	return u, u.Scheme + "://" + u.Host + u.EscapedPath(), nil
}

func isLocal(host string) bool {
	if host == "localhost" {
		return true
	}
	ip := net.ParseIP(host)
	return ip != nil && ip.IsLoopback()
}

// client is one connection to a server.
type client struct {
	http    *http.Client
	address string
	// protocol and session go into the headers of every request.
	protocol, session string
	lastID            int
	left              int64
}

// refusal is an HTTP status that is not a success.
type refusal int

func (r refusal) Error() string {
	return fmt.Sprintf("the server answered with HTTP status %d", int(r))
}

// Read reads the server once. The context ends it.
func Read(ctx context.Context, address *url.URL, version string) (*catalog.Catalog, error) {
	transport := http.DefaultTransport.(*http.Transport).Clone()
	defer transport.CloseIdleConnections()
	c := &client{address: address.String(), left: maxAnswers, http: &http.Client{
		Transport: transport,
		// Another address is for the user to decide on.
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}}
	list, err := c.read(ctx, version)
	if ctx.Err() != nil {
		return nil, ctx.Err()
	}
	return list, err
}

func (c *client) read(ctx context.Context, version string) (*catalog.Catalog, error) {
	meta := gate.Meta(version)
	c.protocol = gate.ModernVersion
	hello, err := c.ask(ctx, "server/discover", "{"+meta+"}")
	if final(err) {
		return nil, err
	}
	if err != nil || isError(hello) {
		// An older server does not know this question, and says so in many ways.
		meta, c.protocol = "", ""
		hello, err = c.ask(ctx, "initialize", fmt.Sprintf(`{"protocolVersion":%q,"capabilities":%s,"clientInfo":%s}`, gate.LegacyVersion, gate.Features, gate.ClientInfo(version)))
		if err != nil {
			return nil, err
		}
		if isError(hello) {
			return nil, errors.New("the server refused to start a session")
		}
		var h struct {
			Result struct {
				ProtocolVersion string `json:"protocolVersion"`
			} `json:"result"`
		}
		c.protocol = gate.LegacyVersion
		if jsonv2.Unmarshal(hello, &h) == nil && isDate(h.Result.ProtocolVersion) {
			c.protocol = h.Result.ProtocolVersion
		}
		if c.session != "" {
			defer c.end()
		}
		if err := c.tell(ctx, "notifications/initialized"); err != nil {
			return nil, err
		}
	}
	instructions, err := gate.ReadInstructions(hello)
	if err != nil {
		return nil, fmt.Errorf("cannot read the server's introduction: %w", err)
	}
	list, err := c.tools(ctx, meta)
	if err != nil {
		return nil, err
	}
	list.HasServerResult, list.Instructions = true, instructions
	if v, said := gate.ReadVersion(hello); said {
		list.Version = v
	}
	return list, nil
}

func (c *client) tools(ctx context.Context, meta string) (*catalog.Catalog, error) {
	var definitions []jsontext.Value
	var cursor jsontext.Value
	version := ""
	for range maxPages {
		var params []string
		if meta != "" {
			params = append(params, meta)
		}
		if cursor != nil {
			params = append(params, `"cursor":`+string(cursor))
		}
		m, err := c.ask(ctx, "tools/list", "{"+strings.Join(params, ",")+"}")
		if err != nil {
			return nil, err
		}
		if isError(m) {
			return nil, errors.New("the server refused to list its tools")
		}
		page, next, err := gate.ReadList(m)
		if err != nil {
			return nil, fmt.Errorf("cannot read the tool list: %w", err)
		}
		definitions = append(definitions, page...)
		if v, said := gate.ReadVersion(m); said {
			version = v
		}
		if len(definitions) > catalog.MaxTools || next == nil {
			list, err := catalog.New(definitions)
			if err == nil {
				list.Version = version
			}
			return list, err
		}
		cursor = next
	}
	return nil, fmt.Errorf("the tool list has more than %d pages", maxPages)
}

// final reports whether asking in the older way is of no use.
func final(err error) bool {
	var status refusal
	return err != nil && !errors.As(err, &status) && !errors.Is(err, errNoAnswer)
}

var errNoAnswer = errors.New("no MCP server answered at this address; it often ends in /mcp")

// ask sends a request and returns the answer to it.
func (c *client) ask(ctx context.Context, method, params string) ([]byte, error) {
	c.lastID++
	id := fmt.Sprintf(`"mcpstet-%d"`, c.lastID)
	response, err := c.post(ctx, method, fmt.Sprintf(`{"jsonrpc":"2.0","id":%s,"method":%q,"params":%s}`, id, method, params))
	if err != nil {
		return nil, err
	}
	defer response.Body.Close()
	if s := response.Header.Get("Mcp-Session-Id"); method == "initialize" && s != "" {
		c.session = s
	}
	body := &limited{response.Body, &c.left}
	if kind, _, _ := mime.ParseMediaType(response.Header.Get("Content-Type")); kind == "text/event-stream" {
		return answerIn(body, id)
	}
	text, err := io.ReadAll(body)
	if err != nil {
		return nil, cannotRead(err)
	}
	if text = bytes.TrimSpace(text); !answers(text, id) {
		return nil, errNoAnswer
	}
	return text, nil
}

// tell sends a notification, which gets no answer.
func (c *client) tell(ctx context.Context, method string) error {
	response, err := c.post(ctx, method, fmt.Sprintf(`{"jsonrpc":"2.0","method":%q}`, method))
	if err == nil {
		response.Body.Close()
	}
	return err
}

func (c *client) post(ctx context.Context, method, body string) (*http.Response, error) {
	r, err := http.NewRequestWithContext(ctx, http.MethodPost, c.address, strings.NewReader(body))
	if err != nil {
		return nil, errors.New("the web address is not valid")
	}
	r.Header.Set("Content-Type", "application/json")
	r.Header.Set("Accept", "application/json, text/event-stream")
	r.Header.Set("User-Agent", "mcpstet")
	if c.protocol == gate.ModernVersion {
		r.Header.Set("Mcp-Method", method)
	}
	c.identify(r)
	response, err := c.http.Do(r)
	if err != nil {
		// The error of the package repeats the address, which can hold a key.
		if e, ok := errors.AsType[*url.Error](err); ok {
			err = e.Err
		}
		return nil, fmt.Errorf("cannot reach the server: %w", err)
	}
	switch s := response.StatusCode; {
	case s >= 200 && s < 300:
		return response, nil
	case s == http.StatusUnauthorized || s == http.StatusForbidden:
		err = ErrSignIn
	case s >= 300 && s < 400:
		err = errors.New("the server sends to another address, which MCPstet does not follow")
		if to, e := response.Location(); e == nil {
			err = fmt.Errorf("the server sends to another address, which MCPstet does not follow: %s://%s%s", to.Scheme, to.Host, to.EscapedPath())
		}
	default:
		err = refusal(s)
	}
	response.Body.Close()
	return nil, err
}

func (c *client) identify(r *http.Request) {
	if c.protocol != "" {
		r.Header.Set("MCP-Protocol-Version", c.protocol)
	}
	if c.session != "" {
		r.Header.Set("Mcp-Session-Id", c.session)
	}
}

// end closes the session. A server need not support that.
func (c *client) end() {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	r, err := http.NewRequestWithContext(ctx, http.MethodDelete, c.address, nil)
	if err != nil {
		return
	}
	c.identify(r)
	if response, err := c.http.Do(r); err == nil {
		response.Body.Close()
	}
}

// answerIn finds the answer in a stream of events. The stream can stay open
// after it.
func answerIn(body io.Reader, id string) ([]byte, error) {
	in := bufio.NewReaderSize(body, 64<<10)
	var data []byte
	for {
		line, err := in.ReadBytes('\n')
		if err != nil && err != io.EOF {
			return nil, cannotRead(err)
		}
		ended := err == io.EOF
		line = bytes.TrimRight(line, "\r\n")
		if value, ok := bytes.CutPrefix(line, []byte("data:")); ok {
			if len(data) > 0 {
				data = append(data, '\n')
			}
			data = append(data, bytes.TrimPrefix(value, []byte(" "))...)
		}
		if len(line) == 0 || ended {
			if answers(data, id) {
				return data, nil
			}
			data = nil
		}
		if ended {
			return nil, errNoAnswer
		}
	}
}

func cannotRead(err error) error {
	if errors.Is(err, errTooLarge) {
		return err
	}
	return fmt.Errorf("the answer of the server broke off: %w", err)
}

// answers reports whether a message is the answer to this request.
func answers(message []byte, id string) bool {
	var m struct {
		ID     jsontext.Value `json:"id"`
		Method jsontext.Value `json:"method"`
	}
	return len(message) > 0 && jsonv2.Unmarshal(message, &m) == nil && m.Method == nil && string(m.ID) == id
}

func isError(message []byte) bool {
	var m struct {
		Error jsontext.Value `json:"error"`
	}
	return jsonv2.Unmarshal(message, &m) != nil || m.Error != nil
}

func isDate(text string) bool {
	_, err := time.Parse(time.DateOnly, text)
	return err == nil
}

var errTooLarge = fmt.Errorf("the server sent more than %d MiB", maxAnswers>>20)

// limited counts against what is left for the whole reading.
type limited struct {
	from io.Reader
	left *int64
}

func (l *limited) Read(p []byte) (int, error) {
	if *l.left <= 0 {
		return 0, errTooLarge
	}
	n, err := l.from.Read(p[:min(int64(len(p)), *l.left)])
	*l.left -= int64(n)
	return n, err
}
