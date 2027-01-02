# Long word comparisons

**11.098× pooled, 10.020× with equal weight per server** against the faster
scalar alternative for every field. All 173 long fields got faster.
This outcome is the runtime of one `words.Budget.DiffParts` call with a fresh
budget. Parsing, loading and the rest of the review are outside the measurement.

## Coverage

The [protocol](protocol.md) was committed as 83de714 before testing. The
[HISTOR snapshot](https://zenodo.org/records/23512760) of 2026-10-20
(CC BY 4.0, hashes in [eval/data.json](../../../eval/data.json)) had 21,902
changes with two list digests. Its 9,012 latest updates all parsed. Of those,
5,008 had a modified string field counted as text. We found 30,507 such fields.

- The long cohort covers **173/30,507 fields (0.57%)** on **105/9,012 servers
  (1.17%)**. This is every case with at least 256 tokens per side after
  trimming shared ends and 262,144 to 4,000,000 table cells.
- For context, the short probe covers **4,996/30,507 fields (16.38%)** on
  **4,996/9,012 servers (55.44%)**. It takes the first non-long field per
  server in diff order within the four-million-cell limit. A server can
  contribute to both groups. Over-budget comparisons still use the original
  fallback. A partially spent budget can further reduce actual coverage.

## Outcome metrics

Times sum each field's median ns/op and convert to milliseconds. Speedup is
comparator time divided by candidate time. Equal-server speedup takes the
geometric mean of those ratios after summing within each server.

| Cohort | Comparator | Before → after (ms) | Pooled | Equal servers | Faster | Slower | Tied |
| --- | --- | ---: | ---: | ---: | ---: | ---: | ---: |
| Long | Faster per field | 288.484 → 25.995 | 11.098× | 10.020× | 173 | 0 | 0 |
| Long | Original | 810.383 → 25.995 | 31.175× | 28.153× | 173 | 0 | 0 |
| Short | Faster per field | 125.337 → 218.506 | 0.574× | 0.680× | 1,006 | 3,987 | 3 |
| Short | Original | 283.428 → 218.506 | 1.297× | 1.378× | 3,726 | 1,263 | 7 |

**Set aside the short result.** The optimized scalar implementation beats the
candidate on most short inputs. The production code retains the ordinary table
for short comparisons and shares token storage only when both texts reach
256 bytes. The short result includes regressions against the original on
1,263 fields. None of these results estimates cold process startup, how often
a user sees these inputs or the runtime of a whole review.

The [test harness](../../../eval/word_lcs_test.go) retains the recurrence and
edit reconstruction from edb133d. The scalar challenger interns tokens, uses
16-bit row slices and reuses matrix, token ID and string storage. It can keep
scratch across calls without synchronization. The production implementation
reuses bounded temporary storage through a pool, clears references to user text,
and computes 64 suffix length differences at a time. The original budget
charge and preference for deleting the old token on ties stay unchanged.

Testing used Go 1.27.5 on Windows amd64 with one Go scheduler thread during
timing. Other builds and tests ran on the same host. Each case warmed all
three variants and checked exact edit parts and budget spending. Each of six
rounds rotated execution order. Calibration targeted 5 ms for long fields
and 1 ms for short fields. Batches shorter than 100 µs, including zero clock
deltas, doubled and retried. No case was removed. The [timings](times.csv)
contain the mean of the two middle observations, with anonymous server
ordinal and change index. No tool text is included.

## Development runs

Two preliminary implementations missed the required 5× on at least one
aggregation. Both used the same coverage above and the faster per-field
comparator, then without reusable token splitting. The first had short
batches close to the Windows timer resolution. The second calibrated longer
batches and consolidated mask storage. The final implementation added
reusable buffers on both sides. The protocol, sources and threshold stayed
fixed throughout. This was iterative work on the same cases.

| Outcome | Pooled | Equal servers | Faster | Slower | Tied |
| --- | ---: | ---: | ---: | ---: | ---: |
| First, long | 3.533× | 2.959× | 170 | 3 | 0 |
| First, short | 0.701× | 0.766× | 1,438 | 3,535 | 23 |
| Second, long | 5.312× | 4.834× | 173 | 0 | 0 |
| Second, short | 0.596× | 0.783× | 1,343 | 3,636 | 17 |

## Reproduce

Use the [offline evaluation data](../../../eval/README.md#get-the-data).
From the repository root, export `HISTOR` pointing at the three gzip
files' directory. The benchmark writes a CSV to `WORD_TIMES`. To summarize
the checked-in results without rerunning, use only the last command.

```sh
cd eval
WORD_TIMES="$PWD/../docs/win-hunt/word-lcs/times.csv" GOMAXPROCS=3 \
  go test -tags winhunt -count=1 -timeout 30m -run '^TestWordLCS(Edges)?$' -v .
cd ..
python docs/win-hunt/word-lcs/summarize.py
```
