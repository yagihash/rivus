# Measure only, never merged: compares the rows of the three modes.
import collections, os, sys

out = sys.argv[1]
KEY = ('lang', 'prog', 'name', 'dir', 'combo', 'ctx', 'fixture', 'axis', 'variant', 'pair', 'id', 'func', 'source', 'sink', 'flow', 'site', 'callee')


def load(path):
    with open(path) as f:
        lines = [l.rstrip('\n').split('\t') for l in f]
    head = lines[0]
    rows = {}
    for c in lines[1:]:
        r = dict(zip(head, c))
        k = tuple(r[h] for h in KEY if h in r)
        while k in rows:
            k += ('+',)
        rows[k] = r
    return rows


def group(k, r):
    return k + '/' + r['dir'] if 'dir' in r else k


for k in ('axes', 'combos', 'combos-calls'):
    try:
        base = load(os.path.join(out, f'{k}-all.tsv'))
    except OSError as e:
        print(f'{k}: {e}')
        continue
    for m in ('none', 'project'):
        try:
            new = load(os.path.join(out, f'{k}-{m}.tsv'))
        except OSError as e:
            print(f'{k} {m}: {e}')
            continue
        print(f'\n## {k}: all -> {m}: rows {len(base)} -> {len(new)}, missing {len(set(base) - set(new))}, new {len(set(new) - set(base))}')
        g = collections.defaultdict(lambda: [collections.Counter(), collections.Counter(), collections.Counter(), 0, 0])
        examples = collections.defaultdict(list)
        for key, r in base.items():
            n = new.get(key)
            if n is None:
                continue
            x = g[group(k, r)]
            x[0][r['class']] += 1
            x[1][n['class']] += 1
            if r['class'] != n['class']:
                x[2][(r['class'], n['class'])] += 1
                if len(examples[(r['class'], n['class'])]) < 3:
                    examples[(r['class'], n['class'])].append(' '.join(key) + ' | ' + n.get('uncertainty_kinds', n.get('detail', '')))
            x[3] += 'unmodeled_library_call' in r.get('uncertainty_kinds', '')
            x[4] += 'unmodeled_library_call' in n.get('uncertainty_kinds', '')
        for name, (a, b, moved, ua, ub) in sorted(g.items()):
            print(f'- {name}: rows {sum(a.values())}, rows with unmodeled_library_call {ua} -> {ub}')
            print(f'  - all: {dict(sorted(a.items()))}')
            if moved:
                print(f'  - {m}: {dict(sorted(b.items()))}')
                print(f'  - moved: {", ".join(f"{x}->{y} {c}" for (x, y), c in moved.most_common())}')
            else:
                print('  - no class moved')
        for (x, y), ex in examples.items():
            for e in ex:
                print(f'  - example {x}->{y}: {e}')
