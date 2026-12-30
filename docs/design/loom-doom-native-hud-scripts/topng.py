import sys, zlib, struct
raw = open(sys.argv[1],'rb').read(); W,H = 120,42
def ch(t,d): return struct.pack('>I',len(d))+t+d+struct.pack('>I',zlib.crc32(t+d))
open(sys.argv[2],'wb').write(b'\x89PNG\r\n\x1a\n'+ch(b'IHDR',struct.pack('>IIBBBBB',W,H,8,6,0,0,0))
  +ch(b'IDAT',zlib.compress(b''.join(b'\0'+raw[4*W*y:4*W*(y+1)] for y in range(H))))+ch(b'IEND',b''))
