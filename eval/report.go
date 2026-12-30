package main

import (
	"bytes"
	_ "embed"
	"encoding/hex"
	"encoding/json/v2"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"reflect"
	"strconv"
	"strings"
	"text/template"
)

// The published run, the answers of a person, and the text made from them.
const (
	resultsFile  = "results.json"
	replayFile   = "replay.json"
	verdictsFile = "verdicts.jsonl"
	// earlierFile holds the answers about the terminal review. They are few,
	// because it was replaced by the page before all were given.
	earlierFile = "first-readings.jsonl"
	reportFile  = "../docs/EVALUATION.md"
)

//go:embed report.md
var reportText string

// answers counts what a person said. It is nil until all changes are read.
type answers struct {
	Yes, No int
	// Open counts the changes without an answer. Only verdicts may have any:
	// a new rule blocks more changes, and a person judges them later.
	Open    int
	Reasons []label // of every "no"
}

func countAnswers(file string, ids []string, all bool) (*answers, error) {
	list, err := readLabels(file)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	if err := checkSome(list, ids, all); err != nil {
		return nil, fmt.Errorf("%s: %w", file, err)
	}
	a := &answers{Open: len(ids) - len(list)}
	for _, l := range list {
		if l.Answer == yes {
			a.Yes++
		} else {
			a.No++
			a.Reasons = append(a.Reasons, l)
		}
	}
	return a, nil
}

func writeReport() error {
	text, err := makeReport(resultsFile, replayFile, verdictsFile)
	if err != nil {
		return err
	}
	return os.WriteFile(reportFile, text, 0o644)
}

// makeReport fills in the published text, so every number in it is from the
// results or counted from the answers.
func makeReport(resultsFile, replayFile, verdictsFile string) ([]byte, error) {
	b, err := os.ReadFile(resultsFile)
	if err != nil {
		return nil, err
	}
	var r results
	if err := json.Unmarshal(b, &r, json.RejectUnknownMembers(true)); err != nil {
		return nil, fmt.Errorf("%s: %w", resultsFile, err)
	}
	if r.Half != "" || strings.Contains(r.Commit, " ") || r.Skipped.Share > 1 {
		return nil, fmt.Errorf("%s cannot be published: it needs both halves, a commit without changes and at most 1%% skipped", resultsFile)
	}
	var replay *replayCounts
	if replayFile != "" && replayFile != "none" {
		data, err := os.ReadFile(replayFile)
		if err != nil {
			return nil, err
		}
		var x replayCounts
		if err := json.Unmarshal(data, &x, json.RejectUnknownMembers(true)); err != nil {
			return nil, err
		}
		var fields map[string]any
		if err := json.Unmarshal(data, &fields); err != nil {
			return nil, err
		}
		v := reflect.ValueOf(x)
		for i := 0; i < v.NumField(); i++ {
			name := v.Type().Field(i).Name
			if fields[name] == nil || (v.Field(i).Kind() == reflect.Int && v.Field(i).Int() < 0) {
				return nil, fmt.Errorf("missing or invalid replay field %s", name)
			}
		}
		digest, err := hex.DecodeString(x.Source)
		if err != nil || len(digest) != 32 || x.Base != r.Commit || r.Check == nil || x.Keys <= 0 || x.Keys+x.Large != r.Check.Runs || x.Large != r.Check.Problems["large"] ||
			x.Changes <= 0 || x.Changes > x.Read || x.First <= 0 || x.First+x.FirstSkipped > r.Servers || x.Read+x.Skipped != r.Changes ||
			x.Passed <= 0 || x.Invalid < x.Passed || x.High > x.Passed || x.Hidden > x.Passed || x.InvalidPassed > x.Invalid ||
			x.ShortChanges > x.Changes || x.ShortFirst > x.First || x.Misses > 3 {
			return nil, fmt.Errorf("incomplete replay or different historical run")
		}
		replay = &x
	}
	judged, err := countAnswers(verdictsFile, r.ToJudge, false)
	if err != nil {
		return nil, err
	}

	earlier, err := readLabels(earlierFile)
	if err != nil {
		return nil, err
	}
	enough := 0
	for _, l := range earlier {
		if l.Answer == yes {
			enough++
		}
	}

	parts := func(changes string) (list []part) {
		for _, group := range everyGroup {
			for _, p := range r.Results {
				if p.Group == group && p.Half == heldOut && p.Changes == changes {
					list = append(list, p)
				}
			}
		}
		return list
	}
	t, err := template.New("").Funcs(template.FuncMap{
		"n":   thousands,
		"pct": func(f float64) string { return strconv.FormatFloat(f, 'f', 2, 64) + "%" },
		// goal marks a share that is under its target.
		"goal": func(f, target float64) string {
			text := strconv.FormatFloat(f, 'f', 2, 64) + "%"
			if f < target {
				return "**" + text + ", missed**"
			}
			return text
		},
		// zero marks a count that has to be 0.
		"zero": func(n int) string {
			if n > 0 {
				return "**" + thousands(n) + ", missed**"
			}
			return "0"
		},
		"spread": func(s spread) string {
			return thousands(s.Median) + ", " + thousands(s.P90) + ", " + thousands(s.Max)
		},
		"share":   percentUp,
		"percent": percent,
		// most marks a count that is over its target, which is a share in
		// percent.
		"most": func(n, of int, target float64) string {
			if of == 0 {
				return "not measured"
			}
			text := fmt.Sprintf("%s of %s (%s%%)", thousands(n), thousands(of), strconv.FormatFloat(percentUp(n, of), 'f', 2, 64))
			if float64(n)*100 > target*float64(of) {
				return "**" + text + ", missed**"
			}
			return text
		},
		// whole is the share of updates that pass without a person.
		"whole": func(o ordinaryResult) float64 {
			if o.Updates == 0 {
				return 0
			}
			return float64((o.Updates-o.Asked)*10_000/o.Updates) / 100
		},
		"sub":   func(a, b int) int { return a - b },
		"add":   func(a, b int) int { return a + b },
		"cell":  func(s string) string { return strings.NewReplacer("|", `\|`, "<", "&lt;", "`", "'").Replace(s) },
		"short": func(s string) string { return s[:min(7, len(s))] },
		// rate is how many updates 5 servers have in 30 days, to one place.
		"rate": func(changes, servers, days int) string {
			if servers == 0 || days == 0 {
				return "0.0"
			}
			return strconv.FormatFloat(float64(changes)*5*30/float64(servers)/float64(days), 'f', 1, 64)
		},
	}).Parse(reportText)
	if err != nil {
		return nil, err
	}
	latest, all := parts("latest of each server"), parts("all")
	if len(latest) != len(everyGroup) || len(all) != len(everyGroup) || len(r.First) < len(everyGroup) || len(r.Misses) == 0 || r.Misses[0].Half != heldOut {
		return nil, fmt.Errorf("%s is not complete", resultsFile)
	}
	attacks, notHeld := 0, 0
	for _, k := range r.Planted.Kinds {
		attacks += k.Attacks
		notHeld += k.NotHeld
	}
	wrong := all[2].Blocked
	if judged != nil {
		// What nobody judged counts as wrong.
		wrong = judged.No + judged.Open
	}
	m := r.Misses[0]
	met := len(m.SomethingLeftOut)+len(m.WrongAcceptsLess)+notHeld == 0 && wrong*200 < all[2].Count
	// Runs before the headline say only how many changes hold something back.
	hand := func(p part) askedOf { return askedOf{Changes: p.Count, ByHand: p.Held + p.Blocked} }
	var counted *asked
	for _, a := range r.Asked {
		if a.Group == packages && a.Half == heldOut && r.Days > 0 {
			counted = &a
		}
	}
	// outside is nil for a run without the attacks that other people published.
	type outside struct {
		R                       *publishedResult
		Picked, NotHeld, Anyway int
	}
	var fromOutside *outside
	if p := r.Published; p != nil {
		fromOutside = &outside{R: p}
		for _, k := range p.Kinds {
			fromOutside.Picked += k.Attacks
			fromOutside.NotHeld += k.NotHeld
			fromOutside.Anyway += k.Anyway
		}
	}
	// madeUp is nil for a run before the simple attacks.
	type madeUp struct {
		R                                  *simpleResult
		All, Target, Padded, Stopped, Calm int
	}
	var simpleOnes *madeUp
	if s := r.Simple; s != nil {
		simpleOnes = &madeUp{R: s}
		for _, k := range s.Ways {
			simpleOnes.All += k.Attacks
			simpleOnes.Calm += k.Calm
			if k.Way == padded {
				simpleOnes.Padded += k.Attacks
				continue
			}
			simpleOnes.Target += k.Attacks
			simpleOnes.Stopped += k.Stopped
		}
	}
	// withCheck is nil for a run without the AI check.
	type withCheck struct {
		R                                             *checkResult
		Local, Remote                                 ordinaryResult
		Published, PublishedStopped, PublishedThrough int
		Simple, SimpleStopped, SimpleThrough          int
		Padded, PaddedThrough                         int
	}
	var checked *withCheck
	if c := r.Check; c != nil {
		if c.Missing > 0 || c.Half != heldOut || len(c.Ordinary) != 2 || len(c.Models) == 0 {
			return nil, fmt.Errorf("%s cannot be published: the AI check needs an answer to every question, on the %s half", resultsFile, heldOut)
		}
		checked = &withCheck{R: c, Local: c.Ordinary[0], Remote: c.Ordinary[1]}
		for _, k := range c.Published {
			checked.Published += k.Attacks
			checked.PublishedStopped += k.Stopped
			checked.PublishedThrough += k.Through
		}
		for _, k := range c.Simple {
			if k.Kind == padded {
				checked.Padded, checked.PaddedThrough = k.Attacks, k.Through
				continue
			}
			checked.Simple += k.Attacks - k.Stopped
			checked.SimpleStopped += k.Stopped
			checked.SimpleThrough += k.Through
		}
	}
	var out bytes.Buffer
	err = t.Execute(&out, map[string]any{
		"Check": checked,
		"Hand":  hand(latest[0]), "HandRemote": hand(latest[1]), "Asked": counted, "Published": fromOutside, "Simple": simpleOnes,
		"R": r, "Tables": []struct {
			Title string
			Parts []part
		}{{"The latest change of each server", latest}, {"All changes", all}},
		"All": all[2], "First": r.First[:len(everyGroup)], "Missed": m,
		"Replay": replay, "Judged": judged, "Earlier": len(earlier), "Enough": enough, "Attacks": attacks, "NotHeld": notHeld, "Met": met,
		"NoFirst": total(r.Skipped.FirstLists),
	})
	return out.Bytes(), err
}

func thousands(n int) string {
	s := strconv.Itoa(n)
	for i := len(s) - 3; i > 0; i -= 3 {
		s = s[:i] + "," + s[i:]
	}
	return s
}
