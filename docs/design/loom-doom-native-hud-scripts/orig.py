# Original status bar composed from the WAD, as a raw 320x200 RGBA frame.
import sys, struct, os, zlib
src = open('/tmp/loom-hud-mock/gen.py').read()
exec(src[:src.index("\ndef dump(g, name):")])
AMMO, HP, ARMOR = 42, 64, 35
classic_bar()
open(sys.argv[1], 'wb').write(b''.join(bytes(FACE[(x, y)] if y >= 168 else (0,0,0)) + b'\xff' for y in range(200) for x in range(320)))
