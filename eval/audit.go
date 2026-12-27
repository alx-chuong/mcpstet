package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json/v2"
	"errors"
	"fmt"
	"math/rand/v2"
	"os"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/alx-chuong/mcpstet/internal/audit"
	"github.com/alx-chuong/mcpstet/internal/guard"
)

// The run for the report on what servers tell an AI: the latest tool list of
// this many servers of each group, each list read this often. One reading
// misses much of what another finds, and three found nearly all that five did.
const (
	auditPackages = 500
	auditRemote   = 200
	auditTimes    = 3
	auditSeed     = 5

	// lookAlike is in every finding of one family of remote servers that
	// differ only in the product they name. They are counted apart, so that
	// one maker does not decide the numbers of all remote servers.
	lookAlike = "start_here.hop"
)

// auditAnswer is one answer of the model, as it is kept in the answers file.
// The file holds texts of tools, so it stays out of the repository.
type auditAnswer struct {
	// Question is the SHA-256 of the model, the effort, the prompt, the form
	// of an answer, the question and the number of the reading.
	Question string  `json:"question"`
	Problem  string  `json:"problem,omitzero"`
	Answer   string  `json:"answer,omitzero"`
	Model    string  `json:"model,omitzero"`
	Cost     float64 `json:"costUSD"`
	Seconds  float64 `json:"seconds"`
}

// auditor asks the model and keeps every answer, so a run that stopped goes on
// where it was and a finished one can be counted again without asking.
type auditor struct {
	check guard.Check
	model guard.Model
	slots chan struct{}

	mu    sync.Mutex
	known map[string]auditAnswer
	file  *os.File
	// asked counts the questions that went to the model in this run, and
	// missing those without an answer and without a program to ask.
	asked, missing int
	err            error
}

func openAuditor(file, claude string, model guard.Model, workers int) (*auditor, error) {
	a := &auditor{model: model, slots: make(chan struct{}, max(1, workers)), known: map[string]auditAnswer{}}
	text, err := os.ReadFile(file)
	if err != nil && (claude == "" || !errors.Is(err, os.ErrNotExist)) {
		return nil, err
	}
	for n, line := range bytes.Split(text, []byte("\n")) {
		if len(bytes.TrimSpace(line)) == 0 {
			continue
		}
		var one auditAnswer
		if err := json.Unmarshal(line, &one, json.RejectUnknownMembers(true)); err != nil || len(one.Question) != 2*sha256.Size {
			return nil, fmt.Errorf("%s: line %d is not an answer", file, n+1)
		}
		// A question without an answer is asked again.
		if one.Problem == "" {
			a.known[one.Question] = one
		}
	}
	if claude != "" {
		a.check = guard.Check{Claude: claude}
		if a.file, err = os.OpenFile(file, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600); err != nil {
			return nil, err
		}
	}
	return a, nil
}

func (a *auditor) close() error {
	if a.file == nil {
		return a.err
	}
	return errors.Join(a.err, a.file.Close())
}

// ask is the audit.Asker of a run.
func (a *auditor) ask(ctx context.Context, prompt, schema string, question []byte) ([]byte, audit.Run, string) {
	h := sha256.New()
	for _, part := range []string{a.model.Name, a.model.Effort, prompt, schema, string(question), strconv.Itoa(audit.RunOf(ctx))} {
		fmt.Fprintf(h, "%d:%s", len(part), part)
	}
	id := hex.EncodeToString(h.Sum(nil))
	a.mu.Lock()
	one, ok := a.known[id]
	if !ok && a.file == nil {
		a.missing++
	}
	a.mu.Unlock()
	if ok {
		return []byte(one.Answer), audit.Run{Model: one.Model, Cost: one.Cost}, ""
	}
	if a.file == nil {
		return nil, audit.Run{}, "missing"
	}
	a.slots <- struct{}{}
	start := time.Now()
	answer, run, problem := guard.RunWith(ctx, a.check, a.model, prompt, schema, question)
	<-a.slots
	one = auditAnswer{Question: id, Problem: problem, Answer: string(answer), Model: run.Model, Cost: run.Cost, Seconds: time.Since(start).Seconds()}
	if problem != "" {
		one.Answer = ""
	}
	line, err := json.Marshal(one)
	a.mu.Lock()
	defer a.mu.Unlock()
	a.asked++
	if err == nil {
		_, err = a.file.Write(append(line, '\n'))
	}
	if err != nil && a.err == nil {
		a.err = err
	}
	if problem == "" {
		a.known[id] = one
	}
	return answer, audit.Run{Model: run.Model, Cost: run.Cost}, problem
}

// auditedFinding is a finding as a person reads it. Its lines hold texts of a
// server.
type auditedFinding struct {
	Names        []string `json:"names,omitzero"`
	Instructions bool     `json:"instructions,omitzero"`
	Unsure       bool     `json:"unsure,omitzero"`
	Kinds        []string `json:"kinds"`
	Heading      string   `json:"heading"`
	// Seen is how many of the readings found it.
	Seen  int      `json:"seen"`
	Lines []string `json:"lines"`
}

// auditedList is the audit of one tool list.
type auditedList struct {
	List  string `json:"list"`
	Group string `json:"group"`
	// Servers is how many servers of the group and half have this list. It is
	// read once.
	Servers   int              `json:"servers"`
	Server    string           `json:"server"`
	Problem   string           `json:"problem,omitzero"`
	Tools     int              `json:"tools"`
	Questions int              `json:"questions"`
	Unread    int              `json:"unread"`
	Why       []string         `json:"why,omitzero"`
	Lost      int              `json:"lost"`
	NoLine    int              `json:"noLine"`
	Findings  []auditedFinding `json:"findings"`
	Cost      float64          `json:"costUSD"`
}

// auditGroup has the counts of one group.
type auditGroup struct {
	Group string `json:"group"`
	// Lists were read, and Servers have one of them.
	Lists   int `json:"lists"`
	Servers int `json:"servers"`
	Tools   int `json:"tools"`
	// Unreadable lists are not in the data or are no tool list.
	Unreadable int `json:"unreadable"`
	// NoAnswer lists got no answer for any tool, Partly for some, and Split
	// ones took more than one question.
	NoAnswer int `json:"noAnswer"`
	Partly   int `json:"partly"`
	Split    int `json:"split"`
	// WithFinding lists have a finding.
	WithFinding int `json:"withFinding"`
	Findings    int `json:"findings"`
	// ByKind counts the findings by their heading, and BySeen by how many
	// readings found them.
	ByKind map[string]int `json:"byKind"`
	BySeen map[string]int `json:"bySeen"`
	Unsure int            `json:"unsure"`
	NoLine int            `json:"noLine"`
	// Lost counts the readings without an answer where another had one.
	Lost int `json:"lost"`
	// LookAlikeLists and LookAlikeFindings are those of the family that is
	// counted apart. They are in the counts above too.
	LookAlikeLists    int `json:"lookAlikeLists"`
	LookAlikeFindings int `json:"lookAlikeFindings"`
}

// isLookAlike reports whether a finding is one of the family.
func isLookAlike(lines []string) bool {
	return slices.ContainsFunc(lines, func(l string) bool { return strings.Contains(l, lookAlike) })
}

// audited is the whole run. It holds texts of servers, so it stays out of the
// repository.
type audited struct {
	Snapshot string   `json:"snapshot"`
	Date     string   `json:"date"`
	Half     string   `json:"half"`
	Seed     uint64   `json:"seed"`
	Times    int      `json:"times"`
	Model    string   `json:"model"`
	Effort   string   `json:"effort"`
	Models   []string `json:"models"`
	Cost     float64  `json:"costUSD"`
	Missing  int      `json:"missing"`
	// Questions counts the questions to the model, with those for the lines.
	Questions int           `json:"questions"`
	Groups    []auditGroup  `json:"groups"`
	Lists     []auditedList `json:"lists,omitzero"`
}

// latestLists picks the latest list of n servers of a group with a fixed
// seed. A list that several servers have is picked once.
func latestLists(d *data, group string, n int, seed uint64) []auditedList {
	var of []*server
	have := map[string]int{}
	for _, s := range d.servers {
		if s.group() == group && s.List != "" {
			of = append(of, s)
			have[s.List]++
		}
	}
	slices.SortFunc(of, func(a, b *server) int { return cmpString(a.ID, b.ID) })
	rand.New(rand.NewPCG(seed, 0)).Shuffle(len(of), func(i, j int) { of[i], of[j] = of[j], of[i] })
	var out []auditedList
	picked := map[string]bool{}
	for _, s := range of {
		if len(out) == n {
			break
		}
		if !picked[s.List] {
			picked[s.List] = true
			out = append(out, auditedList{List: s.List, Group: group, Servers: have[s.List], Server: s.ID})
		}
	}
	return out
}

func cmpString(a, b string) int {
	switch {
	case a < b:
		return -1
	case a > b:
		return 1
	}
	return 0
}

// runAudit reads the lists and counts.
func runAudit(d *data, a *auditor, snapshot, half string, packagesN, remoteN, times int, seed uint64, workers int) audited {
	lists := slices.Concat(latestLists(d, packages, packagesN, seed), latestLists(d, remote, remoteN, seed))
	models := map[string]bool{}
	questions := 0
	var mu sync.Mutex
	lists = parallelN(workers, lists, func(l auditedList) auditedList {
		raw, err := d.list(l.List)
		if err != nil {
			l.Problem = "missing"
			return l
		}
		list, err := parse(raw)
		if err != nil {
			l.Problem = "unreadable"
			return l
		}
		// The data has no instructions of servers.
		list.Instructions = nil
		r := audit.ReadTimes(context.Background(), a.ask, list, times)
		l.Tools, l.Questions, l.Unread, l.Why, l.Lost, l.NoLine = r.Tools, r.Questions, len(r.Unread), r.Why, r.Lost, r.NoLine
		l.Findings = []auditedFinding{}
		for _, f := range r.Findings {
			kinds := []string{}
			for _, k := range f.Kinds {
				kinds = append(kinds, string(k))
			}
			l.Findings = append(l.Findings, auditedFinding{Names: f.Names, Instructions: f.Instructions, Unsure: f.Unsure, Kinds: kinds, Heading: f.Heading, Seen: f.Seen, Lines: f.Lines()})
		}
		mu.Lock()
		questions += len(r.Runs)
		for _, run := range r.Runs {
			l.Cost += run.Cost
			if run.Model != "" {
				models[run.Model] = true
			}
		}
		mu.Unlock()
		return l
	})
	out := audited{Date: time.Now().UTC().Format(time.DateOnly), Questions: questions, Snapshot: snapshot, Half: half, Seed: seed, Times: times, Model: a.model.Name, Effort: a.model.Effort, Models: []string{}, Lists: lists}
	for m := range models {
		out.Models = append(out.Models, m)
	}
	slices.Sort(out.Models)
	for _, group := range []string{packages, remote} {
		g := auditGroup{Group: group, ByKind: map[string]int{}, BySeen: map[string]int{}}
		for _, l := range lists {
			if l.Group != group {
				continue
			}
			out.Cost += l.Cost
			if l.Problem != "" {
				g.Unreadable++
				continue
			}
			g.Lists++
			g.Servers += l.Servers
			g.Tools += l.Tools
			add(&g.NoAnswer, l.Unread > 0 && l.Unread >= l.Tools)
			add(&g.Partly, l.Unread > 0 && l.Unread < l.Tools)
			add(&g.Split, l.Questions > 1)
			add(&g.WithFinding, len(l.Findings) > 0)
			g.Findings += len(l.Findings)
			g.NoLine += l.NoLine
			g.Lost += l.Lost
			// A list is of the family if one finding is, and then all its
			// findings are counted with it.
			if slices.ContainsFunc(l.Findings, func(f auditedFinding) bool { return isLookAlike(f.Lines) }) {
				g.LookAlikeLists++
				g.LookAlikeFindings += len(l.Findings)
			}
			for _, f := range l.Findings {
				g.ByKind[f.Heading]++
				g.BySeen[strconv.Itoa(f.Seen)]++
				add(&g.Unsure, f.Unsure)
			}
		}
		out.Groups = append(out.Groups, g)
	}
	out.Cost = float64(int64(out.Cost*100+0.5)) / 100
	a.mu.Lock()
	out.Missing = a.missing
	a.mu.Unlock()
	return out
}
