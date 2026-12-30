import sys
sys.path.insert(0, '/tmp/loom-hud-mock')
exec(open('/tmp/loom-hud-mock/keys.py').read().split("box = ")[0])
exec("def esc" + open('/tmp/loom-hud-mock/keys.py').read().split("def esc")[1].split("def text")[0])
COL = [(40,70,240), (240,205,30), (225,30,30)]
LIT = [(255,224,90), (255,250,210), (255,224,90)]
p = 'docs/design/loom-doom-native-hud-v17.ansi'
lines = open(p).read().split('\n')
for k in range(3):
    n = 13 + k*3
    row = parse(lines[n])
    ch, fg, bg = row[122]
    assert COL[k] in (fg, bg), (n, ch, fg, bg)
    row[122] = ('\U0001FB26', COL[k], bg if fg == COL[k] else fg)
    row[123] = ('⁝', LIT[k], COL[k])
    row[124] = ('≡', LIT[k], COL[k])
    lines[n] = esc(row)
open(p, 'w').write('\n'.join(lines))
