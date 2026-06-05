

import { useCallback, useEffect, useRef, useState } from "react";
import { MUSIC_URL, WAITING_MUSIC_URL, VICTORY_MUSIC_URL, LOSE_MUSIC_URL } from "./sprites";

export type GameTrack = "waiting" | "match" | "victory" | "lose";

const TRACK_URL: Record<GameTrack, string | null> = {
  waiting: WAITING_MUSIC_URL,
  match: MUSIC_URL,
  victory: VICTORY_MUSIC_URL,
  lose: LOSE_MUSIC_URL,
};


const TRACK_LOOP: Record<GameTrack, boolean> = {
  waiting: true,
  match: true,
  victory: false,
  lose: false,
};


const TRACK_SEGMENT: Partial<Record<GameTrack, { start: number; end: number }>> = {
  victory: { start: 37, end: 53 },
};


const VOLUME = 0.15;

export interface GameAudio {
  muted: boolean;
  toggleMuted: () => void;
   
  playFor: (track: GameTrack | null) => void;
}

export function useGameAudio(): GameAudio {
  const [muted, setMuted] = useState(false);
  
  const elsRef = useRef<Partial<Record<GameTrack, HTMLAudioElement>>>({});
  
  const cleanupsRef = useRef<Array<() => void>>([]);
  
  const currentRef = useRef<GameTrack | null>(null);
  
  
  const segmentDoneRef = useRef(false);
  const mutedRef = useRef(muted);
  mutedRef.current = muted;


  const elFor = useCallback((track: GameTrack): HTMLAudioElement | null => {
    const url = TRACK_URL[track];
    if (!url) return null;
    let el = elsRef.current[track];
    if (!el) {
      el = new Audio(url);
      el.loop = TRACK_LOOP[track];
      el.volume = VOLUME;
      el.preload = "auto";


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
      if (!el) return; 
      
      const seg = TRACK_SEGMENT[track];
      el.currentTime = seg ? seg.start : 0;
      el.play().catch(() => {
        
        
      });
    },
    [elFor, pauseOthers],
  );

  const toggleMuted = useCallback(() => setMuted((m) => !m), []);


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
