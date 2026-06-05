

import { BinaryReader, BinaryWriter } from "@bufbuild/protobuf/wire";
import { grpc } from "@improbable-eng/grpc-web";
import { BrowserHeaders } from "browser-headers";
import { Observable } from "rxjs";
import { share } from "rxjs/operators";
import { Empty } from "./common";

export const protobufPackage = "travelohi.chat";

export interface PingResponse {
  message: string;
}

export interface ConnectInit {


  conversationId: string;
}

export interface SendMessage {
  body: string;
}

export interface Typing {
  isTyping: boolean;
}

export interface ClientFrame {
  init?: ConnectInit | undefined;
  send?: SendMessage | undefined;
  typing?: Typing | undefined;
}

export interface Message {
  id: string;
  conversationId: string;
  senderId: string;
   
  senderRole: string;
  body: string;
  createdAt: number;
   
  seenAt: number;


  clientMsgId: string;


  receiverId: string;
}

export interface TypingEvent {
  conversationId: string;
  fromUserId: string;
  fromRole: string;
  isTyping: boolean;


  receiverId: string;
}

export interface SeenEvent {
  conversationId: string;
  byUserId: string;
   
  upTo: number;


  receiverId: string;
}

export interface ServerFrame {
  message?: Message | undefined;
  typing?: TypingEvent | undefined;
  seen?: SeenEvent | undefined;
}

export interface Conversation {
  id: string;
  userId: string;
   
  userEmail: string;
  lastMessageAt: number;
  unreadForAdmin: number;
  unreadForUser: number;


  userFirstName: string;
  userLastName: string;
   
  userAvatarUrl: string;


  lastMessagePreview: string;
}

export interface ListConversationsRequest {
  page: number;
  pageSize: number;


  search: string;
   
  emailContains: string;
}

export interface ListConversationsResponse {
  conversations: Conversation[];
  page: number;
  pageSize: number;
  total: number;
}

export interface GetMessagesRequest {
   
  conversationId: string;
  page: number;
  pageSize: number;
}

export interface GetMessagesResponse {
  messages: Message[];
  page: number;
  pageSize: number;
  total: number;
}

export interface MarkSeenRequest {
  conversationId: string;
   
  upTo: number;
}

export interface SendMessageRequest {


  conversationId: string;
  body: string;


  clientMsgId: string;
}

function createBasePingResponse(): PingResponse {
  return { message: "" };
}

export const PingResponse: MessageFns<PingResponse> = {
  encode(message: PingResponse, writer: BinaryWriter = new BinaryWriter()): BinaryWriter {
    if (message.message !== "") {
      writer.uint32(10).string(message.message);
    }
    return writer;
  },

  decode(input: BinaryReader | Uint8Array, length?: number): PingResponse {
    const reader = input instanceof BinaryReader ? input : new BinaryReader(input);
    const end = length === undefined ? reader.len : reader.pos + length;
    const message = createBasePingResponse();
    while (reader.pos < end) {
      const tag = reader.uint32();
      switch (tag >>> 3) {
        case 1: {
          if (tag !== 10) {
            break;
          }

          message.message = reader.string();
          continue;
        }
      }
      if ((tag & 7) === 4 || tag === 0) {
        break;
      }
      reader.skip(tag & 7);
    }
    return message;
  },

  fromJSON(object: any): PingResponse {
    return { message: isSet(object.message) ? globalThis.String(object.message) : "" };
  },

  toJSON(message: PingResponse): unknown {
    const obj: any = {};
    if (message.message !== "") {
      obj.message = message.message;
    }
    return obj;
  },

  create(base?: DeepPartial<PingResponse>): PingResponse {
    return PingResponse.fromPartial(base ?? {});
  },
  fromPartial(object: DeepPartial<PingResponse>): PingResponse {
    const message = createBasePingResponse();
    message.message = object.message ?? "";
    return message;
  },
};

function createBaseConnectInit(): ConnectInit {
  return { conversationId: "" };
}

export const ConnectInit: MessageFns<ConnectInit> = {
  encode(message: ConnectInit, writer: BinaryWriter = new BinaryWriter()): BinaryWriter {
    if (message.conversationId !== "") {
      writer.uint32(10).string(message.conversationId);
    }
    return writer;
  },

  decode(input: BinaryReader | Uint8Array, length?: number): ConnectInit {
    const reader = input instanceof BinaryReader ? input : new BinaryReader(input);
    const end = length === undefined ? reader.len : reader.pos + length;
    const message = createBaseConnectInit();
    while (reader.pos < end) {
      const tag = reader.uint32();
      switch (tag >>> 3) {
        case 1: {
          if (tag !== 10) {
            break;
          }

          message.conversationId = reader.string();
          continue;
        }
      }
      if ((tag & 7) === 4 || tag === 0) {
        break;
      }
      reader.skip(tag & 7);
    }
    return message;
  },

  fromJSON(object: any): ConnectInit {
    return {
      conversationId: isSet(object.conversationId)
        ? globalThis.String(object.conversationId)
        : isSet(object.conversation_id)
        ? globalThis.String(object.conversation_id)
        : "",
    };
  },

  toJSON(message: ConnectInit): unknown {
    const obj: any = {};
    if (message.conversationId !== "") {
      obj.conversationId = message.conversationId;
    }
    return obj;
  },

  create(base?: DeepPartial<ConnectInit>): ConnectInit {
    return ConnectInit.fromPartial(base ?? {});
  },
  fromPartial(object: DeepPartial<ConnectInit>): ConnectInit {
    const message = createBaseConnectInit();
    message.conversationId = object.conversationId ?? "";
    return message;
  },
};

function createBaseSendMessage(): SendMessage {
  return { body: "" };
}

export const SendMessage: MessageFns<SendMessage> = {
  encode(message: SendMessage, writer: BinaryWriter = new BinaryWriter()): BinaryWriter {
    if (message.body !== "") {
      writer.uint32(10).string(message.body);
    }
    return writer;
  },

  decode(input: BinaryReader | Uint8Array, length?: number): SendMessage {
    const reader = input instanceof BinaryReader ? input : new BinaryReader(input);
    const end = length === undefined ? reader.len : reader.pos + length;
    const message = createBaseSendMessage();
    while (reader.pos < end) {
      const tag = reader.uint32();
      switch (tag >>> 3) {
        case 1: {
          if (tag !== 10) {
            break;
          }

          message.body = reader.string();
          continue;
        }
      }
      if ((tag & 7) === 4 || tag === 0) {
        break;
      }
      reader.skip(tag & 7);
    }
    return message;
  },

  fromJSON(object: any): SendMessage {
    return { body: isSet(object.body) ? globalThis.String(object.body) : "" };
  },

  toJSON(message: SendMessage): unknown {
    const obj: any = {};
    if (message.body !== "") {
      obj.body = message.body;
    }
    return obj;
  },

  create(base?: DeepPartial<SendMessage>): SendMessage {
    return SendMessage.fromPartial(base ?? {});
  },
  fromPartial(object: DeepPartial<SendMessage>): SendMessage {
    const message = createBaseSendMessage();
    message.body = object.body ?? "";
    return message;
  },
};

function createBaseTyping(): Typing {
  return { isTyping: false };
}

export const Typing: MessageFns<Typing> = {
  encode(message: Typing, writer: BinaryWriter = new BinaryWriter()): BinaryWriter {
    if (message.isTyping !== false) {
      writer.uint32(8).bool(message.isTyping);
    }
    return writer;
  },

  decode(input: BinaryReader | Uint8Array, length?: number): Typing {
    const reader = input instanceof BinaryReader ? input : new BinaryReader(input);
    const end = length === undefined ? reader.len : reader.pos + length;
    const message = createBaseTyping();
    while (reader.pos < end) {
      const tag = reader.uint32();
      switch (tag >>> 3) {
        case 1: {
          if (tag !== 8) {
            break;
          }

          message.isTyping = reader.bool();
          continue;
        }
      }
      if ((tag & 7) === 4 || tag === 0) {
        break;
      }
      reader.skip(tag & 7);
    }
    return message;
  },

  fromJSON(object: any): Typing {
    return {
      isTyping: isSet(object.isTyping)
        ? globalThis.Boolean(object.isTyping)
        : isSet(object.is_typing)
        ? globalThis.Boolean(object.is_typing)
        : false,
    };
  },

  toJSON(message: Typing): unknown {
    const obj: any = {};
    if (message.isTyping !== false) {
      obj.isTyping = message.isTyping;
    }
    return obj;
  },

  create(base?: DeepPartial<Typing>): Typing {
    return Typing.fromPartial(base ?? {});
  },
  fromPartial(object: DeepPartial<Typing>): Typing {
    const message = createBaseTyping();
    message.isTyping = object.isTyping ?? false;
    return message;
  },
};

function createBaseClientFrame(): ClientFrame {
  return { init: undefined, send: undefined, typing: undefined };
}

export const ClientFrame: MessageFns<ClientFrame> = {
  encode(message: ClientFrame, writer: BinaryWriter = new BinaryWriter()): BinaryWriter {
    if (message.init !== undefined) {
      ConnectInit.encode(message.init, writer.uint32(10).fork()).join();
    }
    if (message.send !== undefined) {
      SendMessage.encode(message.send, writer.uint32(18).fork()).join();
    }
    if (message.typing !== undefined) {
      Typing.encode(message.typing, writer.uint32(26).fork()).join();
    }
    return writer;
  },

  decode(input: BinaryReader | Uint8Array, length?: number): ClientFrame {
    const reader = input instanceof BinaryReader ? input : new BinaryReader(input);
    const end = length === undefined ? reader.len : reader.pos + length;
    const message = createBaseClientFrame();
    while (reader.pos < end) {
      const tag = reader.uint32();
      switch (tag >>> 3) {
        case 1: {
          if (tag !== 10) {
            break;
          }

          message.init = ConnectInit.decode(reader, reader.uint32());
          continue;
        }
        case 2: {
          if (tag !== 18) {
            break;
          }

          message.send = SendMessage.decode(reader, reader.uint32());
          continue;
        }
        case 3: {
          if (tag !== 26) {
            break;
          }

          message.typing = Typing.decode(reader, reader.uint32());
          continue;
        }
      }
      if ((tag & 7) === 4 || tag === 0) {
        break;
      }
      reader.skip(tag & 7);
    }
    return message;
  },

  fromJSON(object: any): ClientFrame {
    return {
      init: isSet(object.init) ? ConnectInit.fromJSON(object.init) : undefined,
      send: isSet(object.send) ? SendMessage.fromJSON(object.send) : undefined,
      typing: isSet(object.typing) ? Typing.fromJSON(object.typing) : undefined,
    };
  },

  toJSON(message: ClientFrame): unknown {
    const obj: any = {};
    if (message.init !== undefined) {
      obj.init = ConnectInit.toJSON(message.init);
    }
    if (message.send !== undefined) {
      obj.send = SendMessage.toJSON(message.send);
    }
    if (message.typing !== undefined) {
      obj.typing = Typing.toJSON(message.typing);
    }
    return obj;
  },

  create(base?: DeepPartial<ClientFrame>): ClientFrame {
    return ClientFrame.fromPartial(base ?? {});
  },
  fromPartial(object: DeepPartial<ClientFrame>): ClientFrame {
    const message = createBaseClientFrame();
    message.init = (object.init !== undefined && object.init !== null)
      ? ConnectInit.fromPartial(object.init)
      : undefined;
    message.send = (object.send !== undefined && object.send !== null)
      ? SendMessage.fromPartial(object.send)
      : undefined;
    message.typing = (object.typing !== undefined && object.typing !== null)
      ? Typing.fromPartial(object.typing)
      : undefined;
    return message;
  },
};

function createBaseMessage(): Message {
  return {
    id: "",
    conversationId: "",
    senderId: "",
    senderRole: "",
    body: "",
    createdAt: 0,
    seenAt: 0,
    clientMsgId: "",
    receiverId: "",
  };
}

export const Message: MessageFns<Message> = {
  encode(message: Message, writer: BinaryWriter = new BinaryWriter()): BinaryWriter {
    if (message.id !== "") {
      writer.uint32(10).string(message.id);
    }
    if (message.conversationId !== "") {
      writer.uint32(18).string(message.conversationId);
    }
    if (message.senderId !== "") {
      writer.uint32(26).string(message.senderId);
    }
    if (message.senderRole !== "") {
      writer.uint32(34).string(message.senderRole);
    }
    if (message.body !== "") {
      writer.uint32(42).string(message.body);
    }
    if (message.createdAt !== 0) {
      writer.uint32(48).int64(message.createdAt);
    }
    if (message.seenAt !== 0) {
      writer.uint32(56).int64(message.seenAt);
    }
    if (message.clientMsgId !== "") {
      writer.uint32(66).string(message.clientMsgId);
    }
    if (message.receiverId !== "") {
      writer.uint32(74).string(message.receiverId);
    }
    return writer;
  },

  decode(input: BinaryReader | Uint8Array, length?: number): Message {
    const reader = input instanceof BinaryReader ? input : new BinaryReader(input);
    const end = length === undefined ? reader.len : reader.pos + length;
    const message = createBaseMessage();
    while (reader.pos < end) {
      const tag = reader.uint32();
      switch (tag >>> 3) {
        case 1: {
          if (tag !== 10) {
            break;
          }

          message.id = reader.string();
          continue;
        }
        case 2: {
          if (tag !== 18) {
            break;
          }

          message.conversationId = reader.string();
          continue;
        }
        case 3: {
          if (tag !== 26) {
            break;
          }

          message.senderId = reader.string();
          continue;
        }
        case 4: {
          if (tag !== 34) {
            break;
          }

          message.senderRole = reader.string();
          continue;
        }
        case 5: {
          if (tag !== 42) {
            break;
          }

          message.body = reader.string();
          continue;
        }
        case 6: {
          if (tag !== 48) {
            break;
          }

          message.createdAt = longToNumber(reader.int64());
          continue;
        }
        case 7: {
          if (tag !== 56) {
            break;
          }

          message.seenAt = longToNumber(reader.int64());
          continue;
        }
        case 8: {
          if (tag !== 66) {
            break;
          }

          message.clientMsgId = reader.string();
          continue;
        }
        case 9: {
          if (tag !== 74) {
            break;
          }

          message.receiverId = reader.string();
          continue;
        }
      }
      if ((tag & 7) === 4 || tag === 0) {
        break;
      }
      reader.skip(tag & 7);
    }
    return message;
  },

  fromJSON(object: any): Message {
    return {
      id: isSet(object.id) ? globalThis.String(object.id) : "",
      conversationId: isSet(object.conversationId)
        ? globalThis.String(object.conversationId)
        : isSet(object.conversation_id)
        ? globalThis.String(object.conversation_id)
        : "",
      senderId: isSet(object.senderId)
        ? globalThis.String(object.senderId)
        : isSet(object.sender_id)
        ? globalThis.String(object.sender_id)
        : "",
      senderRole: isSet(object.senderRole)
        ? globalThis.String(object.senderRole)
        : isSet(object.sender_role)
        ? globalThis.String(object.sender_role)
        : "",
      body: isSet(object.body) ? globalThis.String(object.body) : "",
      createdAt: isSet(object.createdAt)
        ? globalThis.Number(object.createdAt)
        : isSet(object.created_at)
        ? globalThis.Number(object.created_at)
        : 0,
      seenAt: isSet(object.seenAt)
        ? globalThis.Number(object.seenAt)
        : isSet(object.seen_at)
        ? globalThis.Number(object.seen_at)
        : 0,
      clientMsgId: isSet(object.clientMsgId)
        ? globalThis.String(object.clientMsgId)
        : isSet(object.client_msg_id)
        ? globalThis.String(object.client_msg_id)
        : "",
      receiverId: isSet(object.receiverId)
        ? globalThis.String(object.receiverId)
        : isSet(object.receiver_id)
        ? globalThis.String(object.receiver_id)
        : "",
    };
  },

  toJSON(message: Message): unknown {
    const obj: any = {};
    if (message.id !== "") {
      obj.id = message.id;
    }
    if (message.conversationId !== "") {
      obj.conversationId = message.conversationId;
    }
    if (message.senderId !== "") {
      obj.senderId = message.senderId;
    }
    if (message.senderRole !== "") {
      obj.senderRole = message.senderRole;
    }
    if (message.body !== "") {
      obj.body = message.body;
    }
    if (message.createdAt !== 0) {
      obj.createdAt = Math.round(message.createdAt);
    }
    if (message.seenAt !== 0) {
      obj.seenAt = Math.round(message.seenAt);
    }
    if (message.clientMsgId !== "") {
      obj.clientMsgId = message.clientMsgId;
    }
    if (message.receiverId !== "") {
      obj.receiverId = message.receiverId;
    }
    return obj;
  },

  create(base?: DeepPartial<Message>): Message {
    return Message.fromPartial(base ?? {});
  },
  fromPartial(object: DeepPartial<Message>): Message {
    const message = createBaseMessage();
    message.id = object.id ?? "";
    message.conversationId = object.conversationId ?? "";
    message.senderId = object.senderId ?? "";
    message.senderRole = object.senderRole ?? "";
    message.body = object.body ?? "";
    message.createdAt = object.createdAt ?? 0;
    message.seenAt = object.seenAt ?? 0;
    message.clientMsgId = object.clientMsgId ?? "";
    message.receiverId = object.receiverId ?? "";
    return message;
  },
};

function createBaseTypingEvent(): TypingEvent {
  return { conversationId: "", fromUserId: "", fromRole: "", isTyping: false, receiverId: "" };
}

export const TypingEvent: MessageFns<TypingEvent> = {
  encode(message: TypingEvent, writer: BinaryWriter = new BinaryWriter()): BinaryWriter {
    if (message.conversationId !== "") {
      writer.uint32(10).string(message.conversationId);
    }
    if (message.fromUserId !== "") {
      writer.uint32(18).string(message.fromUserId);
    }
    if (message.fromRole !== "") {
      writer.uint32(26).string(message.fromRole);
    }
    if (message.isTyping !== false) {
      writer.uint32(32).bool(message.isTyping);
    }
    if (message.receiverId !== "") {
      writer.uint32(42).string(message.receiverId);
    }
    return writer;
  },

  decode(input: BinaryReader | Uint8Array, length?: number): TypingEvent {
    const reader = input instanceof BinaryReader ? input : new BinaryReader(input);
    const end = length === undefined ? reader.len : reader.pos + length;
    const message = createBaseTypingEvent();
    while (reader.pos < end) {
      const tag = reader.uint32();
      switch (tag >>> 3) {
        case 1: {
          if (tag !== 10) {
            break;
          }

          message.conversationId = reader.string();
          continue;
        }
        case 2: {
          if (tag !== 18) {
            break;
          }

          message.fromUserId = reader.string();
          continue;
        }
        case 3: {
          if (tag !== 26) {
            break;
          }

          message.fromRole = reader.string();
          continue;
        }
        case 4: {
          if (tag !== 32) {
            break;
          }

          message.isTyping = reader.bool();
          continue;
        }
        case 5: {
          if (tag !== 42) {
            break;
          }

          message.receiverId = reader.string();
          continue;
        }
      }
      if ((tag & 7) === 4 || tag === 0) {
        break;
      }
      reader.skip(tag & 7);
    }
    return message;
  },

  fromJSON(object: any): TypingEvent {
    return {
      conversationId: isSet(object.conversationId)
        ? globalThis.String(object.conversationId)
        : isSet(object.conversation_id)
        ? globalThis.String(object.conversation_id)
        : "",
      fromUserId: isSet(object.fromUserId)
        ? globalThis.String(object.fromUserId)
        : isSet(object.from_user_id)
        ? globalThis.String(object.from_user_id)
        : "",
      fromRole: isSet(object.fromRole)
        ? globalThis.String(object.fromRole)
        : isSet(object.from_role)
        ? globalThis.String(object.from_role)
        : "",
      isTyping: isSet(object.isTyping)
        ? globalThis.Boolean(object.isTyping)
        : isSet(object.is_typing)
        ? globalThis.Boolean(object.is_typing)
        : false,
      receiverId: isSet(object.receiverId)
        ? globalThis.String(object.receiverId)
        : isSet(object.receiver_id)
        ? globalThis.String(object.receiver_id)
        : "",
    };
  },

  toJSON(message: TypingEvent): unknown {
    const obj: any = {};
    if (message.conversationId !== "") {
      obj.conversationId = message.conversationId;
    }
    if (message.fromUserId !== "") {
      obj.fromUserId = message.fromUserId;
    }
    if (message.fromRole !== "") {
      obj.fromRole = message.fromRole;
    }
    if (message.isTyping !== false) {
      obj.isTyping = message.isTyping;
    }
    if (message.receiverId !== "") {
      obj.receiverId = message.receiverId;
    }
    return obj;
  },

  create(base?: DeepPartial<TypingEvent>): TypingEvent {
    return TypingEvent.fromPartial(base ?? {});
  },
  fromPartial(object: DeepPartial<TypingEvent>): TypingEvent {
    const message = createBaseTypingEvent();
    message.conversationId = object.conversationId ?? "";
    message.fromUserId = object.fromUserId ?? "";
    message.fromRole = object.fromRole ?? "";
    message.isTyping = object.isTyping ?? false;
    message.receiverId = object.receiverId ?? "";
    return message;
  },
};

function createBaseSeenEvent(): SeenEvent {
  return { conversationId: "", byUserId: "", upTo: 0, receiverId: "" };
}

export const SeenEvent: MessageFns<SeenEvent> = {
  encode(message: SeenEvent, writer: BinaryWriter = new BinaryWriter()): BinaryWriter {
    if (message.conversationId !== "") {
      writer.uint32(10).string(message.conversationId);
    }
    if (message.byUserId !== "") {
      writer.uint32(18).string(message.byUserId);
    }
    if (message.upTo !== 0) {
      writer.uint32(24).int64(message.upTo);
    }
    if (message.receiverId !== "") {
      writer.uint32(34).string(message.receiverId);
    }
    return writer;
  },

  decode(input: BinaryReader | Uint8Array, length?: number): SeenEvent {
    const reader = input instanceof BinaryReader ? input : new BinaryReader(input);
    const end = length === undefined ? reader.len : reader.pos + length;
    const message = createBaseSeenEvent();
    while (reader.pos < end) {
      const tag = reader.uint32();
      switch (tag >>> 3) {
        case 1: {
          if (tag !== 10) {
            break;
          }

          message.conversationId = reader.string();
          continue;
        }
        case 2: {
          if (tag !== 18) {
            break;
          }

          message.byUserId = reader.string();
          continue;
        }
        case 3: {
          if (tag !== 24) {
            break;
          }

          message.upTo = longToNumber(reader.int64());
          continue;
        }
        case 4: {
          if (tag !== 34) {
            break;
          }

          message.receiverId = reader.string();
          continue;
        }
      }
      if ((tag & 7) === 4 || tag === 0) {
        break;
      }
      reader.skip(tag & 7);
    }
    return message;
  },

  fromJSON(object: any): SeenEvent {
    return {
      conversationId: isSet(object.conversationId)
        ? globalThis.String(object.conversationId)
        : isSet(object.conversation_id)
        ? globalThis.String(object.conversation_id)
        : "",
      byUserId: isSet(object.byUserId)
        ? globalThis.String(object.byUserId)
        : isSet(object.by_user_id)
        ? globalThis.String(object.by_user_id)
        : "",
      upTo: isSet(object.upTo)
        ? globalThis.Number(object.upTo)
        : isSet(object.up_to)
        ? globalThis.Number(object.up_to)
        : 0,
      receiverId: isSet(object.receiverId)
        ? globalThis.String(object.receiverId)
        : isSet(object.receiver_id)
        ? globalThis.String(object.receiver_id)
        : "",
    };
  },

  toJSON(message: SeenEvent): unknown {
    const obj: any = {};
    if (message.conversationId !== "") {
      obj.conversationId = message.conversationId;
    }
    if (message.byUserId !== "") {
      obj.byUserId = message.byUserId;
    }
    if (message.upTo !== 0) {
      obj.upTo = Math.round(message.upTo);
    }
    if (message.receiverId !== "") {
      obj.receiverId = message.receiverId;
    }
    return obj;
  },

  create(base?: DeepPartial<SeenEvent>): SeenEvent {
    return SeenEvent.fromPartial(base ?? {});
  },
  fromPartial(object: DeepPartial<SeenEvent>): SeenEvent {
    const message = createBaseSeenEvent();
    message.conversationId = object.conversationId ?? "";
    message.byUserId = object.byUserId ?? "";
    message.upTo = object.upTo ?? 0;
    message.receiverId = object.receiverId ?? "";
    return message;
  },
};

function createBaseServerFrame(): ServerFrame {
  return { message: undefined, typing: undefined, seen: undefined };
}

export const ServerFrame: MessageFns<ServerFrame> = {
  encode(message: ServerFrame, writer: BinaryWriter = new BinaryWriter()): BinaryWriter {
    if (message.message !== undefined) {
      Message.encode(message.message, writer.uint32(10).fork()).join();
    }
    if (message.typing !== undefined) {
      TypingEvent.encode(message.typing, writer.uint32(18).fork()).join();
    }
    if (message.seen !== undefined) {
      SeenEvent.encode(message.seen, writer.uint32(26).fork()).join();
    }
    return writer;
  },

  decode(input: BinaryReader | Uint8Array, length?: number): ServerFrame {
    const reader = input instanceof BinaryReader ? input : new BinaryReader(input);
    const end = length === undefined ? reader.len : reader.pos + length;
    const message = createBaseServerFrame();
    while (reader.pos < end) {
      const tag = reader.uint32();
      switch (tag >>> 3) {
        case 1: {
          if (tag !== 10) {
            break;
          }

          message.message = Message.decode(reader, reader.uint32());
          continue;
        }
        case 2: {
          if (tag !== 18) {
            break;
          }

          message.typing = TypingEvent.decode(reader, reader.uint32());
          continue;
        }
        case 3: {
          if (tag !== 26) {
            break;
          }

          message.seen = SeenEvent.decode(reader, reader.uint32());
          continue;
        }
      }
      if ((tag & 7) === 4 || tag === 0) {
        break;
      }
      reader.skip(tag & 7);
    }
    return message;
  },

  fromJSON(object: any): ServerFrame {
    return {
      message: isSet(object.message) ? Message.fromJSON(object.message) : undefined,
      typing: isSet(object.typing) ? TypingEvent.fromJSON(object.typing) : undefined,
      seen: isSet(object.seen) ? SeenEvent.fromJSON(object.seen) : undefined,
    };
  },

  toJSON(message: ServerFrame): unknown {
    const obj: any = {};
    if (message.message !== undefined) {
      obj.message = Message.toJSON(message.message);
    }
    if (message.typing !== undefined) {
      obj.typing = TypingEvent.toJSON(message.typing);
    }
    if (message.seen !== undefined) {
      obj.seen = SeenEvent.toJSON(message.seen);
    }
    return obj;
  },

  create(base?: DeepPartial<ServerFrame>): ServerFrame {
    return ServerFrame.fromPartial(base ?? {});
  },
  fromPartial(object: DeepPartial<ServerFrame>): ServerFrame {
    const message = createBaseServerFrame();
    message.message = (object.message !== undefined && object.message !== null)
      ? Message.fromPartial(object.message)
      : undefined;
    message.typing = (object.typing !== undefined && object.typing !== null)
      ? TypingEvent.fromPartial(object.typing)
      : undefined;
    message.seen = (object.seen !== undefined && object.seen !== null) ? SeenEvent.fromPartial(object.seen) : undefined;
    return message;
  },
};

function createBaseConversation(): Conversation {
  return {
    id: "",
    userId: "",
    userEmail: "",
    lastMessageAt: 0,
    unreadForAdmin: 0,
    unreadForUser: 0,
    userFirstName: "",
    userLastName: "",
    userAvatarUrl: "",
    lastMessagePreview: "",
  };
}

export const Conversation: MessageFns<Conversation> = {
  encode(message: Conversation, writer: BinaryWriter = new BinaryWriter()): BinaryWriter {
    if (message.id !== "") {
      writer.uint32(10).string(message.id);
    }
    if (message.userId !== "") {
      writer.uint32(18).string(message.userId);
    }
    if (message.userEmail !== "") {
      writer.uint32(26).string(message.userEmail);
    }
    if (message.lastMessageAt !== 0) {
      writer.uint32(32).int64(message.lastMessageAt);
    }
    if (message.unreadForAdmin !== 0) {
      writer.uint32(40).int32(message.unreadForAdmin);
    }
    if (message.unreadForUser !== 0) {
      writer.uint32(48).int32(message.unreadForUser);
    }
    if (message.userFirstName !== "") {
      writer.uint32(58).string(message.userFirstName);
    }
    if (message.userLastName !== "") {
      writer.uint32(66).string(message.userLastName);
    }
    if (message.userAvatarUrl !== "") {
      writer.uint32(74).string(message.userAvatarUrl);
    }
    if (message.lastMessagePreview !== "") {
      writer.uint32(82).string(message.lastMessagePreview);
    }
    return writer;
  },

  decode(input: BinaryReader | Uint8Array, length?: number): Conversation {
    const reader = input instanceof BinaryReader ? input : new BinaryReader(input);
    const end = length === undefined ? reader.len : reader.pos + length;
    const message = createBaseConversation();
    while (reader.pos < end) {
      const tag = reader.uint32();
      switch (tag >>> 3) {
        case 1: {
          if (tag !== 10) {
            break;
          }

          message.id = reader.string();
          continue;
        }
        case 2: {
          if (tag !== 18) {
            break;
          }

          message.userId = reader.string();
          continue;
        }
        case 3: {
          if (tag !== 26) {
            break;
          }

          message.userEmail = reader.string();
          continue;
        }
        case 4: {
          if (tag !== 32) {
            break;
          }

          message.lastMessageAt = longToNumber(reader.int64());
          continue;
        }
        case 5: {
          if (tag !== 40) {
            break;
          }

          message.unreadForAdmin = reader.int32();
          continue;
        }
        case 6: {
          if (tag !== 48) {
            break;
          }

          message.unreadForUser = reader.int32();
          continue;
        }
        case 7: {
          if (tag !== 58) {
            break;
          }

          message.userFirstName = reader.string();
          continue;
        }
        case 8: {
          if (tag !== 66) {
            break;
          }

          message.userLastName = reader.string();
          continue;
        }
        case 9: {
          if (tag !== 74) {
            break;
          }

          message.userAvatarUrl = reader.string();
          continue;
        }
        case 10: {
          if (tag !== 82) {
            break;
          }

          message.lastMessagePreview = reader.string();
          continue;
        }
      }
      if ((tag & 7) === 4 || tag === 0) {
        break;
      }
      reader.skip(tag & 7);
    }
    return message;
  },

  fromJSON(object: any): Conversation {
    return {
      id: isSet(object.id) ? globalThis.String(object.id) : "",
      userId: isSet(object.userId)
        ? globalThis.String(object.userId)
        : isSet(object.user_id)
        ? globalThis.String(object.user_id)
        : "",
      userEmail: isSet(object.userEmail)
        ? globalThis.String(object.userEmail)
        : isSet(object.user_email)
        ? globalThis.String(object.user_email)
        : "",
      lastMessageAt: isSet(object.lastMessageAt)
        ? globalThis.Number(object.lastMessageAt)
        : isSet(object.last_message_at)
        ? globalThis.Number(object.last_message_at)
        : 0,
      unreadForAdmin: isSet(object.unreadForAdmin)
        ? globalThis.Number(object.unreadForAdmin)
        : isSet(object.unread_for_admin)
        ? globalThis.Number(object.unread_for_admin)
        : 0,
      unreadForUser: isSet(object.unreadForUser)
        ? globalThis.Number(object.unreadForUser)
        : isSet(object.unread_for_user)
        ? globalThis.Number(object.unread_for_user)
        : 0,
      userFirstName: isSet(object.userFirstName)
        ? globalThis.String(object.userFirstName)
        : isSet(object.user_first_name)
        ? globalThis.String(object.user_first_name)
        : "",
      userLastName: isSet(object.userLastName)
        ? globalThis.String(object.userLastName)
        : isSet(object.user_last_name)
        ? globalThis.String(object.user_last_name)
        : "",
      userAvatarUrl: isSet(object.userAvatarUrl)
        ? globalThis.String(object.userAvatarUrl)
        : isSet(object.user_avatar_url)
        ? globalThis.String(object.user_avatar_url)
        : "",
      lastMessagePreview: isSet(object.lastMessagePreview)
        ? globalThis.String(object.lastMessagePreview)
        : isSet(object.last_message_preview)
        ? globalThis.String(object.last_message_preview)
        : "",
    };
  },

  toJSON(message: Conversation): unknown {
    const obj: any = {};
    if (message.id !== "") {
      obj.id = message.id;
    }
    if (message.userId !== "") {
      obj.userId = message.userId;
    }
    if (message.userEmail !== "") {
      obj.userEmail = message.userEmail;
    }
    if (message.lastMessageAt !== 0) {
      obj.lastMessageAt = Math.round(message.lastMessageAt);
    }
    if (message.unreadForAdmin !== 0) {
      obj.unreadForAdmin = Math.round(message.unreadForAdmin);
    }
    if (message.unreadForUser !== 0) {
      obj.unreadForUser = Math.round(message.unreadForUser);
    }
    if (message.userFirstName !== "") {
      obj.userFirstName = message.userFirstName;
    }
    if (message.userLastName !== "") {
      obj.userLastName = message.userLastName;
    }
    if (message.userAvatarUrl !== "") {
      obj.userAvatarUrl = message.userAvatarUrl;
    }
    if (message.lastMessagePreview !== "") {
      obj.lastMessagePreview = message.lastMessagePreview;
    }
    return obj;
  },

  create(base?: DeepPartial<Conversation>): Conversation {
    return Conversation.fromPartial(base ?? {});
  },
  fromPartial(object: DeepPartial<Conversation>): Conversation {
    const message = createBaseConversation();
    message.id = object.id ?? "";
    message.userId = object.userId ?? "";
    message.userEmail = object.userEmail ?? "";
    message.lastMessageAt = object.lastMessageAt ?? 0;
    message.unreadForAdmin = object.unreadForAdmin ?? 0;
    message.unreadForUser = object.unreadForUser ?? 0;
    message.userFirstName = object.userFirstName ?? "";
    message.userLastName = object.userLastName ?? "";
    message.userAvatarUrl = object.userAvatarUrl ?? "";
    message.lastMessagePreview = object.lastMessagePreview ?? "";
    return message;
  },
};

function createBaseListConversationsRequest(): ListConversationsRequest {
  return { page: 0, pageSize: 0, search: "", emailContains: "" };
}

export const ListConversationsRequest: MessageFns<ListConversationsRequest> = {
  encode(message: ListConversationsRequest, writer: BinaryWriter = new BinaryWriter()): BinaryWriter {
    if (message.page !== 0) {
      writer.uint32(8).int32(message.page);
    }
    if (message.pageSize !== 0) {
      writer.uint32(16).int32(message.pageSize);
    }
    if (message.search !== "") {
      writer.uint32(26).string(message.search);
    }
    if (message.emailContains !== "") {
      writer.uint32(34).string(message.emailContains);
    }
    return writer;
  },

  decode(input: BinaryReader | Uint8Array, length?: number): ListConversationsRequest {
    const reader = input instanceof BinaryReader ? input : new BinaryReader(input);
    const end = length === undefined ? reader.len : reader.pos + length;
    const message = createBaseListConversationsRequest();
    while (reader.pos < end) {
      const tag = reader.uint32();
      switch (tag >>> 3) {
        case 1: {
          if (tag !== 8) {
            break;
          }

          message.page = reader.int32();
          continue;
        }
        case 2: {
          if (tag !== 16) {
            break;
          }

          message.pageSize = reader.int32();
          continue;
        }
        case 3: {
          if (tag !== 26) {
            break;
          }

          message.search = reader.string();
          continue;
        }
        case 4: {
          if (tag !== 34) {
            break;
          }

          message.emailContains = reader.string();
          continue;
        }
      }
      if ((tag & 7) === 4 || tag === 0) {
        break;
      }
      reader.skip(tag & 7);
    }
    return message;
  },

  fromJSON(object: any): ListConversationsRequest {
    return {
      page: isSet(object.page) ? globalThis.Number(object.page) : 0,
      pageSize: isSet(object.pageSize)
        ? globalThis.Number(object.pageSize)
        : isSet(object.page_size)
        ? globalThis.Number(object.page_size)
        : 0,
      search: isSet(object.search) ? globalThis.String(object.search) : "",
      emailContains: isSet(object.emailContains)
        ? globalThis.String(object.emailContains)
        : isSet(object.email_contains)
        ? globalThis.String(object.email_contains)
        : "",
    };
  },

  toJSON(message: ListConversationsRequest): unknown {
    const obj: any = {};
    if (message.page !== 0) {
      obj.page = Math.round(message.page);
    }
    if (message.pageSize !== 0) {
      obj.pageSize = Math.round(message.pageSize);
    }
    if (message.search !== "") {
      obj.search = message.search;
    }
    if (message.emailContains !== "") {
      obj.emailContains = message.emailContains;
    }
    return obj;
  },

  create(base?: DeepPartial<ListConversationsRequest>): ListConversationsRequest {
    return ListConversationsRequest.fromPartial(base ?? {});
  },
  fromPartial(object: DeepPartial<ListConversationsRequest>): ListConversationsRequest {
    const message = createBaseListConversationsRequest();
    message.page = object.page ?? 0;
    message.pageSize = object.pageSize ?? 0;
    message.search = object.search ?? "";
    message.emailContains = object.emailContains ?? "";
    return message;
  },
};

function createBaseListConversationsResponse(): ListConversationsResponse {
  return { conversations: [], page: 0, pageSize: 0, total: 0 };
}

export const ListConversationsResponse: MessageFns<ListConversationsResponse> = {
  encode(message: ListConversationsResponse, writer: BinaryWriter = new BinaryWriter()): BinaryWriter {
    for (const v of message.conversations) {
      Conversation.encode(v!, writer.uint32(10).fork()).join();
    }
    if (message.page !== 0) {
      writer.uint32(16).int32(message.page);
    }
    if (message.pageSize !== 0) {
      writer.uint32(24).int32(message.pageSize);
    }
    if (message.total !== 0) {
      writer.uint32(32).int32(message.total);
    }
    return writer;
  },

  decode(input: BinaryReader | Uint8Array, length?: number): ListConversationsResponse {
    const reader = input instanceof BinaryReader ? input : new BinaryReader(input);
    const end = length === undefined ? reader.len : reader.pos + length;
    const message = createBaseListConversationsResponse();
    while (reader.pos < end) {
      const tag = reader.uint32();
      switch (tag >>> 3) {
        case 1: {
          if (tag !== 10) {
            break;
          }

          message.conversations.push(Conversation.decode(reader, reader.uint32()));
          continue;
        }
        case 2: {
          if (tag !== 16) {
            break;
          }

          message.page = reader.int32();
          continue;
        }
        case 3: {
          if (tag !== 24) {
            break;
          }

          message.pageSize = reader.int32();
          continue;
        }
        case 4: {
          if (tag !== 32) {
            break;
          }

          message.total = reader.int32();
          continue;
        }
      }
      if ((tag & 7) === 4 || tag === 0) {
        break;
      }
      reader.skip(tag & 7);
    }
    return message;
  },

  fromJSON(object: any): ListConversationsResponse {
    return {
      conversations: globalThis.Array.isArray(object?.conversations)
        ? object.conversations.map((e: any) => Conversation.fromJSON(e))
        : [],
      page: isSet(object.page) ? globalThis.Number(object.page) : 0,
      pageSize: isSet(object.pageSize)
        ? globalThis.Number(object.pageSize)
        : isSet(object.page_size)
        ? globalThis.Number(object.page_size)
        : 0,
      total: isSet(object.total) ? globalThis.Number(object.total) : 0,
    };
  },

  toJSON(message: ListConversationsResponse): unknown {
    const obj: any = {};
    if (message.conversations?.length) {
      obj.conversations = message.conversations.map((e) => Conversation.toJSON(e));
    }
    if (message.page !== 0) {
      obj.page = Math.round(message.page);
    }
    if (message.pageSize !== 0) {
      obj.pageSize = Math.round(message.pageSize);
    }
    if (message.total !== 0) {
      obj.total = Math.round(message.total);
    }
    return obj;
  },

  create(base?: DeepPartial<ListConversationsResponse>): ListConversationsResponse {
    return ListConversationsResponse.fromPartial(base ?? {});
  },
  fromPartial(object: DeepPartial<ListConversationsResponse>): ListConversationsResponse {
    const message = createBaseListConversationsResponse();
    message.conversations = object.conversations?.map((e) => Conversation.fromPartial(e)) || [];
    message.page = object.page ?? 0;
    message.pageSize = object.pageSize ?? 0;
    message.total = object.total ?? 0;
    return message;
  },
};

function createBaseGetMessagesRequest(): GetMessagesRequest {
  return { conversationId: "", page: 0, pageSize: 0 };
}

export const GetMessagesRequest: MessageFns<GetMessagesRequest> = {
  encode(message: GetMessagesRequest, writer: BinaryWriter = new BinaryWriter()): BinaryWriter {
    if (message.conversationId !== "") {
      writer.uint32(10).string(message.conversationId);
    }
    if (message.page !== 0) {
      writer.uint32(16).int32(message.page);
    }
    if (message.pageSize !== 0) {
      writer.uint32(24).int32(message.pageSize);
    }
    return writer;
  },

  decode(input: BinaryReader | Uint8Array, length?: number): GetMessagesRequest {
    const reader = input instanceof BinaryReader ? input : new BinaryReader(input);
    const end = length === undefined ? reader.len : reader.pos + length;
    const message = createBaseGetMessagesRequest();
    while (reader.pos < end) {
      const tag = reader.uint32();
      switch (tag >>> 3) {
        case 1: {
          if (tag !== 10) {
            break;
          }

          message.conversationId = reader.string();
          continue;
        }
        case 2: {
          if (tag !== 16) {
            break;
          }

          message.page = reader.int32();
          continue;
        }
        case 3: {
          if (tag !== 24) {
            break;
          }

          message.pageSize = reader.int32();
          continue;
        }
      }
      if ((tag & 7) === 4 || tag === 0) {
        break;
      }
      reader.skip(tag & 7);
    }
    return message;
  },

  fromJSON(object: any): GetMessagesRequest {
    return {
      conversationId: isSet(object.conversationId)
        ? globalThis.String(object.conversationId)
        : isSet(object.conversation_id)
        ? globalThis.String(object.conversation_id)
        : "",
      page: isSet(object.page) ? globalThis.Number(object.page) : 0,
      pageSize: isSet(object.pageSize)
        ? globalThis.Number(object.pageSize)
        : isSet(object.page_size)
        ? globalThis.Number(object.page_size)
        : 0,
    };
  },

  toJSON(message: GetMessagesRequest): unknown {
    const obj: any = {};
    if (message.conversationId !== "") {
      obj.conversationId = message.conversationId;
    }
    if (message.page !== 0) {
      obj.page = Math.round(message.page);
    }
    if (message.pageSize !== 0) {
      obj.pageSize = Math.round(message.pageSize);
    }
    return obj;
  },

  create(base?: DeepPartial<GetMessagesRequest>): GetMessagesRequest {
    return GetMessagesRequest.fromPartial(base ?? {});
  },
  fromPartial(object: DeepPartial<GetMessagesRequest>): GetMessagesRequest {
    const message = createBaseGetMessagesRequest();
    message.conversationId = object.conversationId ?? "";
    message.page = object.page ?? 0;
    message.pageSize = object.pageSize ?? 0;
    return message;
  },
};

function createBaseGetMessagesResponse(): GetMessagesResponse {
  return { messages: [], page: 0, pageSize: 0, total: 0 };
}

export const GetMessagesResponse: MessageFns<GetMessagesResponse> = {
  encode(message: GetMessagesResponse, writer: BinaryWriter = new BinaryWriter()): BinaryWriter {
    for (const v of message.messages) {
      Message.encode(v!, writer.uint32(10).fork()).join();
    }
    if (message.page !== 0) {
      writer.uint32(16).int32(message.page);
    }
    if (message.pageSize !== 0) {
      writer.uint32(24).int32(message.pageSize);
    }
    if (message.total !== 0) {
      writer.uint32(32).int32(message.total);
    }
    return writer;
  },

  decode(input: BinaryReader | Uint8Array, length?: number): GetMessagesResponse {
    const reader = input instanceof BinaryReader ? input : new BinaryReader(input);
    const end = length === undefined ? reader.len : reader.pos + length;
    const message = createBaseGetMessagesResponse();
    while (reader.pos < end) {
      const tag = reader.uint32();
      switch (tag >>> 3) {
        case 1: {
          if (tag !== 10) {
            break;
          }

          message.messages.push(Message.decode(reader, reader.uint32()));
          continue;
        }
        case 2: {
          if (tag !== 16) {
            break;
          }

          message.page = reader.int32();
          continue;
        }
        case 3: {
          if (tag !== 24) {
            break;
          }

          message.pageSize = reader.int32();
          continue;
        }
        case 4: {
          if (tag !== 32) {
            break;
          }

          message.total = reader.int32();
          continue;
        }
      }
      if ((tag & 7) === 4 || tag === 0) {
        break;
      }
      reader.skip(tag & 7);
    }
    return message;
  },

  fromJSON(object: any): GetMessagesResponse {
    return {
      messages: globalThis.Array.isArray(object?.messages) ? object.messages.map((e: any) => Message.fromJSON(e)) : [],
      page: isSet(object.page) ? globalThis.Number(object.page) : 0,
      pageSize: isSet(object.pageSize)
        ? globalThis.Number(object.pageSize)
        : isSet(object.page_size)
        ? globalThis.Number(object.page_size)
        : 0,
      total: isSet(object.total) ? globalThis.Number(object.total) : 0,
    };
  },

  toJSON(message: GetMessagesResponse): unknown {
    const obj: any = {};
    if (message.messages?.length) {
      obj.messages = message.messages.map((e) => Message.toJSON(e));
    }
    if (message.page !== 0) {
      obj.page = Math.round(message.page);
    }
    if (message.pageSize !== 0) {
      obj.pageSize = Math.round(message.pageSize);
    }
    if (message.total !== 0) {
      obj.total = Math.round(message.total);
    }
    return obj;
  },

  create(base?: DeepPartial<GetMessagesResponse>): GetMessagesResponse {
    return GetMessagesResponse.fromPartial(base ?? {});
  },
  fromPartial(object: DeepPartial<GetMessagesResponse>): GetMessagesResponse {
    const message = createBaseGetMessagesResponse();
    message.messages = object.messages?.map((e) => Message.fromPartial(e)) || [];
    message.page = object.page ?? 0;
    message.pageSize = object.pageSize ?? 0;
    message.total = object.total ?? 0;
    return message;
  },
};

function createBaseMarkSeenRequest(): MarkSeenRequest {
  return { conversationId: "", upTo: 0 };
}

export const MarkSeenRequest: MessageFns<MarkSeenRequest> = {
  encode(message: MarkSeenRequest, writer: BinaryWriter = new BinaryWriter()): BinaryWriter {
    if (message.conversationId !== "") {
      writer.uint32(10).string(message.conversationId);
    }
    if (message.upTo !== 0) {
      writer.uint32(16).int64(message.upTo);
    }
    return writer;
  },

  decode(input: BinaryReader | Uint8Array, length?: number): MarkSeenRequest {
    const reader = input instanceof BinaryReader ? input : new BinaryReader(input);
    const end = length === undefined ? reader.len : reader.pos + length;
    const message = createBaseMarkSeenRequest();
    while (reader.pos < end) {
      const tag = reader.uint32();
      switch (tag >>> 3) {
        case 1: {
          if (tag !== 10) {
            break;
          }

          message.conversationId = reader.string();
          continue;
        }
        case 2: {
          if (tag !== 16) {
            break;
          }

          message.upTo = longToNumber(reader.int64());
          continue;
        }
      }
      if ((tag & 7) === 4 || tag === 0) {
        break;
      }
      reader.skip(tag & 7);
    }
    return message;
  },

  fromJSON(object: any): MarkSeenRequest {
    return {
      conversationId: isSet(object.conversationId)
        ? globalThis.String(object.conversationId)
        : isSet(object.conversation_id)
        ? globalThis.String(object.conversation_id)
        : "",
      upTo: isSet(object.upTo)
        ? globalThis.Number(object.upTo)
        : isSet(object.up_to)
        ? globalThis.Number(object.up_to)
        : 0,
    };
  },

  toJSON(message: MarkSeenRequest): unknown {
    const obj: any = {};
    if (message.conversationId !== "") {
      obj.conversationId = message.conversationId;
    }
    if (message.upTo !== 0) {
      obj.upTo = Math.round(message.upTo);
    }
    return obj;
  },

  create(base?: DeepPartial<MarkSeenRequest>): MarkSeenRequest {
    return MarkSeenRequest.fromPartial(base ?? {});
  },
  fromPartial(object: DeepPartial<MarkSeenRequest>): MarkSeenRequest {
    const message = createBaseMarkSeenRequest();
    message.conversationId = object.conversationId ?? "";
    message.upTo = object.upTo ?? 0;
    return message;
  },
};

function createBaseSendMessageRequest(): SendMessageRequest {
  return { conversationId: "", body: "", clientMsgId: "" };
}

export const SendMessageRequest: MessageFns<SendMessageRequest> = {
  encode(message: SendMessageRequest, writer: BinaryWriter = new BinaryWriter()): BinaryWriter {
    if (message.conversationId !== "") {
      writer.uint32(10).string(message.conversationId);
    }
    if (message.body !== "") {
      writer.uint32(18).string(message.body);
    }
    if (message.clientMsgId !== "") {
      writer.uint32(26).string(message.clientMsgId);
    }
    return writer;
  },

  decode(input: BinaryReader | Uint8Array, length?: number): SendMessageRequest {
    const reader = input instanceof BinaryReader ? input : new BinaryReader(input);
    const end = length === undefined ? reader.len : reader.pos + length;
    const message = createBaseSendMessageRequest();
    while (reader.pos < end) {
      const tag = reader.uint32();
      switch (tag >>> 3) {
        case 1: {
          if (tag !== 10) {
            break;
          }

          message.conversationId = reader.string();
          continue;
        }
        case 2: {
          if (tag !== 18) {
            break;
          }

          message.body = reader.string();
          continue;
        }
        case 3: {
          if (tag !== 26) {
            break;
          }

          message.clientMsgId = reader.string();
          continue;
        }
      }
      if ((tag & 7) === 4 || tag === 0) {
        break;
      }
      reader.skip(tag & 7);
    }
    return message;
  },

  fromJSON(object: any): SendMessageRequest {
    return {
      conversationId: isSet(object.conversationId)
        ? globalThis.String(object.conversationId)
        : isSet(object.conversation_id)
        ? globalThis.String(object.conversation_id)
        : "",
      body: isSet(object.body) ? globalThis.String(object.body) : "",
      clientMsgId: isSet(object.clientMsgId)
        ? globalThis.String(object.clientMsgId)
        : isSet(object.client_msg_id)
        ? globalThis.String(object.client_msg_id)
        : "",
    };
  },

  toJSON(message: SendMessageRequest): unknown {
    const obj: any = {};
    if (message.conversationId !== "") {
      obj.conversationId = message.conversationId;
    }
    if (message.body !== "") {
      obj.body = message.body;
    }
    if (message.clientMsgId !== "") {
      obj.clientMsgId = message.clientMsgId;
    }
    return obj;
  },

  create(base?: DeepPartial<SendMessageRequest>): SendMessageRequest {
    return SendMessageRequest.fromPartial(base ?? {});
  },
  fromPartial(object: DeepPartial<SendMessageRequest>): SendMessageRequest {
    const message = createBaseSendMessageRequest();
    message.conversationId = object.conversationId ?? "";
    message.body = object.body ?? "";
    message.clientMsgId = object.clientMsgId ?? "";
    return message;
  },
};


export interface ChatService {
  Ping(request: DeepPartial<Empty>, metadata?: grpc.Metadata): Promise<PingResponse>;


  Connect(request: Observable<DeepPartial<ClientFrame>>, metadata?: grpc.Metadata): Observable<ServerFrame>;
   
  ListConversations(
    request: DeepPartial<ListConversationsRequest>,
    metadata?: grpc.Metadata,
  ): Promise<ListConversationsResponse>;
   
  GetMessages(request: DeepPartial<GetMessagesRequest>, metadata?: grpc.Metadata): Promise<GetMessagesResponse>;
   
  MarkSeen(request: DeepPartial<MarkSeenRequest>, metadata?: grpc.Metadata): Promise<Empty>;


  SendMessage(request: DeepPartial<SendMessageRequest>, metadata?: grpc.Metadata): Promise<Message>;
}

export class ChatServiceClientImpl implements ChatService {
  private readonly rpc: Rpc;

  constructor(rpc: Rpc) {
    this.rpc = rpc;
    this.Ping = this.Ping.bind(this);
    this.Connect = this.Connect.bind(this);
    this.ListConversations = this.ListConversations.bind(this);
    this.GetMessages = this.GetMessages.bind(this);
    this.MarkSeen = this.MarkSeen.bind(this);
    this.SendMessage = this.SendMessage.bind(this);
  }

  Ping(request: DeepPartial<Empty>, metadata?: grpc.Metadata): Promise<PingResponse> {
    return this.rpc.unary(ChatServicePingDesc, Empty.fromPartial(request), metadata);
  }

  Connect(request: Observable<DeepPartial<ClientFrame>>, metadata?: grpc.Metadata): Observable<ServerFrame> {
    throw new Error("ts-proto does not yet support client streaming!");
  }

  ListConversations(
    request: DeepPartial<ListConversationsRequest>,
    metadata?: grpc.Metadata,
  ): Promise<ListConversationsResponse> {
    return this.rpc.unary(ChatServiceListConversationsDesc, ListConversationsRequest.fromPartial(request), metadata);
  }

  GetMessages(request: DeepPartial<GetMessagesRequest>, metadata?: grpc.Metadata): Promise<GetMessagesResponse> {
    return this.rpc.unary(ChatServiceGetMessagesDesc, GetMessagesRequest.fromPartial(request), metadata);
  }

  MarkSeen(request: DeepPartial<MarkSeenRequest>, metadata?: grpc.Metadata): Promise<Empty> {
    return this.rpc.unary(ChatServiceMarkSeenDesc, MarkSeenRequest.fromPartial(request), metadata);
  }

  SendMessage(request: DeepPartial<SendMessageRequest>, metadata?: grpc.Metadata): Promise<Message> {
    return this.rpc.unary(ChatServiceSendMessageDesc, SendMessageRequest.fromPartial(request), metadata);
  }
}

export const ChatServiceDesc = { serviceName: "travelohi.chat.ChatService" };

export const ChatServicePingDesc: UnaryMethodDefinitionish = {
  methodName: "Ping",
  service: ChatServiceDesc,
  requestStream: false,
  responseStream: false,
  requestType: {
    serializeBinary() {
      return Empty.encode(this).finish();
    },
  } as any,
  responseType: {
    deserializeBinary(data: Uint8Array) {
      const value = PingResponse.decode(data);
      return {
        ...value,
        toObject() {
          return value;
        },
      };
    },
  } as any,
};

export const ChatServiceListConversationsDesc: UnaryMethodDefinitionish = {
  methodName: "ListConversations",
  service: ChatServiceDesc,
  requestStream: false,
  responseStream: false,
  requestType: {
    serializeBinary() {
      return ListConversationsRequest.encode(this).finish();
    },
  } as any,
  responseType: {
    deserializeBinary(data: Uint8Array) {
      const value = ListConversationsResponse.decode(data);
      return {
        ...value,
        toObject() {
          return value;
        },
      };
    },
  } as any,
};

export const ChatServiceGetMessagesDesc: UnaryMethodDefinitionish = {
  methodName: "GetMessages",
  service: ChatServiceDesc,
  requestStream: false,
  responseStream: false,
  requestType: {
    serializeBinary() {
      return GetMessagesRequest.encode(this).finish();
    },
  } as any,
  responseType: {
    deserializeBinary(data: Uint8Array) {
      const value = GetMessagesResponse.decode(data);
      return {
        ...value,
        toObject() {
          return value;
        },
      };
    },
  } as any,
};

export const ChatServiceMarkSeenDesc: UnaryMethodDefinitionish = {
  methodName: "MarkSeen",
  service: ChatServiceDesc,
  requestStream: false,
  responseStream: false,
  requestType: {
    serializeBinary() {
      return MarkSeenRequest.encode(this).finish();
    },
  } as any,
  responseType: {
    deserializeBinary(data: Uint8Array) {
      const value = Empty.decode(data);
      return {
        ...value,
        toObject() {
          return value;
        },
      };
    },
  } as any,
};

export const ChatServiceSendMessageDesc: UnaryMethodDefinitionish = {
  methodName: "SendMessage",
  service: ChatServiceDesc,
  requestStream: false,
  responseStream: false,
  requestType: {
    serializeBinary() {
      return SendMessageRequest.encode(this).finish();
    },
  } as any,
  responseType: {
    deserializeBinary(data: Uint8Array) {
      const value = Message.decode(data);
      return {
        ...value,
        toObject() {
          return value;
        },
      };
    },
  } as any,
};

interface UnaryMethodDefinitionishR extends grpc.UnaryMethodDefinition<any, any> {
  requestStream: any;
  responseStream: any;
}

type UnaryMethodDefinitionish = UnaryMethodDefinitionishR;

interface Rpc {
  unary<T extends UnaryMethodDefinitionish>(
    methodDesc: T,
    request: any,
    metadata: grpc.Metadata | undefined,
  ): Promise<any>;
  invoke<T extends UnaryMethodDefinitionish>(
    methodDesc: T,
    request: any,
    metadata: grpc.Metadata | undefined,
  ): Observable<any>;
}

export class GrpcWebImpl {
  private host: string;
  private options: {
    transport?: grpc.TransportFactory;
    streamingTransport?: grpc.TransportFactory;
    debug?: boolean;
    metadata?: grpc.Metadata;
    upStreamRetryCodes?: number[];
  };

  constructor(
    host: string,
    options: {
      transport?: grpc.TransportFactory;
      streamingTransport?: grpc.TransportFactory;
      debug?: boolean;
      metadata?: grpc.Metadata;
      upStreamRetryCodes?: number[];
    },
  ) {
    this.host = host;
    this.options = options;
  }

  unary<T extends UnaryMethodDefinitionish>(
    methodDesc: T,
    _request: any,
    metadata: grpc.Metadata | undefined,
  ): Promise<any> {
    const request = { ..._request, ...methodDesc.requestType };
    const maybeCombinedMetadata = metadata && this.options.metadata
      ? new BrowserHeaders({ ...this.options?.metadata.headersMap, ...metadata?.headersMap })
      : metadata ?? this.options.metadata;
    return new Promise((resolve, reject) => {
      grpc.unary(methodDesc, {
        request,
        host: this.host,
        metadata: maybeCombinedMetadata ?? {},
        ...(this.options.transport !== undefined ? { transport: this.options.transport } : {}),
        debug: this.options.debug ?? false,
        onEnd: function (response) {
          if (response.status === grpc.Code.OK) {
            resolve(response.message!.toObject());
          } else {
            const err = new GrpcWebError(response.statusMessage, response.status, response.trailers);
            reject(err);
          }
        },
      });
    });
  }

  invoke<T extends UnaryMethodDefinitionish>(
    methodDesc: T,
    _request: any,
    metadata: grpc.Metadata | undefined,
  ): Observable<any> {
    const upStreamCodes = this.options.upStreamRetryCodes ?? [];
    const DEFAULT_TIMEOUT_TIME: number = 3_000;
    const request = { ..._request, ...methodDesc.requestType };
    const transport = this.options.streamingTransport ?? this.options.transport;
    const maybeCombinedMetadata = metadata && this.options.metadata
      ? new BrowserHeaders({ ...this.options?.metadata.headersMap, ...metadata?.headersMap })
      : metadata ?? this.options.metadata;
    return new Observable((observer) => {
      const upStream = () => {
        const client = grpc.invoke(methodDesc, {
          host: this.host,
          request,
          ...(transport !== undefined ? { transport } : {}),
          metadata: maybeCombinedMetadata ?? {},
          debug: this.options.debug ?? false,
          onMessage: (next) => observer.next(next),
          onEnd: (code: grpc.Code, message: string, trailers: grpc.Metadata) => {
            if (code === 0) {
              observer.complete();
            } else if (upStreamCodes.includes(code)) {
              setTimeout(upStream, DEFAULT_TIMEOUT_TIME);
            } else {
              const err = new Error(message) as any;
              err.code = code;
              err.metadata = trailers;
              observer.error(err);
            }
          },
        });
        observer.add(() => client.close());
      };
      upStream();
    }).pipe(share());
  }
}

type Builtin = Date | Function | Uint8Array | string | number | boolean | undefined;

export type DeepPartial<T> = T extends Builtin ? T
  : T extends globalThis.Array<infer U> ? globalThis.Array<DeepPartial<U>>
  : T extends ReadonlyArray<infer U> ? ReadonlyArray<DeepPartial<U>>
  : T extends {} ? { [K in keyof T]?: DeepPartial<T[K]> }
  : Partial<T>;

function longToNumber(int64: { toString(): string }): number {
  const num = globalThis.Number(int64.toString());
  if (num > globalThis.Number.MAX_SAFE_INTEGER) {
    throw new globalThis.Error("Value is larger than Number.MAX_SAFE_INTEGER");
  }
  if (num < globalThis.Number.MIN_SAFE_INTEGER) {
    throw new globalThis.Error("Value is smaller than Number.MIN_SAFE_INTEGER");
  }
  return num;
}

function isSet(value: any): boolean {
  return value !== null && value !== undefined;
}

export class GrpcWebError extends globalThis.Error {
  constructor(message: string, public code: grpc.Code, public metadata: grpc.Metadata) {
    super(message);
  }
}

export interface MessageFns<T> {
  encode(message: T, writer?: BinaryWriter): BinaryWriter;
  decode(input: BinaryReader | Uint8Array, length?: number): T;
  fromJSON(object: any): T;
  toJSON(message: T): unknown;
  create(base?: DeepPartial<T>): T;
  fromPartial(object: DeepPartial<T>): T;
}
