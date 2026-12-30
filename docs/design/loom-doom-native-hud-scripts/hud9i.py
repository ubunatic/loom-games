# full HUD: the v9 layout with the v9i digits, converted to cells by cati
import sys, re, os, subprocess, zlib, struct
M='/tmp/loom-hud-mock/'
h = open(M+'hud9.py').read()
h = h[:h.index("# unreduced pixel design")]
h = h.replace("    bignum(O+44, 3, str(ammo)); bignum(O+102, 3, f'{hp}%'); bignum(O+232, 3, f'{armor}%')\n",
              "    digits([(52,3,str(ammo)), (110,3,f'{hp}%'), (240,3,f'{armor}%')])\n")
d = open(M+'compose_i.py').read()
d = d[d.index("F,L,R,B = "):]                 # glyphs, frame, shadow and bevel rules
for a, b in (('range(0, 42, 3)','range(0, H, 3)'), ('range(0,120,2)','range(0,W,2)'), ('range(0, 120, 2)','range(0, W, 2)'),
             ('range(42)','range(H)'), ('range(120)','range(W)')):
    d = d.replace(a, b)
h = h.replace("def bar(vals=", "def digits(layout):\n    exec(DIGITS, globals(), {}) if False else exec(DIGITS, {**globals(), 'LAYOUT': layout})\ndef bar(vals=")
h = h.replace("def cells(g, top):", "def _unused(g, top):").replace("\nbar(); face_slot()\n", """
def cells(g, top):
    ch = lambda t,x: struct.pack('>I',len(x))+t+x+struct.pack('>I',zlib.crc32(t+x))
    open(M+'bar.png','wb').write(b'\\x89PNG\\r\\n\\x1a\\n'+ch(b'IHDR',struct.pack('>IIBBBBB',W,H,8,2,0,0,0))
        +ch(b'IDAT',zlib.compress(b''.join(b'\\0'+bytes(v for p in r for v in p) for r in cv)))+ch(b'IEND',b''))
    a = subprocess.run(['cati','-m','x','-W',str(COLS),'-H','11','--aspect','pixel','--no-header',M+'bar.png'],
        capture_output=True, env={**os.environ,'COLORTERM':'truecolor'}, check=True).stdout.decode()
    rows = [r for r in a.replace('\\x1b[2K','').replace('\\r','').split('\\n') if r]
    assert len(rows) == 11
    for r, line in enumerate(rows):
        fg, bg, c = WHITE, BLACK, 0
        for esc, s in re.findall(r'\\x1b\\[([0-9;]*)m|([^\\x1b])', line):
            if s: g[top+r][c] = (s, fg, bg); c += 1; continue
            n = [int(v or 0) for v in esc.split(';')]
            if n == [0]: fg, bg = WHITE, BLACK
            elif n[0] == 38: fg = tuple(n[2:5])
            elif n[0] == 48: bg = tuple(n[2:5])
        assert c == COLS, c
bar(); face_slot()
""")
sys.argv = ['hud', 'docs/design/loom-doom-native-hud-v9i.ansi']
exec(h, {'DIGITS': d, 'M': M, 're': re, 'os': os, 'subprocess': subprocess, 'zlib': zlib, 'struct': struct, 'sys': sys})
