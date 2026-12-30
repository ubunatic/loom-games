import os, struct, zlib
d = open(os.path.expanduser('~/.local/share/games/doom/doom1.wad'),'rb').read()
n, off = struct.unpack('<ii', d[4:12]); L = {}
for i in range(n):
    p, s = struct.unpack('<ii', d[off+16*i:off+16*i+8]); L[d[off+16*i+8:off+16*i+16].rstrip(b'\0').decode()] = d[p:p+s]
pal = L['PLAYPAL']
W, H = 3*16, 18; img = [[(82,82,82)]*W for _ in range(H)]
for k, name in enumerate(('STTNUM0','STTNUM2','STTNUM8')):
    q = L[name]; w, h = struct.unpack('<hh', q[:4])
    for x in range(w):
        o = struct.unpack('<i', q[8+4*x:12+4*x])[0]
        while q[o] != 255:
            top, ln = q[o], q[o+1]
            for i in range(ln):
                c = q[o+3+i]; img[top+i+1][16*k+x+1] = tuple(pal[3*c:3*c+3])
            o += ln+4
print('STTNUM0 red channel (g,b>10 marked *):')
for r in img: print(' '.join('%3d%s' % (c[0], '*' if c[1] > 10 else ' ') for c in r[:16]))
S = 16
big = [b''.join(bytes(c)*S for c in r) for r in img for _ in range(S)]
ch = lambda t,x: struct.pack('>I',len(x))+t+x+struct.pack('>I',zlib.crc32(t+x))
open('/tmp/loom-hud-mock/stt.png','wb').write(b'\x89PNG\r\n\x1a\n'+ch(b'IHDR',struct.pack('>IIBBBBB',W*S,H*S,8,2,0,0,0))+ch(b'IDAT',zlib.compress(b''.join(b'\0'+x for x in big)))+ch(b'IEND',b''))
