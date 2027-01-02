package catalog

import (
	"encoding/json/jsontext"
	"slices"
	"testing"
)

func TestWalkStringsOrder(t *testing.T) {
	for _, v := range []jsontext.Value{
		[]byte(`{"a/b":{"~":"é","nested":["first",null,{"":"second"}]},"🖋":"\u0061"}`),
		[]byte(`["a",{"x":true,"y":123},[],{}]`),
		[]byte(`"alone"`),
	} {
		var want, got []string
		Walk(v, func(path []string, value jsontext.Value) {
			switch value.Kind() {
			case '{':
				for _, m := range Members(value) {
					want = append(want, string(Pointer(path)), m.Key)
				}
			case '"':
				want = append(want, string(Pointer(path)), Text(value))
			}
		})
		WalkStrings(v, func(path []string, text string) { got = append(got, string(Pointer(path)), text) })
		if !slices.Equal(got, want) {
			t.Fatalf("got %q, want %q", got, want)
		}
	}
}
