import sys, json
s=open('/tmp/loom-hud-mock/hud11.py').read()
a=s.index("exec(open('/tmp/loom-hud-mock/glyphs.py').read())"); z=s.index("def on_bar(c, r, ch, fg, bg)")
new='''T = json.load(open('/tmp/loom-hud-mock/glyphs12.json'))
BG = (82,82,82)
def number(put, right, row, text):   # right: first cell column after the number
    for n, ch in enumerate(text):
        x = right - 7*(len(text)-n)
        for r, line in enumerate(T[ch]):
            for c, (a, b, sym) in enumerate(line):
                rgb = {'.': BG, 's': (44,44,44), 'F': (67,0,0), 'R': (max(105, 205-18*r-7*c), 0, 0)}
                put(x+c, row+r, sym, rgb[b], rgb[a])
'''
s=s[:a]+new+s[z:]
s=s.replace("sheet = [[(' ', WHITE, BG)]*83", "sheet = [[(' ', WHITE, BG)]*83",1)
open('/tmp/loom-hud-mock/hud12.py','w').write('import json\n'+s)
