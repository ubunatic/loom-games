# 9-row HUD variants, v9i digits, cells by cati
import sys, re, os, subprocess, zlib, struct, random
M='/tmp/loom-hud-mock/'
h = open(M+'hud9.py').read()
h = h[:h.index("def bar(vals=")]                      # canvas helpers, fonts, labels, face source
D = open(M+'compose_i.py').read(); D = D[D.index("F,L,R,B = "):]
for a, b in (('range(0, 42, 3)','range(0, H, 3)'),('range(0,120,2)','range(0,W,2)'),('range(0, 120, 2)','range(0, W, 2)'),
             ('range(42)','range(H)'),('range(120)','range(W)')): D = D.replace(a, b)

def cati(img, cols, rows):                            # pixel rows -> cells (ch, fg, bg)
    ch = lambda t,x: struct.pack('>I',len(x))+t+x+struct.pack('>I',zlib.crc32(t+x))
    open(M+'v13.png','wb').write(b'\x89PNG\r\n\x1a\n'+ch(b'IHDR',struct.pack('>IIBBBBB',len(img[0]),len(img),8,2,0,0,0))
        +ch(b'IDAT',zlib.compress(b''.join(b'\0'+bytes(v for p in r for v in p) for r in img)))+ch(b'IEND',b''))
    a = subprocess.run(['cati','-m','x','-W',str(cols),'-H',str(rows),'--aspect','pixel','--no-header',M+'v13.png'],
        capture_output=True, env={**os.environ,'COLORTERM':'truecolor'}, check=True).stdout.decode()
    out = []
    for line in [r for r in a.replace('\x1b[2K','').replace('\r','').split('\n') if r]:
        fg, bg, row = (255,255,255), (0,0,0), []
        for esc, s in re.findall(r'\x1b\[([0-9;]*)m|([^\x1b])', line):
            if s: row.append((s, fg, bg)); continue
            n = [int(v or 0) for v in esc.split(';')]
            if n == [0]: fg, bg = (255,255,255), (0,0,0)
            elif n[0] == 38: fg = tuple(n[2:5])
            elif n[0] == 48: bg = tuple(n[2:5])
        assert len(row) == cols; out.append(row)
    assert len(out) == rows
    return out

def build(name, face, widths):
    W = sum(w for _, w in widths); H = 27
    sys.argv = ['hud', M+'unused']
    ns = {}
    exec(h.replace("W, H, O = 338, 33, 9", f"W, H, O = {W}, {H}, 0"), ns)
    px, bevel, label, small, clamp, FACE = (ns[k] for k in ('px','bevel','label','small','clamp','FACE'))
    at, x = {}, 0
    for k, w in widths:
        at[k] = (x, x+w)
        if k != 'face': bevel(x if x == 0 else x+1, 0, w-(x != 0), H)
        x += w
    nums = []
    for k, val, lab in (('ammo','42','AMMO'), ('health','64%','HEALTH'), ('armor','35%','ARMOR')):
        a, b = at[k]
        nums.append(((b-4) & ~1, 3, val)); label((a+b)//2, 18, lab)
    exec(D, {**ns, 'LAYOUT': nums, 'random': random})
    label(sum(at['arms'])//2, 18, 'ARMS')
    a, b = at['keys']
    for k, (c, have) in enumerate(zip([(30,50,235),(240,205,30),(225,25,25)], (True,False,True))):
        y = k*9; bevel(a, y, 13, 9)
        if have:
            for j in range(5):
                for i in range(7): px(a+3+i, y+2+j, tuple(clamp(v*(1.25 if j==0 else 1)) for v in c))
            for i in (3,5): px(a+3+i, y+4, (15,15,25))
    a = at['table'][0] + 4
    for k, (n, v, m) in enumerate([('BULL',87,200),('SHEL',42,50),('RCKT',3,50),('CELL',0,300)]):
        y = 3+k*6
        small(a, y, n, ns['gray']); small(a+33-4*len(str(v)), y, str(v)); small(a+35, y, '/', ns['gray']); small(a+55-4*len(str(m)), y, str(m))
    if face in ('shrink','crop'):
        a, b = at['face']
        fw = 30 if face == 'shrink' else 36
        for y in range(H):
            for i in range(b-a): px(a+i, y, (20,20,20))
            for i in range(fw):
                if face == 'crop': c = FACE[(142+i, 168+min(31, y+2))]
                else:          # area average of the 36x33 source
                    s = [FACE[(142+int((i+u/3)*36/fw), 168+min(31, int((y+v/3)*33/H)))] for u in range(3) for v in range(3)]
                    c = tuple(sum(k)//len(s) for k in zip(*s))
                px(a+(b-a-fw)//2+i, y, c)
    cells = cati(ns['cv'], W//2, 9)
    # arms buttons: hand-picked cells, 5x3; face colour and ink only, dark lip below
    a = at['arms'][0]//2 + 2
    SM, sext = ns['SM'], lambda bits: (lambda m: ' ' if m == 0 else '█' if m == 63 else '▌' if m == 21 else '▐' if m == 42 else chr(0x1FB00+m-1-(m>21)-(m>42)))(sum(1<<i for i,on in enumerate(bits) if on))
    for k, n in enumerate(range(2,8)):
        bx, by = a+(k%3)*6, (k//3)*3
        L, F, Dk = (194,194,194), (102,102,102), (38,38,38)
        ink = (255,224,70) if n <= 4 else (190,186,176)
        for r in range(2):
            cells[by+r][bx] = (' ', F, F); cells[by+r][bx+4] = (' ', F, F)
            for c in range(3):
                bits = [0 <= 2*c+i%2-1 < 3 and 0 <= 3*r+i//2-1 < 5 and SM[str(n)][3*r+i//2-1][2*c+i%2-1] == '#' for i in range(6)]
                cells[by+r][bx+1+c] = (sext(bits), ink, F)
        for c in range(5): cells[by+2][bx+c] = (sext([0,0,0,0,1,1]), Dk, F)
    # screen: 12 rows of game view, the bar centred below it, the status line
    VIEW = 12
    g = ns['grid'](); ns['view'](g, 0, 58); ns['info'](g, '160x67')
    scr = g[58-VIEW-9:58-9] + [[(' ',(0,0,0),(0,0,0))]*169 for _ in range(9)] + g[79:81]
    off = (169 - W//2)//2
    for r in range(9):
        side = g[58-9+r][:]
        side[off:off+W//2] = cells[r]
        scr[VIEW+r] = side
    if face == 'outside':
        img = [[FACE[(142+i, 168+min(31,y))] for i in range(36)] for y in range(33)]
        for r, row in enumerate(cati(img, 18, 11)): scr[VIEW-11+r][2:20] = row
    out = []
    for row in scr:
        s, last = '', None
        for ch, fg, bg in row:
            if (fg,bg) != last: s += '\x1b[38;2;%d;%d;%d;48;2;%d;%d;%dm' % (fg+bg); last = (fg,bg)
            s += ch
        assert len(row) == 169
        out.append(s+'\x1b[0m')
    open(f'docs/design/loom-doom-native-hud-{name}.ansi','w').write('\n'.join(out))
    print(name, 'bar', W//2, 'x 9 cells')

build('v13a', 'shrink',  [('ammo',56),('health',56),('arms',38),('face',38),('armor',58),('keys',14),('table',78)])
build('v13b', 'crop',    [('ammo',44),('health',54),('arms',38),('face',38),('armor',54),('keys',14),('table',62)])
build('v13c', 'outside', [('ammo',44),('health',54),('arms',38),('armor',54),('keys',14),('table',62)])
