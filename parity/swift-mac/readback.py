"""Reads the os.Logger entries back with `log show` and compares them with what AppLog.swift said it logged."""
import collections, json, subprocess, sys, time

subsystem, expected_file = sys.argv[1], sys.argv[2]
want = collections.Counter()
for line in open(expected_file):
    if line.startswith("oslog ") and not line.startswith("oslog-count"):
        head, msg = line.rstrip("\n").split(" | ", 1)
        _, cat, level = head.split(" ")
        want[(cat, msg)] += 1
total = sum(want.values())

got = collections.Counter()
for attempt in range(12):
    out = subprocess.run(
        ["log", "show", "--style", "ndjson", "--info", "--last", "10m", "--predicate", f'subsystem == "{subsystem}"'],
        capture_output=True, text=True).stdout
    got = collections.Counter()
    for l in out.splitlines():
        try:
            d = json.loads(l)
        except ValueError:
            continue
        if d.get("subsystem") == subsystem:
            got[(d["category"], d["eventMessage"])] += 1
    if got == want:
        print(f"os.Logger read back: {total} entries match what AppLog.swift logged")
        sys.exit(0)
    time.sleep(5)
print("os.Logger readback differs", file=sys.stderr)
for k in sorted(set(want) | set(got)):
    if want[k] != got[k]:
        print(k, "wanted", want[k], "got", got[k], file=sys.stderr)
sys.exit(1)
