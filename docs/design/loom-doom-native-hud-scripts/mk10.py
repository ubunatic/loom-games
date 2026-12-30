s = open('/tmp/loom-hud-mock/hud9.py').read()
def sub(a, b):
    global s
    assert s.count(a) == 1, a
    s = s.replace(a, b)
# no converted numbers; a flat dark field (whole cells, rows 1..6) instead of metal
sub("bignum(O+44, 3, str(ammo)); bignum(O+102, 3, f'{hp}%'); bignum(O+232, 3, f'{armor}%')",
    """for c0, c1 in ((2,27), (30,56), (96,121)):
        for y in range(3, 21):
            for x in range(2*c0, 2*c1): px(x, y, (60,60,60))""")
sub("info(g, '160x67')\nlines", '''# Cell-drawn numbers. Digits are masks of whole cells (6x5, 2-cell verticals), so a
# cell inside holds only frame+fill and a cell outside only field+shadow.
BG, SHADE, FRAME = (60,60,60), (28,28,28), (78,8,4)
A, L, R, LR = '######', '##....', '....##', '##..##'
CD = {'0':[A,LR,LR,LR,A], '1':['..##..','####..','..##..','..##..',A], '2':[A,R,A,L,A],
      '3':[A,R,A,R,A], '4':[LR,LR,A,R,R], '5':[A,L,A,R,A], '6':[A,L,A,LR,A],
      '7':[A,R,R,R,R], '8':[A,LR,A,LR,A], '9':[A,LR,A,R,A],
      '%':['##..##','...##.','..##..','.##...','##..##']}
def number(right, row, text):   # right: first cell column after the number
    inside = set()
    x = right - (7*len(text)-1)
    for ch in text:
        inside |= {(2*(x+c)+i, 3*r+j) for r, line in enumerate(CD[ch]) for c, v in enumerate(line)
                   if v == '#' for i in range(2) for j in range(3)}
        x += 7
    frame = {(X,Y) for X,Y in inside if any((X+a,Y+b) not in inside for a in (-1,0,1) for b in (-1,0,1))}
    shadow = {(X+1,Y+1) for X,Y in inside} - inside
    left = right - (7*len(text)-1)
    for r in range(6):
        for c in range(left, right+1):
            sub_ = [(2*c+i%2, 3*r+i//2) for i in range(6)]
            if sub_[0] in inside:
                v = 208 - 20*r - 4*((c-left) % 7)    # lit from the upper left
                g[top+56+1+r][c] = (sext([p in frame for p in sub_]), FRAME, (v,0,0))
            else:
                g[top+56+1+r][c] = (sext([p in shadow for p in sub_]), SHADE, BG)
number(26, 1, str(42)); number(55, 1, '64%'); number(120, 1, '35%')
info(g, '160x67')
lines''')
open('/tmp/loom-hud-mock/hud10.py', 'w').write(s)
