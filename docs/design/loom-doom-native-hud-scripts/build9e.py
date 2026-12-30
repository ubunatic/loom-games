import sys, subprocess, zlib, struct, re
M='/tmp/loom-hud-mock/'; out='docs/design/loom-doom-native-hud-v9e-digits.ansi'
ns={}; exec(open(M+'sheet9e.py').read(), ns)
cv=ns['cv']
def ch(t,d): return struct.pack('>I',len(d))+t+d+struct.pack('>I',zlib.crc32(t+d))
open(M+'s9e.png','wb').write(b'\x89PNG\r\n\x1a\n'+ch(b'IHDR',struct.pack('>IIBBBBB',120,42,8,2,0,0,0))
  +ch(b'IDAT',zlib.compress(b''.join(b'\0'+bytes(v for p in r for v in p) for r in cv)))+ch(b'IEND',b''))
a=subprocess.run(['cati','-m','x','-W','60','-H','14','--aspect','pixel','--no-header',M+'s9e.png'],capture_output=True,env={**__import__('os').environ,'COLORTERM':'truecolor'},check=True).stdout.decode()
open(out,'w').write(a.replace('\x1b[2K','').replace('\r',''))
sys.argv=['cmp',out]; c={}; exec(open(M+'cmp.py').read(), c)
g=c['load'](out)
lost=extra=0
for y in range(42):
    for x in range(120):
        r,gr,_=g[y//3][x//2][y%3*2+x%2]
        red = r>100 and gr<40
        want=(x,y) in ns['fill']
        lost+= want and not red; extra+= red and not want
print('fill subpixels', len(ns['fill']), 'lost', lost, 'spilled', extra)
sh=ns['shadow']
print('shadow subpixels',len(sh),'shown light',sum(1 for x,y in sh if g[y//3][x//2][y%3*2+x%2][0]>62))
