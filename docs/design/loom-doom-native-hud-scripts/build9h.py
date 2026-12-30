import os, subprocess, zlib, struct
M='/tmp/loom-hud-mock/'; env={**os.environ,'COLORTERM':'truecolor'}
c={}; import sys; sys.argv=['x']; 
src=open(M+'cmp.py').read(); exec(src[:src.index("grids={")], c)
code=open(M+'compose_h.py').read()
def ch(t,d): return struct.pack('>I',len(d))+t+d+struct.pack('>I',zlib.crc32(t+d))
def render(layout, out):
    ns={'LAYOUT':layout}; sys.argv=['x']; exec(code, ns)
    open(M+'k.png','wb').write(b'\x89PNG\r\n\x1a\n'+ch(b'IHDR',struct.pack('>IIBBBBB',120,42,8,2,0,0,0))
      +ch(b'IDAT',zlib.compress(b''.join(b'\0'+bytes(v for p in r for v in p) for r in ns['cv'])))+ch(b'IEND',b''))
    a=subprocess.run(['cati','-m','x','-W','60','-H','14','--aspect','pixel','--no-header',M+'k.png'],capture_output=True,env=env,check=True).stdout.decode()
    open(out,'w').write(a.replace('\x1b[2K','').replace('\r',''))
    return ns, c['load'](out)
def glyph(ns,g,x,y):   # rendered colours of one glyph's digit and frame subpixels
    return {(X-x,Y-y): g[Y//3][X//2][Y%3*2+X%2] for X in range(x,x+12) for Y in range(y,y+12) if (X,Y) in ns['fill'] or (X,Y) in ns['frame']}
for name, layout in (('digits', [(90,3,'01234'),(90,21,'56789'),(108,21,'%')]),
                     ('numbers', [(54,3,'100%'),(108,3,'47'),(54,21,'177%'),(108,21,'171')])):
    ns,g=render(layout, 'docs/design/loom-doom-native-hud-v9h-%s.ansi' % name)
    red=lambda x,y: (lambda p: p[0]>100 and p[1]<40)(g[y//3][x//2][y%3*2+x%2])
    print(name, 'fill lost', sum(not red(*p) for p in ns['fill']), 'spilled', sum(red(x,y) and (x,y) not in ns['fill'] for x in range(120) for y in range(42)))
