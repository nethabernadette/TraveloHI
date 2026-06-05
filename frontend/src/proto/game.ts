

import { BinaryReader, BinaryWriter } from "@bufbuild/protobuf/wire";
import { grpc } from "@improbable-eng/grpc-web";
import { BrowserHeaders } from "browser-headers";
import { Observable } from "rxjs";
import { share } from "rxjs/operators";
import { Empty } from "./common";

export const protobufPackage = "travelohi.game";

export enum MatchPhase {
  MATCH_PHASE_UNSPECIFIED = 0,
  WAITING_FOR_OPPONENT = 1,
  IN_PROGRESS = 2,
  FINISHED = 3,
  UNRECOGNIZED = -1,
}

export function matchPhaseFromJSON(object: any): MatchPhase {
  switch (object) {
    case 0:
    case "MATCH_PHASE_UNSPECIFIED":
      return MatchPhase.MATCH_PHASE_UNSPECIFIED;
    case 1:
    case "WAITING_FOR_OPPONENT":
      return MatchPhase.WAITING_FOR_OPPONENT;
    case 2:
    case "IN_PROGRESS":
      return MatchPhase.IN_PROGRESS;
    case 3:
    case "FINISHED":
      return MatchPhase.FINISHED;
    case -1:
    case "UNRECOGNIZED":
    default:
      return MatchPhase.UNRECOGNIZED;
  }
}

export function matchPhaseToJSON(object: MatchPhase): string {
  switch (object) {
    case MatchPhase.MATCH_PHASE_UNSPECIFIED:
      return "MATCH_PHASE_UNSPECIFIED";
    case MatchPhase.WAITING_FOR_OPPONENT:
      return "WAITING_FOR_OPPONENT";
    case MatchPhase.IN_PROGRESS:
      return "IN_PROGRESS";
    case MatchPhase.FINISHED:
      return "FINISHED";
    case MatchPhase.UNRECOGNIZED:
    default:
      return "UNRECOGNIZED";
  }
}

export interface PingResponse {
  message: string;
}

 
export interface PlayerInput {
   
  moveX: number;
   
  moveY: number;
  attack: boolean;
}

export interface ClientFrame {
  input?: PlayerInput | undefined;
}

export interface PlayerState {
  userId: string;
  displayName: string;
  x: number;
  y: number;
  hp: number;
   
  facing: number;
  attacking: boolean;
  lastInputMs: number;
}

export interface GameState {
  matchId: string;
  phase: MatchPhase;
  tick: number;
  remainingMs: number;
  you?: PlayerState | undefined;
  opponent?:
    | PlayerState
    | undefined;
   
  winnerUserId: string;
   
  prizeAmount: number;
}

export interface ServerFrame {
  state?: GameState | undefined;
}

export interface RateLimitInfo {
  playsInWindow: number;
  limit: number;
  windowSeconds: number;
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

function createBasePlayerInput(): PlayerInput {
  return { moveX: 0, moveY: 0, attack: false };
}

export const PlayerInput: MessageFns<PlayerInput> = {
  encode(message: PlayerInput, writer: BinaryWriter = new BinaryWriter()): BinaryWriter {
    if (message.moveX !== 0) {
      writer.uint32(8).int32(message.moveX);
    }
    if (message.moveY !== 0) {
      writer.uint32(16).int32(message.moveY);
    }
    if (message.attack !== false) {
      writer.uint32(24).bool(message.attack);
    }
    return writer;
  },

  decode(input: BinaryReader | Uint8Array, length?: number): PlayerInput {
    const reader = input instanceof BinaryReader ? input : new BinaryReader(input);
    const end = length === undefined ? reader.len : reader.pos + length;
    const message = createBasePlayerInput();
    while (reader.pos < end) {
      const tag = reader.uint32();
      switch (tag >>> 3) {
        case 1: {
          if (tag !== 8) {
            break;
          }

          message.moveX = reader.int32();
          continue;
        }
        case 2: {
          if (tag !== 16) {
            break;
          }

          message.moveY = reader.int32();
          continue;
        }
        case 3: {
          if (tag !== 24) {
            break;
          }

          message.attack = reader.bool();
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

  fromJSON(object: any): PlayerInput {
    return {
      moveX: isSet(object.moveX)
        ? globalThis.Number(object.moveX)
        : isSet(object.move_x)
        ? globalThis.Number(object.move_x)
        : 0,
      moveY: isSet(object.moveY)
        ? globalThis.Number(object.moveY)
        : isSet(object.move_y)
        ? globalThis.Number(object.move_y)
        : 0,
      attack: isSet(object.attack) ? globalThis.Boolean(object.attack) : false,
    };
  },

  toJSON(message: PlayerInput): unknown {
    const obj: any = {};
    if (message.moveX !== 0) {
      obj.moveX = Math.round(message.moveX);
    }
    if (message.moveY !== 0) {
      obj.moveY = Math.round(message.moveY);
    }
    if (message.attack !== false) {
      obj.attack = message.attack;
    }
    return obj;
  },

  create(base?: DeepPartial<PlayerInput>): PlayerInput {
    return PlayerInput.fromPartial(base ?? {});
  },
  fromPartial(object: DeepPartial<PlayerInput>): PlayerInput {
    const message = createBasePlayerInput();
    message.moveX = object.moveX ?? 0;
    message.moveY = object.moveY ?? 0;
    message.attack = object.attack ?? false;
    return message;
  },
};

function createBaseClientFrame(): ClientFrame {
  return { input: undefined };
}

export const ClientFrame: MessageFns<ClientFrame> = {
  encode(message: ClientFrame, writer: BinaryWriter = new BinaryWriter()): BinaryWriter {
    if (message.input !== undefined) {
      PlayerInput.encode(message.input, writer.uint32(10).fork()).join();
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

          message.input = PlayerInput.decode(reader, reader.uint32());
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
    return { input: isSet(object.input) ? PlayerInput.fromJSON(object.input) : undefined };
  },

  toJSON(message: ClientFrame): unknown {
    const obj: any = {};
    if (message.input !== undefined) {
      obj.input = PlayerInput.toJSON(message.input);
    }
    return obj;
  },

  create(base?: DeepPartial<ClientFrame>): ClientFrame {
    return ClientFrame.fromPartial(base ?? {});
  },
  fromPartial(object: DeepPartial<ClientFrame>): ClientFrame {
    const message = createBaseClientFrame();
    message.input = (object.input !== undefined && object.input !== null)
      ? PlayerInput.fromPartial(object.input)
      : undefined;
    return message;
  },
};

function createBasePlayerState(): PlayerState {
  return { userId: "", displayName: "", x: 0, y: 0, hp: 0, facing: 0, attacking: false, lastInputMs: 0 };
}

export const PlayerState: MessageFns<PlayerState> = {
  encode(message: PlayerState, writer: BinaryWriter = new BinaryWriter()): BinaryWriter {
    if (message.userId !== "") {
      writer.uint32(10).string(message.userId);
    }
    if (message.displayName !== "") {
      writer.uint32(18).string(message.displayName);
    }
    if (message.x !== 0) {
      writer.uint32(29).float(message.x);
    }
    if (message.y !== 0) {
      writer.uint32(37).float(message.y);
    }
    if (message.hp !== 0) {
      writer.uint32(40).int32(message.hp);
    }
    if (message.facing !== 0) {
      writer.uint32(48).int32(message.facing);
    }
    if (message.attacking !== false) {
      writer.uint32(56).bool(message.attacking);
    }
    if (message.lastInputMs !== 0) {
      writer.uint32(64).int64(message.lastInputMs);
    }
    return writer;
  },

  decode(input: BinaryReader | Uint8Array, length?: number): PlayerState {
    const reader = input instanceof BinaryReader ? input : new BinaryReader(input);
    const end = length === undefined ? reader.len : reader.pos + length;
    const message = createBasePlayerState();
    while (reader.pos < end) {
      const tag = reader.uint32();
      switch (tag >>> 3) {
        case 1: {
          if (tag !== 10) {
            break;
          }

          message.userId = reader.string();
          continue;
        }
        case 2: {
          if (tag !== 18) {
            break;
          }

          message.displayName = reader.string();
          continue;
        }
        case 3: {
          if (tag !== 29) {
            break;
          }

          message.x = reader.float();
          continue;
        }
        case 4: {
          if (tag !== 37) {
            break;
          }

          message.y = reader.float();
          continue;
        }
        case 5: {
          if (tag !== 40) {
            break;
          }

          message.hp = reader.int32();
          continue;
        }
        case 6: {
          if (tag !== 48) {
            break;
          }

          message.facing = reader.int32();
          continue;
        }
        case 7: {
          if (tag !== 56) {
            break;
          }

          message.attacking = reader.bool();
          continue;
        }
        case 8: {
          if (tag !== 64) {
            break;
          }

          message.lastInputMs = longToNumber(reader.int64());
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

  fromJSON(object: any): PlayerState {
    return {
      userId: isSet(object.userId)
        ? globalThis.String(object.userId)
        : isSet(object.user_id)
        ? globalThis.String(object.user_id)
        : "",
      displayName: isSet(object.displayName)
        ? globalThis.String(object.displayName)
        : isSet(object.display_name)
        ? globalThis.String(object.display_name)
        : "",
      x: isSet(object.x) ? globalThis.Number(object.x) : 0,
      y: isSet(object.y) ? globalThis.Number(object.y) : 0,
      hp: isSet(object.hp) ? globalThis.Number(object.hp) : 0,
      facing: isSet(object.facing) ? globalThis.Number(object.facing) : 0,
      attacking: isSet(object.attacking) ? globalThis.Boolean(object.attacking) : false,
      lastInputMs: isSet(object.lastInputMs)
        ? globalThis.Number(object.lastInputMs)
        : isSet(object.last_input_ms)
        ? globalThis.Number(object.last_input_ms)
        : 0,
    };
  },

  toJSON(message: PlayerState): unknown {
    const obj: any = {};
    if (message.userId !== "") {
      obj.userId = message.userId;
    }
    if (message.displayName !== "") {
      obj.displayName = message.displayName;
    }
    if (message.x !== 0) {
      obj.x = message.x;
    }
    if (message.y !== 0) {
      obj.y = message.y;
    }
    if (message.hp !== 0) {
      obj.hp = Math.round(message.hp);
    }
    if (message.facing !== 0) {
      obj.facing = Math.round(message.facing);
    }
    if (message.attacking !== false) {
      obj.attacking = message.attacking;
    }
    if (message.lastInputMs !== 0) {
      obj.lastInputMs = Math.round(message.lastInputMs);
    }
    return obj;
  },

  create(base?: DeepPartial<PlayerState>): PlayerState {
    return PlayerState.fromPartial(base ?? {});
  },
  fromPartial(object: DeepPartial<PlayerState>): PlayerState {
    const message = createBasePlayerState();
    message.userId = object.userId ?? "";
    message.displayName = object.displayName ?? "";
    message.x = object.x ?? 0;
    message.y = object.y ?? 0;
    message.hp = object.hp ?? 0;
    message.facing = object.facing ?? 0;
    message.attacking = object.attacking ?? false;
    message.lastInputMs = object.lastInputMs ?? 0;
    return message;
  },
};

function createBaseGameState(): GameState {
  return {
    matchId: "",
    phase: 0,
    tick: 0,
    remainingMs: 0,
    you: undefined,
    opponent: undefined,
    winnerUserId: "",
    prizeAmount: 0,
  };
}

export const GameState: MessageFns<GameState> = {
  encode(message: GameState, writer: BinaryWriter = new BinaryWriter()): BinaryWriter {
    if (message.matchId !== "") {
      writer.uint32(10).string(message.matchId);
    }
    if (message.phase !== 0) {
      writer.uint32(16).int32(message.phase);
    }
    if (message.tick !== 0) {
      writer.uint32(24).int64(message.tick);
    }
    if (message.remainingMs !== 0) {
      writer.uint32(32).int64(message.remainingMs);
    }
    if (message.you !== undefined) {
      PlayerState.encode(message.you, writer.uint32(42).fork()).join();
    }
    if (message.opponent !== undefined) {
      PlayerState.encode(message.opponent, writer.uint32(50).fork()).join();
    }
    if (message.winnerUserId !== "") {
      writer.uint32(58).string(message.winnerUserId);
    }
    if (message.prizeAmount !== 0) {
      writer.uint32(64).int64(message.prizeAmount);
    }
    return writer;
  },

  decode(input: BinaryReader | Uint8Array, length?: number): GameState {
    const reader = input instanceof BinaryReader ? input : new BinaryReader(input);
    const end = length === undefined ? reader.len : reader.pos + length;
    const message = createBaseGameState();
    while (reader.pos < end) {
      const tag = reader.uint32();
      switch (tag >>> 3) {
        case 1: {
          if (tag !== 10) {
            break;
          }

          message.matchId = reader.string();
          continue;
        }
        case 2: {
          if (tag !== 16) {
            break;
          }

          message.phase = reader.int32() as any;
          continue;
        }
        case 3: {
          if (tag !== 24) {
            break;
          }

          message.tick = longToNumber(reader.int64());
          continue;
        }
        case 4: {
          if (tag !== 32) {
            break;
          }

          message.remainingMs = longToNumber(reader.int64());
          continue;
        }
        case 5: {
          if (tag !== 42) {
            break;
          }

          message.you = PlayerState.decode(reader, reader.uint32());
          continue;
        }
        case 6: {
          if (tag !== 50) {
            break;
          }

          message.opponent = PlayerState.decode(reader, reader.uint32());
          continue;
        }
        case 7: {
          if (tag !== 58) {
            break;
          }

          message.winnerUserId = reader.string();
          continue;
        }
        case 8: {
          if (tag !== 64) {
            break;
          }

          message.prizeAmount = longToNumber(reader.int64());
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

  fromJSON(object: any): GameState {
    return {
      matchId: isSet(object.matchId)
        ? globalThis.String(object.matchId)
        : isSet(object.match_id)
        ? globalThis.String(object.match_id)
        : "",
      phase: isSet(object.phase) ? matchPhaseFromJSON(object.phase) : 0,
      tick: isSet(object.tick) ? globalThis.Number(object.tick) : 0,
      remainingMs: isSet(object.remainingMs)
        ? globalThis.Number(object.remainingMs)
        : isSet(object.remaining_ms)
        ? globalThis.Number(object.remaining_ms)
        : 0,
      you: isSet(object.you) ? PlayerState.fromJSON(object.you) : undefined,
      opponent: isSet(object.opponent) ? PlayerState.fromJSON(object.opponent) : undefined,
      winnerUserId: isSet(object.winnerUserId)
        ? globalThis.String(object.winnerUserId)
        : isSet(object.winner_user_id)
        ? globalThis.String(object.winner_user_id)
        : "",
      prizeAmount: isSet(object.prizeAmount)
        ? globalThis.Number(object.prizeAmount)
        : isSet(object.prize_amount)
        ? globalThis.Number(object.prize_amount)
        : 0,
    };
  },

  toJSON(message: GameState): unknown {
    const obj: any = {};
    if (message.matchId !== "") {
      obj.matchId = message.matchId;
    }
    if (message.phase !== 0) {
      obj.phase = matchPhaseToJSON(message.phase);
    }
    if (message.tick !== 0) {
      obj.tick = Math.round(message.tick);
    }
    if (message.remainingMs !== 0) {
      obj.remainingMs = Math.round(message.remainingMs);
    }
    if (message.you !== undefined) {
      obj.you = PlayerState.toJSON(message.you);
    }
    if (message.opponent !== undefined) {
      obj.opponent = PlayerState.toJSON(message.opponent);
    }
    if (message.winnerUserId !== "") {
      obj.winnerUserId = message.winnerUserId;
    }
    if (message.prizeAmount !== 0) {
      obj.prizeAmount = Math.round(message.prizeAmount);
    }
    return obj;
  },

  create(base?: DeepPartial<GameState>): GameState {
    return GameState.fromPartial(base ?? {});
  },
  fromPartial(object: DeepPartial<GameState>): GameState {
    const message = createBaseGameState();
    message.matchId = object.matchId ?? "";
    message.phase = object.phase ?? 0;
    message.tick = object.tick ?? 0;
    message.remainingMs = object.remainingMs ?? 0;
    message.you = (object.you !== undefined && object.you !== null) ? PlayerState.fromPartial(object.you) : undefined;
    message.opponent = (object.opponent !== undefined && object.opponent !== null)
      ? PlayerState.fromPartial(object.opponent)
      : undefined;
    message.winnerUserId = object.winnerUserId ?? "";
    message.prizeAmount = object.prizeAmount ?? 0;
    return message;
  },
};

function createBaseServerFrame(): ServerFrame {
  return { state: undefined };
}

export const ServerFrame: MessageFns<ServerFrame> = {
  encode(message: ServerFrame, writer: BinaryWriter = new BinaryWriter()): BinaryWriter {
    if (message.state !== undefined) {
      GameState.encode(message.state, writer.uint32(10).fork()).join();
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

          message.state = GameState.decode(reader, reader.uint32());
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
    return { state: isSet(object.state) ? GameState.fromJSON(object.state) : undefined };
  },

  toJSON(message: ServerFrame): unknown {
    const obj: any = {};
    if (message.state !== undefined) {
      obj.state = GameState.toJSON(message.state);
    }
    return obj;
  },

  create(base?: DeepPartial<ServerFrame>): ServerFrame {
    return ServerFrame.fromPartial(base ?? {});
  },
  fromPartial(object: DeepPartial<ServerFrame>): ServerFrame {
    const message = createBaseServerFrame();
    message.state = (object.state !== undefined && object.state !== null)
      ? GameState.fromPartial(object.state)
      : undefined;
    return message;
  },
};

function createBaseRateLimitInfo(): RateLimitInfo {
  return { playsInWindow: 0, limit: 0, windowSeconds: 0 };
}

export const RateLimitInfo: MessageFns<RateLimitInfo> = {
  encode(message: RateLimitInfo, writer: BinaryWriter = new BinaryWriter()): BinaryWriter {
    if (message.playsInWindow !== 0) {
      writer.uint32(8).int32(message.playsInWindow);
    }
    if (message.limit !== 0) {
      writer.uint32(16).int32(message.limit);
    }
    if (message.windowSeconds !== 0) {
      writer.uint32(24).int64(message.windowSeconds);
    }
    return writer;
  },

  decode(input: BinaryReader | Uint8Array, length?: number): RateLimitInfo {
    const reader = input instanceof BinaryReader ? input : new BinaryReader(input);
    const end = length === undefined ? reader.len : reader.pos + length;
    const message = createBaseRateLimitInfo();
    while (reader.pos < end) {
      const tag = reader.uint32();
      switch (tag >>> 3) {
        case 1: {
          if (tag !== 8) {
            break;
          }

          message.playsInWindow = reader.int32();
          continue;
        }
        case 2: {
          if (tag !== 16) {
            break;
          }

          message.limit = reader.int32();
          continue;
        }
        case 3: {
          if (tag !== 24) {
            break;
          }

          message.windowSeconds = longToNumber(reader.int64());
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

  fromJSON(object: any): RateLimitInfo {
    return {
      playsInWindow: isSet(object.playsInWindow)
        ? globalThis.Number(object.playsInWindow)
        : isSet(object.plays_in_window)
        ? globalThis.Number(object.plays_in_window)
        : 0,
      limit: isSet(object.limit) ? globalThis.Number(object.limit) : 0,
      windowSeconds: isSet(object.windowSeconds)
        ? globalThis.Number(object.windowSeconds)
        : isSet(object.window_seconds)
        ? globalThis.Number(object.window_seconds)
        : 0,
    };
  },

  toJSON(message: RateLimitInfo): unknown {
    const obj: any = {};
    if (message.playsInWindow !== 0) {
      obj.playsInWindow = Math.round(message.playsInWindow);
    }
    if (message.limit !== 0) {
      obj.limit = Math.round(message.limit);
    }
    if (message.windowSeconds !== 0) {
      obj.windowSeconds = Math.round(message.windowSeconds);
    }
    return obj;
  },

  create(base?: DeepPartial<RateLimitInfo>): RateLimitInfo {
    return RateLimitInfo.fromPartial(base ?? {});
  },
  fromPartial(object: DeepPartial<RateLimitInfo>): RateLimitInfo {
    const message = createBaseRateLimitInfo();
    message.playsInWindow = object.playsInWindow ?? 0;
    message.limit = object.limit ?? 0;
    message.windowSeconds = object.windowSeconds ?? 0;
    return message;
  },
};


export interface GameService {
  Ping(request: DeepPartial<Empty>, metadata?: grpc.Metadata): Promise<PingResponse>;
  JoinRoom(request: Observable<DeepPartial<ClientFrame>>, metadata?: grpc.Metadata): Observable<ServerFrame>;
  GetRateLimit(request: DeepPartial<Empty>, metadata?: grpc.Metadata): Promise<RateLimitInfo>;
}

export class GameServiceClientImpl implements GameService {
  private readonly rpc: Rpc;

  constructor(rpc: Rpc) {
    this.rpc = rpc;
    this.Ping = this.Ping.bind(this);
    this.JoinRoom = this.JoinRoom.bind(this);
    this.GetRateLimit = this.GetRateLimit.bind(this);
  }

  Ping(request: DeepPartial<Empty>, metadata?: grpc.Metadata): Promise<PingResponse> {
    return this.rpc.unary(GameServicePingDesc, Empty.fromPartial(request), metadata);
  }

  JoinRoom(request: Observable<DeepPartial<ClientFrame>>, metadata?: grpc.Metadata): Observable<ServerFrame> {
    throw new Error("ts-proto does not yet support client streaming!");
  }

  GetRateLimit(request: DeepPartial<Empty>, metadata?: grpc.Metadata): Promise<RateLimitInfo> {
    return this.rpc.unary(GameServiceGetRateLimitDesc, Empty.fromPartial(request), metadata);
  }
}

export const GameServiceDesc = { serviceName: "travelohi.game.GameService" };

export const GameServicePingDesc: UnaryMethodDefinitionish = {
  methodName: "Ping",
  service: GameServiceDesc,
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

export const GameServiceGetRateLimitDesc: UnaryMethodDefinitionish = {
  methodName: "GetRateLimit",
  service: GameServiceDesc,
  requestStream: false,
  responseStream: false,
  requestType: {
    serializeBinary() {
      return Empty.encode(this).finish();
    },
  } as any,
  responseType: {
    deserializeBinary(data: Uint8Array) {
      const value = RateLimitInfo.decode(data);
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
