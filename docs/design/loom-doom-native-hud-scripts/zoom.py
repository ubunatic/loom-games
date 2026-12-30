import struct, zlib, collections
src = open('/tmp/loom-hud-mock/gen.py').read()
exec(src[:src.index("\ndef dump(g, name):")].replace('OUT = sys.argv[1]', ''))
classic = dict(FACE); 
num = '64'
x = 46
for ch in num:
    PATCH('STTNUM'+ch, x, 171); x += 14
PATCH('STTPRCNT', x, 171)
S = 16
img = []
for y in range(169, 190):
    line = b''.join(bytes(FACE[(X, y)])*S for X in range(44, 104))
    img += [line]*S
def chunk(t,d):return struct.pack('>I',len(d))+t+d+struct.pack('>I',zlib.crc32(t+d))
open('zoom.png','wb').write(b'\x89PNG\r\n\x1a\n'+chunk(b'IHDR',struct.pack('>IIBBBBB',60*S,len(img),8,2,0,0,0))+chunk(b'IDAT',zlib.compress(b''.join(b'\0'+l for l in img)))+chunk(b'IEND',b''))
# every colour in the 6 glyph, by role
pal = [tuple(LUMPS['PLAYPAL'][i*3:i*3+3]) for i in range(256)]
b = LUMPS['STTNUM6']; w,h,lo,to = struct.unpack_from('<hhhh', b); g = {}
for col in range(w):
    q = struct.unpack_from('<i', b, 8+4*col)[0]
    while b[q] != 255:
        top, ln = b[q], b[q+1]
        for k in range(ln): g[(col, top+k)] = pal[b[q+3+k]]
        q += ln+4
print(w, h)
keys = {}
for y in range(h):
    row = ''
    for x in range(w):
        c = g.get((x,y))
        if c is None: row += '.'; continue
        keys.setdefault(c, 'abcdefghijklmnopqrstuvwxyz'[len(keys)%26])
        row += keys[c]
    print(row)
print({v: k for k, v in keys.items()})
