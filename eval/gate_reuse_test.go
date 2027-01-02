//go:build winhunt

package main

import (
	"encoding/json/jsontext"
	"encoding/json/v2"
	"fmt"
	"os"
	"reflect"
	"runtime"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/alx-chuong/mcpstet/internal/catalog"
	"github.com/alx-chuong/mcpstet/internal/gate"
)

// rebuild reproduces State.Candidate at edb133d. Optional preallocation
// and concurrent validation strengthen that baseline.
func rebuild(s gate.State, prealloc bool, workers int) (*catalog.Catalog, error) {
	var defs []jsontext.Value
	if prealloc {
		defs = make([]jsontext.Value, 0, len(s.Approved.Tools)+len(s.Held.Tools))
	}
	for _, t := range s.Approved.Tools {
		if _, ok := slices.BinarySearchFunc(s.Held.Tools, t.Name, func(t catalog.Tool, name string) int { return strings.Compare(t.Name, name) }); !ok {
			defs = append(defs, t.Definition)
		}
	}
	for _, t := range s.Held.Tools {
		defs = append(defs, t.Definition)
	}
	build := catalog.New
	if workers != 0 {
		build = func(defs []jsontext.Value) (*catalog.Catalog, error) { return inChunks(defs, workers) }
	}
	c, err := build(defs)
	if err != nil {
		return nil, err
	}
	c.HasServerResult = true
	c.Instructions, c.Version = s.Approved.Instructions, s.Approved.Version
	if s.Held.Instructions != nil {
		c.Instructions = s.Held.Instructions.Text
	}
	return c, nil
}

func inChunks(defs []jsontext.Value, workers int) (*catalog.Catalog, error) {
	if len(defs) < 2 || len(defs) > catalog.MaxTools {
		return catalog.New(defs)
	}
	// Negative workers divide the work by bytes instead of tool count.
	balanced := workers < 0
	if balanced {
		workers = -workers
	}
	chunks := make([]*catalog.Catalog, min(workers, len(defs)))
	var bounds [5]int
	if balanced {
		total := 0
		for _, def := range defs {
			total += len(def)
		}
		consumed := 0
		for i := range chunks {
			end := bounds[i]
			for end < len(defs)-(len(chunks)-1-i) && (end == bounds[i] || consumed < total*(i+1)/len(chunks)) {
				consumed += len(defs[end])
				end++
			}
			bounds[i+1] = end
		}
	} else {
		for i := range chunks {
			bounds[i+1] = (i + 1) * len(defs) / len(chunks)
		}
	}
	var wg sync.WaitGroup
	for i := range chunks {
		run := func() {
			chunks[i], _ = catalog.New(defs[bounds[i]:bounds[i+1]])
		}
		if i == len(chunks)-1 {
			run()
		} else {
			wg.Go(run)
		}
	}
	wg.Wait()
	all := make([]catalog.Tool, 0, len(defs))
	for _, chunk := range chunks {
		if chunk == nil {
			return catalog.New(defs)
		} // original error and index
		all = append(all, chunk.Tools...)
	}
	slices.SortFunc(all, func(a, b catalog.Tool) int { return strings.Compare(a.Name, b.Name) })
	for i := 1; i < len(all); i++ {
		if all[i-1].Name == all[i].Name {
			return catalog.New(defs)
		}
	}
	return &catalog.Catalog{Tools: all}, nil
}

type preparation func(gate.State) (*catalog.Catalog, error)

func timeCandidate(t *testing.T, s gate.State) [6]float64 {
	methods := [...]preparation{
		func(s gate.State) (*catalog.Catalog, error) { return rebuild(s, false, 0) },
		func(s gate.State) (*catalog.Catalog, error) { return rebuild(s, true, 0) },
		func(s gate.State) (*catalog.Catalog, error) { return rebuild(s, true, 4) },
		func(s gate.State) (*catalog.Catalog, error) { return rebuild(s, true, 2) },
		func(s gate.State) (*catalog.Catalog, error) { return rebuild(s, true, -4) },
		gate.State.Candidate,
	}
	want, wantErr := methods[0](s)
	batch := func(f preparation, n int) time.Duration {
		start := time.Now()
		for range n {
			c, err := f(s)
			runtime.KeepAlive(c)
			runtime.KeepAlive(err)
		}
		return time.Since(start)
	}
	var n [6]int
	var samples [6][7]float64
	for i, f := range methods {
		c, err := f(s)
		if fmt.Sprint(wantErr) != fmt.Sprint(err) || !reflect.DeepEqual(want, c) || c != nil && c.Digest() != want.Digest() {
			t.Fatalf("method %d disagreed", i)
		}
		n[i] = 1
		for n[i] < 1<<20 {
			ok := true
			for range 3 {
				if batch(f, n[i]) < 20*time.Millisecond {
					ok = false
					break
				}
			}
			if ok {
				break
			}
			n[i] *= 2
		}
	}
	for round := range 7 {
		for pos := range methods {
			i := (pos + round) % len(methods)
			samples[i][round] = float64(batch(methods[i], n[i])) / float64(n[i])
		}
	}
	var result [6]float64
	for i := range samples {
		slices.Sort(samples[i][:])
		result[i] = samples[i][3]
		if result[i] <= 0 {
			t.Fatal("zero median")
		}
	}
	return result
}

func TestCandidateTimes(t *testing.T) {
	if runtime.GOMAXPROCS(0) != 4 {
		t.Fatal("set GOMAXPROCS=4")
	}
	var src source
	if err := json.Unmarshal(snapshot, &src); err != nil {
		t.Fatal(err)
	}
	d, err := load(os.Getenv("HISTOR"), src)
	if err != nil {
		t.Fatal(err)
	}
	var rows []*change
	for _, row := range d.changes {
		if row.server.half() == tuning {
			rows = append(rows, row)
		}
	}
	slices.SortFunc(rows, func(a, b *change) int { return strings.Compare(a.LabelID, b.LabelID) })
	read := func(digest string) *catalog.Catalog {
		raw, err := d.list(digest)
		if err != nil {
			return nil
		}
		list, _ := parse(raw)
		return list
	}
	fmt.Printf("two-list tuning changes %d, unread lines %d\n", len(rows), d.unread)
	fmt.Println("label,server,approved,held,original_ns,preallocated_ns,parallel4_ns,parallel2_ns,balanced4_ns,candidate_ns")
	type totals struct {
		base, fast, orig float64
		n                int
	}
	per := map[string]*totals{}
	var all totals
	better, worse := 0, 0
	seen := map[string]bool{}
	for _, row := range rows[:256] {
		seen[row.ServerID] = true
	}
	fresh := slices.DeleteFunc(rows, func(c *change) bool { return seen[c.ServerID] })
	fmt.Printf("fresh pool %d\n", len(fresh))
	for _, row := range fresh[:256] {
		a, b := read(row.From), read(row.To)
		if a == nil || b == nil {
			fmt.Printf("excluded %s\n", row.LabelID)
			continue
		}
		s := gate.State{Approved: a, Held: holding(a, b)}
		got := timeCandidate(t, s)
		fmt.Printf("%s,%s,%d,%d,%.3f,%.3f,%.3f,%.3f,%.3f,%.3f\n", row.LabelID, row.ServerID, len(a.Tools), len(s.Held.Tools), got[0], got[1], got[2], got[3], got[4], got[5])
		base, fast := slices.Min(got[:5]), got[5]
		if fast < base {
			better++
		} else if fast > base {
			worse++
		}
		if per[row.ServerID] == nil {
			per[row.ServerID] = &totals{}
		}
		for _, sum := range []*totals{&all, per[row.ServerID]} {
			sum.n++
			sum.orig += got[0]
			sum.base += base
			sum.fast += fast
		}
	}
	var equal totals
	for _, sum := range per {
		equal.base += sum.base / float64(sum.n)
		equal.fast += sum.fast / float64(sum.n)
		equal.orig += sum.orig / float64(sum.n)
	}
	fmt.Printf("%d timed, %d faster, %d slower, %d tied, %d sources\n", all.n, better, worse, all.n-better-worse, len(per))
	fmt.Printf("original %.3fx, strongest %.3fx, equal source original %.3fx, equal source strongest %.3fx\n", all.orig/all.fast, all.base/all.fast, equal.orig/equal.fast, equal.base/equal.fast)
}
