# Reusing validated definitions when preparing a guard review

This plan is fixed before executing the candidate or collecting measurements.

## Claim

Outcome metric. Elapsed time per gate.State.Candidate call, from an already loaded
guard state to a fully independent candidate tool list, will improve at least 5x
by reusing validation of unchanged canonical bytes. This is one stage of guard
review, approval and agent change reporting. It excludes file reads, the first
validation, risk analysis, rendering, human decisions and process startup.
No claim about a whole command or about human effort.

## Cases

Use the local HISTOR snapshot of 2026-10-20 and the existing eval module's
hash checks, loader, tuning half and parser. Sort two-list tuning changes by
labelId ascending. Take the first 256 without replacement or backfill. For each
load both lists. Use the old one as approved and put the new or modified tools
from the new one in Held, as for a fresh list response. Include rows with no
held tools and errors from Candidate. Count unavailable or unreadable lists as
excluded. Report coverage among the 256, share sampled from all two-list
tuning changes and distinct servers. Keep the untrusted exports outside Git.

Compare all outputs including errors, tool order, definitions, fingerprints,
digest, instructions, version and server flag. Independently check empty,
one-tool, maximum and over-limit, duplicates, malformed and changed definitions,
forged metadata and non-aliasing. Include local failure and Windows-specific
checks via headless tests. No servers outside test fixtures, models or GUI.

## Comparisons and decision

Compare against the original algorithm in edb133d, a preallocated serial
rebuild, and a bounded parallel rebuild using up to four workers with stable
ordering and the original error behavior. Use the fastest correct comparator
per case, including any further faster equivalent alternative found before
claiming a win. Simply trusting exported mutable fields or sharing definition
buffers would change behavior. No memoization across different calls.

One process, GOMAXPROCS=4, same inputs, one warmup per method and case, then
five timed batches per method in rotating order. Calibrate each batch to at
least 2 ms during warmup by doubling from one operation (cap 65536). Take
median ns/op per method and case. Save per-case times and label IDs. The
primary outcome is the sum of comparator medians divided by the sum of candidate
medians. Also average each method's case medians per serverId before summing
over servers for the equal-source outcome. Require both ratios at least 5x,
exact parity, and report counts faster, slower and tied by strict comparisons.
Publish no speed claim from synthetic cases. Results go in a separate commit.

## Confirmation amendment

The initial run is exploratory. Four median times fell on zero because of
coarse timing or scheduling. Keep the initial measurements separately. Use
only the confirmation below to judge the claim. No confirmation server was
part of the exploratory sample.

Keep the dataset, sorting, inclusion, output checks and 5x decision above,
with the following changes. Drop every change from any serverId in the first
256, then take the first 256 remaining rows in the same order. Preserve
repeated sources within that fresh sample. Calibrate by doubling from one
until **three consecutive batches** each take at least 20 ms at the same
iteration count, capped at 1,048,576 iterations. Record seven rotating
batches per case and method, and take their median. A zero median invalidates
the run. In addition to serial, preallocated and four-way chunked validation,
test two-way chunked and up-to-four-way chunking by approximate byte counts.
The fastest of all five correct alternatives for each row remains the bar.
