# 13x15 digit shapes. Horizontal bars sit on fixed rows so that no edge splits a cell:
# top 0-2, gap 3-4, middle 5-8, gap 9-10, bottom 11-14. Stems are 5 wide.
import json
def rows(*spec):
    r=[line for line,n in spec for _ in range(n)]
    assert len(r)==15 and all(len(x)==13 for x in r), (len(r),[len(x) for x in r])
    return r
F='#############'; BOTH='#####...#####'; L='#####........'; R='........#####'
TOP=[('..#########..',1),('.###########.',1),(F,1)]; TOPF=[(F,3)]
BOT=[(F,2),('.###########.',1),('..#########..',1)]; BOTF=[(F,4)]
S={
'0':rows(*TOP,(BOTH,8),*BOT),
'1':rows(('...#######...',1),('.#########...',1),('##########...',3),('...#######...',6),(F,4)),
'2':rows(('###########..',1),('############.',1),(F,1),(R,2),('.############',1),(F,2),('############.',1),(L,2),*BOTF),
'3':rows(('###########..',1),('############.',1),(F,1),(R,2),('..###########',1),('..##########.',2),('..###########',1),(R,2),(F,2),('############.',1),('###########..',1)),
'4':rows((BOTH,5),(F,3),('.############',1),(R,6)),
'5':rows(*TOPF,(L,2),('###########..',1),('############.',1),(F,2),(R,2),(F,2),('############.',1),('###########..',1)),
'6':rows(('..###########',1),('.############',1),(F,1),(L,2),('###########..',1),('############.',1),(F,2),(BOTH,2),*BOT),
'7':rows(*TOPF,(R,2),('.......#####.',3),('......#####..',3),('.....#####...',4)),
'8':rows(*TOP,(BOTH,2),('.###########.',1),('..#########..',2),('.###########.',1),(BOTH,2),*BOT),
'9':rows(*TOP,(BOTH,2),(F,2),('.############',1),('..###########',1),(R,2),(F,2),('############.',1),('###########..',1)),
}
# %: the slash moves two columns per cell row; both dots cover whole cells
pc=[]
for y in range(15):
    line=['.']*13
    x0=8-2*(y//3)
    for x in range(x0,x0+5): line[x]='#'
    if y<6: line[0:4]='####'
    if y>=9: line[9:13]='####'
    pc.append(''.join(line))
S['%']=pc
def char(m):
    return ' ' if m==0 else '█' if m==63 else '▌' if m==21 else '▐' if m==42 else chr(0x1FB00+m-1-(m>21)-(m>42))
table={}
for k,d in S.items():
    m={(x,y) for y,l in enumerate(d) for x,v in enumerate(l) if v=='#'}
    near=((0,1),(1,0),(0,-1),(-1,0)) if k=='%' else [(a,b) for a in (-1,0,1) for b in (-1,0,1)]
    def col(x,y):
        if (x,y) in m: return 'F' if any((x+a,y+b) not in m for a,b in near) else 'R'
        return 's' if (x-1,y-1) in m else '.'
    out=[]; lost=notch=0
    for r in range(6):
        row=[]
        for c in range(7):
            p=[col(2*c+i%2,3*r+i//2) for i in range(6)]
            if 'R' in p and ('s' in p or '.' in p):      # corner: the frame wins over the fill
                lost+=p.count('R'); p=['F' if v=='R' else v for v in p]
            if '.' in p and 's' in p:                    # one outside colour per cell
                if 'F' in p: notch+=p.count('.'); p=['s' if v=='.' else v for v in p]
            kinds=sorted(set(p),key='R.sF'.index); assert len(kinds)<=2,(k,r,c,p)
            a,b=kinds[0],kinds[-1]
            row.append((a,b,char(sum(1<<i for i in range(6) if p[i]==b) if a!=b else 0)))
        out.append(row)
    table[k]=out
    print(k,'fill lost at corners:',lost,' shadow widened:',notch)
json.dump(table,open('/tmp/loom-hud-mock/glyphs12.json','w'))
