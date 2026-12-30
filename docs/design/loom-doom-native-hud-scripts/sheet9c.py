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
for right, y, text in ((90,3,'01234'),(90,21,'56789'),(108,21,'%')):
    for k, ch in enumerate(reversed(text)):
        x = right - 12*(k+1)
        assert x % 2 == 0 and y % 3 == 0
        f = {(x+1+i, y+1+j): (i,j) for j,r in enumerate(NUM[ch]) for i,c in enumerate(r) if c=='#'}
        fill.update(f)
        frame |= {(X+a, Y+b) for X,Y in f for a in (-1,0,1) for b in (-1,0,1)}
# a cell that holds fill holds nothing else but frame
for X,Y in list(fill):
    frame |= {(X//2*2+a, Y//3*3+b) for a in range(2) for b in range(3)}
frame -= set(fill)
solid = frame | set(fill)
# continuous shadow (no diagonal gaps), one flat tone, so no light grain shows through
shadow = {(X+a, Y+b) for X,Y in solid for a,b in ((0,1),(1,1),(0,2),(1,2),(2,2))} - solid
# close pinholes: a metal pixel boxed in by digit or shadow on 3+ sides is shadow too
while True:
    add = {(X,Y) for X,Y in {(X+a,Y+b) for X,Y in shadow for a,b in ((1,0),(-1,0),(0,1),(0,-1))} - solid - shadow
           if sum((X+a,Y+b) in solid|shadow for a,b in ((1,0),(-1,0),(0,1),(0,-1))) >= 3}
    if not add: break
    shadow |= add
# one unbroken band under each row of digits: bridge short gaps (e.g. between 6 and 7)
for Y in (15,16,33,34):
    xs = sorted(X for X,y in shadow if y == Y)
    for a,b in zip(xs, xs[1:]):
        if 1 < b-a <= 5 and b <= 90: shadow |= {(X,Y) for X in range(a+1,b)} - solid
# any metal the digits and shadow fully enclose is a hole: flood from the edge, fill the rest
out, todo = set(), [(0,0)]
while todo:
    X,Y = todo.pop()
    if (X,Y) in out or (X,Y) in solid or (X,Y) in shadow or not (0 <= X < 120 and 0 <= Y < 42): continue
    out.add((X,Y)); todo += [(X+1,Y),(X-1,Y),(X,Y+1),(X,Y-1)]
holes = {(X,Y) for X in range(120) for Y in range(42)} - out - solid - shadow
print('enclosed metal subpixels filled:', len(holes)); shadow |= holes
SHADOW = (46,46,46)
for cy in range(0, 42, 3):
    for cx in range(0, 120, 2):
        cell = [(cx+a, cy+b) for a in range(2) for b in range(3)]
        if not any(p in shadow for p in cell): continue
        metal = [p for p in cell if p not in solid and p not in shadow]
        if any(p in frame for p in cell):      # only two colours fit: frame + shadow
            shadow |= set(metal); metal = []
        v = round(sum(cv[y][x][0] for x,y in metal)/len(metal)) if metal else 0
        for X,Y in metal: px(X, Y, (max(v,76),)*3)
for X,Y in shadow: px(X, Y, SHADOW)
for X,Y in frame: px(X, Y, (67,0,0))
for (X,Y),(i,j) in sorted(fill.items()):
    px(X, Y, (max(140, min(215, round(210-5*j-2.5*i) + grain.randint(-10,10))), 0, 0))
