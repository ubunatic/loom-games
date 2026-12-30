# Digit sheets drawn by the unchanged v8 / v9 code: same metal, digits, cell conversion
# and cell phase (x odd, y steps in multiples of 3) as in the HUD mockups.
import sys
sys.argv = ['sheets', '/tmp/loom-hud-mock']              # gen.py reads argv[1]
for ver in (8, 9):
    s = open(f'/tmp/loom-hud-mock/hud{ver}.py').read()
    s = s[:s.index("def bar(vals=")]                     # canvas, fonts, bignum
    s = s.replace("W, H, O = 338, 33, 9", "W, H, O = 120, 42, 9")
    c = open('/tmp/loom-hud-mock/hud5.py').read()
    c = c[c.index("def cells(g, top):"):c.index("bar(); face_slot()")]
    c = c.replace("range(11)", "range(14)").replace("range(COLS)", "range(60)")
    ns = {}
    exec(s + c, ns)
    ns['bignum'](91, 3, '01234')
    ns['bignum'](91, 21, '56789')
    ns['bignum'](111, 21, '%')
    open(f"/tmp/loom-hud-mock/sheet{ver}.rgba","wb").write(bytes(v for row in ns["cv"] for p in row for v in (*p,255)))
    g = [[None]*60 for _ in range(14)]
    ns['cells'](g, 0)
    out = [''.join('\x1b[38;2;%d;%d;%d;48;2;%d;%d;%dm' % (f+b) + ch for ch, f, b in row) + '\x1b[0m' for row in g]
    open(f'docs/design/loom-doom-native-hud-v{ver}-digits.ansi', 'w').write('\n'.join(out))
