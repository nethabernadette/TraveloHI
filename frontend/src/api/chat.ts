// Unary chat RPCs. WebSocket (ws/chat.ts) carries everything live; this file
// is used for the initial history load + the admin's conversation list +
// MarkSeen on focus changes.

import { chatClient, authMeta } from "./client";
import type { Message as PbMessage, Conversation as PbConversation } from "../proto/chat";
import type { Conversation, ChatMessage } from "../data/types";

function toConversation(c: PbConversation): Conversation {
  return {
    id: c.id,
    userId: c.userId,
    userEmail: c.userEmail,
    lastMessageAt: c.lastMessageAt,
    unreadForAdmin: c.unreadForAdmin,
    unreadForUser: c.unreadForUser,
    userFirstName: c.userFirstName ?? "",
    userLastName: c.userLastName ?? "",
    userAvatarUrl: c.userAvatarUrl ?? "",
    lastMessagePreview: c.lastMessagePreview ?? "",
  };
}

function toMessage(m: PbMessage): ChatMessage {
  return {
    id: m.id,
    conversationId: m.conversationId,
    senderId: m.senderId,
    senderRole: m.senderRole === "admin" ? "admin" : "user",
    body: m.body,
    createdAt: m.createdAt,
    seenAt: m.seenAt,
  };
}

// listConversations supports a combined search input (matches email, first
// name, last name on the backend). Empty `search` returns the full list.
export async function listConversations(search = ""): Promise<Conversation[]> {
  const res = await chatClient.ListConversations(
    { page: 1, pageSize: 50, search, emailContains: "" },
    authMeta(),
  );
  return res.conversations.map(toConversation);
}

export async function getMessages(conversationId: string): Promise<ChatMessage[]> {
  const res = await chatClient.GetMessages(
    { conversationId, page: 1, pageSize: 100 },
    authMeta(),
  );
  return res.messages.map(toMessage);
}

export async function markSeen(conversationId: string): Promise<void> {
  await chatClient.MarkSeen({ conversationId, upTo: 0 }, authMeta());
}

// sendMessage is the unary fallback used by the optimistic-insert path if
// the WS isn't connected. The clientMsgId is echoed back so the caller can
// reconcile its optimistic row with the server-authoritative one.
export async function sendMessage(
  conversationId: string,
  body: string,
  clientMsgId = "",
): Promise<ChatMessage> {
  const m = await chatClient.SendMessage(
    { conversationId, body, clientMsgId },
    authMeta(),
  );
  return toMessage(m);
}

// getMyConversationId — preserved for callers; the WS path doesn't need it.
export function getMyConversationId(): string {
  return "";
}
