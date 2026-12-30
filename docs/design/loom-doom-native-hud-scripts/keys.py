import re
src = 'docs/design/loom-doom-native-hud-v16.ansi'
def parse(line):
    fg = bg = (0,0,0); cells = []
    for esc, ch in re.findall(r'\x1b\[([0-9;]*)m|(.)', line):
        if ch: cells.append((ch, fg, bg)); continue
        p = [int(v) for v in esc.split(';') if v]
        if p in ([], [0]): fg = bg = (0,0,0)
        while len(p) >= 5:
            if p[0] == 38: fg = tuple(p[2:5])
            if p[0] == 48: bg = tuple(p[2:5])
            p = p[5:]
    return cells
box = [parse(l)[121:127] for l in open(src).read().split('\n')[12:21]]
COL = [(40,70,240), (240,205,30), (225,30,30)]
LIT = [(255,224,90), (255,250,210), (255,224,90)]
DIM = [(10,16,80), (90,70,0), (80,0,0)]
L = '\U0001FB26'
# letter: (card cells, detail colour set)
V = [('A', L+'\U0001FB34'*3, LIT),
     ('B', L+'…', LIT), ('C', L+'⁝', LIT), ('D', L+'≡', LIT), ('E', L+'∷', LIT),
     ('F', L+'┅', LIT), ('G', L+'┉', LIT), ('H', L+'┋', LIT),
     ('I', L+'…█', LIT), ('J', L+'⁝█', LIT), ('K', L+'≡█', LIT), ('L', L+'∷█', LIT),
     ('M', L+'┅█', LIT), ('N', L+'╏█', LIT), ('O', L+'•…', LIT), ('P', L+'⁝…', LIT),
     ('Q', L+'⁝≡', LIT), ('R', L+'……', LIT), ('S', L+'…', DIM), ('T', L+'⁝…', DIM),
     ('U', L+'≡█', DIM), ('V', L+'∷█', DIM), ('W', L+'┅┅', DIM), ('X', L+'┋…', LIT)]
def panel(cards, detail):
    g = [list(r) for r in box]
    for k in range(3):
        row = g[k*3+1]
        ch, fg, bg = row[1]
        metal = bg if fg == COL[k] else fg
        for i in range(1,5): row[i] = (' ', metal, metal)
        start = 2 if len(cards) == 2 else 1
        for i, c in enumerate(cards):
            if c == L: row[start+i] = (c, COL[k], metal)
            elif c == '█': row[start+i] = (c, COL[k], COL[k])
            elif c == '\U0001FB34': row[start+i] = (c, COL[k], detail[k])
            else: row[start+i] = (c, detail[k], COL[k])
    return g
def esc(cells):
    return ''.join('\x1b[38;2;%d;%d;%d;48;2;%d;%d;%dm%s' % (*f, *b, c) for c, f, b in cells) + '\x1b[0m'
def text(s, w, col=(220,220,220)):
    return [(c, col, (0,0,0)) for c in s.ljust(w)]
out = ['']
for r in range(0, len(V), 8):
    part = V[r:r+8]
    out.append(esc(sum([text('  '+n, 9, (255,255,255)) for n,_,_ in part], [])))
    ps = [panel(c, d) for _, c, d in part]
    for y in range(9):
        out.append(esc(sum([text(' ',1) + p[y] + text(' ',2) for p in ps], [])))
    out.append('')
open('docs/design/loom-doom-native-hud-keycards.ansi', 'w').write('\n'.join(out) + '\n')
