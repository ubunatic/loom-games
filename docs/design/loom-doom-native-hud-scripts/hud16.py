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
    def plate(x0, y0, w, h, floor=False):
        for i in range(w): ns['shade'](x0+i, y0, 55)
        for j in range(1, h):
            ns['shade'](x0, y0+j, 55); ns['shade'](x0+w-1, y0+j, -55)
        if floor:
            for i in range(1, w): ns['shade'](x0+i, y0+h-1, -55)
    at, x = {}, 0
    for k, w in widths:
        at[k] = (x, x+w)
        if k not in ('face','keys'): plate(x if x == 0 else x+1, 0, w-(x != 0), H)
        x += w
    nums = []
    for k, val, lab in (('ammo','42','AMMO'), ('health','64%','HEALTH'), ('armor','35%','ARMOR')):
        a, b = at[k]
        nums.append(((b-4) & ~1, 3, val)); label((a+b)//2, 18, lab)
    exec(D, {**ns, 'LAYOUT': nums, 'random': random})
    label(sum(at['arms'])//2, 18, 'ARMS')
    a, b = at['keys']
    for k, c in enumerate([(40,70,240),(240,205,30),(225,30,30)]):
        y = k*9; plate(a, y, b-a, 9, floor=k < 2)
        # the cells U+1FB26 U+1FB34 U+1FB34 U+1FB34, one flat metal tone behind each
        for n, mask in enumerate((40, 55, 55, 55)):
            sp = [(a+2+n*2+i, y+3+j, mask >> (j*2+i) & 1) for j in range(3) for i in range(2)]
            off = [ns['cv'][Y][X][0] for X, Y, on in sp if not on]
            v = round(sum(off)/len(off)) if off else 0
            lit = (255,250,210) if k == 1 else (255,224,90)
            for X, Y, on in sp: px(X, Y, c if on else ((v,v,v) if n == 0 else lit))
    a = at['table'][0] + 6
    for k, (n, v, m) in enumerate([('BULL',187,200),('SHEL',42,50),('RCKT',3,50),('CELL',300,600)]):
        y = 3+k*6
        small(a, y, n, ns['gray']); small(a+31-4*len(str(v)), y, str(v)); small(a+31, y, '/', ns['gray']); small(a+47-4*len(str(m)), y, str(m))
    if face in ('shrink','crop'):
        a, b = at['face']
        fw = 30 if face == 'shrink' else min(36, b-a)
        for y in range(H):
            for i in range(b-a): px(a+i, y, (20,20,20))
            for i in range(fw):
                if face == 'crop': c = FACE[(142+(36-fw)//2+i, 168+min(31, y+2))]
                else:          # area average of the 36x33 source
                    s = [FACE[(142+int((i+u/3)*36/fw), 168+min(31, int((y+v/3)*33/H)))] for u in range(3) for v in range(3)]
                    c = tuple(sum(k)//len(s) for k in zip(*s))
                px(a+(b-a-fw)//2+i, y, c)
    SM, cv, rnd = ns['SM'], ns['cv'], random.Random(5)
    ax = at['arms'][0] + 2
    for k, n in enumerate(range(2,8)):
        bx, by = ax+(k%3)*10, (k//3)*9
        for y in range(by, by+9):
            for i in range(8):
                v = 108 + rnd.randint(-11,11) - (60 if y == by+8 else 0)
                px(bx+i, y, (v,v,v))
        ink = {(bx+3+i, by+1+j) for j,r in enumerate(SM[str(n)]) for i,c in enumerate(r) if c == '#'}
        for X, Y in {(X//2*2, Y//3*3) for X,Y in ink}:
            face_px = [(X+i, Y+j) for i in range(2) for j in range(3) if (X+i, Y+j) not in ink]
            v = round(sum(cv[y][x][0] for x,y in face_px)/len(face_px))
            for x, y in face_px: px(x, y, (v,v,v))
        for X, Y in ink: px(X, Y, (255,224,70) if n <= 4 else (196,192,182))
    cells = cati(cv, W//2, 9)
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

build('v16', 'crop', [('ammo',42),('health',54),('arms',32),('face',32),('armor',54),('keys',12),('table',56)])
