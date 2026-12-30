exec(open('/tmp/loom-hud-mock/cardq.py').read().split("COL = ")[0])
OLD = [(40,70,240), (240,205,30), (225,30,30)]
CARD = [(84,108,196), (184,152,52), (164,48,44)]     # muted blue, darker yellow, darker red
INK = [(196,210,248), (62,46,8), (236,196,184)]      # pale blue, dark brown, pale pink
lines = open('docs/design/loom-doom-native-hud-v17.ansi').read().split('\n')
for k in range(3):
    n = 13 + k*3
    row = parse(lines[n])
    ch, fg, bg = row[122]
    assert OLD[k] in (fg, bg)
    row[122] = (ch, CARD[k], bg if fg == OLD[k] else fg)
    for c in (123, 124): row[c] = (row[c][0], INK[k], CARD[k])
    a, b, d = esc(row[:123])[:-4], esc(row[123:125])[:-4], esc(row[125:])
    lines[n] = a + '\x1b[1m' + b + '\x1b[22m' + d
open('docs/design/loom-doom-native-hud-v18.ansi', 'w').write('\n'.join(lines))
