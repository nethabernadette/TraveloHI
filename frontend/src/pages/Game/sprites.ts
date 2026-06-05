// Sprite + audio loader for GamePage.
//
// ANIMATION MODEL — folder-per-action, multiple frames each.
// Each action is a folder under the character directory, and every PNG inside
// it is one animation frame. Frames are ordered by their numeric filename
// (0.png, 1.png, 2.png, …) and cycled by the renderer:
//
//   src/assets/game/player/idle/0.png, 1.png, 2.png …
//   src/assets/game/player/walk/0.png, 1.png …
//   src/assets/game/player/jump/…  low-kick/…  front-kick/…
//   src/assets/game/enemy/<same five folders>/…
//
// Drop more PNGs into a folder and they're picked up at the next build — no
// code change. Missing frames/folders degrade gracefully (see resolveFrame).
//
// Files are discovered at build time via Vite's import.meta.glob. The resolved
// entries look like { "../../assets/game/player/idle/0.png": "/assets/…hash.png" }
// — a string URL we feed straight to `new Image()`.

import type { ActionState } from "../../ws/game";

type SpriteUrlMap = Record<string, string>;

// IMPORTANT: `import.meta.glob(...)` MUST be called directly (not through a
// variable alias). Vite's build-time transformer only rewrites literal
// `import.meta.glob(...)` call sites into a static object; calling it via an
// aliased variable leaves a runtime `.glob()` access that does not exist in
// the production bundle (works in dev only). That mismatch produces a
// "glob is not a function" crash at module load → blank page. The
// `@ts-expect-error` lines suppress the missing-type complaint without
// breaking the static analysis Vite needs.

// One glob per character matches EVERY frame in EVERY action subfolder. The
// `*/*` means "<action-folder>/<frame-file>", so flat files directly under
// player/ are intentionally ignored — frames must live in an action folder.
// @ts-expect-error import.meta.glob is a Vite build-time API (no vite/client types).
const playerFrameUrls = import.meta.glob(
  "../../assets/game/player/*/*.{png,jpg,jpeg,webp,gif}",
  { eager: true, query: "?url", import: "default" },
) as SpriteUrlMap;
// @ts-expect-error import.meta.glob is a Vite build-time API.
const enemyFrameUrls = import.meta.glob(
  "../../assets/game/enemy/*/*.{png,jpg,jpeg,webp,gif}",
  { eager: true, query: "?url", import: "default" },
) as SpriteUrlMap;

// @ts-expect-error import.meta.glob is a Vite build-time API.
const backgroundUrls = import.meta.glob(
  "../../assets/game/background.{png,jpg,jpeg,webp}",
  { eager: true, query: "?url", import: "default" },
) as SpriteUrlMap;
// @ts-expect-error import.meta.glob is a Vite build-time API.
const musicUrls = import.meta.glob(
  "../../assets/game/music.{mp3,ogg,wav}",
  { eager: true, query: "?url", import: "default" },
) as SpriteUrlMap;
// State-specific audio tracks. Each is optional — a missing file resolves to
// null and that game state simply plays no audio.
// @ts-expect-error import.meta.glob is a Vite build-time API.
const waitingMusicUrls = import.meta.glob(
  "../../assets/game/waiting.{mp3,ogg,wav}",
  { eager: true, query: "?url", import: "default" },
) as SpriteUrlMap;
// @ts-expect-error import.meta.glob is a Vite build-time API.
const victoryMusicUrls = import.meta.glob(
  "../../assets/game/victory.{mp3,ogg,wav}",
  { eager: true, query: "?url", import: "default" },
) as SpriteUrlMap;
// @ts-expect-error import.meta.glob is a Vite build-time API.
const loseMusicUrls = import.meta.glob(
  "../../assets/game/lose.{mp3,ogg,wav}",
  { eager: true, query: "?url", import: "default" },
) as SpriteUrlMap;

// ---- Action model --------------------------------------------------------

// Animation keys (camelCase) ↔ on-disk folder names (kebab-case).
const ACTION_FOLDERS = {
  idle: "idle",
  walk: "walk",
  jump: "jump",
  lowKick: "low-kick",
  frontKick: "front-kick",
} as const;

export type AnimKey = keyof typeof ACTION_FOLDERS;
const ANIM_KEYS = Object.keys(ACTION_FOLDERS) as AnimKey[];

// Per-action playback config.
//   ms   — wall-clock duration of ONE frame (frame-rate independent).
//   loop — true: cycle forever (idle/walk/jump). false: play once then hold
//          the last frame until the action changes (kicks).
const FRAME_MS: Record<AnimKey, number> = {
  idle: 160,
  walk: 90,
  jump: 120,
  lowKick: 70,
  frontKick: 70,
};
const LOOP: Record<AnimKey, boolean> = {
  idle: true,
  walk: true,
  jump: true,
  lowKick: false,
  frontKick: false,
};

// All frames for one character, grouped by action and ordered for playback.
export type CharacterFrames = Record<AnimKey, string[]>;

// Pull the numeric value out of a frame filename's stem ("12.png" → 12). Files
// that aren't purely numeric (e.g. a legacy "idle.png") return null and fall
// back to a stable alphabetical order.
function numericStem(path: string): number | null {
  const base = path.split("/").pop() ?? "";
  const stem = base.replace(/\.[^.]+$/, "");
  if (/^\d+$/.test(stem)) return parseInt(stem, 10);
  return null;
}

// Predictable frame order: numeric filenames sort by value (so 2 < 10), any
// non-numeric names fall back to locale order, mixed sets keep numerics first.
function frameSort(a: string, b: string): number {
  const na = numericStem(a);
  const nb = numericStem(b);
  if (na !== null && nb !== null) return na - nb;
  if (na !== null) return -1;
  if (nb !== null) return 1;
  return a.localeCompare(b);
}

// Group a character's flat glob map into ordered per-action frame arrays.
// The action folder is the path segment immediately before the filename, e.g.
// ".../player/low-kick/0.png" → folder "low-kick" → key "lowKick".
function groupFrames(map: SpriteUrlMap): CharacterFrames {
  const folderToKey: Record<string, AnimKey> = {};
  for (const key of ANIM_KEYS) folderToKey[ACTION_FOLDERS[key]] = key;

  const out: CharacterFrames = {
    idle: [],
    walk: [],
    jump: [],
    lowKick: [],
    frontKick: [],
  };

  // Collect raw (path,url) pairs per action so we can sort by path, then keep
  // only the resolved URLs.
  const buckets: Record<AnimKey, string[]> = {
    idle: [],
    walk: [],
    jump: [],
    lowKick: [],
    frontKick: [],
  };
  for (const path of Object.keys(map)) {
    const parts = path.split("/");
    const folder = parts[parts.length - 2] ?? "";
    const key = folderToKey[folder];
    if (key) buckets[key].push(path);
  }
  for (const key of ANIM_KEYS) {
    out[key] = buckets[key].sort(frameSort).map((p) => map[p]);
  }
  return out;
}

export const PLAYER_FRAMES: CharacterFrames = groupFrames(playerFrameUrls);
export const ENEMY_FRAMES: CharacterFrames = groupFrames(enemyFrameUrls);

// Dev-only sanity log so you can confirm every frame folder actually loaded
// (e.g. "player front-kick loaded 5 frames"). Stripped from production builds
// because import.meta.env.DEV is statically false there. Typed defensively so
// it compiles without vite/client ambient types.
if (
  typeof import.meta !== "undefined" &&
  (import.meta as { env?: { DEV?: boolean } }).env?.DEV
) {
  const report = (who: string, f: CharacterFrames) =>
    // eslint-disable-next-line no-console
    console.info(
      `[game-sprites] ${who}: idle ${f.idle.length}, walk ${f.walk.length}, ` +
        `jump ${f.jump.length}, low-kick ${f.lowKick.length}, front-kick ${f.frontKick.length}`,
    );
  report("player", PLAYER_FRAMES);
  report("enemy", ENEMY_FRAMES);
}

// First available frame across any action — last-ditch fallback so a character
// with art in *some* folder is never rendered as an empty placeholder.
function firstAvailable(frames: CharacterFrames): string | null {
  for (const key of ANIM_KEYS) {
    if (frames[key].length > 0) return frames[key][0];
  }
  return null;
}

// Map an FSM action state → the animation key whose folder we play.
export function animKeyForState(state: ActionState): AnimKey {
  switch (state) {
    case "walking":
      return "walk";
    case "jumping":
      return "jump";
    case "low_kick":
      return "lowKick";
    case "front_kick":
      return "frontKick";
    case "hitstun":
    case "idle":
    default:
      return "idle";
  }
}

// resolveFrame picks the URL to draw for an action given how long that action
// has been active (elapsedMs). Cycling is wall-clock based so it's identical
// at any refresh rate.
//
// Fallback chain when the requested action has no frames:
//   1. animate the idle frames instead, else
//   2. the first available frame of any action, else
//   3. null → the caller draws the procedural placeholder.
export function resolveFrame(
  frames: CharacterFrames,
  key: AnimKey,
  elapsedMs: number,
): string | null {
  let arr = frames[key];
  let activeKey = key;
  if (arr.length === 0) {
    arr = frames.idle; // 1) fall back to the idle animation
    activeKey = "idle";
  }
  if (arr.length === 0) {
    return firstAvailable(frames); // 2) any single frame we have
  }
  if (arr.length === 1) return arr[0];

  const dur = FRAME_MS[activeKey];
  const raw = Math.floor(Math.max(0, elapsedMs) / dur);
  const idx = LOOP[activeKey]
    ? raw % arr.length // loop forever
    : Math.min(raw, arr.length - 1); // play once, hold last frame
  return arr[idx];
}

// ---- Kick latching + active-hit-frame helpers ----------------------------
// The server's kick *state* only lasts ~200ms (12 ticks), which is too short
// to read a 5–7 frame kick. The renderer "latches" a kick — keeps playing it
// until its frames finish — so the kick is actually visible. These helpers let
// GamePage do that without reaching into the timing tables.

export function isKickAction(key: AnimKey): boolean {
  return key === "lowKick" || key === "frontKick";
}

// How long one full pass of an action's frames takes (ms). 0 when the action
// has no frames, so the caller can skip latching and fall back gracefully.
export function actionDurationMs(frames: CharacterFrames, key: AnimKey): number {
  return frames[key].length * FRAME_MS[key];
}

// The frame index currently showing for an action (clamped for one-shots,
// wrapped for loops). Used to gate the attack hitbox to the active frames.
export function currentFrameIndex(
  frames: CharacterFrames,
  key: AnimKey,
  elapsedMs: number,
): number {
  const n = frames[key].length;
  if (n <= 1) return 0;
  const raw = Math.floor(Math.max(0, elapsedMs) / FRAME_MS[key]);
  return LOOP[key] ? raw % n : Math.min(raw, n - 1);
}

// Active hit-frames per kick (0-indexed, inclusive) — the frames where the leg
// is extended and actually connects. Startup frames before and recovery frames
// after show NO attack hitbox. Tuned to the supplied art (front-kick connects
// around frame 2–3, low-kick around frame 3–4).
const ACTIVE_HIT_FRAMES: Partial<Record<AnimKey, [number, number]>> = {
  frontKick: [2, 3],
  lowKick: [3, 4],
};

export function isActiveHitFrame(key: AnimKey, frameIdx: number): boolean {
  const range = ACTIVE_HIT_FRAMES[key];
  return !!range && frameIdx >= range[0] && frameIdx <= range[1];
}

// ---- Background + audio (unchanged public surface) -----------------------

export const BACKGROUND_URL: string | null =
  (Object.values(backgroundUrls)[0] as string | undefined) ?? null;

// Active-match background music (looped).
export const MUSIC_URL: string | null =
  (Object.values(musicUrls)[0] as string | undefined) ?? null;
// Waiting-for-opponent music (looped).
export const WAITING_MUSIC_URL: string | null =
  (Object.values(waitingMusicUrls)[0] as string | undefined) ?? null;
// Victory sting (played once when the local player wins).
export const VICTORY_MUSIC_URL: string | null =
  (Object.values(victoryMusicUrls)[0] as string | undefined) ?? null;
// Lose sting (played once when the local player loses).
export const LOSE_MUSIC_URL: string | null =
  (Object.values(loseMusicUrls)[0] as string | undefined) ?? null;

// Lazy-load an image once and cache the HTMLImageElement so the render loop
// doesn't keep re-fetching the same URL. Returns null until decoded; the
// renderer falls back to the placeholder while we wait.
const imageCache = new Map<string, HTMLImageElement | null>();
export function getImage(url: string | null): HTMLImageElement | null {
  if (!url) return null;
  const cached = imageCache.get(url);
  if (cached !== undefined) return cached;
  imageCache.set(url, null);
  const img = new Image();
  img.onload = () => imageCache.set(url, img);
  img.onerror = () => imageCache.set(url, null);
  img.src = url;
  return null;
}
