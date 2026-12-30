import os, subprocess, zlib, struct
M='/tmp/loom-hud-mock/'; env={**os.environ,'COLORTERM':'truecolor'}
c={}; import sys; sys.argv=['x']; 
src=open(M+'cmp.py').read(); exec(src[:src.index("grids={")], c)
code=open(M+'compose.py').read()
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
chars='0123456789%'
alone={k: glyph(*render([(54,3,k)], M+'k.ansi'), 42, 3) for k in chars}
bad=[]
for a in chars:
    for b in chars:
        ns,g=render([(54,3,a+b)], M+'k.ansi')
        for k,x in ((a,30),(b,42)):
            if glyph(ns,g,x,3)!=alone[k]: bad.append(a+b+':'+k)
print('pairs tested', len(chars)**2, 'glyphs that changed', len(bad), bad[:8])
render([(54,3,'100%'),(108,3,'47'),(54,21,'200%'),(108,21,'369')], 'docs/design/loom-doom-native-hud-v9g-numbers.ansi')
