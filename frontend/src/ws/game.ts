// GameSocket — native WebSocket client for the game-service WS endpoint.
// See docs/websocket-migration.md for the wire protocol.

import { session } from "../api/client";

const WS_URL = (import.meta as { env?: { VITE_GAME_WS_URL?: string } }).env?.VITE_GAME_WS_URL ?? "ws://localhost:9109";

// Action-state names mirror the arena FSM (services/game/internal/arena/engine.go).
// The renderer picks an animation from this string.
export type ActionState =
  | "idle"
  | "walking"
  | "jumping"
  | "low_kick"
  | "front_kick"
  | "hitstun";

export type AttackKind = "low_kick" | "front_kick";

export interface PlayerSnapshot {
  userId: string;
  displayName: string;
  x: number;
  y: number;
  hp: number;
  facing: number;
  attacking?: boolean;
  actionState?: ActionState;
  attackKind?: AttackKind | "";
  onGround?: boolean;
}

interface WaitingFrame { kind: "waiting"; state: "waiting_for_opponent" | "waiting_for_room"; }
interface MatchFoundFrame { kind: "matchFound"; matchId: string; youAreP1: boolean; you: PlayerSnapshot; opponent: PlayerSnapshot; }
interface StateFrame { kind: "state"; frame: number; remainingMs: number; phase: string; you: PlayerSnapshot; opponent: PlayerSnapshot; }
interface OverFrame { kind: "over"; matchId: string; winnerUserId: string; draw: boolean; prizeAmount: number; }
interface ErrorFrame { kind: "error"; message: string; }
export type IncomingFrame = WaitingFrame | MatchFoundFrame | StateFrame | OverFrame | ErrorFrame;

export interface GameHandlers {
  onWaiting?: (f: WaitingFrame) => void;
  onMatchFound?: (f: MatchFoundFrame) => void;
  onState?: (f: StateFrame) => void;
  onOver?: (f: OverFrame) => void;
  onError?: (f: ErrorFrame) => void;
  onOpen?: () => void;
  onClose?: () => void;
}

export class GameSocket {
  private ws: WebSocket | null = null;
  private handlers: GameHandlers = {};
  private closedByUser = false;

  constructor(handlers: GameHandlers = {}) {
    this.handlers = handlers;
  }

  connect() {
    const token = session.read().accessToken;
    if (!token) {
      this.handlers.onError?.({ kind: "error", message: "no token" });
      return;
    }
    const url = `${WS_URL}/ws/game?token=${encodeURIComponent(token)}`;
    const ws = new WebSocket(url);
    this.ws = ws;

    ws.onopen = () => this.handlers.onOpen?.();

    ws.onmessage = (ev) => {
      try {
        const frame = JSON.parse(ev.data) as IncomingFrame;
        switch (frame.kind) {
          case "waiting":    this.handlers.onWaiting?.(frame); break;
          case "matchFound": this.handlers.onMatchFound?.(frame); break;
          case "state":      this.handlers.onState?.(frame); break;
          case "over":       this.handlers.onOver?.(frame); break;
          case "error":      this.handlers.onError?.(frame); break;
        }
      } catch {
        // ignore malformed
      }
    };

    ws.onerror = () => {
      // surface via onclose
    };

    ws.onclose = () => {
      this.ws = null;
      this.handlers.onClose?.();
      // Game sockets are single-match: no auto-reconnect (would resurrect a
      // dead match). The page reloads to start a new one.
    };
  }

  /**
   * Send a per-tick input. Throttle in the caller — typical pattern: send on
   * key state change. `attackKind` is only meaningful when `attack` is true.
   */
  sendInput(moveX: number, moveY: number, attack: boolean, attackKind?: AttackKind) {
    this.send({
      kind: "input",
      moveX,
      moveY,
      attack,
      attackKind: attack && attackKind ? attackKind : "",
    });
  }

  forfeit() {
    this.send({ kind: "forfeit" });
  }

  private send(frame: Record<string, unknown>) {
    if (this.ws?.readyState === WebSocket.OPEN) {
      this.ws.send(JSON.stringify(frame));
    }
  }

  close() {
    this.closedByUser = true;
    this.ws?.close();
    this.ws = null;
  }
}
