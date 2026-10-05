# Doom in tested terminals

The project owner reports `loom-doom` tested and playable in these terminals.
The list records terminal names only; per-terminal versions, glyph modes,
truecolor behavior, frame rates, and test dates were not recorded.

| Terminal | Status | Real key-up in terminal mode |
|---|---|---|
| Tilix | Tested and playable | No (75 ms synthetic release) |
| Foot | Tested and playable | Yes (Kitty keyboard protocol) |
| Kitty | Tested and playable | Yes (Kitty keyboard protocol) |
| Ptyxis | Tested and playable | No (75 ms synthetic release) |
| CRT | Tested and playable | No (75 ms synthetic release) |
| xfce4-terminal | Tested and playable | No (75 ms synthetic release) |
| Alacritty | Tested and playable | Yes (Kitty keyboard protocol) |

Key-up support was reported by the owner on 2026-10-05 (issue 065). Without it, holding a key
gives repeated short taps; `--mode capture` provides real key-up in every terminal.

This compatibility report does not mean every terminal is supported. Doom game
data is not included; use a legally obtained IWAD. Chocolate Doom is GPL
licensed.
