package guard

import (
	"bytes"
	"errors"
	"io/fs"
	"reflect"
	"testing"
	"time"

	"github.com/alx-chuong/mcpstet/internal/gate"
)

func TestReviewReads(t *testing.T) {
	home(t)
	s, err := Create(id)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	var reads ReviewReads
	save := func(word string) {
		t.Helper()
		approve(t, `"hi"`, def("a", word))
		c, _, err := s.Approved()
		if err != nil {
			t.Fatal(err)
		}
		h := gate.Held{Tools: c.Tools, Instructions: &gate.Instructions{Text: c.Instructions},
			Definitions: []gate.Definition{definition(t, "b", word)}}
		if err := s.setHeld(h, times{notified: time.Now().Add(time.Hour)}, time.Now()); err != nil {
			t.Fatal(err)
		}
	}
	check := func() {
		t.Helper()
		want, raw, err := s.Approved()
		if err != nil {
			t.Fatal(err)
		}
		held, err := s.Held()
		if err != nil {
			t.Fatal(err)
		}
		for range 3 {
			got, data, err := reads.Approved(s)
			if err != nil || !reflect.DeepEqual(got, want) || !bytes.Equal(data, raw) {
				t.Fatalf("approvals differ: %v", err)
			}
			h, err := reads.Held(s)
			if err != nil || !reflect.DeepEqual(h, held) {
				t.Fatalf("held changes differ: %v", err)
			}
			// Neither the first read nor a later one may alias private state.
			data[0], got.Tools[0].Definition[0], got.Instructions[0] = 0, 0, 0
			h.Raw[0], h.Tools[0].Definition[0], h.Instructions.Text[0] = 0, 0, 0
			h.Definitions[0].Content[0] = 0
			clear(h.since)
		}
	}
	save("one")
	check()
	save("two")
	check()

	other, err := Create("other")
	if err != nil {
		t.Fatal(err)
	}
	defer other.Close()
	for _, file := range []string{approvedFile, heldFile} {
		raw, err := s.read(file)
		if err != nil {
			t.Fatal(err)
		}
		if err := other.root.WriteFile(file, raw, 0600); err != nil {
			t.Fatal(err)
		}
		check()
		bad := func(store *Store) {
			t.Helper()
			if file == approvedFile {
				_, _, err = reads.Approved(store)
			} else {
				_, err = reads.Held(store)
			}
			if err == nil {
				t.Fatalf("accepted invalid %s for %s", file, store.id)
			}
		}
		bad(other)
		check()
		damaged := bytes.Clone(raw)
		damaged[0] = 0xff
		if err := s.root.WriteFile(file, damaged, 0600); err != nil {
			t.Fatal(err)
		}
		bad(s)
		if err := s.root.Remove(file); err != nil {
			t.Fatal(err)
		}
		if file == approvedFile {
			if _, _, err := reads.Approved(s); !errors.Is(err, fs.ErrNotExist) {
				t.Fatalf("missing approvals: %v", err)
			}
		} else if h, err := reads.Held(s); err != nil || !reflect.DeepEqual(h, Held{}) {
			t.Fatalf("missing held changes: %+v, %v", h, err)
		}
		if err := s.root.WriteFile(file, raw, 0600); err != nil {
			t.Fatal(err)
		}
		check()
	}
}
