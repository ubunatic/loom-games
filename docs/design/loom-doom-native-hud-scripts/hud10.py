# Hand-drawn status bar in the original style. Only the face comes from the WAD.
import random, sys, struct, zlib
src = open('/tmp/loom-hud-mock/gen.py').read()
exec(src[:src.index("\ndef dump(g, name):")])   # grid, scene view, info bar, WAD face

W, H, O = 338, 33, 9          # pixels: 169 x 11 cells at 2x3; O shifts the 320px layout
rnd = random.Random(7)
def clamp(v): return max(0, min(255, int(v)))
# metal: blotchy gray noise
coarse = [[rnd.uniform(-13,13) for _ in range((W+H//4)//3+2)] for _ in range(H//2+2)]
cv = [[None]*W for _ in range(H)]
for y in range(H):
    for x in range(W):
        v = 82 + coarse[y//2][(x+y//4)//3] + rnd.uniform(-9,9)
        cv[y][x] = (clamp(v), clamp(v), clamp(v))
def px(x,y,c):
    if 0 <= x < W and 0 <= y < H: cv[y][x] = c
def shade(x,y,d):
    if 0 <= x < W and 0 <= y < H: cv[y][x] = tuple(clamp(k+d) for k in cv[y][x])
def bevel(x,y,w,h,raised=True):
    a, b = (55,-55) if raised else (-55,55)
    for i in range(w): shade(x+i,y,a); shade(x+i,y+h-1,b)
    for j in range(1,h-1): shade(x,y+j,a); shade(x+w-1,y+j,b)

def glyph(rows, x, y, colors, shadow=None, sx=1, sy=1):
    pts = [(x+i*sx+a, y+j*sy+b, j*sy+b) for j,r in enumerate(rows) for i,ch in enumerate(r) if ch=='#'
           for a in range(sx) for b in range(sy)]
    if shadow:
        for X,Y in {(X+1,Y+1) for X,Y,_ in pts}: (px if isinstance(shadow, tuple) else shade)(X,Y,shadow)
    for X,Y,j in pts: px(X,Y,colors(j))

# big red numbers, 14x16 like the original
BIG = {k: v.split() for k,v in {
 '0':'.####. ##..## ##..## ##..## ##..## ##..## .####.',
 '1':'..##.. .###.. ..##.. ..##.. ..##.. ..##.. ######',
 '2':'#####. ....## ....## .####. ##.... ##.... ######',
 '3':'#####. ....## ....## .####. ....## ....## #####.',
 '4':'##.##. ##.##. ##.##. ###### ...##. ...##. ...##.',
 '5':'###### ##.... ##.... #####. ....## ....## #####.',
 '6':'.####. ##.... ##.... #####. ##..## ##..## .####.',
 '7':'###### ....## ....## ...##. ..##.. ..##.. ..##..',
 '8':'.####. ##..## ##..## .####. ##..## ##..## .####.',
 '9':'.####. ##..## ##..## .##### ....## ....## .####.',
 '%':'##..## ##.##. ...##. ..##.. .##... .##.## ##..##'}.items()}
red = lambda j: (196,48,38) if j < 2 else (178,32,26) if j < 8 else (154,26,22) if j < 12 else (130,24,20)
# 10x11 fill, 3px verticals, 2px horizontals; 12x13 with the frame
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
# bevelled metal letters
LET = {k: v.split() for k,v in {
 'A':'.###. ##.## ##.## ##### ##.## ##.##',
 'M':'#...# ##.## ##### #.#.# #...# #...#',
 'O':'.###. ##.## ##.## ##.## ##.## .###.',
 'H':'##.## ##.## ##### ##.## ##.## ##.##',
 'E':'##### ##... ####. ##... ##... #####',
 'L':'##... ##... ##... ##... ##... #####',
 'T':'##### .##.. .##.. .##.. .##.. .##..',
 'R':'####. ##.## ##.## ####. ##.#. ##.##',
 'S':'.#### ##... .###. ...## ...## ####.'}.items()}
metal = lambda y0: (lambda j: (150,)*3 if j < 2 else (137,)*3 if j < 4 else (124,)*3)
def label(cx, y, text):
    x = cx - (len(text)*6-1)//2
    for ch in text: glyph(LET[ch], x, y, metal(y), -30); x += 6
# small font 3x5
SM = {k: v.split() for k,v in {
 '0':'### #.# #.# #.# ###','1':'.#. ##. .#. .#. ###','2':'### ..# ### #.. ###','3':'### ..# .## ..# ###',
 '4':'#.# #.# ### ..# ..#','5':'### #.. ### ..# ###','6':'### #.. ### #.# ###','7':'### ..# ..# .#. .#.',
 '8':'### #.# ### #.# ###','9':'### #.# ### ..# ###','B':'##. #.# ##. #.# ##.','U':'#.# #.# #.# #.# ###',
 'L':'#.. #.. #.. #.. ###','S':'.## #.. .#. ..# ##.','H':'#.# #.# ### #.# #.#','E':'### #.. ##. #.. ###',
 'R':'##. #.# ##. #.# #.#','C':'.## #.. #.. #.. .##','K':'#.# #.# ##. #.# #.#','T':'### .#. .#. .#. .#.',
 '/':'..# ..# .#. #.. #..'}.items()}
yellow = lambda j: (255,255,115) if j < 2 else (231,190,60)
gray = lambda j: (190,190,190)
dull = lambda j: (125,120,115)
def small(x, y, text, col=yellow, sx=1):
    for ch in text: glyph(SM[ch], x, y, col, -45, sx, 1); x += 3*sx+1
    return x

def bar(vals=(42,64,35), arms={2,3,4}, keys=(True,False,True)):
    edges = [0, O+47, O+104, O+142, O+179, O+236, O+250, W]
    for a, b in zip(edges, edges[1:]):
        if a != O+236: bevel(a if a == 0 else a+1, 0, b-a-(a != 0), H)
    ammo, hp, armor = vals
    for c0, c1 in ((2,27), (30,56), (96,121)):
        for y in range(3, 21):
            for x in range(2*c0, 2*c1): px(x, y, (60,60,60))
    label(O+24, 24, 'AMMO'); label(O+75, 24, 'HEALTH'); label(O+123, 24, 'ARMS'); label(O+207, 24, 'ARMOR')
    for k, (c, have) in enumerate(zip([(30,50,235),(240,205,30),(225,25,25)], keys)):
        x, y = O+237, k*11
        bevel(x, y, 13, 11)
        if have:
            for j in range(5):
                for i in range(7): px(x+3+i, y+3+j, tuple(clamp(v*(1.25 if j==0 else 1)) for v in c))
            for i in (3,5): px(x+3+i, y+5, (15,15,25))
    for k, (name, v, m) in enumerate([('BULL',87,200),('SHEL',42,50),('RCKT',3,50),('CELL',0,300)]):
        y = 4+k*6
        small(O+255, y, name, gray)
        small(O+288-4*len(str(v)), y, str(v)); small(O+290, y, '/', gray); small(O+310-4*len(str(m)), y, str(m))

# The face is its own asset: 36x33 source pixels = 18x11 cells, placeable anywhere.
def face_slot(x=O+143):
    for y in range(H):
        for i in range(36): px(x+i, y, FACE[(142+i, 168+min(31,y))])

def cells(g, top):
    for r in range(11):
        for c in range(COLS):
            p = [cv[3*r+i//2][2*c+i%2] for i in range(6)]
            d = lambda a, b: sum((i-j)**2 for i, j in zip(a, b))
            a, b = max(((a, b) for a in p for b in p), key=lambda t: d(*t))
            if lum(b) > lum(a): a, b = b, a
            hi = [i for i in range(6) if d(p[i], a) < d(p[i], b)]
            lo = [p[i] for i in range(6) if i not in hi]
            m = sum(1<<i for i in hi)
            ch = ' ' if m == 0 else '█' if m == 63 else '▌' if m == 21 else '▐' if m == 42 else chr(0x1FB00+m-1-(m>21)-(m>42))
            g[top+r][c] = (ch, mean([p[i] for i in hi]) if hi else WHITE, mean(lo) if lo else BLACK)

bar(); face_slot()
g = grid(); top = (ROWS-2-67)//2
view(g, top, 56); cells(g, top+56)
DIG = {k: v.split() for k,v in {
 '2':'####. ...## ..##. .##.. ##... #####', '3':'####. ...## .###. ...## ...## ####.',
 '4':'##.## ##.## ##### ...## ...## ...##', '5':'##### ##... ####. ...## ...## ####.',
 '6':'.###. ##... ####. ##.## ##.## .###.', '7':'##### ...## ..##. ..##. .##.. .##..'}.items()}
def sext(bits):
    m = sum(1<<i for i, on in enumerate(bits) if on)
    return ' ' if m == 0 else '█' if m == 63 else '▌' if m == 21 else '▐' if m == 42 else chr(0x1FB00+m-1-(m>21)-(m>42))
def button(x, y, n, owned):   # 5x4 cells: outline ring, digit in the inner 3x2
    L, F, D = (194,194,194), (102,102,102), (38,38,38)
    ink = (255,224,70) if owned else (186,182,172)
    def put_(r, c, ch, fg): g[y+r][x+c] = (ch, fg, F)
    put_(0,0,sext([1,1,1,0,1,0]),L); put_(3,4,sext([0,1,0,1,1,1]),D)
    for c in range(1,5): put_(0,c,sext([1,1,0,0,0,0]),L)
    for c in range(0,4): put_(3,c,sext([0,0,0,0,1,1]),D)
    for r in (1,2): put_(r,0,'▌',L); put_(r,4,'▐',D)
    for r in range(2):        # the ammo table's 3x5 font and yellows
        col = ((255,255,115) if r == 0 else (231,190,60)) if owned else (186,182,172)
        for c in range(3):
            bits = []
            for i in range(6):
                px_, py = 2*c+i%2-1, 3*r+i//2
                bits.append(0 <= px_ < 3 and py < 5 and SM[str(n)][py][px_] == '#')
            put_(r+1, c+1, sext(bits), col)
for k, n in enumerate(range(2,8)):
    button(58+(k%3)*6, top+56+(k//3)*4, n, n in (2,3,4))
# Cell-drawn numbers. Digits are masks of whole cells (6x5, 2-cell verticals), so a
# cell inside holds only frame+fill and a cell outside only field+shadow.
BG, SHADE, FRAME = (60,60,60), (28,28,28), (78,8,4)
A, L, R, LR = '######', '##....', '....##', '##..##'
CD = {'0':[A,LR,LR,LR,A], '1':['..##..','####..','..##..','..##..',A], '2':[A,R,A,L,A],
      '3':[A,R,A,R,A], '4':[LR,LR,A,R,R], '5':[A,L,A,R,A], '6':[A,L,A,LR,A],
      '7':[A,R,R,R,R], '8':[A,LR,A,LR,A], '9':[A,LR,A,R,A],
      '%':['##..##..','....##..','..####..','..##....','..##..##']}
def number(right, row, text):   # right: first cell column after the number
    inside = set()
    left = right - (sum(len(CD[c][0])+1 for c in text)-1)
    x, starts = left, []
    for ch in text:
        starts.append(x)
        inside |= {(2*(x+c)+i, 3*r+j) for r, line in enumerate(CD[ch]) for c, v in enumerate(line)
                   if v == '#' for i in range(2) for j in range(3)}
        x += len(CD[ch][0])+1
    frame = {(X,Y) for X,Y in inside if any((X+a,Y+b) not in inside for a in (-1,0,1) for b in (-1,0,1))}
    shadow = {(X+1,Y+1) for X,Y in inside} - inside
    for r in range(6):
        for c in range(left, right+1):
            sub_ = [(2*c+i%2, 3*r+i//2) for i in range(6)]
            if sub_[0] in inside:
                v = 208 - 20*r - 4*min(6, c - max(x for x in starts if x <= c))    # lit from the upper left
                g[top+56+1+r][c] = (sext([p in frame for p in sub_]), FRAME, (v,0,0))
            else:
                g[top+56+1+r][c] = (sext([p in shadow for p in sub_]), SHADE, BG)
number(26, 1, str(42)); number(55, 1, '64%'); number(120, 1, '35%')
info(g, '160x67')
lines = []
for row in g:
    out, last = '', None
    for ch, fg, bg in row:
        if (fg,bg) != last: out += '\x1b[38;2;%d;%d;%d;48;2;%d;%d;%dm' % (fg+bg); last = (fg,bg)
        out += ch
    lines.append(out+'\x1b[0m')
open(sys.argv[1], 'w').write('\n'.join(lines[58:73]+lines[79:81]))
assert len(lines) == 81 and all(len(r) == 169 for r in g)

# unreduced pixel design, for checking what the cells lose
S = 6
big_ = [b''.join(bytes(c)*S for c in row) for row in cv for _ in range(S)]
def _ch(t,d): return struct.pack('>I',len(d))+t+d+struct.pack('>I',zlib.crc32(t+d))
open(sys.argv[2]+'.design.png','wb').write(b'\x89PNG\r\n\x1a\n'+_ch(b'IHDR',struct.pack('>IIBBBBB',W*S,len(big_),8,2,0,0,0))+_ch(b'IDAT',zlib.compress(b''.join(b'\0'+x for x in big_)))+_ch(b'IEND',b''))
# preview image of the bar as the terminal cells show it
def bit(ch,i,j):
    if ch==' ':return 0
    if ch=='█':return 1
    if ch=='▌':return i==0
    if ch=='▐':return i==1
    o=ord(ch)-0x1FB00;m=o+1;m+=m>=21;m+=m>=42
    return m>>(i+2*j)&1
S=4; img=[]
for r in g[top+56:top+67]:
    for j in range(3):
        line=b''.join(bytes(fg if bit(ch,i,j) else bg)*S for ch,fg,bg in r for i in range(2))
        img+=[line]*S
def chunk(t,d):return struct.pack('>I',len(d))+t+d+struct.pack('>I',zlib.crc32(t+d))
open(sys.argv[2],'wb').write(b'\x89PNG\r\n\x1a\n'+chunk(b'IHDR',struct.pack('>IIBBBBB',W*S,len(img),8,2,0,0,0))+chunk(b'IDAT',zlib.compress(b''.join(b'\0'+x for x in img)))+chunk(b'IEND',b''))
