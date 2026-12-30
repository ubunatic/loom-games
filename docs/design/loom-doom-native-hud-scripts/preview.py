import sys, re, struct, zlib
def bit(ch,i,j):
    if ch==' ':return 0
    if ch=='█':return 1
    if ch=='▌':return i==0
    if ch=='▐':return i==1
    m=ord(ch)-0x1FB00+1;m+=m>=21;m+=m>=42
    return m>>(i+2*j)&1
img=[];S=4
for line in open(sys.argv[1]).read().split('\n')[4:15]:
    fg=bg=(0,0,0);cells=[]
    for esc,ch in re.findall(r'\x1b\[([0-9;]*)m|(.)',line):
        if ch: cells.append((ch,fg,bg));continue
        p=[int(v) for v in esc.split(';') if v]
        if p in([],[0]): fg=bg=(0,0,0)
        while len(p)>=5:
            if p[0]==38:fg=tuple(p[2:5])
            if p[0]==48:bg=tuple(p[2:5])
            p=p[5:]
    for j in range(3):
        img+=[b''.join(bytes(f if bit(c,i,j) else b)*S for c,f,b in cells for i in range(2))]*S
def chunk(t,d):return struct.pack('>I',len(d))+t+d+struct.pack('>I',zlib.crc32(t+d))
open(sys.argv[2],'wb').write(b'\x89PNG\r\n\x1a\n'+chunk(b'IHDR',struct.pack('>IIBBBBB',len(img[0])//3,len(img),8,2,0,0,0))+chunk(b'IDAT',zlib.compress(b''.join(b'\0'+x for x in img)))+chunk(b'IEND',b''))
