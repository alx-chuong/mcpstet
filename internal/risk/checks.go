package risk

import (
	"bytes"
	"runtime"
	"slices"
	"sync"
	"sync/atomic"

	"github.com/alx-chuong/mcpstet/internal/catalog"
)

// Checks shares a review's tool scans between the gate and the display.
// Definitions are immutable during the review. It holds no results from
// another server or another review.
type Checks struct {
	byName map[string]*checkedTool
}

type checkedTool struct {
	tool  catalog.Tool
	old   *catalog.Tool
	found []Finding
}

// CheckTools checks each changed tool against the version with the same
// name in approved, on up to GOMAXPROCS processors.
func CheckTools(tools []catalog.Tool, approved *catalog.Catalog) *Checks {
	before := make(map[string]*catalog.Tool, len(approved.Tools))
	for i, t := range approved.Tools {
		before[t.Name] = &approved.Tools[i]
	}
	c := &Checks{byName: make(map[string]*checkedTool, len(tools))}
	pairs := make([]checkedTool, len(tools))
	for i, t := range tools {
		pairs[i] = checkedTool{tool: t, old: before[t.Name]}
		c.byName[t.Name] = &pairs[i]
	}
	var next atomic.Int64
	var all sync.WaitGroup
	for range min(len(pairs), runtime.GOMAXPROCS(0)) {
		all.Go(func() {
			for i := int(next.Add(1)) - 1; i < len(pairs); i = int(next.Add(1)) - 1 {
				p := &pairs[i]
				p.found = Tool(p.tool, p.old)
			}
		})
	}
	all.Wait()
	return c
}

// Tool returns the same findings as Tool, including for a different old
// version, a definition from a result or a tool that was never checked.
func (c *Checks) Tool(t catalog.Tool, old *catalog.Tool) []Finding {
	if c != nil {
		p := c.byName[t.Name]
		if p != nil && bytes.Equal(p.tool.Definition, t.Definition) &&
			(p.old == nil && old == nil || p.old != nil && old != nil && bytes.Equal(p.old.Definition, old.Definition)) {
			return slices.Clone(p.found)
		}
	}
	return Tool(t, old)
}
