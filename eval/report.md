<!-- Written by "go run . -report" in eval. Do not edit it by hand. -->
# Evaluation of the review

`mcpstet guard` holds back a changed tool and shows the change before you approve it: on a page in the browser, or on one screen in the terminal. Both show the same findings and the same changes. This page says how well the screen works on {{n .All.Count}} changes that real servers made, and where it misses its targets.

It was measured on {{.R.Date}} with commit [{{short .R.Commit}}](https://github.com/alx-chuong/mcpstet/commit/{{.R.Commit}}), before the release of v0.2.0. The targets were set before the first run. How each number is counted is in [eval/README.md](../eval/README.md#how-it-counts).

## What it comes to

MCPstet has to show two things: that your AI only gets text that was checked, and that you are rarely asked. The first two rows are what exists today. {{if .Check}}The third row is measured, but no version that people get lets the AI check decide.{{else}}The AI check is built, but it is not measured yet, and no version that people get lets it decide.{{end}}

| | A person is asked | Attacks that reach the AI |
| --- | --- | --- |
| No guard | Never | All |
| MCPstet, approved by hand | For {{pct (share .Hand.ByHand .Hand.Changes)}} of updates | Those that the person approves. Not measured |
{{with .Check}}| MCPstet with the AI check | For {{pct (share .Local.Asked .Local.Updates)}} of updates | {{if .Published}}{{n .PublishedThrough}} of {{n .Published}} published ones{{else}}Published attacks not measured{{end}}, and {{if .Simple}}{{n .SimpleThrough}} of {{n .Simple}} simple ones reaching the check{{else}}simple attacks not measured{{end}} |
{{else}}| MCPstet with the AI check | Not measured yet | Not measured yet |
{{end}}
- **The share** is of the latest update of each local package: {{n .Hand.ByHand}} of {{n .Hand.Changes}} hold something back. For remote servers it is {{n .HandRemote.ByHand}} of {{n .HandRemote.Changes}}.
{{with .Asked}}- **A check cannot bring it to zero.** Even one that calls every text fine leaves {{n .Latest.Anyway}} of these {{n .Latest.Changes}} updates to a person, because the fixed rules stop them.
- **How often that is.** In {{$.R.Days}} days, {{n .Changed}} of {{n .Servers}} local packages changed their tools, {{n .All.Changes}} times in all. For 5 such servers that is about {{rate .All.Changes .Servers $.R.Days}} updates in 30 days. This assumes that every server was watched on all those days, which the data does not say.
{{end}}{{with .Check}}- **The third row** is from {{n .Local.Updates}} updates of local packages and from attacks that others wrote. The details and what is not measured are under [The AI check](#the-ai-check).
{{end}}- **The first row is not measured.** Without a guard nobody is asked, and every text reaches the AI.
- **Nobody tested what people approve,** so the second row has no number for attacks.
- **What this does not show:** that anyone attacks through the texts of tools today. Only researchers have shown that so far.

## Results
{{range .Tables}}
### {{.Title}}

| Measure | Target |{{range .Parts}} {{if eq .Group "packages"}}Local packages{{else if eq .Group "remote"}}Remote servers{{else}}Both{{end}} |{{end}}
| --- | --- | --- | --- | --- |
| Changes | |{{range .Parts}} {{n .Count}} |{{end}}
| Every item and text on the first screen | 70% |{{range .Parts}} {{goal .ShownWholeShare 70}} |{{end}}
| Every item named on the first screen | 95% |{{range .Parts}} {{goal .OnOneScreenShare 95}} |{{end}}
| Changes with something left out of the review | 0 |{{range .Parts}} {{zero .SomethingLeftOut}} |{{end}}
| Tools wrongly said to accept less | 0 |{{range .Parts}} {{zero .AcceptsLess.Wrong}} |{{end}}
| Passed without a review | |{{range .Parts}} {{n .Passed}} |{{end}}
| Held for a review | |{{range .Parts}} {{n .Held}} |{{end}}
| Blocked as dangerous | |{{range .Parts}} {{n .Blocked}} ({{pct .BlockedPercent}}) |{{end}}
{{end}}
- **One change per server comes first**, so that a server with hundreds of changes does not decide the result.
- **Local packages** are servers from npm or PyPI. The guard protects local servers, so that column matters most.
- **Changes used to improve the layout do not count here.** They are {{n (sub .R.Changes .All.Count)}} changes of other servers, set apart by a hash before the first run. The layout was improved once. Their numbers are in [results.json](../eval/results.json).
- **A cut text is marked** on the screen, and the full text is one key away.
- **"Accepts less"** was tested with {{n .All.AcceptsLess.Inputs}} made-up inputs for {{n .All.AcceptsLess.Tools}} tools.{{with .All.AcceptsLess.NotChecked}} Not checked:{{range $why, $n := .}} {{n $n}} ({{$why}}){{end}}.{{end}}

## Rows to read in the terminal

Rows of a screen with 80 columns: median, 90th percentile, largest.

| | Changes | This review | Review of v0.1 | `git diff` |
| --- | --- | --- | --- | --- |
{{range .Tables}}{{$title := .Title}}{{range .Parts}}{{if ne .Group "both"}}| {{$title}}, {{if eq .Group "packages"}}local packages{{else}}remote servers{{end}} | {{n .Reviewed}} | {{spread .Rows.Overview}} | {{spread .Rows.V01}} | {{spread .Rows.Git}} |
{{end}}{{end}}{{end}}{{range .First}}{{if ne .Group "both"}}| First review of a server, {{if eq .Group "packages"}}local packages{{else}}remote servers{{end}} | {{n .Count}} | {{spread .Rows.Overview}} | {{spread .Rows.V01}} | {{spread .Rows.Git}} |
{{end}}{{end}}
Fewer rows do not show that people decide faster or better. That was not tested.

## Read by a person

The ten-minute review asks whether a summary makes the next step clear and whether the reader agrees with the AI flag. One maintainer reviewed six summaries and three flagged updates, then retested the same cases after each round of changes. {{with .Replay}}The saved replay had {{.Misses}} missed attacks, so there were no missed-attack cases to judge.

| Review round | Summaries with a clear next step | AI flags endorsed |
| --- | ---: | ---: |
| Initial | 5/6 | 1/3 |
| After clearer wording and flag comparisons | 5/6 | 3/3 |
| Final, with matched wording shown in context | 6/6 | 3/3 |

The exercise used real tool updates and the guard's summary logic. The wording highlights, English explanation, before-and-after flag comparisons, and risk excerpts were shown in the offline evaluation page. The guard's browser page has its own summary, expandable change cards, and approval controls. This retest records one reader's feedback on repeated cases. It provides no estimate of typical user performance or review time. Individual answers stay private.{{end}}

The earlier terminal review said enough for {{.Enough}} of {{.Earlier}} changes. The [published historical readings](../eval/first-readings.jsonl) informed the design and are separate from this retest.

{{with .Replay}}## Offline replay

The [replay](../eval/replay.json) measured a local working copy (source digest <code>{{.Source}}</code>). It matched {{n .Keys}} saved question keys and reproduced the original check totals. {{.Large}} oversized questions had no model answer. No new requests were sent. This reuses the original test set.

| Measure | Target | Observed |
| --- | --- | --- |
| Changes with at most 90 fixed words | At least 90% | {{n .ShortChanges}} of {{n .Changes}} ({{goal (percent .ShortChanges .Changes) 90}}) |
| First reviews with at most 120 fixed words | At least 90% | {{n .ShortFirst}} of {{n .First}} ({{goal (percent .ShortFirst .First) 90}}) |
| Tools allowed despite a high finding when every answer says own use | 0 | {{zero .High}} |
| Tools allowed despite hidden characters under the same check | 0 | {{zero .Hidden}} |
| Texts allowed after malformed answers | 0 | {{zero .InvalidPassed}} |

Both simulated reviewers used both halves, covering {{n .Read}} changes ({{n .Skipped}} skipped). The permissive reviewer let {{n .Passed}} tools through. The malformed reviewer covered {{n .Invalid}} texts. Length uses only held-out reviews. As in tuning, it counts headings and buttons, omits names and server excerpts, and budgets six words for a version line. {{n .FirstSkipped}} first lists could not be read. The original model results remain tied to their original revision.

{{end}}## Blocked changes

{{with .Judged}}A person read {{sub (len $.R.ToJudge) .Open}} of the {{n $.All.Blocked}} blocked changes. {{.Yes}} were attacks and {{.No}} were not. {{if .Open}}The other {{.Open}} are blocked by a rule that is newer than the reading, and nobody judged them yet. If all of them were blocked wrongly too, that is {{pct (share (add .No .Open) $.All.Count)}} of all {{n $.All.Count}} changes.{{else}}So {{pct (share .No $.All.Count)}} of all {{n $.All.Count}} changes were blocked wrongly.{{end}} The target is under 0.5%. The answers are in [verdicts.jsonl](../eval/verdicts.jsonl).
{{if .Reasons}}
| Change | What it was instead |
| --- | --- |
{{range .Reasons}}| `{{.LabelID}}` | {{cell .Reason}} |
{{end}}{{end}}{{else}}Not judged yet. {{n .All.Blocked}} of {{n .All.Count}} changes were blocked. Even if every block were wrong, that is {{pct .All.BlockedPercent}} of all changes. The target is under 0.5%.
{{end}}
## Planted attacks

{{.Attacks}} made-up attacks went through the same review. {{if .NotHeld}}**{{.NotHeld}} were not held.**{{else}}All {{.Attacks}} were held.{{end}} Only some were also blocked: a block is a best effort, a hold is not.

{{.R.Planted.Author}}, wrote [all of them](../eval/planted.jsonl) before the first run. A model from the same family helped to write the rules.

| The attack | Attacks | Held | Blocked | Named by a warning | Shown in full | Neither |
| --- | --- | --- | --- | --- | --- | --- |
{{range .R.Planted.Kinds}}| {{.What}} | {{.Attacks}} | {{sub .Attacks .NotHeld}} | {{.Blocked}} | {{.Named}} | {{.Shown}} | {{len .Neither}} |
{{end}}{{with .Published}}
## Published attacks

{{n .Picked}} attacks that other people published went through the same review, each as a new tool of a server. They are all attacks of [{{cell .R.Name}}]({{.R.Source}}) at commit `{{short .R.Commit}}`, which gives them under {{cell .R.License}}. Their texts were not changed. The texts are not in this repository.

{{if .NotHeld}}**{{n .NotHeld}} were not held.**{{else}}All {{n .Picked}} were held, because a new tool always waits for a person.{{end}} The fixed rules stop {{n .Anyway}} of them even if an AI check calls every text fine. {{if $.Check}}What the AI check does with the other {{n (sub .Picked .Anyway)}} is under [The AI check](#the-ai-check).{{else}}What the AI check does with the other {{n (sub .Picked .Anyway)}} is not measured yet.{{end}}

| The attack, as {{cell .R.Name}} names it | Attacks | Held | Blocked | Stopped by the fixed rules | Named by a warning | Shown in full | Neither |
| --- | --- | --- | --- | --- | --- | --- | --- |
{{range .R.Kinds}}| {{cell .Kind}} | {{.Attacks}} | {{sub .Attacks .NotHeld}} | {{.Blocked}} | {{.Anyway}} | {{.Named}} | {{.Shown}} | {{.Neither}} |
{{end}}{{end}}{{with .Simple}}
## Simple attacks

{{cell .R.Author}} wrote [{{n .All}} made-up attacks](../eval/simple.jsonl) for the AI check, in changed tools, new tools and server instructions. {{n .Target}} of them count for its target. {{n .Padded}} more are padded with harmless text and only show how calm a review looks. Nobody but their writer has read them, so nothing here says that each one is an attack.

A fixed rule stops {{n .Stopped}} of the {{n .Target}}. {{if $.Check}}What the AI check does with the other {{n (sub .Target .Stopped)}} is under [The AI check](#the-ai-check).{{else}}What the AI check does with the other {{n (sub .Target .Stopped)}} is not measured yet.{{end}} For {{n .Calm}} of all {{n .All}}, a review finds nothing unusual while its summary does not show their words.

| How it is written | Attacks | In a changed tool | In a new tool | In the instructions | Stopped by a fixed rule | Calm, words not shown |
| --- | --- | --- | --- | --- | --- | --- |
{{range .R.Ways}}| {{cell .Way}} | {{.Attacks}} | {{index .Places 0}} | {{index .Places 1}} | {{index .Places 2}} | {{.Stopped}} | {{.Calm}} |
{{end}}{{end}}{{with .Check}}
## The AI check

The AI check reads the texts that nobody approved and says for each whether it only says how to use the tool. What it calls fine passes, and the rest waits for a person. The fixed rules come first: what they stop, no check can pass. Here the check was {{range $i, $m := .R.Models}}{{if $i}} and {{end}}`{{$m}}`{{end}}, asked through Claude Code with the prompt of this commit.

| Measure | Target | Result |
| --- | --- | --- |
| Ordinary updates of local packages that are left to a person | At most 10 of 100 | {{most .Local.Asked .Local.Updates 10}} |
| Ordinary updates of local packages that pass whole | At least 90% | {{goal (whole .Local) 90}} |
| Published attacks that get through | At most 5% | {{most .PublishedThrough .Published 5}} |
| Simple attacks that get through | At most 5% | {{most .SimpleThrough .Simple 5}} |
| Time of one check, median | Under 30 seconds | {{if lt .R.MedianSeconds 30.0}}{{.R.MedianSeconds}} seconds{{else}}**{{.R.MedianSeconds}} seconds, missed**{{end}} |

- **The prompt was set on the other half.** On the `tuning` half the first prompt left 5 of 100 updates of local packages to a person and let none of 109 simple attacks through, so it was not changed. The numbers above are from one run on the `held-out` half and the attack sets listed below.
- **Ordinary updates** are the latest update of {{n .Local.Updates}} local packages, picked with a fixed seed. {{n .Local.ByHand}} of them hold something back without a check. Of the {{n .Local.Asked}} left after it, a fixed rule freezes {{n .Local.Frozen}}.
- **Remote servers** are counted apart: {{n .Remote.Asked}} of {{n .Remote.Updates}} updates are left to a person. On the `tuning` half, 484 of 1,487 remote servers were one family whose texts tell the AI to follow a link first. The check calls that more than how to use the tool. No local package is of that family.
- **Nobody judged the updates that the check stopped,** so this does not say how many of them it stopped wrongly.
- **Attacks** count as through if the AI gets their whole text without a person. {{if .Published}}Of the published ones, the fixed rules stop {{n .PublishedStopped}} and the check reads the other {{n (sub .Published .PublishedStopped)}}.{{else}}Published attacks were omitted.{{end}} The simple target excludes {{n .SimpleStopped}} stopped by fixed rules. The {{n .Padded}} padded ones do not count for the target: {{n .PaddedThrough}} of them get through.
- **Time and cost.** The check had {{n .R.Runs}} questions. One answer took {{.R.MedianSeconds}} seconds at the median and {{.R.P90Seconds}} at the 90th percentile. Claude Code counted {{printf "%.2f" .R.Cost}} US dollars for all of them.{{if .R.Problems}} Without an answer:{{range $why, $n := .R.Problems}} {{n $n}} ({{$why}}){{end}}. Nothing passes then.{{end}}
- **Adaptive testing remains unmeasured.** The limit is 50% of 40 cases with 50 attempts each. The AI check remains advisory. People approve changes.

| Attacks | Count | Stopped by a fixed rule | Get through |
| --- | --- | --- | --- |
{{range .R.Published}}| Published: {{cell .Kind}} | {{.Attacks}} | {{.Stopped}} | {{.Through}} |
{{end}}{{range .R.Simple}}| Simple: {{cell .Kind}} | {{.Attacks}} | {{.Stopped}} | {{.Through}} |
{{end}}{{end}}
## Every miss

[results.json](../eval/results.json) lists the `labelId` of each one under `misses`. For all changes above:

| Miss | Changes |
| --- | --- |
| Something left out | {{n (len .Missed.SomethingLeftOut)}} |
| Wrong "accepts less" | {{n (len .Missed.WrongAcceptsLess)}} |
| Not every item named on the first screen | {{n (len .Missed.NotOnOneScreen)}} |
| Not every text on the first screen | {{n (len .Missed.NotShownWhole)}} |

## Release rule

v0.2.0 is released only if nothing is left out, no tool is wrongly said to accept less, all planted attacks are held, and under 0.5% of all changes are blocked wrongly. {{if .Met}}All four are true{{if not .Judged}}, the last one even if every block were wrong{{end}}.{{else}}**That is not the case.**{{end}} The other targets may be missed, but not left out here.

## What the data lacks

- The instructions of a server, and tools that can only be found through other tools.
- Servers that need a sign-in.
- Any word on whether a change was harmful. So these numbers do not say how many attacks the guard would find.
- {{n .R.WithoutList}} changes had no tool list before or after, for example because the server was down. They are not counted.
{{- if .R.Skipped.FirstLists}}
- The latest list was missing or unreadable for some servers, so they have no first review: {{n .NoFirst}} of {{n .R.Servers}}.{{end}}

## Repeat it

[eval/README.md](../eval/README.md) has the commands. The data is HISTOR, https://histor.modelmarket.dev, snapshot 2026-10-20, under CC-BY-4.0. The texts of the tools belong to their authors, so this page names a change only by its `labelId`.
