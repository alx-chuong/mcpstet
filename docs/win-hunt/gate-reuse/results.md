# Gate candidate preparation

**8.945× faster in the confirmation sample, 9.153× with equal server weight.**
The outcome measured here is elapsed time for one `gate.State.Candidate` call.
The improved implementation won all 256 paired comparisons, with no ties
or regressions. It passed both preregistered 5× thresholds.

## What changed

After loading approved and held definitions, the guard used to feed every
definition through validation, canonicalization and hashing again. Each tool
now retains the immutable name and fingerprint produced by validation. The
guard copies the definition and hashes that copy. A match against the private
fingerprint permits reuse of the original name and fingerprint. Otherwise the
ordinary validator runs. Rebuilding still enforces tool count, sorting and
uniqueness.

The extra two string headers cost 32 bytes per tool on amd64, including in
other catalog consumers. They refer to the existing strings. No definition
buffer is shared with the input. Simply using the existing display-only
`State.Shown` would share mutable definitions, omit errors and trust exported
metadata. That would not meet the output contract.

## Confirmation

The local [HISTOR snapshot](https://zenodo.org/records/23512760) (2026-10-20,
CC BY 4.0) passed the repository hash checks. Of 4,142 two-list changes in
the tuning half, 3,036 remained after excluding every server from the
exploratory run. All 256 sampled changes were readable and timed. This covers
100% of the fixed sample, 8.43% of the fresh pool, and 6.18% of all two-list
tuning changes. There were 226 distinct servers. No server overlapped the
exploratory sample. One row had no held tools and the largest approved list
had 241 tools.

Each number below is an outcome, the mean of per-case median times in µs.
All methods ran in the same Go 1.27.5 windows/amd64 binary with GOMAXPROCS=4.
The original algorithm used the same expanded in-memory tool layout
as the candidate. This was a shared machine, so absolute times can vary.

| Preparation | µs/call | Cases as fastest alternative | Speedup | Equal server weight |
| --- | ---: | ---: | ---: | ---: |
| Original algorithm at edb133d | 608.041 | 50 | 11.223× | 11.214× |
| Preallocate the definition slice | 593.060 | 84 | 10.946× | 10.981× |
| Four equal-count chunks | 531.107 | 44 | 9.803× | 10.059× |
| Two equal-count chunks | 564.130 | 14 | 10.412× | 10.604× |
| Four byte-balanced chunks | 525.916 | 64 | 9.707× | 9.990× |
| Best correct alternative per case | 484.653 | 256 | **8.945×** | **9.153×** |
| Reuse checked definitions | 54.179 | | | |

The candidate beat each comparison in all 256 cases.
For the decision, the best alternative per case took 124.071 ms summed over
all case medians versus 13.870 ms with reuse. Equal weighting first averages
each method's times within server before summing. Outputs, including digests
and errors, agreed on all rows. See [confirmation.csv](confirmation.csv).

No first parse, filesystem I/O, risk scan, rendering or model call is part
of this timing. It cannot establish a whole-command or user latency gain.

## Exploratory run

The [initial run](exploratory.csv) had four zero median times at short batch
sizes. Its aggregate was 8.326× against the fastest of three alternatives
and 8.401× equally weighted, with 254 faster, two slower and no ties over
256/256 sampled changes across 233 servers (6.18% of tuning changes).
These timings are unreliable. The [protocol amendment](protocol.md) fixed
longer batches, more alternatives and a source-disjoint sample before
confirmation.

## Reproduce

With the verified snapshot files in a local folder, run from `eval` in
PowerShell. This test performs no network, subprocess, browser or model calls.

```powershell
$env:HISTOR = "$env:USERPROFILE\mcpstet-eval\histor-2026-10-20"
$env:GOMAXPROCS = 4
go test -tags winhunt -timeout 30m -run '^TestCandidateTimes$' -count=1 -v .
```

The measured run also had a temporary Windows test overlay blocking
browser and toast launches and hiding subprocess windows, none of which
are used in this benchmark. No tool text is stored in the measurement files.
