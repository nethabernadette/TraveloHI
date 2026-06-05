import { useCallback, useEffect, useLayoutEffect, useRef, useState } from "react";
import { useAuth } from "../../contexts/AuthContext";
import { ChatSocket } from "../../ws/chat";
import type { IncomingMsg, IncomingSeen, IncomingTyping } from "../../ws/chat";
import { getMessages, listConversations, sendMessage as sendMessageRpc } from "../../api/chat";
import type { ChatMessage, Conversation } from "../../data/types";
import { formatTime, timeAgo } from "../../utils/format";
import "./ComplainPage.scss";

export function ComplainPage() {
  const { state } = useAuth();
  const isAdmin = state.user?.role === "admin";

  if (state.status !== "authed") {
    return <div className="complain-page__loading">Loading…</div>;
  }
  return isAdmin ? <AdminComplainView /> : <UserComplainView />;
}

function UserComplainView() {
  const { state } = useAuth();
  const myUserId = state.user?.userId ?? "";

  const [conversationId, setConversationId] = useState<string>("");
  const [messages, setMessages] = useState<ChatMessage[]>([]);
  const [loadingMessages, setLoadingMessages] = useState(true);
  const [draft, setDraft] = useState("");
  const [otherTyping, setOtherTyping] = useState(false);
  const [connected, setConnected] = useState(false);
  const [toast, setToast] = useState("");
  const [lastSeenAt, setLastSeenAt] = useState(0);

  const socketRef = useRef<ChatSocket | null>(null);
  const typingTimer = useRef<number | null>(null);
  const toastTimer = useRef<number | null>(null);
  const listRef = useRef<HTMLDivElement>(null);
  const conversationIdRef = useRef("");
  conversationIdRef.current = conversationId;

  useEffect(() => {
    setLoadingMessages(true);
    getMessages("")
      .then((rows) => {
        setMessages(rows);
        if (rows.length > 0) setConversationId(rows[0].conversationId);
      })
      .catch(() => setMessages([]))
      .finally(() => setLoadingMessages(false));
  }, []);

  useEffect(() => {
    const ws = new ChatSocket({
      onOpen: () => setConnected(true),
      onClose: () => setConnected(false),
      onMessage: (m) => handleIncomingMessage(m),
      onTyping: (t) => handleIncomingTyping(t),
      onSeen: (s) => handleIncomingSeen(s),
    });
    ws.connect("");
    socketRef.current = ws;
    if (typeof Notification !== "undefined" && Notification.permission === "default") {
      Notification.requestPermission().catch(() => {});
    }
    return () => {
      ws.close();
      socketRef.current = null;
      if (toastTimer.current) window.clearTimeout(toastTimer.current);
    };
    
  }, [myUserId]);

  function handleIncomingMessage(m: IncomingMsg) {
    
    if (!conversationIdRef.current && m.conversationId) {
      setConversationId(m.conversationId);
      conversationIdRef.current = m.conversationId;
    }
    if (conversationIdRef.current && m.conversationId && m.conversationId !== conversationIdRef.current) return;
    setMessages((prev) => reconcileMessage(prev, m, myUserId));
    if (m.senderUserId !== myUserId) {
      socketRef.current?.sendSeen();
      showIncomingToast("TraveloHI Support", m.body, setToast, toastTimer);
    }
  }

  function handleIncomingTyping(t: IncomingTyping) {
    if (conversationIdRef.current && t.conversationId && t.conversationId !== conversationIdRef.current) return;
    if (t.senderUserId === myUserId) return;
    setOtherTyping(t.on);
  }

  function handleIncomingSeen(s: IncomingSeen) {
    if (conversationIdRef.current && s.conversationId && s.conversationId !== conversationIdRef.current) return;
    if (s.senderUserId === myUserId) return;
    setLastSeenAt((prev) => (s.at > prev ? s.at : prev));
  }

  useLayoutEffect(() => {
    const el = listRef.current;
    if (!el) return;
    el.scrollTop = el.scrollHeight;
  }, [messages.length, otherTyping]);

  
  useEffect(() => {
    let highest = 0;
    for (const m of messages) {
      if (m.senderId === myUserId && m.seenAt && m.seenAt > highest) {
        highest = m.seenAt;
      }
    }
    if (highest > 0) setLastSeenAt((prev) => (highest > prev ? highest : prev));
  }, [messages, myUserId]);
  
  useEffect(() => {
    if (!connected || messages.length === 0) return;
    socketRef.current?.sendSeen();
  }, [connected, messages.length > 0]);

  const sendDraft = () => {
    const body = draft.trim();
    if (!body) return;
    setDraft("");
    if (typingTimer.current) window.clearTimeout(typingTimer.current);
    typingTimer.current = null;
    socketRef.current?.sendTyping(false);
    submitMessage({
      body,
      myUserId,
      myRole: "user",
      conversationId: conversationIdRef.current,
      socket: socketRef.current,
      setMessages,
    });
  };

  const onDraftChange = (value: string) => {
    setDraft(value);
    if (!socketRef.current) return;
    
    if (value.length === 0) {
      if (typingTimer.current) window.clearTimeout(typingTimer.current);
      typingTimer.current = null;
      socketRef.current.sendTyping(false);
      return;
    }
    if (!typingTimer.current) {
      socketRef.current.sendTyping(true);
    } else {
      window.clearTimeout(typingTimer.current);
    }
    typingTimer.current = window.setTimeout(() => {
      socketRef.current?.sendTyping(false);
      typingTimer.current = null;
    }, 1_500);
  };

  return (
    <div className="complain-page complain-page--single" data-testid="complain-user">
      {toast && <div className="complain-page__toast" data-testid="complain-toast" role="status" aria-live="polite">{toast}</div>}
      <div className="complain-page__panel">
        <header className="complain-page__panel-head">
          <div className="complain-page__peer" data-testid="peer-header">
            <Avatar label="TS" tone="brand" />
            <div className="complain-page__peer-text">
              <h1>TraveloHI Support</h1>
              <p className="complain-page__panel-sub">@travelohi-support · usually replies in a few minutes</p>
            </div>
          </div>
          <span className={`complain-page__pill ${connected ? "complain-page__pill--ok" : ""}`}>
            {connected ? "● Live" : "○ Connecting…"}
          </span>
        </header>
        <div className="complain-page__messages" ref={listRef} data-testid="complain-messages">
          {loadingMessages ? (
            <MessagesSkeleton />
          ) : messages.length === 0 ? (
            <div className="complain-page__empty">No messages yet — say hi to start the conversation.</div>
          ) : (
            messages.map((m) => (
              <MessageBubble key={m.id} m={m} currentUserId={myUserId} lastSeenAt={lastSeenAt} />
            ))
          )}
          {otherTyping && (
            <div className="complain-page__typing" data-testid="typing-indicator">Admin is typing…</div>
          )}
        </div>
        <Composer value={draft} onChange={onDraftChange} onSend={sendDraft} placeholder="Type your message…" disabled={!connected} />
      </div>
    </div>
  );
}


function AdminComplainView() {
  const { state } = useAuth();
  const myUserId = state.user?.userId ?? "";

  const [conversations, setConversations] = useState<Conversation[]>([]);
  const [selected, setSelected] = useState<Conversation | null>(null);
  const [loadingList, setLoadingList] = useState(true);
  const [lobbyConnected, setLobbyConnected] = useState(false);
  const [lobbyToast, setLobbyToast] = useState("");
  const [searchInput, setSearchInput] = useState("");
  const [debouncedSearch, setDebouncedSearch] = useState("");

  const lobbyRef = useRef<ChatSocket | null>(null);
  const toastTimer = useRef<number | null>(null);
  const selectedRef = useRef<Conversation | null>(null);
  selectedRef.current = selected;

  
  useEffect(() => {
    const t = window.setTimeout(() => setDebouncedSearch(searchInput.trim()), 300);
    return () => window.clearTimeout(t);
  }, [searchInput]);
  useEffect(() => {
    let cancelled = false;
    setLoadingList(true);
    listConversations(debouncedSearch)
      .then((rows) => {
        if (cancelled) return;
        setConversations(rows);
        setSelected((prev) => prev ?? rows[0] ?? null);
      })
      .finally(() => {
        if (!cancelled) setLoadingList(false);
      });
    return () => { cancelled = true; };
  }, [debouncedSearch]);
  
  const debouncedSearchRef = useRef(debouncedSearch);
  debouncedSearchRef.current = debouncedSearch;
  const refreshList = useCallback(async () => {
    const rows = await listConversations(debouncedSearchRef.current);
    setConversations(rows);
    return rows;
  }, []);
  
  useEffect(() => {
    const ws = new ChatSocket({
      onOpen: () => setLobbyConnected(true),
      onClose: () => setLobbyConnected(false),
      onMessage: (m) => {
        if (m.senderUserId === myUserId) return;
        const isActive = selectedRef.current?.id === m.conversationId;
        setConversations((prev) =>
          prev.map((c) =>
            c.id === m.conversationId
              ? {
                  ...c,
                  unreadForAdmin: isActive ? c.unreadForAdmin : c.unreadForAdmin + 1,
                  lastMessageAt: m.createdAt,
                  lastMessagePreview: m.body.length > 80 ? m.body.slice(0, 80) + "…" : m.body,
                }
              : c,
          ),
        );
        refreshList().catch(() => {});
        if (!isActive) {
          const conv = conversations.find((c) => c.id === m.conversationId);
          const from = displayName(conv) || "A user";
          showIncomingToast(from, m.body, setLobbyToast, toastTimer);
        }
      },
      onTyping: () => {},
      onSeen: () => {},
    });
    ws.connect("");
    lobbyRef.current = ws;
    if (typeof Notification !== "undefined" && Notification.permission === "default") {
      Notification.requestPermission().catch(() => {});
    }
    return () => {
      ws.close();
      lobbyRef.current = null;
      if (toastTimer.current) window.clearTimeout(toastTimer.current);
    };
    
  }, [myUserId]);

  const handleSelect = (c: Conversation) => {
    setSelected(c);
    setConversations((prev) => prev.map((row) => (row.id === c.id ? { ...row, unreadForAdmin: 0 } : row)));
  };

  return (
    <div className="complain-page complain-page--admin" data-testid="complain-admin">
      {lobbyToast && (
        <div className="complain-page__toast" data-testid="complain-toast" role="status" aria-live="polite">
          {lobbyToast}
        </div>
      )}
      <aside className="complain-page__list">
        <header className="complain-page__list-head">
          <h2>Complaints</h2>
          <span className={`complain-page__pill ${lobbyConnected ? "complain-page__pill--ok" : ""}`} title="Admin live-update channel">
            {lobbyConnected ? "● Live" : "○"}
          </span>
        </header>
        <div className="complain-page__list-search">
          <input
            type="search"
            placeholder="Search by name or email…"
            value={searchInput}
            onChange={(e) => setSearchInput(e.target.value)}
            data-testid="admin-conv-search"
            aria-label="Search conversations"
          />
        </div>
        {loadingList ? (
          <ConversationListSkeleton />
        ) : conversations.length === 0 ? (
          <div className="complain-page__empty" data-testid="conv-empty">
            {debouncedSearch ? "No conversations found." : "No conversations yet."}
          </div>
        ) : (
          <ul className="complain-page__list-items">
            {conversations.map((c) => (
              <li
                key={c.id}
                className={`complain-page__list-item ${selected?.id === c.id ? "active" : ""}`}
                onClick={() => handleSelect(c)}
                data-testid={`conv-${c.id}`}
              >
                <AvatarFor conv={c} />
                <div className="complain-page__list-text">
                  <div className="complain-page__list-name">{displayName(c)}</div>
                  <div className="complain-page__list-preview">{c.lastMessagePreview || "—"}</div>
                </div>
                <div className="complain-page__list-meta">
                  <span>{timeAgo(c.lastMessageAt)}</span>
                  {c.unreadForAdmin > 0 && <span className="complain-page__unread" data-testid={`unread-${c.id}`}>{c.unreadForAdmin}</span>}
                </div>
              </li>
            ))}
          </ul>
        )}
      </aside>
      {selected ? (
        <AdminConversationPanel key={selected.id} conversation={selected} onListRefresh={refreshList} />
      ) : (
        <div className="complain-page__panel complain-page__panel--placeholder">
          Select a conversation to open the chat.
        </div>
      )}
    </div>
  );
}

function AdminConversationPanel({ conversation, onListRefresh }: { conversation: Conversation; onListRefresh: () => Promise<Conversation[]> }) {
  const { state } = useAuth();
  const myUserId = state.user?.userId ?? "";

  const [messages, setMessages] = useState<ChatMessage[]>([]);
  const [loadingMessages, setLoadingMessages] = useState(true);
  const [draft, setDraft] = useState("");
  const [otherTyping, setOtherTyping] = useState(false);
  const [connected, setConnected] = useState(false);
  const [lastSeenAt, setLastSeenAt] = useState(0);

  const socketRef = useRef<ChatSocket | null>(null);
  const typingTimer = useRef<number | null>(null);
  const listRef = useRef<HTMLDivElement>(null);

  useEffect(() => {
    setLoadingMessages(true);
    getMessages(conversation.id)
      .then(setMessages)
      .catch(() => setMessages([]))
      .finally(() => setLoadingMessages(false));
  }, [conversation.id]);

  useEffect(() => {
    const ws = new ChatSocket({
      onOpen: () => setConnected(true),
      onClose: () => setConnected(false),
      onMessage: (m) => {
        if (m.conversationId && m.conversationId !== conversation.id) return;
        setMessages((prev) => reconcileMessage(prev, m, myUserId));
        if (m.senderUserId !== myUserId) {
          ws.sendSeen();
          onListRefresh().catch(() => {});
        }
      },
      onTyping: (t) => {
        if (t.conversationId && t.conversationId !== conversation.id) return;
        if (t.senderUserId === myUserId) return;
        setOtherTyping(t.on);
      },
      onSeen: (s) => {
        if (s.conversationId && s.conversationId !== conversation.id) return;
        if (s.senderUserId === myUserId) return;
        setLastSeenAt((prev) => (s.at > prev ? s.at : prev));
      },
    });
    ws.connect(conversation.id);
    socketRef.current = ws;
    return () => {
      ws.close();
      socketRef.current = null;
    };
  }, [conversation.id, myUserId, onListRefresh]);
  
  useEffect(() => {
    if (!connected || messages.length === 0) return;
    socketRef.current?.sendSeen();
  }, [conversation.id, connected, messages.length > 0]);

  useEffect(() => {
    let highest = 0;
    for (const m of messages) {
      if (m.senderId === myUserId && m.seenAt && m.seenAt > highest) {
        highest = m.seenAt;
      }
    }
    if (highest > 0) setLastSeenAt((prev) => (highest > prev ? highest : prev));
  }, [messages, myUserId]);

  useLayoutEffect(() => {
    const el = listRef.current;
    if (!el) return;
    el.scrollTop = el.scrollHeight;
  }, [messages.length, otherTyping]);

  const sendDraft = () => {
    const body = draft.trim();
    if (!body) return;
    setDraft("");
    if (typingTimer.current) window.clearTimeout(typingTimer.current);
    typingTimer.current = null;
    socketRef.current?.sendTyping(false);
    submitMessage({
      body,
      myUserId,
      myRole: "admin",
      conversationId: conversation.id,
      socket: socketRef.current,
      setMessages,
    });
  };

  const onDraftChange = (value: string) => {
    setDraft(value);
    if (!socketRef.current) return;
    
    if (value.length === 0) {
      if (typingTimer.current) window.clearTimeout(typingTimer.current);
      typingTimer.current = null;
      socketRef.current.sendTyping(false);
      return;
    }
    if (!typingTimer.current) {
      socketRef.current.sendTyping(true);
    } else {
      window.clearTimeout(typingTimer.current);
    }
    typingTimer.current = window.setTimeout(() => {
      socketRef.current?.sendTyping(false);
      typingTimer.current = null;
    }, 1_500);
  };

  const peerName = displayName(conversation);
  const peerHandle = (conversation.userEmail || conversation.userId).split("@")[0];

  return (
    <section className="complain-page__panel" data-testid="admin-panel">
      <header className="complain-page__panel-head">
        <div className="complain-page__peer" data-testid="peer-header">
          <AvatarFor conv={conversation} />
          <div className="complain-page__peer-text">
            <h2>{peerName}</h2>
            <p className="complain-page__panel-sub">@{peerHandle} · {conversation.userEmail}</p>
          </div>
        </div>
        <span className={`complain-page__pill ${connected ? "complain-page__pill--ok" : ""}`}>
          {connected ? "● Live" : "○ Connecting…"}
        </span>
      </header>
      <div className="complain-page__messages" ref={listRef} data-testid="admin-messages">
        {loadingMessages ? (
          <MessagesSkeleton />
        ) : messages.length === 0 ? (
          <div className="complain-page__empty">No messages yet.</div>
        ) : (
          messages.map((m) => (
            <MessageBubble key={m.id} m={m} currentUserId={myUserId} lastSeenAt={lastSeenAt} />
          ))
        )}
        {otherTyping && (
          <div className="complain-page__typing" data-testid="typing-indicator">{peerName || "User"} is typing…</div>
        )}
      </div>
      <Composer value={draft} onChange={onDraftChange} onSend={sendDraft} placeholder={`Reply to ${peerName || "user"}…`} disabled={!connected} />
    </section>
  );
}

function submitMessage(args: {
  body: string;
  myUserId: string;
  myRole: "user" | "admin";
  conversationId: string;
  socket: ChatSocket | null;
  setMessages: React.Dispatch<React.SetStateAction<ChatMessage[]>>;
}) {
  const clientMsgId = `local-${Math.random().toString(36).slice(2)}-${performance.now().toFixed(0)}`;
  
  const nowSec = Math.floor(Date.now() / 1000);
  const optimistic: ChatMessage = {
    id: clientMsgId,
    clientMsgId,
    conversationId: args.conversationId,
    senderId: args.myUserId,
    senderRole: args.myRole,
    body: args.body,
    createdAt: nowSec,
    seenAt: 0,
    pending: true,
  };
  args.setMessages((prev) => [...prev, optimistic]);

  const wsOpen = !!args.socket && args.socket.isOpen();
  if (wsOpen) {
    args.socket!.sendMessage(args.body, clientMsgId);
    return;
  }
  
  
  sendMessageRpc(args.conversationId, args.body, clientMsgId)
    .then((m) => {
      args.setMessages((prev) => replaceOptimistic(prev, clientMsgId, m));
    })
    .catch(() => {
    });
}

function reconcileMessage(prev: ChatMessage[], m: IncomingMsg, myUserId: string): ChatMessage[] {
  const server: ChatMessage = {
    id: m.id,
    conversationId: m.conversationId,
    senderId: m.senderUserId,
    senderRole: m.senderRole === "admin" ? "admin" : "user",
    body: m.body,
    createdAt: m.createdAt,
    seenAt: m.seenAt ?? 0,
  };
  if (m.clientMsgId && m.senderUserId === myUserId) {
    const idx = prev.findIndex((p) => p.clientMsgId === m.clientMsgId);
    if (idx >= 0) {
      const copy = prev.slice();
      copy[idx] = server;
      return copy;
    }
  }
  if (prev.some((p) => p.id === server.id)) return prev;
  return [...prev, server];
}

function replaceOptimistic(prev: ChatMessage[], clientMsgId: string, server: ChatMessage): ChatMessage[] {
  const idx = prev.findIndex((p) => p.clientMsgId === clientMsgId);
  if (idx < 0) return [...prev, server];
  const copy = prev.slice();
  copy[idx] = server;
  return copy;
}

function isOwnMessage(m: ChatMessage, currentUserId: string): boolean {
  return !!currentUserId && m.senderId === currentUserId;
}

function MessageBubble({ m, currentUserId, lastSeenAt }: { m: ChatMessage; currentUserId: string; lastSeenAt: number }) {
  const mine = isOwnMessage(m, currentUserId);

  const seen = mine && !m.pending && (
    (m.seenAt && m.seenAt > 0) ||
    (lastSeenAt > 0 && m.createdAt <= lastSeenAt)
  );
  let ticks = "";
  let title = "";
  if (mine) {
    if (m.pending) { ticks = "•"; title = "Sending…"; }
    else if (seen) { ticks = "✓✓"; title = "Read"; }
    else { ticks = "✓"; title = "Sent"; }
  }
  return (
    <div
      className={`complain-page__bubble ${mine ? "mine" : "theirs"} ${m.pending ? "pending" : ""}`}
      data-testid={`bubble-${m.id}`}
      data-side={mine ? "right" : "left"}
      data-sender-id={m.senderId}
    >
      <div className="complain-page__bubble-body">{m.body}</div>
      <div className="complain-page__bubble-meta">
        <span>{formatTime(m.createdAt)}</span>
        {ticks && <span title={title} className={seen ? "complain-page__seen" : ""} data-testid={`ticks-${m.id}`}>{ticks}</span>}
      </div>
    </div>
  );
}

function Composer({
  value,
  onChange,
  onSend,
  placeholder,
  disabled,
}: {
  value: string;
  onChange: (v: string) => void;
  onSend: () => void;
  placeholder: string;
  disabled?: boolean;
}) {
  const onKey = (e: React.KeyboardEvent<HTMLTextAreaElement>) => {
    if (e.key === "Enter" && !e.shiftKey) {
      e.preventDefault();
      onSend();
    }
  };
  return (
    <footer className="complain-page__composer">
      <textarea
        value={value}
        onChange={(e) => onChange(e.target.value)}
        onKeyDown={onKey}
        placeholder={placeholder}
        disabled={disabled}
        rows={1}
        data-testid="complain-input"
      />
      <button type="button" onClick={onSend} disabled={disabled || !value.trim()} data-testid="complain-send">
        Send
      </button>
    </footer>
  );
}

function MessagesSkeleton() {
  const rows = [false, true, false, true, false, true];
  return (
    <div className="complain-page__skeletons" data-testid="messages-skeleton" aria-hidden>
      {rows.map((mine, i) => (
        <div
          key={i}
          className={`complain-page__skeleton-bubble ${mine ? "complain-page__skeleton-bubble--mine" : ""}`}
          style={{ width: `${45 + ((i * 13) % 35)}%` }}
        />
      ))}
    </div>
  );
}

function ConversationListSkeleton() {
  return (
    <div className="complain-page__list-skeletons" data-testid="conversations-skeleton" aria-hidden>
      {[0, 1, 2, 3, 4, 5].map((i) => (
        <div key={i} className="complain-page__skeleton-row">
          <div className="complain-page__skeleton-avatar" />
          <div className="complain-page__skeleton-lines">
            <div className="complain-page__skeleton-line complain-page__skeleton-line--title" />
            <div className="complain-page__skeleton-line" />
          </div>
        </div>
      ))}
    </div>
  );
}

function displayName(c?: Conversation | null): string {
  if (!c) return "";
  const full = `${c.userFirstName ?? ""} ${c.userLastName ?? ""}`.trim();
  if (full) return full;
  if (c.userEmail) return c.userEmail;
  if (c.userId) return c.userId.slice(0, 8) + "…";
  return "Unknown user";
}

function AvatarFor({ conv }: { conv: Conversation }) {
  if (conv.userAvatarUrl) {
    return (
      <img
        className="complain-page__avatar-img"
        src={conv.userAvatarUrl}
        alt={displayName(conv)}
        data-testid={`avatar-${conv.id}`}
      />
    );
  }
  return <Avatar label={initialsOf(conv)} tone="neutral" />;
}

function Avatar({ label, tone }: { label: string; tone: "brand" | "neutral" }) {
  return (
    <span className={`complain-page__avatar complain-page__avatar--${tone}`} aria-hidden>
      {label}
    </span>
  );
}

function initialsOf(c: Conversation): string {
  const f = (c.userFirstName ?? "").trim();
  const l = (c.userLastName ?? "").trim();
  if (f && l) return (f[0] + l[0]).toUpperCase();
  if (f) return f.slice(0, 2).toUpperCase();
  if (l) return l.slice(0, 2).toUpperCase();
  return initialsFromEmail(c.userEmail);
}

function initialsFromEmail(email: string): string {
  if (!email) return "??";
  const local = email.split("@")[0];
  const parts = local.split(/[._-]/).filter(Boolean);
  if (parts.length >= 2) return (parts[0][0] + parts[1][0]).toUpperCase();
  return local.slice(0, 2).toUpperCase();
}

function showIncomingToast(
  from: string,
  body: string,
  setToast: (s: string) => void,
  timerRef: React.MutableRefObject<number | null>,
) {
  const preview = body.length > 80 ? body.slice(0, 80) + "…" : body;
  setToast(`${from}: ${preview}`);
  if (timerRef.current) window.clearTimeout(timerRef.current);
  timerRef.current = window.setTimeout(() => setToast(""), 4_000);
  if (
    typeof document !== "undefined" &&
    document.visibilityState === "hidden" &&
    typeof Notification !== "undefined" &&
    Notification.permission === "granted"
  ) {
    try {
      new Notification(from, { body: preview });
    } catch {}
  }
}
