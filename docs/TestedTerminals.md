# Doom in tested terminals

The project owner reports `loom-doom` tested and playable in these terminals.
The list records terminal names only; per-terminal versions, glyph modes,
truecolor behavior, frame rates, and test dates were not recorded.

| Terminal | Status | Real key-up in terminal mode |
|---|---|---|
| Tilix | Tested and playable | No (75 ms bounded tap fallback) |
| Foot | Tested and playable | Yes (Kitty keyboard protocol) |
| Kitty | Tested and playable | Yes (Kitty keyboard protocol) |
| Ptyxis | Tested and playable | No (75 ms bounded tap fallback) |
| CRT | Tested and playable | No (75 ms bounded tap fallback) |
| xfce4-terminal | Tested and playable | No (75 ms bounded tap fallback) |
| Alacritty | Tested and playable | Yes (Kitty keyboard protocol) |

Key-up support was reported by the owner on 2026-10-05 (issue 065). A terminal that sends no
release reports cannot reveal whether another keydown is autorepeat or a new press. Loom therefore
turns each legacy press into a bounded 75 ms tap. Repeat reports are forwarded without extending
that deadline, so they cannot safely represent a continuous physical hold. Use `--mode capture`
for true key-up and continuous holds.

This compatibility report does not mean every terminal is supported. Doom game
data is not included; use a legally obtained IWAD. Chocolate Doom is GPL
licensed.

## Over SSH

Only terminals with the Kitty keyboard protocol are supported over SSH (owner decision). Owner
check of 2026-12-28; versions were not recorded.

| Terminal | Keyboard | Mouse lock |
|---|---|---|
| Alacritty | Works | Works with waypipe (`waypipe ssh -t user@host`, Linux Wayland laptop, capture mode) |

Terminal-mode mouse over SSH without waypipe was not part of this check. See
[LoomDoom](LoomDoom.md) (Playing over SSH).

## Issue #066 terminal mouse spot checks

Owner-reported on 2026-10-06; terminal versions were unavailable.

| Terminal | Click to grab | `m` toggle | `Ctrl+G` | Pointer while grabbed |
|---|---|---|---|---|
| Foot | Did not grab | Grabbed | Released; second press did not regrab | Visible |
| Kitty | Did not grab | Grabbed | Released; second press did not regrab | Visible |
| Alacritty | Not checked | Not checked | Not checked | Not checked |

These checks exposed a renderer bug: glyph mode was used where input mode should be
checked. Terminal grabs now request the documented OSC 22 `default` pointer shape and
pop it on release, focus loss, or shutdown, restoring the prior shape on terminals that
support OSC 22. The owner should retest pointer shape behavior in each terminal. The
pointer may remain visible: the documented shape list has no hidden shape, and no
undocumented value is sent. Visibility remains unresolved. [Kitty's OSC 22 pointer
shape list](https://sw.kovidgoyal.net/kitty/pointer-shapes/) and [Foot's supported
OSCs](https://github.com/DanteAlighierin/foot) document shape support, not a hidden
cursor value; their hide-while-typing settings, and [Alacritty's equivalent](https://alacritty.org/config-alacritty.html), do not establish mouse-only hiding.
