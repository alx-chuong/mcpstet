"""Summarize median call times from TestWordLCS without tool text."""

from collections import defaultdict
import csv
from pathlib import Path
from statistics import geometric_mean


def summarize(rows, label, use_best):
    totals = defaultdict(lambda: [0.0, 0.0])
    faster = slower = tied = 0
    for row in rows:
        stock, scalar, packed = (
            float(row[key + "_ns"]) for key in ("stock", "scalar", "packed")
        )
        best = min(stock, scalar) if use_best else stock
        before, after = totals[row["source"]]
        totals[row["source"]] = before + best, after + packed
        faster += best > packed
        slower += best < packed
        tied += best == packed
    base, new = zip(*totals.values())
    compare = "best" if use_best else "stock"
    print(f"{label} vs {compare}: {len(rows)} fields, {len(totals)} servers")
    print(f"{faster} faster, {slower} slower, {tied} tied")
    print(f"sum of median times {sum(base)/1e6:.3f} ms -> {sum(new)/1e6:.3f} ms")
    print(f"pooled {sum(base)/sum(new):.3f}x")
    print(f"equal servers {geometric_mean(a/b for a,b in totals.values()):.3f}x")


with Path(__file__).with_name("times.csv").open(newline="") as f:
    data = list(csv.DictReader(f))
for best in (True, False):
    summarize([row for row in data if row["long"] == "true"], "long", best)
    summarize([row for row in data if row["long"] == "false"], "short", best)
