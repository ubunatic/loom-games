import sys, re
def load(p):
    g=[]
    for line in open(p).read().rstrip('\n').split('\n'):
        row=[]; f=(255,255,255); b=(0,0,0)
        for esc,ch in re.findall(r'\x1b\[([0-9;]*)m|([^\x1b])', line):
            if ch:
                o=ord(ch)
                if ch==' ': m=0
                elif ch=='█': m=63
                elif ch=='▌': m=21
                elif ch=='▐': m=42
                else:
                    i=o-0x1FB00; m=i+1; m+= m>=21; m+= m>=42
                row.append([f if m>>k&1 else b for k in range(6)])
                continue
            n=[int(x or 0) for x in esc.split(';')]; k=0
            while k<len(n):
                if n[k] in (38,48) and n[k+1]==2:
                    c=tuple(n[k+2:k+5]); f,b=(c,b) if n[k]==38 else (f,c); k+=5
                else:
                    if n[k]==0: f,b=(255,255,255),(0,0,0)
                    k+=1
        if row: g.append(row)
    return g
grids={a:load(a) for a in sys.argv[1:]}
ref=list(grids)[-1]
for n,g in grids.items():
    size=(len(g[0]),len(g))
    diff=sum(1 for r,s in zip(g,grids[ref]) for c,d in zip(r,s) if max(abs(x-y) for p,q in zip(c,d) for x,y in zip(p,q))>24)
    print(n.split('/')[-1],size,'cells visibly differing from',ref.split('/')[-1],':',diff)
