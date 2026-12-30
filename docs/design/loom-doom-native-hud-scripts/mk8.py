s = open('/tmp/loom-hud-mock/hud7b.py').read()
a = s.index("def bignum(right, y, text):"); z = s.index("# bevelled metal letters")
new = '''def bignum(right, y, text):
    # original layering: red fill lit from the upper left, 1px dark red frame, gray shadow
    grain = random.Random(3)
    y += 1
    for ch in reversed(text):
        right -= 14
        fill = {(2*i+a, 2*j+b) for j, r in enumerate(BIG[ch]) for i, c in enumerate(r) if c == '#'
                for a in range(2) for b in range(2)}
        frame = {(i+a, j+b) for i, j in fill for a in (-1,0,1) for b in (-1,0,1)} - fill
        for i, j in {(i+a, j+a) for i, j in fill|frame for a in (1,2)} - fill - frame:
            shade(right+i, y+j, -34)
        for i, j in frame: px(right+i, y+j, (67,0,0))
        for i, j in sorted(fill):
            px(right+i, y+j, (max(103, min(215, 208-5*j-3*i+grain.randint(-12,12))), 0, 0))
'''
s = s[:a] + new + s[z:]
assert s.count("bignum(O+233") == 1
s = s.replace("bignum(O+233", "bignum(O+232")
s = s.replace("# preview image of the bar", """# unreduced pixel design, for checking what the cells lose
S = 6
big_ = [b''.join(bytes(c)*S for c in row) for row in cv for _ in range(S)]
def _ch(t,d): return struct.pack('>I',len(d))+t+d+struct.pack('>I',zlib.crc32(t+d))
open(sys.argv[2]+'.design.png','wb').write(b'\\x89PNG\\r\\n\\x1a\\n'+_ch(b'IHDR',struct.pack('>IIBBBBB',W*S,len(big_),8,2,0,0,0))+_ch(b'IDAT',zlib.compress(b''.join(b'\\0'+x for x in big_)))+_ch(b'IEND',b''))
# preview image of the bar""")
open('/tmp/loom-hud-mock/hud8.py', 'w').write(s)
