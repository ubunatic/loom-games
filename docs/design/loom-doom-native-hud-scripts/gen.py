import sys, math, random
COLS, ROWS, FW, LEFT = 169, 81, 160, 4
OUT = sys.argv[1]
BLACK = (0,0,0)
AMBER, RED, GREEN, CYAN = (255,200,80), (235,80,60), (110,220,120), (120,200,255)
WHITE, MUTED, DIM = (235,235,235), (130,130,140), (62,62,70)
PANEL, EDGE = (22,22,28), (86,80,72)

def grid(): return [[(' ', WHITE, BLACK) for _ in range(COLS)] for _ in range(ROWS)]
def put(g, x, y, s, fg=WHITE, bg=PANEL):
    for i, ch in enumerate(s):
        if 0 <= x+i < COLS and 0 <= y < ROWS: g[y][x+i] = (ch, fg, bg)
def fill(g, x, y, w, h, bg):
    for r in range(y, y+h): put(g, x, r, ' '*w, WHITE, bg)

# Placeholder 3D view: an original procedural corridor, not captured game art.
def scene(u, v):
    cx, cy = 0.5, 0.46
    dx, dy = (u-cx)*1.9, (v-cy)*2.3
    d = max(abs(dx), abs(dy))
    if d < 0.16: c, s = (120,40,30) if abs(dx) < 0.07 and dy > -0.1 else (70,60,52), 0.8
    else:
        z = 1.0/d
        s = min(1.0, 0.25 + d*0.85)
        if abs(dx) >= abs(dy):
            a, b = z*2.2, dy*z
            c = (128,96,62) if (int(b*4+40)%2) == (int(a*3)%2) else (104,78,50)
            if (a*3) % 3 < 0.12: c = (60,44,30)
        elif dy > 0:
            a, b = z*2.0, dx*z
            c = (92,88,78) if (int(a*3)+int(b*3+40))%2 else (74,70,62)
        else:
            a = z*2.0
            c = (230,220,170) if (a*1.5)%2 < 0.35 and abs(dx*z) < 0.3 else (58,54,56)
    n = ((int(u*320)*73 ^ int(v*168)*151) % 17) - 8
    return tuple(max(0, min(255, int((k+n)*s))) for k in c)

def view(g, top, h):
    for r in range(h):
        for x in range(FW):
            u = (x+.5)/FW
            g[top+r][LEFT+x] = ('▀', scene(u, (2*r+.5)/(2*h)), scene(u, (2*r+1.5)/(2*h)))

def messages(g, top):
    put(g, LEFT+2, top+1, 'Picked up a stimpack.', (255,120,100), (20,14,10))

# 3x5 pixel digits, doubled, drawn as half blocks: 6 columns x 5 rows.
FONT = dict(zip('0123456789%', [
 '111101101101111','010110010010111','111001111100111','111001111001111','101101111001001',
 '111100111001111','111100111101111','111001001010010','111101111101111','111101111001111',
 '101001010100101']))
def big(g, x, y, text, color, bg=PANEL):
    for ch in text:
        px = [[FONT[ch][(j//2)*3+i//2] == '1' for i in range(6)] for j in range(10)]
        for r in range(5):
            for i in range(6):
                a, b = px[2*r][i], px[2*r+1][i]
                if a or b:
                    g[y+r][x+i] = ('█' if a and b else '▀' if a else '▄', color, bg)
        x += 7
    return x
def rbig(g, right, y, text, color, bg=PANEL): big(g, right-7*len(text)+1, y, text, color, bg)

# The real status bar face, read from the installed shareware WAD (id Software art).
import struct, os
def wad_face():
    d = open(os.path.expanduser('~/.local/share/games/doom/doom1.wad'),'rb').read()
    n, off = struct.unpack_from('<ii', d, 4)
    L = {}
    for i in range(n):
        pos, size, name = struct.unpack_from('<ii8s', d, off+16*i)
        L[name.rstrip(b'\0').decode()] = d[pos:pos+size]
    pal = [tuple(L['PLAYPAL'][i*3:i*3+3]) for i in range(256)]
    img = {}
    def patch(name, x, y):
        b = L[name]; w, h, lo, to = struct.unpack_from('<hhhh', b)
        for c in range(w):
            q = struct.unpack_from('<i', b, 8+4*c)[0]
            while b[q] != 255:
                top, ln = b[q], b[q+1]
                for k in range(ln): img[(x-lo+c, y-to+top+k)] = pal[b[q+3+k]]
                q += ln+4
    patch('STBAR', 0, 168); patch('STFST11', 143, 168)   # looking ahead, health 60-79
    return img, patch, L
FACE, PATCH, LUMPS = wad_face()
def lum(c): return 3*c[0]+6*c[1]+c[2]
def mean(cs): return tuple(sum(k)//len(cs) for k in zip(*cs))
def face(g, x, y):   # 36x33 source pixels at native sextant resolution: 18x11 cells
    for r in range(11):
        for c in range(18):
            px = [FACE[(142+2*c+i%2, 168+min(31, 3*r+i//2))] for i in range(6)]
            mid = (min(map(lum,px))+max(map(lum,px)))/2
            hi = [i for i in range(6) if lum(px[i]) > mid]
            lo = [px[i] for i in range(6) if i not in hi]
            m = sum(1<<i for i in hi)
            ch = ' ' if m == 0 else '█' if m == 63 else '▌' if m == 21 else '▐' if m == 42 else chr(0x1FB00+m-1-(m>21)-(m>42))
            g[y+r][x+c] = (ch, mean([px[i] for i in hi]) if hi else WHITE, mean(lo) if lo else BLACK)

def box(g, x, y, w, h, title='', fg=EDGE, bg=PANEL):
    fill(g, x, y, w, h, bg)
    put(g, x, y, '╭'+'─'*(w-2)+'╮', fg, bg)
    put(g, x, y+h-1, '╰'+'─'*(w-2)+'╯', fg, bg)
    for r in range(y+1, y+h-1):
        put(g, x, r, '│', fg, bg); put(g, x+w-1, r, '│', fg, bg)
    if title: put(g, x+2, y, f' {title} ', AMBER, bg)

def bar(g, x, y, w, val, mx, color, bg=PANEL):
    n = round(w*min(val, mx)/mx)
    put(g, x, y, '█'*n, color, bg); put(g, x+n, y, '░'*(w-n), DIM, bg)

HP, ARMOR, AMMO = 64, 35, 42
AMMOS = [('BULL',87,200,False),('SHEL',42,50,True),('RCKT',3,50,False),('CELL',0,300,False)]
def arms(g, x, y, bg=PANEL):
    owned = {2,3,4}
    for k, n in enumerate(range(2,8)):
        cx, cy = x+k%3*5, y+(k//3)*2
        if n == 3: put(g, cx, cy, f' {n} ', BLACK, AMBER)
        else: put(g, cx, cy, f' {n} ', AMBER if n in owned else DIM, bg)
def keys(g, x, y, bg=PANEL, step=2, across=False):
    for k, (name, col, have) in enumerate([('blue',(80,140,255),True),('yellow',(240,220,70),False),('red',(240,70,60),True)]):
        cx, cy = (x+k*10, y) if across else (x, y+k*step)
        put(g, cx, cy, ('■ ' if have else '□ ')+name, col if have else DIM, bg)
def ammotable(g, x, y, barw, bg=PANEL, step=1):
    for k, (n, v, m, cur) in enumerate(AMMOS):
        r = y+k*step
        put(g, x, r, ('▸' if cur else ' ')+n, AMBER if cur else MUTED, bg)
        put(g, x+6, r, f'{v:>3}', WHITE, bg); put(g, x+9, r, f'/{m:<3}', MUTED, bg)
        bar(g, x+14, r, barw, v, m, AMBER if cur else (150,120,70), bg)

def info(g, used):
    bg, fg = (35,45,60), (230,230,230)
    a = f'[six | truecolor] 35.0/35 FPS | src: 320x200px | win: 640x400px (texture) | term: {COLS}x{ROWS} | used: {used} | scaled | mouse: captured'
    b = '[r] mode  [v] view  [m] grab  [F10] quit  [i] info  [c] color'
    for r, s in ((ROWS-2, a), (ROWS-1, b)):
        fill(g, 0, r, COLS, 1, bg); put(g, 0, r, s[:COLS], fg, bg)

# A: drop-in. Same slot and size as the original status bar (56 + 11 rows).
def variant_a():
    g = grid(); top = (ROWS-2-67)//2
    view(g, top, 56); messages(g, top)
    y = top+56
    for x, w, t in [(0,23,'AMMO'),(23,30,'HEALTH'),(53,18,'ARMS'),(89,30,'ARMOR'),(119,11,'KEYS'),(130,30,'MAX')]:
        box(g, LEFT+x, y, w, 11, t)
    face(g, LEFT+71, y)
    rbig(g, LEFT+19, y+2, str(AMMO), AMBER); put(g, LEFT+3, y+8, 'SHOTGUN · shells', MUTED)
    rbig(g, LEFT+23+27, y+2, f'{HP}%', RED); bar(g, LEFT+26, y+8, 24, HP, 100, RED)
    arms(g, LEFT+55, y+3)
    rbig(g, LEFT+89+27, y+2, f'{ARMOR}%', GREEN); bar(g, LEFT+92, y+8, 24, ARMOR, 100, GREEN)
    keys(g, LEFT+120, y+3)
    ammotable(g, LEFT+131, y+3, 13, step=2)
    info(g, '160x67'); return g

# B: deck. The HUD also takes the unused rows below and the side columns.
def variant_b():
    g = grid(); view(g, 0, 56); messages(g, 0)
    y = 57
    box(g, 0, y, 52, 22, 'VITALS')
    put(g, 3, y+2, 'HEALTH', MUTED); rbig(g, 47, y+2, f'{HP}%', RED); bar(g, 3, y+8, 45, HP, 100, RED)
    put(g, 3, y+11, 'ARMOR', MUTED); rbig(g, 47, y+11, f'{ARMOR}%', GREEN); bar(g, 3, y+17, 45, ARMOR, 100, GREEN)
    box(g, 52, y, 22, 22)
    face(g, 54, y+5)
    box(g, 74, y, 43, 22, 'WEAPON')
    put(g, 76, y+2, 'SHOTGUN', WHITE); put(g, 76, y+3, 'shells', MUTED); rbig(g, 113, y+2, str(AMMO), AMBER)
    bar(g, 76, y+8, 39, AMMO, 50, AMBER)
    for k, (n, name) in enumerate([(2,'pistol'),(3,'shotgun'),(4,'chaingun'),(5,'rocket'),(6,'plasma'),(7,'bfg')]):
        cx, cy = 76+k%2*20, y+10+(k//2)*3
        cur, own = n == 3, n in (2,3,4)
        col = AMBER if own else DIM
        put(g, cx, cy,   '┏'+'━'*16+'┓' if cur else '┌'+'─'*16+'┐', col)
        put(g, cx, cy+1, ('┃' if cur else '│')+f' {n} {name if own else "·····":<13}'+('┃' if cur else '│'), col)
        put(g, cx, cy+2, '┗'+'━'*16+'┛' if cur else '└'+'─'*16+'┘', col)
    put(g, 76, y+19, '[1] fist   [2-7] select', MUTED)
    box(g, 117, y, 52, 14, 'AMMO')
    ammotable(g, 120, y+3, 31, step=3)
    box(g, 117, y+14, 52, 8, 'KEYS')
    keys(g, 122, y+17, across=True)
    info(g, '160x56'); return g

# C: slim. Three-row strip, centred under the view; the rest stays black.
def variant_c():
    g = grid(); top = (ROWS-2-61)//2
    view(g, top, 56); messages(g, top)
    y = top+56
    fill(g, LEFT, y, FW, 5, PANEL); put(g, LEFT, y, '▔'*FW, EDGE)
    put(g, LEFT+2, y+1, '♥ HEALTH', MUTED); put(g, LEFT+12, y+1, f'{HP:>3}%', RED); bar(g, LEFT+2, y+2, 24, HP, 100, RED)
    put(g, LEFT+30, y+1, '◆ ARMOR', MUTED); put(g, LEFT+40, y+1, f'{ARMOR:>3}%', GREEN); bar(g, LEFT+30, y+2, 24, ARMOR, 100, GREEN)
    put(g, LEFT+58, y+1, '● SHOTGUN', MUTED); put(g, LEFT+70, y+1, f'{AMMO}/50', AMBER); bar(g, LEFT+58, y+2, 24, AMMO, 50, AMBER)
    put(g, LEFT+87, y+1, 'ARMS', MUTED)
    for k, n in enumerate(range(2,8)):
        put(g, LEFT+92+k*4, y+1, f' {n} ', BLACK if n==3 else (AMBER if n<5 else DIM), AMBER if n==3 else PANEL)
    keys(g, LEFT+128, y+1, across=True)
    x = LEFT+2
    for n, v, m, cur in AMMOS:
        s = f'{n} {v:>3}/{m:<3}'; put(g, x, y+3, s, AMBER if cur else MUTED); bar(g, x+13, y+3, 22, v, m, AMBER if cur else (150,120,70)); x += 40
    info(g, '160x61'); return g

def classic_bar():
    PATCH('STARMS', 104, 168)
    PATCH('STFST11', 143, 168)
    def num(font, right, y, text):
        for ch in reversed(text):
            right -= struct.unpack_from('<h', LUMPS[font+ch])[0]
            PATCH(font+ch, right, y)
    num('STTNUM', 44, 171, str(AMMO))
    num('STTNUM', 90, 171, str(HP));    PATCH('STTPRCNT', 90, 171)
    num('STTNUM', 221, 171, str(ARMOR)); PATCH('STTPRCNT', 221, 171)
    for k, n in enumerate(range(2,8)):
        num('STYSNUM' if n < 5 else 'STGNUM', 115+(k%3)*12, 172+(k//3)*10, str(n))
    PATCH('STKEYS0', 239, 171); PATCH('STKEYS2', 239, 191)
    for y, have, mx in zip((173,179,185,191), (87,42,3,0), (200,50,50,300)):
        num('STYSNUM', 288, y, str(have)); num('STYSNUM', 314, y, str(mx))
def variant_d():
    g = grid(); top = (ROWS-2-67)//2
    view(g, top, 56)
    classic_bar()
    # 169 columns = 338 source pixels: the bar plus 9 mirrored pixels per side.
    def src(x, y):
        x -= 9
        if x < 0: x = (-x-1) % 4                 # repeat only the plain metal edge
        elif x > 319: x = 319-(x-320) % 4
        return FACE[(x, y)]
    for r in range(11):
        for c in range(COLS):
            px = [src(2*c+i%2, 168+min(31, 3*r+i//2)) for i in range(6)]
            mid = (min(map(lum,px))+max(map(lum,px)))/2
            hi = [i for i in range(6) if lum(px[i]) > mid]
            lo = [px[i] for i in range(6) if i not in hi]
            m = sum(1<<i for i in hi)
            ch = ' ' if m == 0 else '█' if m == 63 else '▌' if m == 21 else '▐' if m == 42 else chr(0x1FB00+m-1-(m>21)-(m>42))
            g[top+56+r][c] = (ch, mean([px[i] for i in hi]) if hi else WHITE, mean(lo) if lo else BLACK)
    info(g, '160x67'); return g

def dump(g, name):
    lines = []
    for row in g:
        out, last = '', None
        for ch, fg, bg in row:
            if (fg, bg) != last:
                out += '\x1b[38;2;%d;%d;%d;48;2;%d;%d;%dm' % (fg+bg); last = (fg, bg)
            out += ch
        lines.append(out+'\x1b[0m')
    open(f'{OUT}/{name}.ansi', 'w').write('\n'.join(lines))

for n, f in [('loom-doom-native-hud-a-dropin', variant_a), ('loom-doom-native-hud-b-deck', variant_b), ('loom-doom-native-hud-d-classic', variant_d), ]:
    dump(f(), n)
