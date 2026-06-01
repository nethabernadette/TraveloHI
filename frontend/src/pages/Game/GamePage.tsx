import { useCallback, useEffect, useRef, useState } from "react";
import { GameSocket, type PlayerSnapshot, type AttackKind, type ActionState } from "../../ws/game";
import {
  BACKGROUND_URL,
  ENEMY_FRAMES,
  PLAYER_FRAMES,
  getImage,
  animKeyForState,
  resolveFrame,
  isKickAction,
  actionDurationMs,
  currentFrameIndex,
  isActiveHitFrame,
  type AnimKey,
  type CharacterFrames,
} from "./sprites";
import { useGameAudio, type GameTrack } from "./useGameAudio";
import { Swords, Box, Volume2, VolumeX, Play, PartyPopper } from "lucide-react";
import "./GamePage.scss";

const CANVAS_W = 800;
const CANVAS_H = 400;
const PLAYER_W = 50;
const PLAYER_H = 80;
const SPRITE_SCALE = 1.9;
const GROUND_Y = 280;
const MAX_HP = 100;
const IDLE_BOB_PERIOD_MS = 1200;
const WALK_CYCLE_MS = 320;
const HIT_FLASH_MS = 180;

type Phase = "IDLE" | "WAITING_OPPONENT" | "WAITING_ROOM" | "IN_PROGRESS" | "OVER";
interface OverInfo {
  winnerUserId: string;
  draw: boolean;
  prize: number;
}

interface RenderSide {
  prevHp: number;
  lastHitAt: number;
  animKey: AnimKey | null;
  animStartTs: number;
}

export function GamePage() {
  const canvasRef = useRef<HTMLCanvasElement>(null);
  const socketRef = useRef<GameSocket | null>(null);

  const stateRef = useRef<{
    you: PlayerSnapshot | null;
    opp: PlayerSnapshot | null;
    tick: number;
    remainingMs: number;
  }>({ you: null, opp: null, tick: 0, remainingMs: 60_000 });

  const youRenderRef = useRef<RenderSide>({ prevHp: MAX_HP, lastHitAt: 0, animKey: null, animStartTs: 0 });
  const oppRenderRef = useRef<RenderSide>({ prevHp: MAX_HP, lastHitAt: 0, animKey: null, animStartTs: 0 });

  const animRef = useRef<number>(0);
  const lastFrameTsRef = useRef<number>(0);

  const gotOverRef = useRef(false);

  const [phase, setPhase] = useState<Phase>("IDLE");
  const [over, setOver] = useState<OverInfo | null>(null);
  const [error, setError] = useState<string | null>(null);
  const [showHitboxes, setShowHitboxes] = useState(true);

  const { muted, toggleMuted, playFor } = useGameAudio();

  const [hud, setHud] = useState<{
    youHp: number;
    oppHp: number;
    youName: string;
    oppName: string;
  }>({ youHp: MAX_HP, oppHp: MAX_HP, youName: "You", oppName: "Enemy" });

  useEffect(() => {
    let track: GameTrack | null = null;
    if (phase === "WAITING_OPPONENT" || phase === "WAITING_ROOM") {
      track = "waiting";
    } else if (phase === "IN_PROGRESS") {
      track = "match";
    } else if (phase === "OVER" && over) {
      if (over.draw) {
        track = null; 
      } else {
        track = over.winnerUserId === stateRef.current.you?.userId ? "victory" : "lose";
      }
    }
    playFor(track);
  }, [phase, over, playFor]);

  
  const draw = useCallback(
    (ts: number) => {
      const canvas = canvasRef.current;
      if (!canvas) {
        animRef.current = window.requestAnimationFrame(draw);
        return;
      }
      const ctx = canvas.getContext("2d");
      if (!ctx) return;

      const dt = lastFrameTsRef.current === 0 ? 16 : ts - lastFrameTsRef.current;
      lastFrameTsRef.current = ts;
      void dt;

      drawBackground(ctx);

      const { you, opp } = stateRef.current;

      if (you && you.hp < youRenderRef.current.prevHp) {
        youRenderRef.current.lastHitAt = ts;
      }
      if (opp && opp.hp < oppRenderRef.current.prevHp) {
        oppRenderRef.current.lastHitAt = ts;
      }
      if (you) youRenderRef.current.prevHp = you.hp;
      if (opp) oppRenderRef.current.prevHp = opp.hp;

      if (you) drawCharacter(ctx, you, PLAYER_FRAMES, "#3b82f6", "PLAYER", ts, youRenderRef.current, showHitboxes);
      if (opp) drawCharacter(ctx, opp, ENEMY_FRAMES, "#ef4444", "ENEMY", ts, oppRenderRef.current, showHitboxes);

      if (phase === "IN_PROGRESS") {
        const sec = Math.ceil(stateRef.current.remainingMs / 1000);
        ctx.fillStyle = "rgba(0,0,0,0.4)";
        ctx.fillRect(CANVAS_W / 2 - 40, 8, 80, 32);
        ctx.fillStyle = "#fff";
        ctx.font = "bold 22px monospace";
        ctx.textAlign = "center";
        ctx.textBaseline = "middle";
        ctx.fillText(`${sec}s`, CANVAS_W / 2, 24);
      }

      animRef.current = window.requestAnimationFrame(draw);
    },
    [phase, showHitboxes],
  );

  useEffect(() => {
    lastFrameTsRef.current = 0;
    animRef.current = window.requestAnimationFrame(draw);
    return () => {
      window.cancelAnimationFrame(animRef.current);
      animRef.current = 0;
    };
  }, [draw]);


  useEffect(() => {
    const keys = new Set<string>();
    const tracked = ["a", "d", "w", "s", " ", "arrowleft", "arrowright", "arrowup", "arrowdown"];

    const computeInput = () => {
      let mx = 0;
      let my = 0;
      if (keys.has("a") || keys.has("arrowleft")) mx = -1;
      if (keys.has("d") || keys.has("arrowright")) mx = 1;
      if (keys.has("w") || keys.has("arrowup")) my = -1;

      const space = keys.has(" ") || keys.has("spacebar");
      let attackKind: AttackKind | undefined;
      if (space) {
        if (keys.has("s") || keys.has("arrowdown")) {
          attackKind = "low_kick";
        } else if (keys.has("a") || keys.has("arrowleft") || keys.has("d") || keys.has("arrowright")) {
          attackKind = "front_kick";
        } else {
          attackKind = "front_kick"; 
        }
      }
      const attack = !!attackKind;
      return { mx, my, attack, attackKind };
    };

    const sendInput = () => {
      const ws = socketRef.current;
      if (!ws) return;
      if (phase === "OVER") return;
      const { mx, my, attack, attackKind } = computeInput();
      ws.sendInput(mx, my, attack, attackKind);
    };

    const onDown = (e: KeyboardEvent) => {
      const k = e.key.toLowerCase();
      if (tracked.includes(k)) e.preventDefault();
      if (keys.has(k)) return; // ignore OS auto-repeat
      keys.add(k);
      sendInput();
    };
    const onUp = (e: KeyboardEvent) => {
      keys.delete(e.key.toLowerCase());
      sendInput();
    };
    window.addEventListener("keydown", onDown);
    window.addEventListener("keyup", onUp);
    return () => {
      window.removeEventListener("keydown", onDown);
      window.removeEventListener("keyup", onUp);
    };
  }, [phase]);


  const resetRenderState = () => {
    youRenderRef.current = { prevHp: MAX_HP, lastHitAt: 0, animKey: null, animStartTs: 0 };
    oppRenderRef.current = { prevHp: MAX_HP, lastHitAt: 0, animKey: null, animStartTs: 0 };
    stateRef.current = { you: null, opp: null, tick: 0, remainingMs: 60_000 };
    setHud({ youHp: MAX_HP, oppHp: MAX_HP, youName: "You", oppName: "Enemy" });
  };

  const startMatch = () => {
    setOver(null);
    setError(null);
    setPhase("WAITING_OPPONENT");
    resetRenderState();
    gotOverRef.current = false;

    const ws = new GameSocket({
      onWaiting: (f) => {
        setPhase(f.state === "waiting_for_room" ? "WAITING_ROOM" : "WAITING_OPPONENT");
      },
      onMatchFound: (f) => {
        stateRef.current.you = f.you;
        stateRef.current.opp = f.opponent;
        setHud({
          youHp: f.you.hp,
          oppHp: f.opponent.hp,
          youName: f.you.displayName?.slice(0, 12) || "You",
          oppName: f.opponent.displayName?.slice(0, 12) || "Enemy",
        });
        setPhase("IN_PROGRESS");
      },
      onState: (f) => {
        stateRef.current.you = f.you;
        stateRef.current.opp = f.opponent;
        stateRef.current.tick = f.frame;
        stateRef.current.remainingMs = f.remainingMs;
        // Push HP/name into React state ONLY when something visible changed,
        // so the HP bars re-render on a hit without a 60fps render storm.
        setHud((prev) => {
          const youHp = f.you.hp;
          const oppHp = f.opponent.hp;
          const youName = f.you.displayName?.slice(0, 12) || "You";
          const oppName = f.opponent.displayName?.slice(0, 12) || "Enemy";
          if (
            prev.youHp === youHp &&
            prev.oppHp === oppHp &&
            prev.youName === youName &&
            prev.oppName === oppName
          ) {
            return prev; 
          }
          return { youHp, oppHp, youName, oppName };
        });
      },
      onOver: (f) => {
        gotOverRef.current = true;
        setOver({ winnerUserId: f.winnerUserId, draw: f.draw, prize: f.prizeAmount });
        setPhase("OVER");
        socketRef.current?.close();
        socketRef.current = null;
      },
      onError: (f) => {
        const msg = f.message?.toLowerCase().includes("rate_limited")
          ? "You've hit the play limit (3 matches per 10 minutes). Take a break — the limit resets soon."
          : f.message || "Something went wrong.";
        setError(msg);
        setPhase("IDLE");
      },
      onClose: () => {
        if (!gotOverRef.current) {
          setError((prev) => prev ?? "Disconnected from the arena. Try Find match again.");
          setPhase("IDLE");
        }
      },
    });
    ws.connect();
    socketRef.current = ws;
  };

  const cancel = () => {
    socketRef.current?.close();
    socketRef.current = null;
    setPhase("IDLE");
  };

  useEffect(
    () => () => {
      socketRef.current?.close();
      socketRef.current = null;
    },
    [],
  );


  return (
    <div className="game-page" data-testid="game-page">
      <header className="game-page__head">
        <h1><Swords size={22} aria-hidden="true" /> 1v1 Arena</h1>
        <div className="game-page__controls">
          <button
            type="button"
            onClick={() => setShowHitboxes((v) => !v)}
            data-testid="hitbox-toggle"
            aria-pressed={showHitboxes}
          >
            <Box size={16} aria-hidden="true" /> {showHitboxes ? "Hitboxes on" : "Hitboxes off"}
          </button>
          <button type="button" onClick={toggleMuted} data-testid="bgm-toggle" aria-pressed={!muted}>
            {muted ? (
              <>
                <VolumeX size={16} aria-hidden="true" /> Music off
              </>
            ) : (
              <>
                <Volume2 size={16} aria-hidden="true" /> Music on
              </>
            )}
          </button>
        </div>
      </header>

      <div className="game-page__stage">
        <canvas
          ref={canvasRef}
          width={CANVAS_W}
          height={CANVAS_H}
          className="game-page__canvas"
          data-testid="game-canvas"
        />
      </div>

      <div className="game-page__hud" data-testid="game-hud">
        {phase === "IN_PROGRESS" && (
          <div className="game-page__bars">
            <HpBar
              label={`PLAYER · ${hud.youName}`}
              hp={hud.youHp}
              align="left"
            />
            <HpBar
              label={`ENEMY · ${hud.oppName}`}
              hp={hud.oppHp}
              align="right"
            />
          </div>
        )}

        {phase === "IDLE" && (
          <div className="game-page__center">
            <p>Find a real opponent. Only one match runs at a time across the whole site.</p>
            <button type="button" className="btn btn-gradient" onClick={startMatch} data-testid="game-start">
              <Play size={16} aria-hidden="true" /> Find match
            </button>
          </div>
        )}

        {phase === "WAITING_OPPONENT" && (
          <div className="game-page__center" data-testid="waiting-opponent">
            <p>Waiting for an opponent to join…</p>
            <button type="button" className="btn btn-secondary" onClick={cancel}>
              Cancel
            </button>
          </div>
        )}

        {phase === "WAITING_ROOM" && (
          <div className="game-page__center" data-testid="waiting-room">
            <p>The arena is busy. We'll grab the room as soon as the current match ends.</p>
            <button type="button" className="btn btn-secondary" onClick={cancel}>
              Cancel
            </button>
          </div>
        )}

        {phase === "OVER" && over && (
          <div className="game-page__overlay" data-testid="game-over" role="status">
            <h2>
              {over.draw ? (
                "Draw — time ran out"
              ) : over.winnerUserId === stateRef.current.you?.userId ? (
                <>
                  You win <PartyPopper size={20} aria-hidden="true" />
                </>
              ) : (
                "You lose"
              )}
            </h2>
            {over.prize > 0 && over.winnerUserId === stateRef.current.you?.userId && (
              <p>
                Prize: <strong>+{over.prize}</strong> wallet credits
              </p>
            )}
            <button type="button" className="btn btn-gradient" onClick={startMatch} data-testid="game-restart">
              Play again
            </button>
          </div>
        )}

        {error && (
          <div className="banner banner-error" role="alert" data-testid="game-error">
            {error}
          </div>
        )}
      </div>

      <details className="game-page__controls-help" open>
        <summary>Controls</summary>
        <ul>
          <li>
            <strong>A / ← / D / →</strong> move left or right
          </li>
          <li>
            <strong>W / ↑</strong> jump
          </li>
          <li>
            <strong>S + Space</strong> low kick (15 dmg)
          </li>
          <li>
            <strong>A/D + Space</strong> front kick (10 dmg)
          </li>
          <li className="game-page__mobile-hint">
            <em>Tip: keyboard required — desktop or external keyboard recommended.</em>
          </li>
        </ul>
      </details>
    </div>
  );
}

function drawBackground(ctx: CanvasRenderingContext2D) {

  ctx.imageSmoothingEnabled = true;
  const bg = getImage(BACKGROUND_URL);
  if (bg) {
    ctx.drawImage(bg, 0, 0, CANVAS_W, CANVAS_H);
  } else {
    const grad = ctx.createLinearGradient(0, 0, 0, CANVAS_H);
    grad.addColorStop(0, "#1a1a2e");
    grad.addColorStop(1, "#16213e");
    ctx.fillStyle = grad;
    ctx.fillRect(0, 0, CANVAS_W, CANVAS_H);
  }
  ctx.fillStyle = "rgba(15, 52, 96, 0.6)";
  ctx.fillRect(0, GROUND_Y + PLAYER_H, CANVAS_W, CANVAS_H - GROUND_Y - PLAYER_H);
  ctx.strokeStyle = "rgba(255,255,255,0.15)";
  ctx.lineWidth = 1;
  ctx.beginPath();
  ctx.moveTo(0, GROUND_Y + PLAYER_H);
  ctx.lineTo(CANVAS_W, GROUND_Y + PLAYER_H);
  ctx.stroke();
}

function drawCharacter(
  ctx: CanvasRenderingContext2D,
  snap: PlayerSnapshot,
  frames: CharacterFrames,
  bodyColor: string,
  label: string,
  ts: number,
  side: RenderSide,
  showHitboxes: boolean,
) {
  const state: ActionState = snap.actionState ?? "idle";

  const desiredKey = animKeyForState(state);
  let nextKey = desiredKey;
  const cur = side.animKey;
  if (cur && isKickAction(cur)) {
    const kickDur = actionDurationMs(frames, cur);
    if (kickDur > 0 && ts - side.animStartTs < kickDur) {
      nextKey = cur;
    }
  }
  if (side.animKey !== nextKey) {
    side.animKey = nextKey;
    side.animStartTs = ts;
  }
  const animKey = side.animKey;
  const animElapsed = ts - side.animStartTs;
  const url = resolveFrame(frames, animKey, animElapsed);
  const img = getImage(url);

  let renderY = snap.y;
  if (animKey === "idle" && snap.onGround !== false) {
    const t = (ts % IDLE_BOB_PERIOD_MS) / IDLE_BOB_PERIOD_MS;
    renderY += Math.sin(t * Math.PI * 2) * 2;
  }

  const drawW = PLAYER_W * SPRITE_SCALE;
  const drawH = PLAYER_H * SPRITE_SCALE;
  const drawX = snap.x + PLAYER_W / 2 - drawW / 2;
  const drawY = renderY + PLAYER_H - drawH;

  ctx.save();
  if (snap.facing < 0) {
    ctx.translate(snap.x + PLAYER_W, 0);
    ctx.scale(-1, 1);
    ctx.translate(-snap.x, 0);
  }

  const hitElapsed = ts - side.lastHitAt;
  const inFlash = side.lastHitAt > 0 && hitElapsed < HIT_FLASH_MS;

  if (img) {
    ctx.imageSmoothingEnabled = false;
    ctx.drawImage(img, drawX, drawY, drawW, drawH);
    if (inFlash) {
      ctx.globalAlpha = 1 - hitElapsed / HIT_FLASH_MS;
      ctx.fillStyle = "#ffffff";
      ctx.fillRect(drawX, drawY, drawW, drawH);
      ctx.globalAlpha = 1;
    }
  } else {
    drawPlaceholder(ctx, snap, renderY, state, bodyColor, ts, inFlash, hitElapsed);
  }

  ctx.restore();

  ctx.fillStyle = "rgba(0,0,0,0.4)";
  const labelW = ctx.measureText(label).width + 16;
  ctx.fillRect(snap.x + PLAYER_W / 2 - labelW / 2, renderY - 22, labelW, 18);
  ctx.fillStyle = "#fff";
  ctx.font = "bold 11px sans-serif";
  ctx.textAlign = "center";
  ctx.textBaseline = "middle";
  ctx.fillText(label, snap.x + PLAYER_W / 2, renderY - 13);

  if (showHitboxes) {

    const spriteCx = snap.x + PLAYER_W / 2;
    const feetY = renderY + PLAYER_H;
    const bodyW = drawW * 0.46;
    const bodyH = drawH * 0.78;
    const bodyX = spriteCx - bodyW / 2;
    const bodyY = feetY - bodyH;

    ctx.strokeStyle = "rgba(34, 197, 94, 0.9)";
    ctx.lineWidth = 1.5;
    ctx.setLineDash([4, 3]);
    ctx.strokeRect(bodyX, bodyY, bodyW, bodyH);
    ctx.setLineDash([]);

    const kickKey = isKickAction(animKey) ? animKey : null;
    if (kickKey) {
      const haveFrames = frames[kickKey].length > 0;
      const frameIdx = currentFrameIndex(frames, kickKey, animElapsed);
      const active = haveFrames ? isActiveHitFrame(kickKey, frameIdx) : !!snap.attacking;
      if (active) {
        const reach = 60;
        const isLow = kickKey === "lowKick";
        const hitH = isLow ? bodyH * 0.26 : bodyH * 0.34;
        const hitY = isLow
          ? feetY - hitH - bodyH * 0.06
          : bodyY + bodyH * 0.34;
        const facingRight = snap.facing >= 0;
        const hitX = facingRight ? bodyX + bodyW : bodyX - reach;
        ctx.strokeStyle = "rgba(239, 68, 68, 0.95)";
        ctx.lineWidth = 2;
        ctx.strokeRect(hitX, hitY, reach, hitH);
      }
    }
  }
}

function drawPlaceholder(
  ctx: CanvasRenderingContext2D,
  snap: PlayerSnapshot,
  renderY: number,
  state: ActionState,
  color: string,
  ts: number,
  inFlash: boolean,
  hitElapsed: number,
) {
  const x = snap.x;
  const y = renderY;
  const cx = x + PLAYER_W / 2;
  const headR = 12;

  let body = color;
  if (inFlash) {
    const t = 1 - hitElapsed / HIT_FLASH_MS;
    body = `rgba(255,255,255,${0.55 * t + 0.45})`;
  }

  const walkPhase = state === "walking" ? Math.sin(((ts % WALK_CYCLE_MS) / WALK_CYCLE_MS) * Math.PI * 2) : 0;
  const legSwing = walkPhase * 8;

  ctx.fillStyle = body;
  ctx.fillRect(x + 10, y + 24, PLAYER_W - 20, PLAYER_H - 40);

  ctx.beginPath();
  ctx.arc(cx, y + 14, headR, 0, Math.PI * 2);
  ctx.fillStyle = body;
  ctx.fill();
  ctx.fillStyle = "#fff";
  ctx.fillRect(cx + 4, y + 11, 4, 4);

  let leftLegX = x + 12;
  let rightLegX = x + PLAYER_W - 16;
  let legTopY = y + PLAYER_H - 18;
  let legBotY = y + PLAYER_H;

  if (state === "jumping") {
    legTopY -= 8;
    legBotY -= 4;
  } else if (state === "walking") {
    leftLegX += legSwing;
    rightLegX -= legSwing;
  }
  ctx.fillStyle = body;
  ctx.fillRect(leftLegX, legTopY, 6, legBotY - legTopY);
  ctx.fillRect(rightLegX, legTopY, 6, legBotY - legTopY);

  ctx.fillRect(x + 6, y + 28, 6, 26);
  ctx.fillRect(x + PLAYER_W - 12, y + 28, 6, 26);

  if (state === "low_kick" && snap.attacking) {
    ctx.fillStyle = "#fbbf24";
    ctx.fillRect(x + PLAYER_W - 6, y + PLAYER_H - 16, 50, 8);
  }
  if (state === "front_kick" && snap.attacking) {
    ctx.fillStyle = "#fbbf24";
    ctx.fillRect(x + PLAYER_W - 6, y + 36, 56, 12);
  }

  if ((state === "low_kick" || state === "front_kick") && !snap.attacking) {
    ctx.fillStyle = "rgba(251,191,36,0.5)";
    ctx.fillRect(x + PLAYER_W - 4, y + 36, 10, 12);
  }
}


function HpBar({ label, hp, align }: { label: string; hp: number; align: "left" | "right" }) {
  const pct = Math.max(0, Math.min(1, hp / MAX_HP));
  const color = pct > 0.5 ? "#22c55e" : pct > 0.25 ? "#f59e0b" : "#ef4444";
  return (
    <div className={`game-page__hp game-page__hp--${align}`}>
      <div className="game-page__hp-label">{label}</div>
      <div className="game-page__hp-track">
        <div className="game-page__hp-fill" style={{ width: `${pct * 100}%`, background: color }} />
      </div>
      <div className="game-page__hp-value">
        {hp} / {MAX_HP}
      </div>
    </div>
  );
}
