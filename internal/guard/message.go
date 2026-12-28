package guard

import (
	"bufio"
	"bytes"
	"encoding/json/jsontext"
	jsonv2 "encoding/json/v2"
	"errors"
	"fmt"
	"io"
	"strconv"
	"strings"

	"github.com/alx-chuong/mcpstet/internal/gate"
	"github.com/alx-chuong/mcpstet/internal/jsonedit"
)

// maxMessage is the longest message in either direction.
const maxMessage = 64 << 20

var errTooLong = fmt.Errorf("a message is longer than %d MiB", maxMessage>>20)

// readLine returns the next line without its line break. At the end it returns
// what is left, if anything, and then io.EOF.
func readLine(r *bufio.Reader) ([]byte, error) {
	var line []byte
	for {
		part, err := r.ReadSlice('\n')
		if len(line)+len(part) > maxMessage+1 {
			return nil, errTooLong
		}
		line = append(line, part...)
		switch {
		case err == bufio.ErrBufferFull:
		case err == nil, err == io.EOF && len(line) > 0:
			trimmed := bytes.Trim(line, " \t\r\n")
			// A queued or open message must not keep a large padding buffer alive.
			if len(line) > 2*len(trimmed) {
				return bytes.Clone(trimmed), nil
			}
			return trimmed, nil
		default:
			return nil, err
		}
	}
}

// message is one JSON-RPC message.
type message struct {
	raw []byte
	// id is nil in a notification.
	id     jsontext.Value
	method string
	kind   kind
	// call is set for an open tools/call request.
	call gate.Call
	// subscribed is set for an open subscriptions/listen request that covers
	// changes of the tool list.
	subscribed bool
}

type kind int

const (
	request kind = iota
	notification
	answer
)

// parse reads a line that must mean the same to every reader. Anything
// another parser could understand differently is an error.
func parse(line []byte) (message, error) {
	m := message{raw: line}
	// Some readers also end a line at a carriage return.
	if bytes.IndexByte(line, '\r') >= 0 {
		return m, errors.New("it has a carriage return")
	}
	whole, err := jsonedit.Whole(line)
	if err != nil {
		return m, err
	}
	members, err := jsonedit.Object(line, whole)
	if err != nil {
		return m, err
	}
	if err := jsonedit.Lookalike(members, "id", "method", "result", "error"); err != nil {
		return m, err
	}
	if id, ok := jsonedit.Field(members, "id"); ok {
		m.id = id.Of(line).Clone()
	}
	method, hasMethod := jsonedit.Field(members, "method")
	_, hasResult := jsonedit.Field(members, "result")
	_, hasError := jsonedit.Field(members, "error")
	switch {
	case hasMethod && (hasResult || hasError), hasResult && hasError:
		return m, errors.New("it is unclear what it answers or asks")
	case hasMethod:
		if err := jsonv2.Unmarshal(method.Of(line), &m.method); err != nil {
			return m, errors.New("method is not a string")
		}
		m.kind = request
		if m.id == nil {
			m.kind = notification
			return m, nil
		}
	case hasResult || hasError:
		m.kind = answer
	default:
		return m, errors.New("it is not a request, a notification or an answer")
	}
	if _, err := idKey(m.id); err != nil {
		return m, err
	}
	return m, nil
}

// idKey makes ids comparable. 1 and 1.0 are the same id, "1" is another.
func idKey(id jsontext.Value) (string, error) {
	switch id.Kind() {
	case '"':
		var s string
		if err := jsonv2.Unmarshal(id, &s); err != nil {
			return "", err
		}
		return "s" + s, nil
	case '0':
		// Keep the decimal significand exact, even beyond float64 precision.
		mantissa, power, hasPower := strings.Cut(strings.Replace(string(id), "E", "e", 1), "e")
		var exponent int64
		if hasPower {
			n, err := strconv.ParseInt(power, 10, 32)
			if err != nil {
				return "", errors.New("id exponent out of range")
			}
			exponent = n
		}
		digits, negative := strings.CutPrefix(mantissa, "-")
		whole, fraction, _ := strings.Cut(digits, ".")
		digits = strings.TrimLeft(whole+fraction, "0")
		if digits == "" {
			return "n0", nil
		}
		significant := strings.TrimRight(digits, "0")
		exponent += int64(len(digits) - len(significant) - len(fraction))
		if negative {
			significant = "-" + significant
		}
		if exponent != 0 {
			significant += "e" + strconv.FormatInt(exponent, 10)
		}
		return "n" + significant, nil
	}
	return "", errors.New("id is missing or not a string or number")
}

// errorAnswer answers a request with an error. text must be fixed: the client
// may show it to the model.
func errorAnswer(id jsontext.Value, code int, text string) []byte {
	quoted, _ := jsontext.AppendQuote(nil, text)
	return fmt.Appendf(nil, `{"jsonrpc":"2.0","id":%s,"error":{"code":%d,"message":%s}}`, id, code, quoted)
}
