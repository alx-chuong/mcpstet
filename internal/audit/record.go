package audit

import (
	"bytes"
	"encoding/json/jsontext"
	jsonv2 "encoding/json/v2"
	"errors"
	"fmt"
	"slices"
	"time"

	"github.com/alx-chuong/mcpstet/internal/baseline"
	"github.com/alx-chuong/mcpstet/internal/catalog"
	"github.com/alx-chuong/mcpstet/internal/display"
	"github.com/alx-chuong/mcpstet/internal/reviewer"
)

// Since says how a finding stands to an earlier audit of the same server. The
// model does not find the same every time, so a finding that was not there
// before does not mean that the server changed.
type Since string

const (
	// Known was found last time too.
	Known Since = "known"
	// New is in a text that is new, changed or was not read last time.
	New Since = "new"
	// OnlyNow is in a text that was read last time, and is the same.
	OnlyNow Since = "only-now"
	// OnlyThen was found last time and not now, in a text that is the same.
	OnlyThen Since = "only-then"
)

func (s Since) words() string {
	switch s {
	case New:
		return "not found then. The text is new, changed or was not read"
	case OnlyNow:
		return "found only now. The text is the same"
	case OnlyThen:
		return "found then and not now. The text is the same"
	}
	return ""
}

// Record is an audit as it is kept, so that the next one can say what changed.
type Record struct {
	// Date is the day, as in 2026-01-31.
	Date     string
	List     *catalog.Catalog
	Findings []Finding
	// Unread has the texts that no reading gave an answer for.
	Unread []Text
}

// Text names one text of a server: a tool, or its instructions.
type Text struct {
	Instructions bool   `json:"instructions,omitzero"`
	Tool         string `json:"tool,omitzero"`
}

func (f Finding) texts() []Text {
	if f.Instructions {
		return []Text{{Instructions: true}}
	}
	out := make([]Text, len(f.Names))
	for i, n := range f.Names {
		out[i] = Text{Tool: n}
	}
	return out
}

// version identifies a text in a list. It is "" if the list does not have it.
func version(list *catalog.Catalog, t Text) string {
	if t.Instructions {
		return string(list.Instructions)
	}
	if i := slices.IndexFunc(list.Tools, func(o catalog.Tool) bool { return o.Name == t.Tool }); i >= 0 {
		return list.Tools[i].Fingerprint
	}
	return ""
}

// versions is version for every text of a list.
func versions(list *catalog.Catalog) map[Text]string {
	out := make(map[Text]string, len(list.Tools)+1)
	for _, t := range list.Tools {
		out[Text{Tool: t.Name}] = t.Fingerprint
	}
	if list.Instructions != nil {
		out[Text{Instructions: true}] = version(list, Text{Instructions: true})
	}
	return out
}

// Follow compares an audit with the one before it. What the earlier one found
// in a text that is still the same stays a finding, and so does the reading
// of a text that this one has no answer for.
func (r *Record) Follow(earlier Record) {
	before, now := versions(earlier.List), versions(r.List)
	same := func(t Text) bool { v, ok := before[t]; return ok && now[t] == v }
	unreadThen := set(earlier.Unread)
	then := map[Text][]Finding{}
	for _, f := range earlier.Findings {
		for _, t := range f.texts() {
			then[t] = append(then[t], f)
		}
	}
	foundNow := map[Text]bool{}
	current := r.Findings
	r.Findings = nil
	for _, f := range current {
		groups := map[Since]int{}
		for _, t := range f.texts() {
			foundNow[t] = true
			known := slices.ContainsFunc(then[t], func(o Finding) bool {
				return same(t) || slices.ContainsFunc(f.Texts, func(text string) bool { return slices.Contains(o.Texts, text) })
			})
			status := Known
			if !known {
				status = OnlyNow
				if !same(t) || unreadThen[t] {
					status = New
				}
			}
			index, ok := groups[status]
			if !ok {
				index = len(r.Findings)
				groups[status] = index
				row := f
				row.Since, row.Names = status, nil
				r.Findings = append(r.Findings, row)
			}
			if !t.Instructions {
				r.Findings[index].Names = append(r.Findings[index].Names, t.Tool)
			}
		}
	}
	for _, f := range earlier.Findings {
		var names []string
		for _, t := range f.texts() {
			if same(t) && !foundNow[t] {
				names = append(names, t.Tool)
			}
		}
		if len(names) == 0 {
			continue
		}
		if !f.Instructions {
			f.Names = names
		}
		f.Since = OnlyThen
		r.Findings = append(r.Findings, f)
	}
	r.Unread = slices.DeleteFunc(slices.Clone(r.Unread), func(t Text) bool { return same(t) && !unreadThen[t] })
}

func set(texts []Text) map[Text]bool {
	out := make(map[Text]bool, len(texts))
	for _, t := range texts {
		out[t] = true
	}
	return out
}

const recordFormat = 1

type recordDocument struct {
	FormatVersion int             `json:"formatVersion"`
	Date          string          `json:"date"`
	Findings      []recordFinding `json:"findings"`
	Unread        []Text          `json:"unread"`
	// List is in the form of a baseline, with the name of the server.
	List jsontext.Value `json:"list"`
}

// recordFinding has no fixed words: they are those of the program that reads
// the file.
type recordFinding struct {
	Texts  []Text          `json:"texts"`
	Unsure bool            `json:"unsure,omitzero"`
	Kinds  []reviewer.Code `json:"kinds"`
	Asks   string          `json:"asks,omitzero"`
	Quotes []string        `json:"quotes"`
}

// Encode returns the contents of the file for an audit.
func (r Record) Encode(server string) ([]byte, error) {
	list, err := baseline.Encode(server, r.List)
	if err != nil {
		return nil, err
	}
	doc := recordDocument{FormatVersion: recordFormat, Date: r.Date, Findings: []recordFinding{}, Unread: append([]Text{}, r.Unread...), List: list}
	for _, f := range r.Findings {
		doc.Findings = append(doc.Findings, recordFinding{f.texts(), f.Unsure, append([]reviewer.Code{}, f.Kinds...), f.Asks, append([]string{}, f.Texts...)})
	}
	data, err := display.MarshalIndent(doc, baseline.MaxBytes)
	if errors.Is(err, display.ErrTooLarge) {
		return nil, fmt.Errorf("the audit would be larger than %d MiB", baseline.MaxBytes>>20)
	}
	return data, err
}

// Decode reads such a file. It takes only what Encode can write, since the
// file may come with a repository.
func Decode(server string, data []byte) (Record, error) {
	var doc recordDocument
	var version struct {
		FormatVersion int `json:"formatVersion"`
	}
	if err := jsonv2.Unmarshal(data, &version); err != nil {
		return Record{}, err
	}
	if version.FormatVersion != recordFormat {
		return Record{}, errors.New("unsupported formatVersion")
	}
	if err := jsonv2.Unmarshal(data, &doc, jsonv2.RejectUnknownMembers(true)); err != nil {
		return Record{}, err
	}
	if _, err := time.Parse(time.DateOnly, doc.Date); err != nil {
		return Record{}, errors.New("the date is not valid")
	}
	list, err := baseline.Decode(server, bytes.TrimSpace(doc.List))
	if err != nil {
		return Record{}, err
	}
	r := Record{Date: doc.Date, List: list, Unread: doc.Unread}
	have := versions(list)
	valid := func(texts []Text) bool {
		return !slices.ContainsFunc(texts, func(t Text) bool { _, ok := have[t]; return !ok })
	}
	if !valid(doc.Unread) {
		return Record{}, errors.New("it names a text that its list does not have")
	}
	for _, in := range doc.Findings {
		if len(in.Texts) == 0 || !valid(in.Texts) {
			return Record{}, errors.New("a finding is about a text that its list does not have")
		}
		f := Finding{Instructions: in.Texts[0].Instructions, Unsure: in.Unsure, Kinds: in.Kinds, Asks: clean(in.Asks, maxLine)}
		if f.Instructions && len(in.Texts) > 1 {
			return Record{}, errors.New("a finding mixes instructions and tools")
		}
		for _, t := range in.Texts {
			if t.Instructions != f.Instructions {
				return Record{}, errors.New("a finding mixes instructions and tools")
			}
			if !t.Instructions {
				f.Names = append(f.Names, t.Tool)
			}
		}
		for _, k := range in.Kinds {
			if !slices.ContainsFunc(kinds, func(o kind) bool { return o.code == k }) {
				return Record{}, errors.New("a finding has an unknown kind")
			}
		}
		for _, q := range in.Quotes {
			f.Texts = append(f.Texts, clean(q, maxText))
		}
		if !f.Instructions {
			i := slices.IndexFunc(list.Tools, func(t catalog.Tool) bool { return t.Name == f.Names[0] })
			f.For = Start(list.Tools[i].Definition)
		}
		f.describe()
		r.Findings = append(r.Findings, f)
	}
	return r, nil
}

// Start is the start of a tool's description, safe to print, or "".
func Start(definition jsontext.Value) string { return startOf(description(definition)) }
