package catalog

import (
	"bytes"
	"encoding/json/jsontext"
	"strconv"
)

// Member is one field of a JSON object.
type Member struct {
	Key   string
	Value jsontext.Value
}

// Members returns the fields of an encoded object in encoding order.
func Members(object jsontext.Value) []Member {
	d := open(object)
	var members []Member
	for d.PeekKind() != '}' {
		key := must(d.ReadToken()).String()
		members = append(members, Member{key, must(d.ReadValue()).Clone()})
	}
	return members
}

// Items returns the items of an encoded array.
func Items(array jsontext.Value) []jsontext.Value {
	d := open(array)
	var items []jsontext.Value
	for d.PeekKind() != ']' {
		items = append(items, must(d.ReadValue()).Clone())
	}
	return items
}

// Walk visits v and everything inside it. The path is reused between calls.
// Use Pointer only for paths that are needed: keys can be megabytes long, so
// building a path for every value would let a small export stall the tool.
func Walk(v jsontext.Value, visit func(path []string, v jsontext.Value)) {
	walk(nil, v, visit, nil)
}

// WalkStrings visits the keys of each object at the object's path, then
// its children in order. String values are visited at their own paths.
// As in Walk, paths are reused between calls.
func WalkStrings(v jsontext.Value, visit func(path []string, text string)) {
	walk(nil, v, nil, visit)
}

func walk(path []string, v jsontext.Value, visit func([]string, jsontext.Value), text func([]string, string)) {
	if visit != nil {
		visit(path, v)
	}
	switch v.Kind() {
	case '{':
		members := Members(v)
		if text != nil {
			for _, m := range members {
				text(path, m.Key)
			}
		}
		for _, m := range members {
			walk(append(path, m.Key), m.Value, visit, text)
		}
	case '[':
		for i, item := range Items(v) {
			walk(append(path, strconv.Itoa(i)), item, visit, text)
		}
	case '"':
		if text != nil {
			text(path, Text(v))
		}
	}
}

// Pointer joins path elements into a JSON Pointer.
func Pointer(path []string) jsontext.Pointer {
	var p jsontext.Pointer
	for _, element := range path {
		p = p.AppendToken(element)
	}
	return p
}

// Text returns the value of an encoded string.
func Text(v jsontext.Value) string {
	return string(must(jsontext.AppendUnquote(nil, v)))
}

func open(v jsontext.Value) *jsontext.Decoder {
	d := jsontext.NewDecoder(bytes.NewBuffer(v))
	must(d.ReadToken())
	return d
}

// must is for values that Encode already validated, so an error is a bug.
func must[T any](v T, err error) T {
	if err != nil {
		panic("mcpstet: encoded value is not valid JSON: " + err.Error())
	}
	return v
}
