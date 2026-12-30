exec(open('/tmp/loom-hud-mock/cardq.py').read().split("COL = ")[0])
box = [parse(l)[121:126] for l in open('docs/design/loom-doom-native-hud-v17.ansi').read().split('\n')[12:21]]
V17 = [(40,70,240), (240,205,30), (225,30,30)]
INK = [(196,210,248), (62,46,8), (240,200,190)]
C = [  # blue, yellow, red; 1 = v17, 6 = v18
 [(40,70,240), (45,75,205), (55,90,215), (35,60,180), (60,105,220), (84,108,196)],
 [(240,205,30), (212,176,20), (190,156,14), (206,150,22), (168,134,10), (184,152,52)],
 [(225,30,30), (198,20,20), (176,14,14), (150,10,10), (172,22,38), (164,48,44)]]
SETS = [(1,1,1), (2,2,2), (3,3,2), (1,4,3), (4,2,3), (2,1,1)]
def card(slot, hue, rgb):
    g = [list(r) for r in box[slot*3:slot*3+3]]
    ch, fg, bg = g[1][1]
    assert V17[slot] in (fg, bg)
    metal = bg if fg == V17[slot] else fg
    g[1][1] = (ch, rgb, metal)
    for c, sym in ((2, '⁝'), (3, '≡')): g[1][c] = (sym, INK[hue], rgb)
    return g
def row(cells):
    out = ''
    for c, f, b in cells:
        s = esc([(c, f, b)])[:-4]
        out += '\x1b[1m' + s + '\x1b[22m' if c in '⁝≡' else s
    return out + '\x1b[0m'
def text(s, w): return [(c, (230,230,230), (0,0,0)) for c in s.ljust(w)]
out = ['']
def block(labels, cards):
    out.append(row(sum([text(' '+l, 9) for l in labels], [])))
    for y in range(len(cards[0])):
        out.append(row(sum([text(' ', 1) + c[y] + text(' ', 3) for c in cards], [])))
    out.append('')
for hue, name in enumerate('BYR'):
    block([name+str(i+1) for i in range(6)], [card(hue, hue, rgb) for rgb in C[hue]])
block(['S%d' % (i+1) for i in range(6)], [sum([card(h, h, C[h][n-1]) for h, n in enumerate(s)], []) for s in SETS])
for i, s in enumerate(SETS): print('S%d: B%d Y%d R%d' % (i+1, *s))
open('docs/design/loom-doom-native-hud-keycolors.ansi', 'w').write('\n'.join(out) + '\n')
