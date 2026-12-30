s = open('/tmp/loom-hud-mock/hud6.py').read()
def sub(a, b):
    global s
    assert s.count(a) == 1, a
    s = s.replace(a, b)
# label gray rows (top, middle, bottom) + shadow, red per pixel row + shadow
prof = [145,133,126,107,115,135,148,140,127,113,135,158,139,106]
def ramp(a, b): return [tuple(round(x+(y-x)*j/13) for x, y in zip(a, b)) for j in range(14)]
V = {
 'a': ((170,150,128), -38, [(v,0,0) for v in prof],        (55,0,0)),   # like the original
 'b': ((150,137,124), -30, ramp((170,14,10), (100,0,0)),    -28),        # smooth pure red
 'c': ((134,126,118), -24, ramp((140,34,28), (112,22,18)),  -22),        # quiet
}
sub("    for X,Y,j in pts: px(X,Y,colors(j))", "    for X,Y,j in pts: px(X,Y,colors(j))")
sub("for X,Y in {(X+1,Y+1) for X,Y,_ in pts}: shade(X,Y,shadow)",
    "for X,Y in {(X+1,Y+1) for X,Y,_ in pts}: (px if isinstance(shadow, tuple) else shade)(X,Y,shadow)")
base = s
for k, ((t, m, b), ls, red, rs) in V.items():
    s = base
    sub("(188,188,188) if j < 2 else (168,168,168) if j < 4 else (148,148,148)",
        f"({t},)*3 if j < 2 else ({m},)*3 if j < 4 else ({b},)*3")
    sub("glyph(LET[ch], x, y, metal(y), -38)", f"glyph(LET[ch], x, y, metal(y), {ls})")
    sub("glyph(BIG[ch], right, y, red, -28, 2, 2)", f"glyph(BIG[ch], right, y, {red}.__getitem__, {rs}, 2, 2)")
    open(f'/tmp/loom-hud-mock/hud7{k}.py', 'w').write(s)
