exec(open('/tmp/loom-hud-mock/bevel.py').read().split("def column")[0])
import random, re
exec(open('/tmp/loom-hud-mock/keys.py').read().split("box = ")[0].split("src = ")[0])
exec("def parse" + open('/tmp/loom-hud-mock/keys.py').read().split("def parse")[1].split("box = ")[0])
hud = [parse(l) for l in open('docs/design/loom-doom-native-hud-v19.ansi').read().split('\n')[12:21]]
def column(dark, hi, name):
    # the big plates' grain: slanted 3x2 blobs plus fine noise
    rnd = random.Random(11)
    coarse = [[rnd.uniform(-13,13) for _ in range(12)] for _ in range(16)]
    metal = [[82 + coarse[y//2][(x+y//4)//3] + rnd.uniform(-9,9) for x in range(W)] for y in range(H)]
    layer = [['m']*W for _ in range(H)]
    for k in range(3):
        o = k*9
        for x, y in CARDPX:
            if (x+1, y+1) not in CARDPX: layer[y+1+o][x+1] = 'd'
        layer[o] = ['h']*W
        if k < 2: layer[o+8] = ['d']*W
        for x, y in CARDPX: layer[o+y][x] = 'c'
    rows, lossy = [], 0
    for cy in range(9):
        row = []
        for cx in range(5):
            pos = [(cx*2+i, cy*3+j) for j in range(3) for i in range(2)]
            groups = {}
            for i, (x, y) in enumerate(pos): groups.setdefault(layer[y][x], []).append(i)
            val = lambda i: metal[pos[i][1]][pos[i][0]]
            mean = lambda ix, d=0: g(max(0, min(255, round(sum(map(val, ix))/len(ix) + d))))
            if cy % 3 == 1 and cx in (1,2,3):
                k = cy//3
                if cx == 1: row.append((L6, CARD[k], mean(groups['m'])))
                else: row.append(('⁝≡'[cx-2], INK[k], CARD[k]))
                continue
            off = {'m': 0, 'd': -dark, 'h': hi}
            if len(groups) == 1:           # one layer: two tones keep the grain
                (kind, ix), = groups.items()
                order = sorted(ix, key=val)
                lo, up = order[:3], order[3:]
                m = sum(1 << i for i in up)
                row.append((char(m), mean(up, off[kind]), mean(lo, off[kind])))
                continue
            if len(groups) > 2: lossy += 1
            (a, ia), (b, ib) = list(groups.items())[:2]
            row.append((char(sum(1 << i for i in ib)), mean(ib, off[b]), mean(ia, off[a])))
        rows.append(row)
    print(name, 'lossy cells:', lossy)
    return rows
def row(cells):
    out = ''
    for ch, f, b in cells:
        s = '\x1b[38;2;%d;%d;%d;48;2;%d;%d;%dm%s' % (*f, *b, ch)
        out += '\x1b[1m' + s + '\x1b[22m' if ch in '⁝≡' else s
    return out + '\x1b[0m'
def text(s, w): return [(ch, (245,245,245), (104,104,104)) for ch in s.ljust(w)]
V = [('L1', 54, 52), ('L2', 36, 52), ('L3', 28, 52), ('L4', 20, 52), ('L5', 28, 36)]
cols = [column(d, h, n) for n, d, h in V]
BLANK = row(text('', 72))
out = [BLANK, row(sum([text('  '+n, 14) for n,_,_ in V], []) + text('', 2)), ]
for y in range(9):
    out.append(row(sum([text(' ', 2) + hud[y][118:121] + c[y] + hud[y][126:129] + text(' ', 1) for c in cols], []) + text('', 2)))
out.append(BLANK)
open('docs/design/loom-doom-native-hud-keybevels-l.ansi', 'w').write('\n'.join(out) + '\n')
