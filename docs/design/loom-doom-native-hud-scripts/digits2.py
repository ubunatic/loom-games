# Digit shapes (13x15 subpixels in a 7x6 cell box, incl. 1 column and row for the shadow),
# then tuned until no cell needs more than two colours.
import random, math
W,H = 14,18          # box in subpixels
def shape(t):
    r=t.split(); assert len(r)==15 and all(len(x)==13 for x in r), (len(r),[len(x) for x in r]); return r
S = {
'0':'''..#########.. .###########. ############# #####...##### #####...##### #####...##### #####...#####
 #####...##### #####...##### #####...##### #####...##### #####...##### ############# .###########. ..#########..''',
'1':'''...#######... .#########... ##########... ##########... ##########... ...#######... ...#######...
 ...#######... ...#######... ...#######... ...#######... ...#######... ...#######... ...#######... ...#######...''',
'2':'''###########.. ############. ############# ........##### ........##### ############# #############
 ############# ############# ############# #####........ #####........ ############# ############# #############''',
'3':'''###########.. ############. ############# ........##### ........##### ..########### ..###########
 ..########### ..########### ..########### ........##### ........##### ############# ############. ###########..''',
'4':'''#####...##### #####...##### #####...##### #####...##### #####...##### ############# #############
 ############# ############# ############# ........##### ........##### ........##### ........##### ........#####''',
'5':'''############# ############# ############# #####........ #####........ ###########.. ############.
 ############# ############# ############# ........##### ........##### ############# ############. ###########..''',
'6':'''..########### .############ ############# #####........ #####........ ###########.. ############.
 ############# ############# ############# #####...##### #####...##### ############# .###########. ..#########..''',
'7':'''############# ############# ############# ........##### ........##### ........##### .......#####.
 .......#####. ......#####.. ......#####.. .....#####... .....#####... .....#####... .....#####... .....#####...''',
'8':'''..#########.. .###########. ############# #####...##### #####...##### .###########. .###########.
 ############# ############# ############# #####...##### #####...##### ############# .###########. ..#########..''',
'9':'''..#########.. .###########. ############# #####...##### #####...##### ############# #############
 .############ ..########### ..########### ........##### ........##### ############# ############. ###########..''',
'%':'''.###.....#### #####....#### #####...##### #####...####. .###...#####. .......####.. ......#####..
 .....#####... ....#####.... ....####..... ...#####..... ..#####..###. .#####..##### .####...##### ####.....###.''',
}
S={k:shape(v) for k,v in S.items()}
def outside(m):      # pixels reachable from the box border: counters get no shadow
    seen=set(); todo=[(x,y) for x in range(-1,W+1) for y in (-1,H)]+[(x,y) for x in (-1,W) for y in range(H)]
    while todo:
        x,y=todo.pop()
        if (x,y) in seen or not(-1<=x<=W and -1<=y<=H) or (x,y) in m: continue
        seen.add((x,y)); todo+=[(x+1,y),(x-1,y),(x,y+1),(x,y-1)]
    return seen
def paint(m, out):   # colour class per subpixel: . background, s shadow, F frame, R fill
    def col(x,y):
        if (x,y) in m:
            return 'F' if any((x+a,y+b) not in m for a in (-1,0,1) for b in (-1,0,1)) else 'R'
        return 's' if (x-1,y-1) in m and (x,y) in out else '.'
    return col
def cell(col,c,r): return [col(2*c+i%2,3*r+i//2) for i in range(6)]
def excess(p):
    n=sorted((p.count(k) for k in set(p)),reverse=True); return 6-sum(n[:2])
def tune(key, rounds=3, steps=60000):
    want={(x,y) for y,l in enumerate(S[key]) for x,v in enumerate(l) if v=='#'}
    out=outside(want); goal=paint(want,out)
    target={(x,y):goal(x,y) for x in range(W) for y in range(H)}
    def cost(col,c,r):
        p=cell(col,c,r); v=0
        for i,k in enumerate(p):
            t=target[(2*c+i%2,3*r+i//2)]
            if k!=t: v+= 4 if (k in 'FR')!=(t in 'FR') else 1.5
        return v+40*excess(p)
    best=None
    for seed in range(rounds):
        rnd=random.Random(seed); m=set(want); col=paint(m,out)
        cc={(c,r):cost(col,c,r) for c in range(7) for r in range(6)}
        total=sum(cc.values())
        for n in range(steps):
            temp=12*(0.02**(n/steps))
            x,y=rnd.randrange(13),rnd.randrange(15)
            kind=rnd.random()
            flip={(x,y)} if kind<.6 else {(x,y),(min(12,x+1),y)} if kind<.8 else {(x,y),(x,min(14,y+1))}
            m^=flip
            dirty={(px//2,py//3) for X,Y in flip for px in range(max(0,X-1),min(W,X+3)) for py in range(max(0,Y-1),min(H,Y+3))}
            new={k:cost(col,*k) for k in dirty}
            d=sum(new[k]-cc[k] for k in dirty)
            if d<=0 or rnd.random()<math.exp(-d/temp): cc.update(new); total+=d
            else: m^=flip
            if best is None or total<best[0]: best=(total,set(m))
    col=paint(best[1],out)
    bad=sum(excess(cell(col,c,r)) for c in range(7) for r in range(6))
    changed=sum(col(x,y)!=target[(x,y)] for x in range(W) for y in range(H))
    return col,bad,changed
def char(m):
    return ' ' if m==0 else '█' if m==63 else '▌' if m==21 else '▐' if m==42 else chr(0x1FB00+m-1-(m>21)-(m>42))
