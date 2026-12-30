# v9b digit sheet: v9 digits, 10x10 fill, 12x12 box aligned to whole cells (6x4)
import sys, random, subprocess, re
sys.argv = ['x', '/tmp/loom-hud-mock']
s = open('/tmp/loom-hud-mock/hud9.py').read()
s = s[:s.index("def bignum(")].replace("W, H, O = 338, 33, 9", "W, H, O = 120, 42, 9")
exec(s)
F,L,R,B = '##########','###.......','.......###','###....###'
def d(*rows): assert len(rows)==10 and all(len(r)==10 for r in rows), rows; return rows
T='.########.'; S='#########.'
NUM = {
 '0':d(T,F,B,B,B,B,B,B,F,T),
 '1':d('...####...','..#####...',*['....###...']*6,'.#########','.#########'),
 '2':d(S,F,R,R,'.#########',S,L,L,F,F),
 '3':d(S,F,R,R,'..########','..########',R,R,F,S),
 '4':d(*['###...###.']*4,F,F,*['......###.']*4),
 '5':d(F,F,L,L,S,F,R,R,F,S),
 '6':d('.#########',F,L,L,S,F,B,B,F,T),
 '7':d(F,F,R,R,'......###.','.....###..','.....###..',*['....###...']*3),
 '8':d(T,F,B,B,T,T,B,B,F,T),
 '9':d(T,F,B,B,F,'.#########',R,R,F,S),
 '%':d('###....###','###...###.','###...###.','.....###..','....###...','...###....','..###.....','.###...###','.###...###','###....###'),
}
fill, frame, grain = {}, set(), random.Random(3)
origins, grains = [], {}
for right, y, text in LAYOUT:
    for k, ch in enumerate(reversed(text)):
        x = right - 12*(k+1)
        assert x % 2 == 0 and y % 3 == 0
        f = {(x+1+i, y+1+j): (i,j) for j,r in enumerate(NUM[ch]) for i,c in enumerate(r) if c=='#'}
        fill.update(f); origins.append((ch,x,y))
        g_ = random.Random(ord(ch)); grains.update({p: g_.randint(-9,9) for p in sorted(f)})
        frame |= {(X+a, Y+b) for X,Y in f for a in (-1,0,1) for b in (-1,0,1)}
# a cell that holds fill holds nothing else but frame
for X,Y in list(fill):
    frame |= {(X//2*2+a, Y//3*3+b) for a in range(2) for b in range(3)}
frame -= set(fill)
solid = frame | set(fill)
# the v9b shadow shape, unchanged; only its tone is flat, so no light grain shows through
shadow = {(X+a, Y+a) for X,Y in solid for a in (1,2)} - solid
# round the bottom-right shadow corner of 3, 6, 9 and %: drop the outer three subpixels
for x,y in [(x,y) for ch,x,y in origins if ch in '369%']:
    corner = {(x+13,y+13), (x+12,y+13), (x+13,y+12)}
    shadow -= corner
# the metal grain carries on into the shadow: darker, at reduced contrast (never as light as metal)
def dark(X,Y): return max(36, min(60, round(48 + (cv[Y][X][0]-82)*0.6)))
tone = {(X,Y): dark(X,Y) for Y in range(42) for X in range(120)}
for cy in range(0, 42, 3):
    for cx in range(0, 120, 2):
        cell = [(cx+a, cy+b) for a in range(2) for b in range(3)]
        sh = [p for p in cell if p in shadow]
        metal = [p for p in cell if p not in solid and p not in shadow]
        if not sh or len(sh) == 6: continue    # pure shadow keeps its grain
        if any(p in frame for p in cell):      # only two colours fit: frame + shadow
            shadow |= set(metal); sh += metal; metal = []
        # a mixed cell holds one tone per side, so the split falls on the shadow edge
        v = round(sum(tone[p] for p in sh)/len(sh))
        for p in sh: tone[p] = v
        if metal:
            v = max(76, round(sum(cv[y][x][0] for x,y in metal)/len(metal)))
            for X,Y in metal: px(X, Y, (v,v,v))
for X,Y in shadow: px(X, Y, (tone[X,Y],)*3)
for X,Y in frame: px(X, Y, (67,0,0))
# bevel: light from the upper left hits the top/left rim, bottom/right rim is in shade
def bevel_tone(X,Y,i,j):
    up, left, down, right = ((X,Y-1) not in fill, (X-1,Y) not in fill, (X,Y+1) not in fill, (X+1,Y) not in fill)
    v = 148 - 2*j                        # darker body than before, slightly lit from above
    if up: v += 62
    elif left: v += 34
    if down: v -= 30
    elif right: v -= 24
    return v
rg = {p: max(112, min(215, bevel_tone(*p,*ij) + grains[p])) for p,ij in sorted(fill.items())}
for cy in range(0, 42, 3):             # a cell with frame has one red only: flatten it
    for cx in range(0, 120, 2):
        cell = [(cx+a, cy+b) for a in range(2) for b in range(3)]
        red = [p for p in cell if p in rg]
        if red and len(red) < 6:
            v = round(sum(rg[p] for p in red)/len(red))
            for p in red: rg[p] = v
for (X,Y),v in rg.items(): px(X, Y, (v,0,0))
