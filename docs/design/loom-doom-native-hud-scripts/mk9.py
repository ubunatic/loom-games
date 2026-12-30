s = open('/tmp/loom-hud-mock/hud8.py').read()
a = s.index("def bignum(right, y, text):"); z = s.index("# bevelled metal letters")
new = '''# 10x11 fill, 3px verticals, 2px horizontals; 12x13 with the frame
def _d(rows): return [r for r, n in rows for _ in range(n)]
F, L, R, B = '##########', '###.......', '.......###', '###....###'
NUM = {
 '0':_d([('.########.',1),(F,1),(B,7),(F,1),('.########.',1)]),
 '1':_d([('...####...',1),('..#####...',1),('....###...',7),('.#########',2)]),
 '2':_d([('#########.',1),(F,1),(R,2),('.#########',1),('#########.',1),(L,3),(F,2)]),
 '3':_d([('#########.',1),(F,1),(R,3),('..########',2),(R,2),(F,1),('#########.',1)]),
 '4':_d([('###...###.',5),(F,2),('......###.',4)]),
 '5':_d([(F,2),(L,3),('#########.',1),(F,1),(R,2),(F,1),('#########.',1)]),
 '6':_d([('.#########',1),(F,1),(L,3),('#########.',1),(F,1),(B,2),(F,1),('.########.',1)]),
 '7':_d([(F,2),(R,2),('......###.',2),('.....###..',2),('....###...',3)]),
 '8':_d([('.########.',1),(F,1),(B,3),('.########.',2),(B,2),(F,1),('.########.',1)]),
 '9':_d([('.########.',1),(F,1),(B,2),(F,1),('.#########',1),(R,3),(F,1),('#########.',1)]),
 '%':['###....###','###...###.','###...###.','.....###..','....###...','....###...','...###....',
      '..###.....','.###...###','.###...###','###....###'],
}
assert all(len(g) == 11 and all(len(r) == 10 for r in g) for g in NUM.values()), {k: len(g) for k, g in NUM.items()}
def bignum(right, y, text):
    grain = random.Random(3)
    y += 2
    for ch in reversed(text):
        right -= 12
        fill = {(i, j) for j, r in enumerate(NUM[ch]) for i, c in enumerate(r) if c == '#'}
        frame = {(i+a, j+b) for i, j in fill for a in (-1,0,1) for b in (-1,0,1)} - fill
        for i, j in {(i+a, j+a) for i, j in fill|frame for a in (1,2)} - fill - frame:
            shade(right+i, y+j, -34)
        for i, j in frame: px(right+i, y+j, (67,0,0))
        for i, j in sorted(fill):
            px(right+i, y+j, (max(103, min(215, round(208-6.3*j-3.6*i)+grain.randint(-12,12))), 0, 0))
'''
open('/tmp/loom-hud-mock/hud9.py', 'w').write(s[:a] + new + s[z:])
