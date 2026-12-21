import json, sys

whole, narrowed, category = sys.argv[1], sys.argv[2], sys.argv[3]


def load(path):
    with open(path) as f:
        return json.load(f)


def pick(report):
    return sorted(json.dumps(x, sort_keys=True) for x in report.get("findings") or [] if category == "*" or x.get("category") == category)


a, b = load(whole), load(narrowed)
x, y = pick(a), pick(b)
print("compare %s: whole=%d narrowed=%d lost=%d new=%d" % (category, len(x), len(y), len(set(x) - set(y)), len(set(y) - set(x))))
for name, report in (("whole", a), ("narrowed", b)):
    s = report["stats"]
    print("  %s: %s" % (name, {k: s.get(k) for k in ("functions", "summary_elems", "passes", "converged", "timed_out", "duration_ms", "func_timeouts")}))
