package gate

import (
	"bytes"
	"crypto/sha256"
	"encoding/json/jsontext"
	"fmt"
	"reflect"
	"slices"
	"testing"

	"github.com/alx-chuong/mcpstet/internal/catalog"
)

// Candidate must still behave like New, even if the exported fields of a
// checked tool have been replaced, invalidated or changed in place.
func TestCandidateRechecks(t *testing.T) {
	raw := func(name string) jsontext.Value { return jsontext.Value(def(name, "test")) }
	tool := func(name string) catalog.Tool {
		c, err := catalog.New([]jsontext.Value{raw(name)})
		if err != nil {
			t.Fatal(err)
		}
		return c.Tools[0]
	}
	changed := tool("one")
	changed.Definition[bytes.Index(changed.Definition, []byte("one"))] = 'a'
	forged := tool("two")
	forged.Definition, forged.Fingerprint = raw("other"), tool("other").Fingerprint
	corrupt := tool("bad")
	corrupt.Definition[0] = '['
	corrupt.Fingerprint = fmt.Sprintf("sha256:%x", sha256.Sum256(corrupt.Definition))
	metadata := tool("checked")
	metadata.Name, metadata.Fingerprint = "unrelated", "unrelated"
	many := make([]catalog.Tool, catalog.MaxTools+1)
	for i := range many {
		many[i] = tool(fmt.Sprint(i))
	}
	for _, tools := range [][]catalog.Tool{
		{}, {tool("one")}, {changed, forged, metadata, {Definition: raw("new")}},
		{tool("one"), corrupt}, {tool("one"), tool("one")}, {metadata, tool("checked")},
		{tool("one"), {Definition: jsontext.Value(`{"name":"two","inputSchema":false}`)}},
		many[:catalog.MaxTools], many,
	} {
		s := State{Approved: &catalog.Catalog{Version: "1", Instructions: jsontext.Value(`"first"`)},
			Held: Held{Tools: tools, Instructions: &Instructions{Text: jsontext.Value(`"second"`)}}}
		var defs []jsontext.Value
		for _, item := range tools {
			defs = append(defs, item.Definition.Clone())
		}
		want, wantErr := catalog.New(defs)
		if want != nil {
			want.Instructions, want.HasServerResult, want.Version = s.Held.Instructions.Text, true, s.Approved.Version
		}
		got, err := s.Candidate()
		if fmt.Sprint(err) != fmt.Sprint(wantErr) || !reflect.DeepEqual(got, want) {
			t.Fatalf("wrong result for %d tools, got error %v, want %v", len(tools), err, wantErr)
		}
		if got != nil {
			for _, item := range got.Tools {
				item.Definition[0] = '!'
			}
			for i, input := range tools {
				if !slices.Equal(input.Definition, defs[i]) {
					t.Fatalf("tool %d was shared or overwritten", i)
				}
			}
		}
	}
}

func TestCandidateOwnsBothDefinitions(t *testing.T) {
	s := approve(t, "", def("a", "kept"), def("b", "before"))
	_, s = s.must(t, list(def("b", "after")))
	before := s.Approved.Digest()
	held := s.Held.Tools[0].Definition.Clone()
	c, err := s.Candidate()
	if err != nil || len(c.Tools) != 2 {
		t.Fatal(c, err)
	}
	c.Tools[0].Definition[0] = '!'
	c.Tools[1].Definition[0] = '!'
	if before != s.Approved.Digest() || !bytes.Equal(s.Held.Tools[0].Definition, held) {
		t.Fatal("changing the candidate affected the approved or held tools")
	}
}
