import random, collections
CARD = [(45,75,205), (212,176,20), (198,20,20)]
INK = [(196,210,248), (62,46,8), (240,200,190)]
W, H, L6 = 10, 27, '\U0001FB26'
def g(v): return (v,v,v)
LIGHT, HI, DARK, SOFT = g(136), g(165), g(28), g(48)
def char(m):
    if m == 0: return ' '
    if m == 63: return '█'
    if m == 21: return '▌'
    if m == 42: return '▐'
    return chr(0x1FB00 + m - 1 - (m > 21) - (m > 42))
CARDPX = [(x,3) for x in range(4,8)] + [(x,y) for y in (4,5) for x in range(3,8)]
def column(v, name):
    rnd = random.Random(7)
    tone = {(cx,cy): 84 + rnd.randint(-7,7) for cx in range(5) for cy in range(9)}
    c = [[g(tone[x//2, y//3]) for x in range(W)] for y in range(H)]
    def put(x, y, col):
        if 0 <= x < W and 0 <= y < H: c[y][x] = col
    def hline(y, col, x0=0, x1=W):
        for x in range(x0, x1): put(x, y, col)
    def vline(x, col, y0=0, y1=H):
        for y in range(y0, y1): put(x, y, col)
    top, side, bot, sh, off = v['top'], v['side'], v['bot'], v['shadow'], v.get('off', (1,1))
    face = v.get('face')
    for k in range(3):
        o = k*9
        if face:
            hline(o+2, HI, 2, 8); hline(o+6, DARK, 2, 8)
        if sh:
            for dx, dy in (off,) if off != 'wide' else ((1,1),(1,2),(2,2),(2,1)):
                for x, y in CARDPX:
                    if (x+dx, y+dy) not in CARDPX: put(x+dx, y+dy+o, sh)
    if side:
        vline(0, side[0]); vline(W-1, side[1])
    for k in range(3):
        o = k*9
        if top and (k == 0 or v.get('each', True)): hline(o, top)
        if bot and k < 2 and v.get('each', True): hline(o+8, bot)
    for k in range(3):
        for x, y in CARDPX: put(x, k*9+y, CARD[k])
    lossy, rows = 0, []
    for cy in range(9):
        row = []
        for cx in range(5):
            px = [c[cy*3+j][cx*2+i] for j in range(3) for i in range(2)]
            if cy % 3 == 1 and cx in (1,2,3):
                k = cy//3
                if cx == 1: row.append((L6, CARD[k], g(tone[cx,cy])))
                else: row.append(('⁝≡'[cx-2], INK[k], CARD[k]))
                continue
            if len(set(px)) > 2 and cx in (0, 4):
                edge = 0 if cx == 0 else 1
                px = [g(tone[cx,cy]) if i % 2 == edge else p for i, p in enumerate(px)] if cy % 3 != 1 else px
            top2 = [p for p, _ in collections.Counter(px).most_common()]
            if len(top2) > 2: lossy += 1
            bg = top2[0]; fg = top2[1] if len(top2) > 1 else bg
            near = lambda p: fg if abs(p[0]-fg[0]) < abs(p[0]-bg[0]) else bg
            row.append((char(sum(1 << i for i, p in enumerate(px) if len(top2) > 1 and near(p) == fg)), fg, bg))
        rows.append(row)
    print(name, 'lossy cells:', lossy)
    return rows
V = {
 'A': dict(top=LIGHT, side=(LIGHT,DARK), bot=DARK, shadow=None),
 'B': dict(top=LIGHT, side=(LIGHT,DARK), bot=DARK, shadow=DARK),
 'C': dict(top=LIGHT, side=(LIGHT,SOFT), bot=None, shadow=SOFT),
 'D': dict(top=LIGHT, side=(LIGHT,DARK), bot=None, shadow=DARK),
 'E': dict(top=LIGHT, side=(LIGHT,SOFT), bot=SOFT, shadow=SOFT),
 'F': dict(top=LIGHT, side=(LIGHT,DARK), bot=DARK, shadow=DARK, each=False),
 'G': dict(top=LIGHT, side=(LIGHT,SOFT), bot=None, shadow=SOFT, each=False, off='wide'),
 'H': dict(top=DARK, side=(DARK,LIGHT), bot=LIGHT, shadow=None),
 'I': dict(top=None, side=(LIGHT,DARK), bot=None, shadow=None, face=True),
 'J': dict(top=LIGHT, side=(LIGHT,DARK), bot=DARK, shadow=DARK, off=(0,1)),
 'K': dict(top=HI, side=(HI,DARK), bot=DARK, shadow=DARK),
 'L': dict(top=LIGHT, side=None, bot=DARK, shadow=DARK),
}
cols = {n: column(v, n) for n, v in V.items()}
def row(cells):
    out = ''
    for ch, f, b in cells:
        s = '\x1b[38;2;%d;%d;%d;48;2;%d;%d;%dm%s' % (*f, *b, ch)
        out += '\x1b[1m' + s + '\x1b[22m' if ch in '⁝≡' else s
    return out + '\x1b[0m'
def text(s, w): return [(ch, (245,245,245), (104,104,104)) for ch in s.ljust(w)]
BLANK = row(text('', 74))
out = [BLANK]
names = list(V)
for r in range(0, len(names), 6):
    part = names[r:r+6]
    out.append(row(sum([text('  '+n, 10) for n in part], []) + text('', 14)))
    for y in range(9):
        out.append(row(sum([text('  ', 2) + cols[n][y] + text('   ', 3) for n in part], []) + text('', 14)))
    out.append(BLANK)
open('docs/design/loom-doom-native-hud-keybevels.ansi', 'w').write('\n'.join(out) + '\n')
