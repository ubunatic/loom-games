# ansi2png.py FILE.ansi OUT.png [scale] [first:last row] [first:last col]
# Draws truecolor cells with block/sextant characters exactly; text shows as a dim box.
import sys, re, struct, zlib
def bit(ch,i,j):
    if ch==' ': return 0
    if ch=='█': return 1
    if ch=='▌': return i==0
    if ch=='▐': return i==1
    o=ord(ch)
    if 0x1FB00<=o<=0x1FB3B:
        m=o-0x1FB00+1; m+=m>=21; m+=m>=42; return m>>(i+2*j)&1
    return j==1
S=int(sys.argv[3]) if len(sys.argv)>3 else 6
span=lambda n: slice(*map(int,sys.argv[n].split(':'))) if len(sys.argv)>n else slice(None)
grid=[]
for line in open(sys.argv[1]).read().split('\n'):
    fg,bg,cells=(200,200,200),(0,0,0),[]
    for esc,ch in re.findall(r'\x1b\[([0-9;]*)m|(.)',line):
        if ch: cells.append((ch,fg,bg)); continue
        p=[int(v) for v in esc.split(';') if v]
        if p in([],[0]): fg,bg=(200,200,200),(0,0,0)
        while len(p)>=5:
            if p[0]==38: fg=tuple(p[2:5])
            if p[0]==48: bg=tuple(p[2:5])
            p=p[5:]
    grid.append(cells)
grid=[r[span(5)] for r in grid[span(4)]]
W=max(map(len,grid)); img=[]
for r in grid:
    r=r+[(' ',(0,0,0),(0,0,0))]*(W-len(r))
    for j in range(3):
        img+=[b''.join(bytes(f if bit(c,i,j) else b)*S for c,f,b in r for i in range(2))]*(S*4//3)
def chunk(t,d): return struct.pack('>I',len(d))+t+d+struct.pack('>I',zlib.crc32(t+d))
open(sys.argv[2],'wb').write(b'\x89PNG\r\n\x1a\n'+chunk(b'IHDR',struct.pack('>IIBBBBB',W*2*S,len(img),8,2,0,0,0))+chunk(b'IDAT',zlib.compress(b''.join(b'\0'+x for x in img)))+chunk(b'IEND',b''))
