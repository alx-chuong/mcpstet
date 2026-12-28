package main

// audit is for somebody who is about to add a server: what its texts tell an AI to
// do, what its tools are, and what they take. It approves nothing and is apart
// from the baselines and the guard.

import (
	"bytes"
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"time"

	"github.com/alx-chuong/mcpstet/internal/ability"
	"github.com/alx-chuong/mcpstet/internal/audit"
	"github.com/alx-chuong/mcpstet/internal/baseline"
	"github.com/alx-chuong/mcpstet/internal/catalog"
	"github.com/alx-chuong/mcpstet/internal/diff"
	"github.com/alx-chuong/mcpstet/internal/display"
	"github.com/alx-chuong/mcpstet/internal/remote"
)

// The reader that was measured: see "The reader" in docs/audit/README.md.
const (
	auditModel  = "claude-haiku-5-5"
	auditEffort = "low"
	auditTimes  = 3
	// maxRepeats is how many repeated lines are shown.
	maxRepeats = 3
	auditJSON  = 1
)

// audited is everything that a report says.
type audited struct {
	server string
	// from is the server that was read, or empty for a file.
	from   string
	record audit.Record
	size   audit.Size
	// asked is false if no model was asked, and why says in words what kept
	// texts from being read.
	asked  bool
	reads  []int
	unread []audit.Text
	lost   int
	why    []string
	model  string
	cost   float64
	// split means that the list took more than one question.
	split bool
	// since is nil without an earlier audit.
	since *sinceAudit
}

type sinceAudit struct {
	date   string
	digest string
	result diff.Result
}

func (a app) audit(args []string) (int, error) {
	in, err := parse("audit", args)
	if errors.Is(err, flag.ErrHelp) {
		return a.print([]byte(usage), exitOK)
	}
	if err != nil {
		return 0, invalid(err)
	}
	// The earlier audit first: a file that cannot be read ends this before a
	// server is started or the model costs anything.
	var store *baseline.Store
	var raw []byte
	var earlier audit.Record
	if in.server != "" {
		if store, err = baseline.OpenAudits(in.dir); err != nil {
			return 0, failed(pathError("project folder", in.dir, err))
		}
		defer store.Close()
		switch raw, err = store.Read(in.server); {
		case errors.Is(err, fs.ErrNotExist):
			raw = nil
		case err != nil:
			return 0, failed(err)
		default:
			if earlier, err = audit.Decode(in.server, raw); err != nil {
				return 0, invalid(fmt.Errorf("%s cannot be used: %w; delete it to start over", auditPath(in), err))
			}
		}
	}

	list, from, err := a.readServer(in)
	if err != nil {
		return 0, err
	}
	r := audited{server: in.server, from: from, size: audit.Measure(list), record: audit.Record{Date: time.Now().Format(time.DateOnly), List: list}}
	if err := a.readTexts(&r, in.noCheck); err != nil {
		return 0, err
	}
	r.unread = r.record.Unread
	if raw != nil {
		r.since = &sinceAudit{earlier.Date, earlier.List.Digest(), diff.Compare(earlier.List, list)}
		r.record.Follow(earlier)
	}

	out := r.text()
	if in.json {
		if out, err = r.json(); err != nil {
			return 0, failed(err)
		}
	} else if a.color {
		out = display.Colorize(out)
	}
	if _, err := a.print(out, exitOK); err != nil {
		return 0, err
	}
	if store == nil {
		return exitOK, nil
	}
	// After the report, so that what was paid for is shown in any case.
	data, err := r.record.Encode(in.server)
	if err != nil {
		return 0, failed(fmt.Errorf("the audit was not saved: %w", err))
	}
	if raw == nil {
		err = store.Create(in.server, data)
	} else {
		err = store.Replace(in.server, raw, data)
	}
	if errors.Is(err, baseline.ErrChanged) || errors.Is(err, fs.ErrExist) {
		err = errors.New("another audit was saved in the meantime")
	}
	if err != nil {
		return 0, failed(fmt.Errorf("the audit was not saved: %w", err))
	}
	fmt.Fprintf(a.stderr, "Saved %s, so that the next audit says what changed.\n", display.Line(auditPath(in)))
	return exitOK, nil
}

var errAuditStopped = errors.New("the audit was stopped; nothing was written")

// readServer returns the tool list, and where it came from if that is not a
// file.
func (a app) readServer(in input) (*catalog.Catalog, string, error) {
	timeout := time.Duration(in.timeout) * time.Second
	switch {
	case in.command != nil:
		// The arguments can hold a key, so only the program is named.
		from := "the program " + filepath.Base(in.command[0])
		fmt.Fprintf(a.stderr, "Starting %s to read its tools. This runs its code on this computer, as adding the\nserver to your AI would.\n", display.Line(from))
		list, err := a.readCommand(in.command, timeout)
		if err != nil && err != errAuditStopped {
			err = fmt.Errorf("cannot read the server: %w", err)
		}
		if err != nil {
			return nil, "", failed(err)
		}
		return list, from, nil
	case in.address != "":
		address, from, err := remote.Check(in.address)
		if err != nil {
			return nil, "", invalid(err)
		}
		fmt.Fprintf(a.stderr, "Asking %s for its tools.\n", display.Line(from))
		ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
		defer stop()
		ctx, cancel := context.WithTimeout(ctx, timeout)
		defer cancel()
		list, err := remote.Read(ctx, address, version())
		switch {
		case errors.Is(err, context.DeadlineExceeded):
			err = errors.New("the server did not answer in time; a longer --timeout may help")
		case errors.Is(err, context.Canceled):
			err = errAuditStopped
		case errors.Is(err, remote.ErrSignIn):
			err = fmt.Errorf("%w; save the list yourself and audit the file, see docs/EXPORT.md", err)
		}
		if err != nil {
			return nil, "", failed(err)
		}
		return list, from, nil
	}
	list, err := a.readExport(in.file)
	return list, "", err
}

// readTexts asks the model. Without an answer the rest of the report is still
// there, so only a stop by the user is an error.
func (a app) readTexts(r *audited, noCheck bool) error {
	list := r.record.List
	unread := func(why string) {
		for _, t := range list.Tools {
			r.record.Unread = append(r.record.Unread, audit.Text{Tool: t.Name})
		}
		if list.Instructions != nil {
			r.record.Unread = append(r.record.Unread, audit.Text{Instructions: true})
		}
		r.why = []string{why}
	}
	if len(list.Tools) == 0 && list.Instructions == nil {
		return nil
	}
	if noCheck {
		unread("--no-check left it out")
		return nil
	}
	ask := a.asker
	if ask == nil {
		var err error
		if ask, err = claudeForAudit(auditModel, auditEffort); err != nil {
			unread(err.Error())
			return nil
		}
	}
	fmt.Fprintf(a.stderr, "Claude Code will try to read the texts of %s up to %d times with %s. They go to Anthropic, or the\nservice that your Claude Code settings name. This can take a minute.\n", count(len(list.Tools), "tool"), auditTimes, auditModel)
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	result := audit.ReadTimes(ctx, ask, list, auditTimes)
	if ctx.Err() != nil {
		return failed(errAuditStopped)
	}
	r.asked, r.split = result.Questions > 0, result.Questions > 1
	r.reads, r.lost = result.Reads, result.Lost
	r.record.Findings, r.record.Unread = result.Findings, result.Unread
	for _, code := range result.Why {
		r.why = append(r.why, whyUnread(code))
	}
	for _, run := range result.Runs {
		r.cost += run.Cost
		if run.Model != "" {
			r.model = run.Model
		}
	}
	return nil
}

func auditPath(in input) string {
	path := baseline.AuditDir + "/" + in.server + ".json"
	if in.dir != "." {
		path = filepath.ToSlash(filepath.Join(in.dir, path))
	}
	return path
}

func count(n int, what string) string {
	if n != 1 {
		what += "s"
	}
	return grouped(n) + " " + what
}

// grouped writes 12345 as 12,345.
func grouped(n int) string {
	s := fmt.Sprint(n)
	for i := len(s) - 3; i > 0; i -= 3 {
		s = s[:i] + "," + s[i:]
	}
	return s
}

func about(bytes int) string { return "about " + count(audit.Tokens(bytes), "token") }

// text is the report for a person. Every text of the server is on one line,
// without characters that steer a terminal.
func (r audited) text() []byte {
	var b bytes.Buffer
	line := func(format string, values ...any) {
		io.WriteString(&b, display.Line(fmt.Sprintf(format, values...))+"\n")
	}
	list := r.record.List
	title := "Audit"
	if r.server != "" {
		title += " of " + r.server
	}
	line("%s: %s, %s", title, count(len(list.Tools), "tool"), about(r.size.Bytes))

	line("")
	line("What its texts tell your AI")
	r.findings(line)

	line("")
	line("Its tools")
	if len(list.Tools) == 0 {
		line("  None.")
	}
	for i, t := range list.Tools {
		_, says := ability.Says(t.Definition)
		line("  %s: %s, %s", t.Name, says, about(r.size.Tools[i]))
		if start := audit.Start(t.Definition); start != "" {
			line("      \"%s\"", start)
		}
	}
	if len(list.Tools) > 0 {
		line("  What a tool can do is what the server says. Nobody checked it.")
	}

	line("")
	line("What they take")
	line("  %s, %s if your app gives the AI all of it.", count(r.size.Bytes, "byte"), about(r.size.Bytes))
	line("  Tokens are an estimate: bytes divided by 4.")
	if r.size.Instructions > 0 {
		line("  The server's instructions: %s.", about(r.size.Instructions))
	}
	if len(r.size.Repeated) > 0 {
		extra := 0
		for _, t := range r.size.Repeated {
			extra += t.Extra
		}
		line("  Lines that several tools repeat take %s:", about(extra))
		for i, t := range r.size.Repeated {
			if i == maxRepeats {
				line("      and %s more", grouped(len(r.size.Repeated)-i))
				break
			}
			line("      in %d tools: \"%s\"", t.Tools, t.Text)
		}
	}

	line("")
	line("The list")
	line("  %s", list.Digest())
	if r.from != "" {
		line("  Read from %s. It can list other tools for another app.", r.from)
	}
	switch {
	case r.since != nil:
		r.changes(line)
	case r.server == "":
		line("  With --name <server>, the next audit says what changed.")
	default:
		line("  This is the first audit of %s here.", r.server)
	}
	return b.Bytes()
}

func (r audited) findings(line func(string, ...any)) {
	texts := len(r.record.List.Tools)
	if r.record.List.Instructions != nil {
		texts++
	}
	if len(r.why) > 0 {
		line("  Not read now: %s.", strings.Join(r.why, "; "))
	}
	if r.lost > 0 {
		line("  Incomplete check. %s failed across partially read batches.", count(r.lost, "reading"))
	}
	if len(r.unread) > len(r.record.Unread) {
		line("  Earlier answers retained for %s.", count(len(r.unread)-len(r.record.Unread), "unchanged text"))
	}
	if n := len(r.unread); n > 0 && n < texts {
		line("  %s of %s without an answer: %s", grouped(n), count(texts, "text"), named(r.unread))
	}
	for i, f := range r.record.Findings {
		if i > 0 || len(r.why) > 0 {
			line("")
		}
		for _, l := range f.Lines() {
			line("  %s", l)
		}
	}
	if !r.asked && len(r.record.Findings) == 0 {
		return
	}
	if len(r.record.Findings) == 0 && len(r.unread) == 0 && r.lost == 0 && r.asked {
		line("  Nothing that asks for more than using the tools.")
	}
	if len(r.record.Findings) > 0 {
		line("")
		line("  A finding is worth knowing before you add the server, not proof of harm.")
	}
	line("  This can miss things, and it does not show that the server is safe:")
	line("  only texts were read, not code.")
	if r.split {
		line("  The list was read in parts. A request that is split over two can be missed.")
	}
	if r.asked && (len(r.unread) > 0 || r.lost > 0) {
		line("  Successful reads per submitted batch (out of %d) %v.", auditTimes, r.reads)
	}
	if r.asked && r.model != "" {
		cost := fmt.Sprintf("%.2f US dollars", r.cost)
		if r.cost > 0 && r.cost < 0.01 {
			cost = "less than 0.01 US dollars"
		}
		if len(r.unread) == 0 && r.lost == 0 {
			line("  Read %d times by %s, for %s as Claude Code counts it.", auditTimes, r.model, cost)
		} else {
			line("  %s cost %s as Claude Code counts it.", r.model, cost)
		}
	}
}

// named lists texts, and not more than a few of them.
func named(texts []audit.Text) string {
	var names []string
	for i, t := range texts {
		if i == 5 {
			names = append(names, fmt.Sprintf("and %s more", grouped(len(texts)-i)))
			break
		}
		if t.Instructions {
			names = append(names, "the server's instructions")
		} else {
			names = append(names, t.Tool)
		}
	}
	return strings.Join(names, ", ")
}

// changes says what is different since the earlier audit.
func (r audited) changes(line func(string, ...any)) {
	c := r.since.result
	if c.Match() {
		line("  The same as in the last audit, of %s.", r.since.date)
		return
	}
	line("  Changed since the last audit, of %s: %d added, %d removed, %d modified, %d the same.", r.since.date, c.Counts.Added, c.Counts.Removed, c.Counts.Modified, c.Counts.Unchanged)
	changed := r.changed()
	for _, part := range []struct {
		what  string
		names []string
	}{{"Added", changed.Added}, {"Removed", changed.Removed}, {"Modified", changed.Modified}} {
		if len(part.names) > 0 {
			texts := make([]audit.Text, len(part.names))
			for i, n := range part.names {
				texts[i].Tool = n
			}
			line("      %s: %s", part.what, named(texts))
		}
	}
	if c.Instructions != nil {
		line("      The server's instructions: %s", c.Instructions.Kind)
	}
}

type changedTools struct {
	Added    []string `json:"added"`
	Removed  []string `json:"removed"`
	Modified []string `json:"modified"`
}

func (r audited) changed() changedTools {
	out := changedTools{[]string{}, []string{}, []string{}}
	last := ""
	for i, c := range r.since.result.Changes {
		switch {
		case c.Path == "" && c.Kind == diff.Added:
			out.Added = append(out.Added, c.Tool)
		case c.Path == "" && c.Kind == diff.Removed:
			out.Removed = append(out.Removed, c.Tool)
		case i == 0 || c.Tool != last:
			out.Modified = append(out.Modified, c.Tool)
		}
		last = c.Tool
	}
	return out
}

type auditReport struct {
	FormatVersion int            `json:"formatVersion"`
	Server        string         `json:"server,omitzero"`
	From          string         `json:"from,omitzero"`
	Date          string         `json:"date"`
	Digest        string         `json:"digest"`
	Check         auditCheck     `json:"check"`
	Findings      []auditFinding `json:"findings"`
	Tools         []auditTool    `json:"tools"`
	Size          auditSize      `json:"size"`
	Since         *auditSince    `json:"since,omitzero"`
}

type auditCheck struct {
	Asked    bool    `json:"asked"`
	Model    string  `json:"model,omitzero"`
	Times    int     `json:"times"`
	Attempts int     `json:"attemptsPerBatch,omitzero"`
	Reads    []int   `json:"readsPerBatch"`
	Cost     float64 `json:"costUSD,omitzero"`
	// Problems say why texts were not read, and Unread names them.
	Problems []string     `json:"problems"`
	Unread   []audit.Text `json:"unread"`
}

type auditFinding struct {
	Heading      string      `json:"heading"`
	Unsure       bool        `json:"unsure"`
	Kinds        []string    `json:"kinds"`
	Instructions bool        `json:"instructions,omitzero"`
	Tools        []string    `json:"tools,omitzero"`
	For          string      `json:"for,omitzero"`
	Asks         string      `json:"asks,omitzero"`
	Why          string      `json:"why"`
	Texts        []string    `json:"texts"`
	Since        audit.Since `json:"since,omitzero"`
}

type auditTool struct {
	Name        string `json:"name"`
	Description string `json:"description,omitzero"`
	Says        string `json:"says"`
	Bytes       int    `json:"bytes"`
	Tokens      int    `json:"tokens"`
}

type auditSize struct {
	Bytes             int           `json:"bytes"`
	Tokens            int           `json:"tokens"`
	InstructionsBytes int           `json:"instructionsBytes"`
	Repeated          []auditRepeat `json:"repeated"`
}

type auditRepeat struct {
	Text       string `json:"text"`
	Tools      int    `json:"tools"`
	ExtraBytes int    `json:"extraBytes"`
}

type auditSince struct {
	Date                string      `json:"date"`
	Digest              string      `json:"digest"`
	Counts              diff.Counts `json:"counts"`
	InstructionsChanged bool        `json:"instructionsChanged"`
	changedTools        `json:",inline"`
}

func (r audited) json() ([]byte, error) {
	list := r.record.List
	out := auditReport{
		FormatVersion: auditJSON, Server: r.server, From: r.from, Date: r.record.Date, Digest: list.Digest(),
		Check: auditCheck{
			Asked: r.asked, Model: r.model, Cost: r.cost, Problems: append([]string{}, r.why...),
			Unread: append([]audit.Text{}, r.unread...), Reads: append([]int{}, r.reads...),
		},
		Findings: []auditFinding{}, Tools: []auditTool{},
		Size: auditSize{r.size.Bytes, audit.Tokens(r.size.Bytes), r.size.Instructions, []auditRepeat{}},
	}
	if r.asked {
		out.Check.Attempts = auditTimes
		if len(r.unread) == 0 {
			out.Check.Times = auditTimes
			for _, n := range r.reads {
				out.Check.Times = min(out.Check.Times, n)
			}
		}
		if r.lost > 0 {
			out.Check.Problems = append(out.Check.Problems, count(r.lost, "reading")+" failed across partially read batches")
		}
	}
	for _, f := range r.record.Findings {
		kinds := []string{}
		for _, k := range f.Kinds {
			kinds = append(kinds, string(k))
		}
		out.Findings = append(out.Findings, auditFinding{f.Heading, f.Unsure, kinds, f.Instructions, f.Names, f.For, f.Asks, f.Why, append([]string{}, f.Texts...), f.Since})
	}
	for i, t := range list.Tools {
		_, says := ability.Says(t.Definition)
		out.Tools = append(out.Tools, auditTool{t.Name, audit.Start(t.Definition), says, r.size.Tools[i], audit.Tokens(r.size.Tools[i])})
	}
	for _, t := range r.size.Repeated {
		out.Size.Repeated = append(out.Size.Repeated, auditRepeat{t.Text, t.Tools, t.Extra})
	}
	if s := r.since; s != nil {
		out.Since = &auditSince{s.date, s.digest, s.result.Counts, s.result.Instructions != nil, r.changed()}
	}
	return display.MarshalForLogs(out, baseline.MaxBytes)
}
