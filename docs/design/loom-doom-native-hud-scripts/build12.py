import sys, json
exec(open('/tmp/loom-hud-mock/digits2.py').read())
RGB={'.':(82,82,82),'s':(44,44,44),'F':(67,0,0)}
table={}
for k in S:
    col,bad,changed=tune(k)
    rows=[]
    for r in range(6):
        row=[]
        for c in range(7):
            p=cell(col,c,r); kinds=sorted(set(p),key=lambda t:'R.sF'.index(t))
            # two colours per cell: bg/fg pair and the sextant mask of the second
            a,b=kinds[0],kinds[-1]
            row.append((a,b,char(sum(1<<i for i in range(6) if p[i]==b) if a!=b else 0)))
        rows.append(row)
    table[k]=rows
    print(k,'cells over two colours:',bad,' subpixels changed from drawing:',changed, flush=True)
json.dump(table,open('/tmp/loom-hud-mock/glyphs12.json','w'))
