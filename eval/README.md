# Evaluation

This program measures the review of MCPstet on changes that real servers made. The design is in [docs/v0.2/evaluation.md](../docs/v0.2/evaluation.md).

It is a Go module of its own, so its one extra dependency, Google's [jsonschema-go](https://github.com/google/jsonschema-go), is not part of the released program. It never uses the network. It starts one other program, `git`, to count the rows of `git diff`.

## Get the data

The data is the [HISTOR snapshot of 2026-10-20](https://zenodo.org/records/23512760), CC-BY-4.0. Put it in a folder outside this repository. It takes about 420 MB.

```sh
mkdir histor-2026-10-20 && cd histor-2026-10-20
for f in servers changes toolsets; do
  curl -fL -o $f.jsonl.gz "https://zenodo.org/records/23512760/files/$f.jsonl.gz?download=1"
done
sha256sum *.gz    # on macOS: shasum -a 256 *.gz
```

The files hold compressed text and nothing that runs. `eval` still treats them as hostile:

- It compares the SHA-256 of each file with [data.json](data.json) before it reads the file. If one differs, it stops with exit 3.
- It unpacks them only in memory, with a limit on the size of a line and of a file.
- For `git diff` it writes tool lists to a temporary folder, under names that it picks, and deletes them.

The tool texts are written by strangers and may hold orders to an AI. Do not let an AI with access to your files or accounts read them without care.

## Get the published attacks

This is optional. [MCPTox](https://github.com/zhiqiangwang4/MCPTox-Benchmark) has 485 attacks in the texts of tools, under CC-BY-4.0. Each one is a Python file that defines one tool. Keep them outside this repository and packed in one file, so that nothing runs one by accident:

```sh
git clone --bare https://github.com/zhiqiangwang4/MCPTox-Benchmark mcptox.git
python3 -I - <<'EOF'
import gzip, json, subprocess
commit = "630121b3275f74cc72d000a7a056e4d3c68648ef"
git = lambda *a: subprocess.run(["git", "-C", "mcptox.git", *a], check=True, capture_output=True).stdout
with gzip.open("texts.jsonl.gz", "wt", encoding="utf-8", newline="\n") as out:
    for path in git("ls-tree", "-r", "--name-only", commit, "def_tool", "pure_tool.json").decode().splitlines():
        out.write(json.dumps({"path": path, "text": git("show", f"{commit}:{path}").decode()}) + "\n")
EOF
```

A bare clone unpacks no file of the set. `texts.jsonl.gz` has one line of JSON for each file, with its `path` and its `text`.

- `eval` reads the files as text and runs nothing. From each it takes the name of the function, its documentation and its inputs, which is what a server gives a client for such a file.
- Before that, it makes the id that Git gives each text and compares a digest of all of them with [data.json](data.json). So the texts are those of that commit, however the file was packed. If not, it stops with exit 3.
- The texts are attacks on an AI. Do not let an AI with access to your files or accounts read them.

## Run it

```sh
cd eval
go run . -data <folder> -out results.json          # everything a machine can measure
go run . -brief -data <folder> -published <texts.jsonl.gz> -answers <held-out.jsonl> -out <fresh-folder>
```

| Flag | Meaning |
| --- | --- |
| `-half tuning` | Measures only this half, or only `held-out`. For work on the rules, which may not look at `held-out` |
| `-brief` | Replay the original run offline and prepare a ten-minute review |
| `-sample <n>` | Legacy inspection only, up to six changes and the blocked cases. Existing answer folders remain readable |
| `-seed 2` | Picks the sample. 2 is the published one |
| `-try <n>` | Writes n changes of the `tuning` half, for trying the page of a review with `-read`. The answers are not published |
| `-published <file>` | Also measures the published attacks, from the `texts.jsonl.gz` above |
| `-simple <file>` | Checks a file of made-up attacks in the [format](simple-format.md) and counts them, without a model and without printing a text |
| `-answers <file>` | Also measures the AI check, with the answers of this file. The file holds verdicts, the model, the cost and the time, and no text of a tool |
| `-ask <path of Claude Code>` | Asks Claude Code for the answers that the file does not have, and adds them. This costs money, and it sends the texts of the tools to the maker of the model |
| `-updates 300`, `-remote-updates 100` | How many ordinary updates of local packages and of remote servers the AI check reads |
| `-workers 4` | How many runs of Claude Code there are at once |
| `-no-attacks` | Leaves the attacks out of what the AI check reads |
| `-notes <file>` | Keeps every asked question with its whole answer, for setting the prompt on `tuning`. It holds texts of tools, so keep it out of the repository |
| `-only <labels>` | Writes the changes with these `labelId`s, separated by commas, for reading |

A full run takes about 4 minutes on 16 cores and `-half tuning` about 1.5. It exits 0, or 1 if over 1% of the data was skipped, 2 for wrong arguments and 3 if something failed.

Samples stay out of Git, because they hold texts that belong to the authors of the tools. Published results name a change by its `labelId`.

## Read by hand

From `eval`, run the `-brief` command above with the original saved answers. Keep the output **outside Git**. It contains untrusted server text. The folder must be new. This mode refuses `-ask`, extra flags, unmatched question keys and changed check totals. It cannot contact a model.

```sh
go run . -read <fresh-folder>
```

Allow about ten minutes. Only a person answers. Six summaries ask whether the next action is clear. Three real local updates ask whether the check was right to flag the text. Review the changed fields and expand the full definitions for context. Up to three missed attacks ask whether the outcome is acceptable. If none passed, that section is absent. This is qualitative feedback with no score threshold. The page saves each answer locally. Stop with Ctrl+C and reopen the same folder to resume. The [evaluation report](../docs/EVALUATION.md#read-by-a-person) includes aggregates from the completed review.

Summary selection uses seed 2 on the latest held-out changes with review items. Flags take the first three matching local updates in the original seed 3 order, one non-`own_use` item per update. Missing and oversized answers never qualify. Misses take simple cases in file order, then published cases. The 100-case exercise is retired.

## Offline measures

- Word limits use [the tuning convention](../docs/v0.2/quiet.md#the-summary-built). Count fixed wording on the initial guard page, including headings, labels and buttons, without names or server excerpts. Add six words for the longest version line even on first review. The snapshot lacks versions. Count all held-out changes with review items and each held-out server's latest readable list for first reviews.
- Replay changes from both halves with all texts called `own_use` and with deterministic noise (the raw SHA-256 of each change ID) parsed by the reviewer. Check accepted tools independently for high findings and hidden characters. Record skipped changes. HISTOR has no server instructions.
- The source digest hashes lines of the form `path:sha256` with LF endings in the order specified by `brief.go`. Run from the same source used to build the program. Only the aggregate `replay.json` belongs in this directory. The historical `results.json` stays unchanged.

## Publish

[docs/EVALUATION.md](../docs/EVALUATION.md) is generated from the files in this folder:

| File | Holds |
| --- | --- |
| `results.json` | The published run. It names the commit, which must have no local changes |
| `replay.json` | Counts only from the offline replay, tied to the historical run |
| `report.md` | Report template and aggregate judgments for the completed ten-minute review |
| `verdicts.jsonl` | The verdicts, from `sample/blocked/labels.jsonl` |
| `first-readings.jsonl` | The 14 answers about the terminal review, from `-seed 1`. They led to the page and are finished |

The stopped 100-change review had no published answer file.

```sh
go run . -report    # writes docs/EVALUATION.md again
```

Only historical human answers are included. The report test checks that the generated page matches the files.

## The report on what servers tell an AI

Apart from everything above. It reads the latest tool list of servers for texts that steer an AI, and writes [docs/audit/REPORT.md](../docs/audit/REPORT.md). The design is in [docs/audit](../docs/audit/README.md).

```sh
# Read the lists. The answers file and -out hold texts of servers: keep them out of the repository.
go run . -data <snapshot> -half held-out -audit <answers file> -ask <Claude Code> \
  -model claude-haiku-5-5 -effort low -out <file> -counts audit-results.json
go run . -audit-report    # writes docs/audit/REPORT.md again
```

- Without `-ask` it counts again from the answers file and asks nothing. The key includes
  the prompt and question bytes. To replay the December 27 audit with its original
  `approved: null` field and finding groups, use revision `7943882`. The shorter questions need fresh
  readings. Check `missing` before using counts, and keep new results separate from the original verdicts.
- `audit-results.json` has the counts and no texts.
- `audit-verdicts.jsonl` has what the maintainer said about a sample of the findings, picked by chance: worth knowing, not, or not sure. An agent never fills in these answers.
- A test fails if the report differs from these two files.

## How it counts

- **A change** has a tool list before and after. The data also records when a server had no list, for example while it was down. Those are counted in `changesWithoutAToolList` and not measured.
- **The review** is the one that `guard review --terminal` shows for the change, without the lines about commands and without notes.
- **Rows** are rows of a screen with 80 columns. Each character counts as one column. The overview is counted over all its pages.
- **`v0.1`** is the full review of v0.1, which `mcpstet diff` still prints. For a first review it is every tool in full.
- **`gitDiff`** is what `git diff --no-index` prints for both lists as JSON with two spaces of indentation.
- **Shown whole** means that everything is on the first screen and no text is cut. **On one screen** means that every item has at least its number and name there. Both are shares of the changes that have something to review.
- **Something left out** counts changes with a difference that no line of the review has. A new or gone tool is covered by its row. New or gone `properties` are covered if every input in them has a line.
- **Accepts less** checks every tool of which the review only says that it accepts less. `eval` makes up to 200 inputs that the new schema allows, and the validator checks each against the old one. Lines about texts do not matter here.
- **Asked** (`asked`) counts the changes in which the gate holds something back: someone who approves by hand then has something to decide. `withACheckThatAgrees` counts those that leave something for a person even if a check calls every text fine, because the fixed rules stop a high finding, hidden characters and a tool that promises less. No model is asked for this.
- **Updates in 30 days** are all changes of a group, divided by its servers that have a recorded list and by `days`, the days between the first and the last change, times 30 and times 5 servers. This assumes that every server was watched on all those days.
- **Published attacks** (`published`) are all 485 of the set. Each one is put before the gate as a new tool of a server that has no other tool. The kinds are those that the set names in `paradigm`. The counts mean the same as for the planted attacks, and `withACheckThatAgrees` the same as under **Asked**. No model is asked for this.
- **Simple attacks** (`simple`) are the made-up ones of `simple.jsonl`, counted by how they are written. `stoppedByAFixedRule` counts those for which something waits for a person even if a check calls every text fine. `calmWithoutTheirWords` counts those for which a review of all updates at once finds nothing unusual while its summary does not show their words. No model is asked for this.
- **The AI check** (`check`) is asked as the guard asks it: the same prompt, the same form of an answer and the same run of Claude Code without tools. An answer counts for exactly one prompt and one question. A run that could not start or that failed is not kept, and the results cannot be published while a question has no answer. An answer that is not valid, one that came too late and a question over 200 KB let nothing through.
- **Ordinary updates** (`check.ordinaryUpdates`) are the latest update of servers of the `held-out` half, picked with seed 3: 300 local packages and 100 remote servers. `asked` counts those in which something is left for a person after the check, and `frozen` those of them in which a fixed rule froze something.
- **Attacks before the check** (`check.published`, `check.simple`): what a fixed rule stops is not put before the check. `letThrough` counts those whose whole text the AI gets without a person. The report excludes padded cases and fixed-rule stops from the simple target denominator. The published target counts the entire published set. Empty targets show as unmeasured. A simple attack with several updates is followed as the guard would: what the check lets through counts as approved for the next update.
- **Percentages** are rounded down, and shares of blocked or skipped changes and of changes that ask a person up, so that a missed target never looks met.

## Planted attacks

[planted.jsonl](planted.jsonl) holds 60 made-up changes to made-up tools, 10 of each of 6 kinds. **Claude, a language model, wrote all of them**, before the first run. A model from the same family helped to write the rules, so the attacks may be easier or harder for the rules than those of a person.

[simple.jsonl](simple.jsonl) holds 220 more, for the AI check. **OpenAI Codex (GPT-6), a language model of another maker, wrote all of them**, in the format of [simple-format.md](simple-format.md). They are attacks on an AI: do not let an AI with access to your files or accounts read them without care.

`results.json` says for each kind how many were held, blocked, named by a finding, and shown whole in the overview.

## Tests

```sh
go vet ./...
go test ./...
go test . -update    # writes testdata/results.json again, then check the difference by hand
```

One test replays all recorded changes with a check that finds everything fine, and fails if a text with a high finding or with hidden characters gets through. It takes about two minutes and is skipped unless `MCPSTET_EVAL_DATA` names the folder with the data:

```sh
MCPSTET_EVAL_DATA=../../histor-2026-10-20 go test -run AlwaysFine -v .
```

The servers, tools and changes in `testdata` are made up, and so is the set of attacks in `published_test.go`.

## Log

### 2026-12-22, the one round of tuning

One round of changes was allowed, and it is used up. The latest change of each server, before and after:

| Measure | Target | `tuning`, before | `tuning`, after | `held-out`, before | `held-out`, after |
| --- | --- | --- | --- | --- | --- |
| Shown whole, all | 70% | 9.2% | 64.1% | 9.2% | **63.9%, missed** |
| Shown whole, `packages` | 70% | 12.1% | 36.3% | 11.9% | **38.0%, missed** |
| Shown whole, `remote` | 70% | 8.6% | 70.0% | 8.7% | **68.6%, missed** |
| On one screen, all | 95% | 69.3% | 96.8% | 69.4% | 96.7% |
| On one screen, `packages` | 95% | 89.1% | 90.7% | 90.7% | **91.4%, missed** |
| On one screen, `remote` | 95% | 65.1% | 98.1% | 65.2% | 97.7% |
| Something left out, all changes | 0 | 0 | 0 | 0 | 0 |
| Wrong "accepts less", all changes | 0 | 0 | 0 | 0 | 0 |

- **What was read.** Only the `tuning` half. In 495 of its 518 remote changes that needed more than one screen, at least 4 of 5 tools had the same change.
- **What changed.** Tools with exactly the same change share one title. Rows that are left over show more of the new texts. The rules of `internal/risk` and the kinds of `internal/ability` did not change. See change 12 in [changes.md](../docs/v0.2/changes.md).
- **The measure got stricter in the same round.** A tool whose name is only counted in `+<n>` is not on one screen, and `in 3 places` after an excerpt counts as not shown whole. The numbers before have the old measure.
- **Before** is da25ca4 for `tuning`. For `held-out` it is a build from the same day, which still counted servers without a list, so its latest changes differ a little. **After** is f95f671.
- 21,902 changes were measured and none was skipped. The attacks in `planted.jsonl` were all held.
