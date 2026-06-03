# Game assets

Drop replacement sprite/audio files into this directory. The GamePage loader
(`src/pages/Game/sprites.ts`) discovers them via Vite's `import.meta.glob`
at build time. If files are missing, the renderer falls back gracefully (see
"Fallback behavior" below) and never crashes.

## Sprites — folder per action, multiple frames each

Each character has one folder per action, and **every PNG inside that folder is
one animation frame**. The renderer cycles through the frames in numeric
filename order. Drop in more frames and they're picked up at the next build —
no code change.

```
src/assets/game/
├── player/
│   ├── idle/        0.png 1.png 2.png …   (loops forever)
│   ├── walk/        0.png 1.png 2.png …   (loops while moving)
│   ├── jump/        0.png 1.png …         (loops while airborne)
│   ├── low-kick/    0.png 1.png …         (plays once, holds last frame)
│   └── front-kick/  0.png 1.png …         (plays once, holds last frame)
├── enemy/
│   ├── idle/        0.png 1.png …
│   ├── walk/        0.png 1.png …
│   ├── jump/        0.png 1.png …
│   ├── low-kick/    0.png 1.png …
│   └── front-kick/  0.png 1.png …
├── background.jpg
├── waiting.mp3   music.mp3   victory.mp3   lose.mp3
```

### Rules for frames

- **Filenames**: use `0.png`, `1.png`, `2.png`, … Frames are sorted by their
  numeric value, so `2.png` correctly comes before `10.png`. Non-numeric names
  (e.g. a single `idle.png`) still work — they're sorted alphabetically after
  the numbered ones.
- **Folder names are exact** (case-sensitive, kebab-case):
  `idle`, `walk`, `jump`, `low-kick`, `front-kick`.
- **Format**: transparent-background PNG. Pixel-art is recommended — the canvas
  draws sprites with `imageSmoothingEnabled = false` (nearest-neighbor), so
  enlarged pixel sprites stay crisp instead of blurry.
- **Cell size**: any size works. The renderer scales each frame to the on-canvas
  draw box. Keep all frames of one action the same dimensions so the animation
  doesn't jitter. ~64×96 px (portrait) reads well.
- Applies to **both** `player/` and `enemy/`.

### Sprite size on canvas

Sprites render larger than the (server-authoritative) collision box. The art is
drawn `SPRITE_SCALE`× the body size — see `SPRITE_SCALE` in
`src/pages/Game/GamePage.tsx` (default `1.9`) — centered horizontally on the
body and anchored at the feet. Increasing `SPRITE_SCALE` makes the characters
bigger without touching collisions, hitboxes, movement, or facing.

### Animation timing

Per-action frame duration and loop/one-shot behavior live in `FRAME_MS` and
`LOOP` in `src/pages/Game/sprites.ts`. Idle/walk/jump loop; the two kicks play
once and hold their last frame until the action changes.

### Fallback behavior (no crashes)

For any action, if its folder is empty the renderer falls back in order:
1. play the **idle** animation instead, else
2. show the **first available frame** of any action, else
3. draw the **procedural placeholder** stick-figure (the original behavior).

So a character with art in only some folders still renders, and a character
with no art at all still animates as a placeholder.

## Audio slots

`waiting.mp3` (lobby, looped), `music.mp3` (match, looped), `victory.mp3`
(win sting — plays the 00:37→00:53 segment once), `lose.mp3` (lose sting).
Volume is capped at 0.15 on the client. Missing files are simply silent.
See `src/pages/Game/useGameAudio.ts`.
