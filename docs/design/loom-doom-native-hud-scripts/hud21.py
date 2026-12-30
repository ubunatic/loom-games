exec(open('/tmp/loom-hud-mock/bevel.py').read().split("def column")[0])
import random, re
exec(open('/tmp/loom-hud-mock/keys.py').read().split("box = ")[0].split("src = ")[0])
exec("def parse" + open('/tmp/loom-hud-mock/keys.py').read().split("def parse")[1].split("box = ")[0])
hud = [parse(l) for l in open('docs/design/loom-doom-native-hud-v19.ansi').read().split('\n')[12:21]]
def column(dark, hi, name, side=None, short=False, below=False):
    # the big plates' grain: slanted 3x2 blobs plus fine noise
    rnd = random.Random(11)
    coarse = [[rnd.uniform(-13,13) for _ in range(12)] for _ in range(16)]
    metal = [[82 + coarse[y//2][(x+y//4)//3] + rnd.uniform(-9,9) for x in range(W)] for y in range(H)]
    layer = [['m']*W for _ in range(H)]
    for k in range(3):
        o = k*9
        for x, y in CARDPX:
            dx = 0 if below else 1
            if (x+dx, y+1) not in CARDPX: layer[y+1+o][x+dx] = 'd'
        end = W-2 if side and short and k else W
        layer[o][:end] = ['h']*end
        if side:
            for y in range(0 if end < W else 3, 9): layer[o+y][W-1] = 'd' if side == dark else 's'
        if k < 2: layer[o+8] = ['d']*W
        for x, y in CARDPX: layer[o+y][x] = 'c'
    for y in range(H):
        layer[y][1] = 'h'
        if y >= 3: layer[y][0] = 'm'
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
            off = {'m': 0, 'd': -dark, 'h': hi, 's': -(side or 0)}
            if len(groups) == 1:           # one layer: two tones keep the grain
                (kind, ix), = groups.items()
                order = sorted(ix, key=val)
                lo, up = order[:3], order[3:]
                m = sum(1 << i for i in up)
                row.append((char(m), mean(up, off[kind]), mean(lo, off[kind])))
                continue
            if len(groups) > 2: lossy += 1
            if (cx, cy) == (4, 0): off['m'] = -16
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
m2 = column(28, 52, 'v21', side=28, short=True, below=True)
lines = open('docs/design/loom-doom-native-hud-v19.ansi').read().split('\n')
for y in range(9):
    full = parse(lines[12+y])
    full[121:126] = m2[y]
    lines[12+y] = row(full)
open('docs/design/loom-doom-native-hud-v21.ansi', 'w').write('\n'.join(lines))

L=open('docs/design/loom-doom-native-hud-v21.ansi').read().split('\n')
top, below = parse(L[12]), parse(L[13+1])
for c, (ch, fg, bg) in enumerate(below):
    right = fg if ch == '▐' else bg if ch == '▌' else None
    other = bg if ch == '▐' else fg
    if right and right[0] < 60 and other[0] - right[0] >= 25 and top[c][0] != '\U0001FB15':
        print('corner at col', c, 'was', top[c][0], 'dark', right[0])
        top[c] = ('\U0001FB15', (119,119,119), right)
L[12] = row(top)
open('docs/design/loom-doom-native-hud-v21.ansi', 'w').write('\n'.join(L))

# the key column's own corner: its dark side is the softer L3 tone
side = parse(L[13])[125]
dark = side[1] if side[0] == '▐' else side[2]
print('key corner: was', top[125][0], 'dark', dark[0])
top[125] = ('\U0001FB15', (119,119,119), dark)
L[12] = row(top)
open('docs/design/loom-doom-native-hud-v21.ansi', 'w').write('\n'.join(L))
