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
