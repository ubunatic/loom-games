M='/tmp/loom-hud-mock/'
ns={}; exec(open(M+'sheet9c.py').read(), ns)
for y in range(22,36):
    print(y, ''.join('#' if (x,y) in ns['fill'] else 'f' if (x,y) in ns['frame'] else 's' if (x,y) in ns['shadow'] else '.' for x in range(44,72)))
