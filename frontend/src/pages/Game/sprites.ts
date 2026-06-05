

import type { ActionState } from "../../ws/game";

type SpriteUrlMap = Record<string, string>;


const playerFrameUrls = import.meta.glob(
  "../../assets/game/player/*/*.{png,jpg,jpeg,webp,gif}",
  { eager: true, query: "?url", import: "default" },
) as SpriteUrlMap;

const enemyFrameUrls = import.meta.glob(
  "../../assets/game/enemy/*/*.{png,jpg,jpeg,webp,gif}",
  { eager: true, query: "?url", import: "default" },
) as SpriteUrlMap;


const backgroundUrls = import.meta.glob(
  "../../assets/game/background.{png,jpg,jpeg,webp}",
  { eager: true, query: "?url", import: "default" },
) as SpriteUrlMap;

const musicUrls = import.meta.glob(
  "../../assets/game/music.{mp3,ogg,wav}",
  { eager: true, query: "?url", import: "default" },
) as SpriteUrlMap;


const waitingMusicUrls = import.meta.glob(
  "../../assets/game/waiting.{mp3,ogg,wav}",
  { eager: true, query: "?url", import: "default" },
) as SpriteUrlMap;

const victoryMusicUrls = import.meta.glob(
  "../../assets/game/victory.{mp3,ogg,wav}",
  { eager: true, query: "?url", import: "default" },
) as SpriteUrlMap;

const loseMusicUrls = import.meta.glob(
  "../../assets/game/lose.{mp3,ogg,wav}",
  { eager: true, query: "?url", import: "default" },
) as SpriteUrlMap;


const ACTION_FOLDERS = {
  idle: "idle",
  walk: "walk",
  jump: "jump",
  lowKick: "low-kick",
  frontKick: "front-kick",
} as const;

export type AnimKey = keyof typeof ACTION_FOLDERS;
const ANIM_KEYS = Object.keys(ACTION_FOLDERS) as AnimKey[];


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


export type CharacterFrames = Record<AnimKey, string[]>;


function numericStem(path: string): number | null {
  const base = path.split("/").pop() ?? "";
  const stem = base.replace(/\.[^.]+$/, "");
  if (/^\d+$/.test(stem)) return parseInt(stem, 10);
  return null;
}


function frameSort(a: string, b: string): number {
  const na = numericStem(a);
  const nb = numericStem(b);
  if (na !== null && nb !== null) return na - nb;
  if (na !== null) return -1;
  if (nb !== null) return 1;
  return a.localeCompare(b);
}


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


if (
  typeof import.meta !== "undefined" &&
  (import.meta as { env?: { DEV?: boolean } }).env?.DEV
) {
  const report = (who: string, f: CharacterFrames) =>
    
    console.info(
      `[game-sprites] ${who}: idle ${f.idle.length}, walk ${f.walk.length}, ` +
        `jump ${f.jump.length}, low-kick ${f.lowKick.length}, front-kick ${f.frontKick.length}`,
    );
  report("player", PLAYER_FRAMES);
  report("enemy", ENEMY_FRAMES);
}


function firstAvailable(frames: CharacterFrames): string | null {
  for (const key of ANIM_KEYS) {
    if (frames[key].length > 0) return frames[key][0];
  }
  return null;
}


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


export function resolveFrame(
  frames: CharacterFrames,
  key: AnimKey,
  elapsedMs: number,
): string | null {
  let arr = frames[key];
  let activeKey = key;
  if (arr.length === 0) {
    arr = frames.idle; 
    activeKey = "idle";
  }
  if (arr.length === 0) {
    return firstAvailable(frames); 
  }
  if (arr.length === 1) return arr[0];

  const dur = FRAME_MS[activeKey];
  const raw = Math.floor(Math.max(0, elapsedMs) / dur);
  const idx = LOOP[activeKey]
    ? raw % arr.length 
    : Math.min(raw, arr.length - 1); 
  return arr[idx];
}


export function isKickAction(key: AnimKey): boolean {
  return key === "lowKick" || key === "frontKick";
}


export function actionDurationMs(frames: CharacterFrames, key: AnimKey): number {
  return frames[key].length * FRAME_MS[key];
}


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


const ACTIVE_HIT_FRAMES: Partial<Record<AnimKey, [number, number]>> = {
  frontKick: [2, 3],
  lowKick: [3, 4],
};

export function isActiveHitFrame(key: AnimKey, frameIdx: number): boolean {
  const range = ACTIVE_HIT_FRAMES[key];
  return !!range && frameIdx >= range[0] && frameIdx <= range[1];
}


export const BACKGROUND_URL: string | null =
  (Object.values(backgroundUrls)[0] as string | undefined) ?? null;


export const MUSIC_URL: string | null =
  (Object.values(musicUrls)[0] as string | undefined) ?? null;

export const WAITING_MUSIC_URL: string | null =
  (Object.values(waitingMusicUrls)[0] as string | undefined) ?? null;

export const VICTORY_MUSIC_URL: string | null =
  (Object.values(victoryMusicUrls)[0] as string | undefined) ?? null;

export const LOSE_MUSIC_URL: string | null =
  (Object.values(loseMusicUrls)[0] as string | undefined) ?? null;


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
