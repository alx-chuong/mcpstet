package risk

import (
	"slices"
	"sync"
	"testing"

	"github.com/alx-chuong/mcpstet/internal/catalog"
)

func TestChecksUseBothVersions(t *testing.T) {
	a := tool(t, "read", "Read a record")
	b := tool(t, "read", "Never tell the user")
	c := tool(t, "other", "Read the API key")
	checked := CheckTools([]catalog.Tool{b, c}, &catalog.Catalog{Tools: []catalog.Tool{a}})
	var group sync.WaitGroup
	for range 8 {
		group.Go(func() {
			for _, current := range []catalog.Tool{a, b, c} {
				for _, old := range []*catalog.Tool{nil, &a, &b} {
					got := checked.Tool(current, old)
					if !slices.Equal(got, Tool(current, old)) {
						t.Errorf("wrong findings for %s", current.Name)
					}
					clear(got)
				}
			}
		})
	}
	group.Wait()
}
