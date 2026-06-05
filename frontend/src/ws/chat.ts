// ChatSocket — native WebSocket client for the chat-service WS endpoint.
// See docs/websocket-migration.md for the wire protocol. Auto-reconnect with
// exponential backoff handles transient drops (Wi-Fi switch, server reboot)
// without losing the page-level subscription.
//
// Every server frame now carries `conversationId` so callers can both:
//   - verify the frame belongs to the conversation they're rendering, and
//   - dispatch lobby (multi-conversation) frames to the right list-item
//     when the admin opens a global lobby socket.

import { session } from "../api/client";

const WS_URL = (import.meta as any).env.VITE_CHAT_WS_URL ?? "ws://localhost:9108";

export interface IncomingMsg {
  kind: "msg";
  conversationId: string;
  id: string;
  senderUserId: string;
  senderRole: string;
  // receiverUserId is the intended audience. Empty when the message is
  // user→admin (any admin can receive). Set to the conversation's user_id
  // when admin→user.
  receiverUserId?: string;
  body: string;
  createdAt: number;
  seenAt?: number;
  // clientMsgId is echoed back by the server when the originator included
  // one on the outbound send frame. Used by the sender to dedupe its
  // optimistic insert against the server-confirmed row.
  clientMsgId?: string;
}
export interface IncomingTyping {
  kind: "typing";
  conversationId: string;
  senderUserId: string;
  senderRole: string;
  receiverUserId?: string;
  on: boolean;
}
export interface IncomingSeen {
  kind: "seen";
  conversationId: string;
  senderUserId: string;
  receiverUserId?: string;
  at: number;
}
export interface IncomingError {
  kind: "error";
  message: string;
}
export type IncomingFrame =
  | IncomingMsg
  | IncomingTyping
  | IncomingSeen
  | IncomingError;

export interface ChatHandlers {
  onMessage?: (m: IncomingMsg) => void;
  onTyping?: (t: IncomingTyping) => void;
  onSeen?: (s: IncomingSeen) => void;
  onError?: (e: IncomingError) => void;
  onOpen?: () => void;
  onClose?: () => void;
}

export class ChatSocket {
  private ws: WebSocket | null = null;
  private handlers: ChatHandlers = {};
  private conversationId = "";
  private retries = 0;
  private closedByUser = false;
  private reconnectTimer: number | null = null;

  constructor(handlers: ChatHandlers = {}) {
    this.handlers = handlers;
  }

  /** Open the socket. Pass conversationId="" for end-users (server resolves). */
  connect(conversationId: string) {
    this.closedByUser = false;
    this.conversationId = conversationId;
    this.openSocket();
  }

  private openSocket() {
    const token = session.read().accessToken;
    if (!token) {
      this.handlers.onError?.({ kind: "error", message: "no token" });
      return;
    }
    const url = `${WS_URL}/ws/chat?token=${encodeURIComponent(token)}`;
    const ws = new WebSocket(url);
    this.ws = ws;

    ws.onopen = () => {
      this.retries = 0;
      // Always send hello first.
      ws.send(JSON.stringify({ kind: "hello", conversationId: this.conversationId }));
      this.handlers.onOpen?.();
    };

    ws.onmessage = (ev) => {
      try {
        const frame = JSON.parse(ev.data) as IncomingFrame;
        switch (frame.kind) {
          case "msg":     this.handlers.onMessage?.(frame); break;
          case "typing":  this.handlers.onTyping?.(frame); break;
          case "seen":    this.handlers.onSeen?.(frame); break;
          case "error":   this.handlers.onError?.(frame); break;
        }
      } catch {
        // Drop malformed frames silently — defensive against partial writes.
      }
    };

    ws.onerror = () => {
      // onerror fires before onclose; rely on onclose to schedule reconnect.
    };

    ws.onclose = () => {
      this.ws = null;
      this.handlers.onClose?.();
      if (!this.closedByUser) {
        this.scheduleReconnect();
      }
    };
  }

  private scheduleReconnect() {
    // Backoff: 0.5s, 1s, 2s, 4s, 8s, then cap at 10s.
    const delay = Math.min(500 * 2 ** this.retries, 10_000);
    this.retries++;
    this.reconnectTimer = window.setTimeout(() => this.openSocket(), delay);
  }

  sendMessage(body: string, clientMsgId = "") {
    this.send({ kind: "msg", body, clientMsgId });
  }

  /** Is the underlying socket currently in the OPEN state? */
  isOpen(): boolean {
    return this.ws?.readyState === WebSocket.OPEN;
  }

  sendTyping(on: boolean) {
    this.send({ kind: "typing", on });
  }

  sendSeen(upToMessageId = "") {
    this.send({ kind: "seen", upToMessageId });
  }

  private send(frame: Record<string, unknown>) {
    if (this.ws?.readyState === WebSocket.OPEN) {
      this.ws.send(JSON.stringify(frame));
    }
  }

  close() {
    this.closedByUser = true;
    if (this.reconnectTimer) {
      window.clearTimeout(this.reconnectTimer);
      this.reconnectTimer = null;
    }
    this.ws?.close();
    this.ws = null;
  }
}
