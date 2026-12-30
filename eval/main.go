// Command eval measures the review of MCPstet on changes that real servers
// made. It reads files that a person downloaded. It never uses the
// network: -read serves a page to this computer only.
package main

import (
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/exec"
	"runtime"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/alx-chuong/mcpstet/internal/guard"
)

const (
	exitOK      = 0
	exitSkipped = 1
	exitInvalid = 2
	exitFailed  = 3
)

func main() {
	var from source
	if err := json.Unmarshal(snapshot, &from); err != nil {
		panic(err)
	}
	os.Exit(run(os.Args[1:], from, os.Stdout, os.Stderr))
}

func run(args []string, from source, stdout, stderr io.Writer) int {
	flags := flag.NewFlagSet("eval", flag.ContinueOnError)
	flags.SetOutput(stderr)
	folder := flags.String("data", "", "folder with the files of the snapshot")
	out := flags.String("out", "", "file for the results, or folder for a sample")
	brief := flags.Bool("brief", false, "offline replay and ten-minute review in a fresh folder")
	sample := flags.Int("sample", 0, "write this many changes for reading by hand instead")
	try := flags.Int("try", 0, "write this many changes of the "+tuning+" half for trying the page instead")
	seed := flags.Uint64("seed", sampleSeed, "picks the sample")
	only := flags.String("only", "", "write the changes with these labels, separated by commas, instead")
	half := flags.String("half", "", "measure only this half, "+tuning+" or "+heldOut)
	answer := flags.String("read", "", "open a page to answer the questions about this sample instead")
	attacks := flags.String("published", "", "file with the published attacks, to measure them too")
	made := flags.String("simple", "", "check this file of simple attacks and count them instead")
	answers := flags.String("answers", "", "file with the answers of the AI check, to measure it too")
	claude := flags.String("ask", "", "path of Claude Code, to ask it for the answers that the file does not have")
	notes := flags.String("notes", "", "file that gets every asked question with its whole answer; it holds texts of tools, so keep it out of the repository")
	workers := flags.Int("workers", 4, "how many runs of Claude Code there are at once")
	updates := flags.Int("updates", checkSize, "how many ordinary updates of local packages the AI check reads")
	remoteUpdates := flags.Int("remote-updates", checkRemote, "how many ordinary updates of remote servers the AI check reads")
	noAttacks := flags.Bool("no-attacks", false, "leave the attacks out of what the AI check reads")
	audits := flags.String("audit", "", "read the latest tool lists for what they tell an AI instead, with this file for the answers of the model; with -ask it asks for those that the file does not have. The file and -out hold texts of tools, so keep them out of the repository")
	model := flags.String("model", "", "the model that reads for -audit")
	effort := flags.String("effort", "", "the effort of that model")
	times := flags.Int("times", auditTimes, "how often -audit reads each list")
	auditLocal := flags.Int("audit-packages", auditPackages, "how many lists of local packages -audit reads")
	auditFar := flags.Int("audit-remote", auditRemote, "how many lists of remote servers -audit reads")
	counts := flags.String("counts", "", "file for the counts of -audit alone, without texts")
	auditReport := flags.Bool("audit-report", false, "write "+auditReportFile+" from "+auditResultsFile+" and "+auditVerdictsFile+" instead")
	report := flags.Bool("report", false, "write "+reportFile+" from "+resultsFile+" and the answers instead")
	if err := flags.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return exitOK
		}
		return exitInvalid
	}
	fail := func(err error) int {
		fmt.Fprintf(stderr, "eval: %v\n", err)
		return exitFailed
	}
	if (*answer != "" || *report || *auditReport || *made != "") && flags.NFlag() == 1 && flags.NArg() == 0 {
		var err error
		if *auditReport {
			err = writeAuditReport()
		} else if *report {
			err = writeReport()
		} else if *made != "" {
			err = checkSimple(*made, stdout)
		} else {
			err = ask(*answer, stdout)
		}
		if err != nil {
			return fail(err)
		}
		return exitOK
	}
	if *sample > sampleSize {
		fmt.Fprintln(stderr, "-sample is limited to six. Use -brief for the ten-minute review.")
		return exitInvalid
	}
	if *folder == "" || *out == "" || flags.NArg() > 0 || *sample < 0 || *try < 0 {
		fmt.Fprintln(stderr, "eval: -data and -out are required")
		flags.Usage()
		return exitInvalid
	}
	if *half != "" && *half != tuning && *half != heldOut {
		fmt.Fprintf(stderr, "eval: -half is %s or %s\n", tuning, heldOut)
		return exitInvalid
	}

	if *brief {
		if *answers == "" || *attacks == "" || flags.NFlag() != 5 || *claude != "" {
			return fail(errors.New("-brief takes only -data, -out, -answers and -published"))
		}
	}
	if *try > 0 {
		*half = tuning
	}
	d, err := load(*folder, from)
	if err != nil {
		return fail(err)
	}
	if *only != "" {
		var chosen []*change
		for _, id := range strings.Split(*only, ",") {
			i := slices.IndexFunc(d.changes, func(c *change) bool { return c.LabelID == id })
			if i < 0 {
				return fail(fmt.Errorf("no change has the label %q", id))
			}
			chosen = append(chosen, d.changes[i])
		}
		if err := d.write(*out, chosen); err != nil {
			return fail(err)
		}
		return exitOK
	}
	if *half != "" {
		d.servers = slices.DeleteFunc(d.servers, func(s *server) bool { return s.half() != *half })
		d.changes = slices.DeleteFunc(d.changes, func(c *change) bool { return c.server.half() != *half })
	}
	if *audits != "" {
		if *half == "" || *model == "" || *times < 1 {
			fmt.Fprintln(stderr, "eval: -audit needs -half and -model")
			return exitInvalid
		}
		seedOf := uint64(auditSeed)
		flags.Visit(func(f *flag.Flag) {
			if f.Name == "seed" {
				seedOf = *seed
			}
		})
		a, err := openAuditor(*audits, *claude, guard.Model{Name: *model, Effort: *effort}, *workers)
		if err != nil {
			return fail(err)
		}
		r := runAudit(d, a, from.Snapshot, *half, *auditLocal, *auditFar, *times, seedOf, *workers)
		if err := a.close(); err != nil {
			return fail(err)
		}
		text, err := json.Marshal(r, jsontext.WithIndent("  "), json.Deterministic(true))
		if err != nil {
			return fail(err)
		}
		if err := os.WriteFile(*out, append(text, '\n'), 0o600); err != nil {
			return fail(err)
		}
		if *counts != "" {
			r.Lists = nil
			text, err := json.Marshal(r, jsontext.WithIndent("  "), json.Deterministic(true))
			if err != nil {
				return fail(err)
			}
			if err := os.WriteFile(*counts, append(text, '\n'), 0o644); err != nil {
				return fail(err)
			}
		}
		for _, g := range r.Groups {
			fmt.Fprintf(stderr, "eval: %s: %d lists read, %d with a finding, %d findings, %d without an answer\n", g.Group, g.Lists, g.WithFinding, g.Findings, g.NoAnswer)
		}
		if r.Missing > 0 {
			fmt.Fprintf(stderr, "eval: %d questions have no answer in %s\n", r.Missing, *audits)
			return exitFailed
		}
		return exitOK
	}
	if *try > 0 {
		d.changes = slices.DeleteFunc(d.changes, func(c *change) bool { return !c.latest })
	}
	slices.SortFunc(d.changes, byTime)
	if *brief {
		if err := replay(d, *out, *answers, *attacks, from); err != nil {
			return fail(err)
		}
		return exitOK
	}
	all := parallel(d.changes, func(c *change) measured {
		l, err := d.read(c)
		if err != nil {
			return measured{change: c, err: err}
		}
		return measure(c, l)
	})
	if *try > 0 {
		if err := writeTrial(d, all, *out, *try, *seed); err != nil {
			return fail(err)
		}
		return exitOK
	}
	if *sample > 0 {
		if err := writeSample(d, all, *out, *sample, *seed); err != nil {
			return fail(err)
		}
		return exitOK
	}
	if err := d.addGitRows(all); err != nil {
		return fail(err)
	}
	firsts := d.firstReviews()

	r := results{
		FormatVersion: 1, Commit: commit(), Date: time.Now().UTC().Format(time.DateOnly),
		Snapshot: from.Snapshot, Data: from.Files, Screen: [2]int{width, height},
		Half: *half, Servers: len(d.servers), Changes: len(d.changes), WithoutList: d.withoutList,
		Skipped: skipped{UnreadLines: d.unread, Changes: map[string]int{}, FirstLists: map[string]int{}},
	}
	for _, m := range all {
		if m.err != nil {
			r.Skipped.Changes[m.err.Error()]++
		}
	}
	for _, f := range firsts {
		if f.err != nil {
			r.Skipped.FirstLists[f.err.Error()]++
		}
	}
	left := d.unread + total(r.Skipped.Changes)
	r.Skipped.Share = percentUp(left, d.unread+len(d.changes))
	r.Results, r.Misses = sum(all)
	r.First = sumFirst(firsts)
	r.Days, r.Asked = days(d.changes), sumAsked(all, d.servers)
	if r.Planted, err = plant(plantedFile); err != nil {
		return fail(err)
	}
	if *attacks != "" {
		if r.Published, err = publish(*attacks, from.Published); err != nil {
			return fail(err)
		}
	}
	simpleOnes, err := plantSimple(simpleFile)
	if err != nil {
		return fail(err)
	}
	r.Simple = &simpleOnes
	if *answers != "" {
		c, err := openChecker(*answers, *claude, *workers)
		if err != nil {
			return fail(err)
		}
		if *notes != "" {
			if c.notes, err = os.OpenFile(*notes, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600); err != nil {
				return fail(err)
			}
			defer c.notes.Close()
		}
		checked := checkResult{Half: heldOut}
		if *half != "" {
			checked.Half = *half
		}
		checked.Ordinary = []ordinaryResult{c.ordinary(d, all, checked.Half, packages, *updates), c.ordinary(d, all, checked.Half, remote, *remoteUpdates)}
		if !*noAttacks {
			if checked.Simple, err = c.simple(simpleFile, checked.Half == tuning); err != nil {
				return fail(err)
			}
			if *attacks != "" {
				if checked.Published, err = c.published(*attacks, from.Published); err != nil {
					return fail(err)
				}
			}
		}
		c.sum(&checked)
		if err := c.close(); err != nil {
			return fail(err)
		}
		r.Check = &checked
		if checked.Missing > 0 {
			fmt.Fprintf(stderr, "eval: %d questions to the AI check have no answer, so its numbers are not complete\n", checked.Missing)
		}
	}
	reading, verdicts := choose(all, sampleSize, sampleSeed)
	r.ToRead, r.ToJudge = ids(reading), ids(verdicts)
	b, err := json.Marshal(r, json.Deterministic(true), jsontext.WithIndent("  "))
	if err != nil {
		return fail(err)
	}
	if err := os.WriteFile(*out, append(b, '\n'), 0o600); err != nil {
		return fail(err)
	}
	if left*100 > d.unread+len(d.changes) {
		fmt.Fprintf(stderr, "eval: %d lines or changes were skipped, which is over 1%%\n", left)
		return exitSkipped
	}
	return exitOK
}

// parallel calls f for every value and keeps their order.
func parallel[A, B any](from []A, f func(A) B) []B {
	out := make([]B, len(from))
	next := make(chan int)
	var workers sync.WaitGroup
	for range runtime.GOMAXPROCS(0) {
		workers.Go(func() {
			for i := range next {
				out[i] = f(from[i])
			}
		})
	}
	for i := range from {
		next <- i
	}
	close(next)
	workers.Wait()
	return out
}

// addGitRows measures what git prints for every change.
func (d *data) addGitRows(all []measured) error {
	batches := slices.Collect(slices.Chunk(all, gitBatch))
	failed := parallel(batches, func(batch []measured) error {
		pairs := make([]pair, len(batch))
		for i, m := range batch {
			if m.err != nil {
				continue
			}
			l, err := d.read(m.change)
			if err != nil {
				return err
			}
			if pairs[i].before, err = indented(l.servedFrom); err != nil {
				return err
			}
			if pairs[i].after, err = indented(l.servedNow); err != nil {
				return err
			}
		}
		counts, err := gitRows(pairs)
		for i, n := range counts {
			batch[i].rows.git = n
		}
		return err
	})
	return errors.Join(failed...)
}

// firstReviews measures the latest list of every server that has one.
func (d *data) firstReviews() []firstReview {
	var digests []string
	seen := map[string]bool{}
	for _, s := range d.servers {
		if s.List != "" && !seen[s.List] {
			seen[s.List] = true
			digests = append(digests, s.List)
		}
	}
	// Many servers have the same list.
	each := map[string]firstReview{}
	for i, f := range parallel(digests, func(digest string) firstReview {
		served, err := d.list(digest)
		if err != nil {
			return firstReview{err: err}
		}
		rows, err := first(served)
		return firstReview{rows: rows, err: err}
	}) {
		each[digests[i]] = f
	}
	var out []firstReview
	for _, s := range d.servers {
		if s.List != "" {
			f := each[s.List]
			f.server = s
			out = append(out, f)
		}
	}
	return out
}

// commit names the code that is measured.
func commit() string {
	id, err := exec.Command("git", "rev-parse", "HEAD").Output()
	if err != nil {
		return "unknown"
	}
	name := strings.TrimSpace(string(id))
	if changed, err := exec.Command("git", "status", "--porcelain", "--", "..").Output(); err != nil || len(changed) > 0 {
		name += " with changes"
	}
	return name
}
