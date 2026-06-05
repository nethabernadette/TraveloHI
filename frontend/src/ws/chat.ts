

import { session } from "../api/client";

const WS_URL = (import.meta as any).env.VITE_CHAT_WS_URL ?? "ws://localhost:9108";

export interface IncomingMsg {
  kind: "msg";
  conversationId: string;
  id: string;
  senderUserId: string;
  senderRole: string;


  receiverUserId?: string;
  body: string;
  createdAt: number;
  seenAt?: number;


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
        
      }
    };

    ws.onerror = () => {
      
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
    
    const delay = Math.min(500 * 2 ** this.retries, 10_000);
    this.retries++;
    this.reconnectTimer = window.setTimeout(() => this.openSocket(), delay);
  }

  sendMessage(body: string, clientMsgId = "") {
    this.send({ kind: "msg", body, clientMsgId });
  }

   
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
