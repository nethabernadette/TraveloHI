// useGameAudio — a small, state-based audio controller for the Game Page.
//
// The game has four audio states, each backed by an optional file in
// src/assets/game/ (discovered at build time in sprites.ts):
//   - "waiting"  → waiting.mp3   (looped)  while waiting for an opponent
//   - "match"    → music.mp3     (looped)  during the active match
//   - "victory"  → victory.mp3   (once)    when the local player wins
//   - "lose"     → lose.mp3      (once)    when the local player loses
//
// Guarantees:
//   - Only ONE track plays at a time (switching stops + rewinds the others).
//   - Missing files resolve to null → that state is simply silent (no crash).
//   - Respects mute: when muted nothing plays; on unmute the current state's
//     track resumes.
//   - Autoplay-safe: play() rejections (no user gesture yet) are swallowed.
//   - Cleans up every element on unmount so leaving the page leaks no audio.

import { useCallback, useEffect, useRef, useState } from "react";
import { MUSIC_URL, WAITING_MUSIC_URL, VICTORY_MUSIC_URL, LOSE_MUSIC_URL } from "./sprites";

export type GameTrack = "waiting" | "match" | "victory" | "lose";

const TRACK_URL: Record<GameTrack, string | null> = {
  waiting: WAITING_MUSIC_URL,
  match: MUSIC_URL,
  victory: VICTORY_MUSIC_URL,
  lose: LOSE_MUSIC_URL,
};

// Looped states vs one-shot stings.
const TRACK_LOOP: Record<GameTrack, boolean> = {
  waiting: true,
  match: true,
  victory: false,
  lose: false,
};

// Optional play window for a track. The victory file is a long song — we only
// want the 00:37 → 00:53 segment, played once. Tracks without an entry play
// from the start. `end` is enforced via a timeupdate watcher in elFor.
const TRACK_SEGMENT: Partial<Record<GameTrack, { start: number; end: number }>> = {
  victory: { start: 37, end: 53 },
};

// Quiet by design — the brief asks for low, reasonable volume.
const VOLUME = 0.15;

export interface GameAudio {
  muted: boolean;
  toggleMuted: () => void;
  /** Switch to a track, or pass null to go silent. Single track at a time. */
  playFor: (track: GameTrack | null) => void;
}

export function useGameAudio(): GameAudio {
  const [muted, setMuted] = useState(false);
  // Lazily-created <audio> elements, one per track that has a file.
  const elsRef = useRef<Partial<Record<GameTrack, HTMLAudioElement>>>({});
  // Detach functions for the per-element timeupdate watchers, removed on unmount.
  const cleanupsRef = useRef<Array<() => void>>([]);
  // The track the game currently wants to hear (independent of mute).
  const currentRef = useRef<GameTrack | null>(null);
  // True once the current track's segment has run to its `end` once. Used so
  // unmuting AFTER a one-shot sting has finished doesn't replay it.
  const segmentDoneRef = useRef(false);
  const mutedRef = useRef(muted);
  mutedRef.current = muted;

  // Get (or lazily create) the <audio> for a track. Returns null when the
  // file is missing, so callers naturally no-op for absent assets.
  const elFor = useCallback((track: GameTrack): HTMLAudioElement | null => {
    const url = TRACK_URL[track];
    if (!url) return null;
    let el = elsRef.current[track];
    if (!el) {
      el = new Audio(url);
      el.loop = TRACK_LOOP[track];
      el.volume = VOLUME;
      el.preload = "auto";

      // Enforce a play window (e.g. victory 37s→53s). When playback crosses
      // `end`, pause and rewind to `start`, and mark the segment done so a
      // later unmute doesn't replay it. If the file is shorter than `end` the
      // watcher simply never fires and the element ends naturally — no crash.
      const seg = TRACK_SEGMENT[track];
      if (seg) {
        const audioEl = el;
        const onTimeUpdate = () => {
          if (audioEl.currentTime >= seg.end) {
            audioEl.pause();
            audioEl.currentTime = seg.start;
            if (currentRef.current === track) segmentDoneRef.current = true;
          }
        };
        audioEl.addEventListener("timeupdate", onTimeUpdate);
        cleanupsRef.current.push(() => audioEl.removeEventListener("timeupdate", onTimeUpdate));
      }

      elsRef.current[track] = el;
    }
    return el;
  }, []);

  const pauseOthers = useCallback((keep: GameTrack | null) => {
    for (const [k, el] of Object.entries(elsRef.current)) {
      if (el && k !== keep) {
        el.pause();
        el.currentTime = 0;
      }
    }
  }, []);

  const playFor = useCallback(
    (track: GameTrack | null) => {
      // Already on this track: just make sure it's playing (e.g. after the
      // phase effect re-fires) without restarting a loop from the top. A
      // one-shot whose segment already finished is left alone (no replay).
      if (currentRef.current === track) {
        if (track && !mutedRef.current && !segmentDoneRef.current) {
          const el = elFor(track);
          if (el && el.paused) el.play().catch(() => {});
        }
        return;
      }
      currentRef.current = track;
      segmentDoneRef.current = false;
      pauseOthers(track);
      if (!track || mutedRef.current) return;
      const el = elFor(track);
      if (!el) return; // missing file → silent state
      // Start at the segment start (victory = 37s) or the top otherwise.
      const seg = TRACK_SEGMENT[track];
      el.currentTime = seg ? seg.start : 0;
      el.play().catch(() => {
        // Autoplay blocked until a user gesture — harmless; the next gesture
        // (toggle mute / find match) will start it.
      });
    },
    [elFor, pauseOthers],
  );

  const toggleMuted = useCallback(() => setMuted((m) => !m), []);

  // React to mute changes: pause everything when muted; resume the current
  // state's track when unmuted — but don't replay a one-shot sting (victory/
  // lose) whose segment already finished.
  useEffect(() => {
    if (muted) {
      for (const el of Object.values(elsRef.current)) el?.pause();
      return;
    }
    const t = currentRef.current;
    if (t && !segmentDoneRef.current) {
      const el = elFor(t);
      el?.play().catch(() => {});
    }
  }, [muted, elFor]);

  // Tear down on unmount so navigating away never leaks music or listeners.
  useEffect(
    () => () => {
      for (const detach of cleanupsRef.current) detach();
      cleanupsRef.current = [];
      for (const el of Object.values(elsRef.current)) {
        if (el) {
          el.pause();
          el.src = "";
        }
      }
      elsRef.current = {};
      currentRef.current = null;
    },
    [],
  );

  return { muted, toggleMuted, playFor };
}
