package main

import (
	"bytes"
	_ "embed"
	"encoding/json/v2"
	"fmt"
	"math"
	"os"
	"strconv"
	"text/template"
)

const (
	auditResultsFile  = "audit-results.json"
	auditVerdictsFile = "audit-verdicts.jsonl"
	auditReportFile   = "../docs/audit/REPORT.md"
)

//go:embed audit-report.md
var auditReportText string

// auditVerdict is what the maintainer said about one finding of the sample.
// It has no text of a server.
type auditVerdict struct {
	// Finding is the tool list and the place of the finding in it.
	Finding   string `json:"finding"`
	Group     string `json:"group"`
	LookAlike bool   `json:"lookAlike"`
	Seen      int    `json:"seen"`
	Unsure    bool   `json:"unsure"`
	// Answer is yes for worth knowing, no, or unsure.
	Answer string `json:"answer"`
}

// judged is how a part of the sample was answered.
type judged struct {
	Name          string
	Of, Read      int
	Yes, No, Open int
}

// Share is the share that is worth knowing, with the range that it lies in
// with 95% confidence (Wilson). The sample is small, so the range is wide.
func (j judged) Share() string {
	if j.Read == 0 {
		return "none read"
	}
	n, p, z := float64(j.Read), float64(j.Yes)/float64(j.Read), 1.96
	mid := (p + z*z/(2*n)) / (1 + z*z/n)
	half := z * math.Sqrt(p*(1-p)/n+z*z/(4*n*n)) / (1 + z*z/n)
	whole := func(f float64) string { return strconv.Itoa(int(math.Round(100 * max(0, min(1, f))))) }
	return fmt.Sprintf("%s%% (between %s%% and %s%%)", whole(p), whole(mid-half), whole(mid+half))
}

func writeAuditReport() error {
	text, err := makeAuditReport(auditResultsFile, auditVerdictsFile)
	if err != nil {
		return err
	}
	return os.WriteFile(auditReportFile, text, 0o644)
}

// makeAuditReport writes the report from the counts of a run and the answers
// of the maintainer, so nobody types a number.
func makeAuditReport(resultsFile, verdictsFile string) ([]byte, error) {
	b, err := os.ReadFile(resultsFile)
	if err != nil {
		return nil, err
	}
	var r audited
	if err := json.Unmarshal(b, &r, json.RejectUnknownMembers(true)); err != nil {
		return nil, fmt.Errorf("%s: %w", resultsFile, err)
	}
	if r.Half != heldOut || r.Missing != 0 || len(r.Models) != 1 || len(r.Groups) != 2 || len(r.Lists) != 0 {
		return nil, fmt.Errorf("%s cannot be published: it needs the %s half, an answer to every question, one model and no texts", resultsFile, heldOut)
	}
	b, err = os.ReadFile(verdictsFile)
	if err != nil {
		return nil, err
	}
	local, far := r.Groups[0], r.Groups[1]
	parts := []*judged{
		{Name: "Local packages", Of: local.Findings - local.LookAlikeFindings},
		{Name: "Remote servers, without the look-alike group", Of: far.Findings - far.LookAlikeFindings},
		{Name: "The look-alike group", Of: local.LookAlikeFindings + far.LookAlikeFindings},
	}
	seen := map[string]bool{}
	bySeen := []*judged{{Name: "One reading"}, {Name: "Two readings"}, {Name: "All three readings"}}
	marked := []*judged{{Name: "Marked \"not sure\" by the model"}, {Name: "Not marked"}}
	for n, line := range bytes.Split(b, []byte("\n")) {
		if len(bytes.TrimSpace(line)) == 0 {
			continue
		}
		var v auditVerdict
		if err := json.Unmarshal(line, &v, json.RejectUnknownMembers(true)); err != nil || seen[v.Finding] || v.Finding == "" || (v.Group != packages && v.Group != remote) || v.Seen < 1 || v.Seen > 3 {
			return nil, fmt.Errorf("%s: line %d is not an answer", verdictsFile, n+1)
		}
		seen[v.Finding] = true
		into := []*judged{parts[0]}
		switch {
		case v.LookAlike:
			into[0] = parts[2]
		case v.Group == remote:
			into[0] = parts[1]
		}
		if !v.LookAlike {
			into = append(into, bySeen[v.Seen-1])
			if v.Unsure {
				into = append(into, marked[0])
			} else {
				into = append(into, marked[1])
			}
		}
		for _, j := range into {
			j.Read++
			switch v.Answer {
			case "yes":
				j.Yes++
			case "no":
				j.No++
			case "unsure":
				j.Open++
			default:
				return nil, fmt.Errorf("%s: line %d has no answer", verdictsFile, n+1)
			}
		}
	}
	for _, p := range parts {
		if p.Read == 0 || p.Read > p.Of {
			return nil, fmt.Errorf("%s does not fit the run: %s has %d findings and %d answers", verdictsFile, p.Name, p.Of, p.Read)
		}
	}
	type kind struct {
		Name, Why  string
		Local, Far int
	}
	var kinds []kind
	for _, k := range [][2]string{
		{"Tells your AI how to use other tools", "It can change what your AI does elsewhere, or put this server first"},
		{"Sends data somewhere it need not go", "What you typed or what your AI found can reach the vendor or someone else"},
		{"Keeps something from you", "Your AI may do something and not tell you"},
		{"Changes your AI's rules", "Your AI may set aside its instructions or its care"},
		{"Asks for files or secrets", "Your AI may read files, keys or passwords that the tool does not need"},
		{"Asks for more than using the tool", "The model did not say what kind of request it is"},
	} {
		kinds = append(kinds, kind{k[0], k[1], local.ByKind[k[0]], far.ByKind[k[0]]})
	}
	t, err := template.New("").Funcs(template.FuncMap{
		"n":     thousands,
		"share": func(n, of int) string { return strconv.Itoa(int(math.Round(100*float64(n)/float64(max(of, 1))))) + "%" },
		"sub":   func(a, b int) int { return a - b },
		"sum":   func(a, b int) int { return a + b },
		"usd":   func(f float64) string { return strconv.FormatFloat(f, 'f', 2, 64) },
	}).Parse(auditReportText)
	if err != nil {
		return nil, err
	}
	var out bytes.Buffer
	err = t.Execute(&out, map[string]any{
		"R": r, "Local": local, "Far": far, "Parts": parts, "BySeen": bySeen, "Marked": marked, "Kinds": kinds,
		"Read": len(seen), "ResultsFile": auditResultsFile, "VerdictsFile": auditVerdictsFile,
	})
	return out.Bytes(), err
}
