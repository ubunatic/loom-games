src = open('/tmp/loom-hud-mock/gen.py').read()
exec(src[:src.index("\ndef dump(g, name):")].replace('OUT = sys.argv[1]', ''))
import statistics
# plain metal patches of STBAR: left of the ammo digits, between digits and labels, right edge
for name, x0, x1, y0, y1 in [('ammo left',2,14,3,20), ('health left',50,56,3,20), ('armor left',181,187,3,20), ('keys col',238,248,172-168,190-168)]:
    px = [FACE[(x, 168+y)] for x in range(x0,x1) for y in range(y0,y1)]
    l = [sum(p)/3 for p in px]
    print(name, 'mean', tuple(sum(c)//len(px) for c in zip(*px)), 'stdev', round(statistics.pstdev(l),1))
