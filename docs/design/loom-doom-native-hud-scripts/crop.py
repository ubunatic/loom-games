import struct, zlib, sys
def read(p):
    d=open(p,'rb').read(); w,h=struct.unpack('>II',d[16:24]); i=8; z=b''
    while i<len(d):
        n=struct.unpack('>I',d[i:i+4])[0]
        if d[i+4:i+8]==b'IDAT': z+=d[i+8:i+8+n]
        i+=12+n
    r=zlib.decompress(z); return [r[y*(w*3+1)+1:(y+1)*(w*3+1)] for y in range(h)]
def chunk(t,d):return struct.pack('>I',len(d))+t+d+struct.pack('>I',zlib.crc32(t+d))
img=read(sys.argv[1]); S=4
# health number, 4x larger
out=[]
for row in img[:76]:
    line=b''.join(row[x*3:x*3+3]*S for x in range(268,448))
    out+=[line]*S
open(sys.argv[2],'wb').write(b'\x89PNG\r\n\x1a\n'+chunk(b'IHDR',struct.pack('>IIBBBBB',len(out[0])//3,len(out),8,2,0,0,0))+chunk(b'IDAT',zlib.compress(b''.join(b'\0'+x for x in out)))+chunk(b'IEND',b''))
