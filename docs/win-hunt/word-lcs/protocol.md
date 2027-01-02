# Long word comparisons

Frozen before implementation or measurement on edb133d. Outcome metric is time per
Budget.DiffParts call including tokenization, trimming, matching and constructing the
exact edits. Claim a win only for long changed texts with at least 256 tokens on each
side **after** trimming equal token prefixes and suffixes and 262,144 through
4,000,000 DP cells (including sentinel row and column), with a fresh review budget.
A bit-parallel suffix LCS must deliver at least 5x lower time both as a ratio of
total times and as the geometric mean of per-server ratios of total times. No
claim about whole reviews. Any difference in returned parts or budget disqualifies.

Use the local HISTOR 2026-10-20 snapshot verified by eval/load, latest change with
two lists per server, all servers. Parse both lists as eval does. A case is every
modified string-to-string leaf of diff.Compare that meets ability.CountsAsText
on at least one side. Report covered cases over all such cases and affected
servers over all latest changes, including parse failures in the latter denominator.
Use server ID as source. Process strings as data only. No model or browser.
Time all long cases. For context measure the first short case per server (in
diff order), separately. Include raw case counts faster, slower and tied by
median time, and source-weighted and pooled ratios for each cohort.

Use the faster per case of edb133d and a strengthened scalar DP with interned
integer tokens, compact uint16 cells, row slicing and scratch reuse across calls.
Both use the same early exits, blank runs, trimming, ties, budget and edit joining.
Run in one Go process with GOMAXPROCS=1 for timings, warm up all variants and
rotate order across six rounds. Use per-case per-variant median ns/op, batching
short calls to at least 100 microseconds per sample where possible. No cross-call
answer caching. Publish the harness and timing records without tool text.

Also compare exact parts and spending to the old implementation for generated
repeats, ties, word boundaries near multiples of 64, invalid bytes, mixed
whitespace, over-limit lengths and partially spent budgets. Exercise normal and
32-bit builds where supported. This pure computation has no external dependencies.
