

import { BinaryReader, BinaryWriter } from "@bufbuild/protobuf/wire";
import { grpc } from "@improbable-eng/grpc-web";
import { BrowserHeaders } from "browser-headers";
import { Empty } from "./common";

export const protobufPackage = "travelohi.wallet";

export enum LedgerKind {
  LEDGER_KIND_UNSPECIFIED = 0,
  CREDIT = 1,
  DEBIT = 2,
  UNRECOGNIZED = -1,
}

export function ledgerKindFromJSON(object: any): LedgerKind {
  switch (object) {
    case 0:
    case "LEDGER_KIND_UNSPECIFIED":
      return LedgerKind.LEDGER_KIND_UNSPECIFIED;
    case 1:
    case "CREDIT":
      return LedgerKind.CREDIT;
    case 2:
    case "DEBIT":
      return LedgerKind.DEBIT;
    case -1:
    case "UNRECOGNIZED":
    default:
      return LedgerKind.UNRECOGNIZED;
  }
}

export function ledgerKindToJSON(object: LedgerKind): string {
  switch (object) {
    case LedgerKind.LEDGER_KIND_UNSPECIFIED:
      return "LEDGER_KIND_UNSPECIFIED";
    case LedgerKind.CREDIT:
      return "CREDIT";
    case LedgerKind.DEBIT:
      return "DEBIT";
    case LedgerKind.UNRECOGNIZED:
    default:
      return "UNRECOGNIZED";
  }
}

export enum LedgerRef {
  LEDGER_REF_UNSPECIFIED = 0,
  INITIAL_GRANT = 1,
  COUPON = 2,
  BOOKING = 3,
  PRIZE = 4,
  REFUND = 5,
  ADJUSTMENT = 6,
  UNRECOGNIZED = -1,
}

export function ledgerRefFromJSON(object: any): LedgerRef {
  switch (object) {
    case 0:
    case "LEDGER_REF_UNSPECIFIED":
      return LedgerRef.LEDGER_REF_UNSPECIFIED;
    case 1:
    case "INITIAL_GRANT":
      return LedgerRef.INITIAL_GRANT;
    case 2:
    case "COUPON":
      return LedgerRef.COUPON;
    case 3:
    case "BOOKING":
      return LedgerRef.BOOKING;
    case 4:
    case "PRIZE":
      return LedgerRef.PRIZE;
    case 5:
    case "REFUND":
      return LedgerRef.REFUND;
    case 6:
    case "ADJUSTMENT":
      return LedgerRef.ADJUSTMENT;
    case -1:
    case "UNRECOGNIZED":
    default:
      return LedgerRef.UNRECOGNIZED;
  }
}

export function ledgerRefToJSON(object: LedgerRef): string {
  switch (object) {
    case LedgerRef.LEDGER_REF_UNSPECIFIED:
      return "LEDGER_REF_UNSPECIFIED";
    case LedgerRef.INITIAL_GRANT:
      return "INITIAL_GRANT";
    case LedgerRef.COUPON:
      return "COUPON";
    case LedgerRef.BOOKING:
      return "BOOKING";
    case LedgerRef.PRIZE:
      return "PRIZE";
    case LedgerRef.REFUND:
      return "REFUND";
    case LedgerRef.ADJUSTMENT:
      return "ADJUSTMENT";
    case LedgerRef.UNRECOGNIZED:
    default:
      return "UNRECOGNIZED";
  }
}

export interface PingResponse {
  message: string;
}

 
export interface Balance {
  userId: string;
   
  currency: string;
   
  amount: number;
}

export interface LedgerEntry {
  id: string;
  userId: string;
  kind: LedgerKind;
   
  amount: number;
  currency: string;
  refType: LedgerRef;
   
  refId: string;
  idempotencyKey: string;
  reason: string;
   
  createdAt: number;
}

export interface GetBalanceRequest {
   
  userId: string;
}

export interface GetLedgerRequest {
   
  userId: string;
  page: number;
  pageSize: number;
}

export interface LedgerPage {
  entries: LedgerEntry[];
  page: number;
  pageSize: number;
  total: number;
}

export interface GrantInitialBalanceRequest {
   
  userId: string;
   
  amount: number;
  currency: string;
}

export interface RedeemCouponRequest {
  userId: string;
  code: string;
}

export interface DebitRequest {
  userId: string;
  amount: number;
  currency: string;
  refType: LedgerRef;
  refId: string;
   
  idempotencyKey: string;
  reason: string;
}

export interface CreditRequest {
  userId: string;
  amount: number;
  currency: string;
  refType: LedgerRef;
  refId: string;
  idempotencyKey: string;
  reason: string;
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

function createBaseBalance(): Balance {
  return { userId: "", currency: "", amount: 0 };
}

export const Balance: MessageFns<Balance> = {
  encode(message: Balance, writer: BinaryWriter = new BinaryWriter()): BinaryWriter {
    if (message.userId !== "") {
      writer.uint32(10).string(message.userId);
    }
    if (message.currency !== "") {
      writer.uint32(18).string(message.currency);
    }
    if (message.amount !== 0) {
      writer.uint32(24).int64(message.amount);
    }
    return writer;
  },

  decode(input: BinaryReader | Uint8Array, length?: number): Balance {
    const reader = input instanceof BinaryReader ? input : new BinaryReader(input);
    const end = length === undefined ? reader.len : reader.pos + length;
    const message = createBaseBalance();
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

          message.currency = reader.string();
          continue;
        }
        case 3: {
          if (tag !== 24) {
            break;
          }

          message.amount = longToNumber(reader.int64());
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

  fromJSON(object: any): Balance {
    return {
      userId: isSet(object.userId)
        ? globalThis.String(object.userId)
        : isSet(object.user_id)
        ? globalThis.String(object.user_id)
        : "",
      currency: isSet(object.currency) ? globalThis.String(object.currency) : "",
      amount: isSet(object.amount) ? globalThis.Number(object.amount) : 0,
    };
  },

  toJSON(message: Balance): unknown {
    const obj: any = {};
    if (message.userId !== "") {
      obj.userId = message.userId;
    }
    if (message.currency !== "") {
      obj.currency = message.currency;
    }
    if (message.amount !== 0) {
      obj.amount = Math.round(message.amount);
    }
    return obj;
  },

  create(base?: DeepPartial<Balance>): Balance {
    return Balance.fromPartial(base ?? {});
  },
  fromPartial(object: DeepPartial<Balance>): Balance {
    const message = createBaseBalance();
    message.userId = object.userId ?? "";
    message.currency = object.currency ?? "";
    message.amount = object.amount ?? 0;
    return message;
  },
};

function createBaseLedgerEntry(): LedgerEntry {
  return {
    id: "",
    userId: "",
    kind: 0,
    amount: 0,
    currency: "",
    refType: 0,
    refId: "",
    idempotencyKey: "",
    reason: "",
    createdAt: 0,
  };
}

export const LedgerEntry: MessageFns<LedgerEntry> = {
  encode(message: LedgerEntry, writer: BinaryWriter = new BinaryWriter()): BinaryWriter {
    if (message.id !== "") {
      writer.uint32(10).string(message.id);
    }
    if (message.userId !== "") {
      writer.uint32(18).string(message.userId);
    }
    if (message.kind !== 0) {
      writer.uint32(24).int32(message.kind);
    }
    if (message.amount !== 0) {
      writer.uint32(32).int64(message.amount);
    }
    if (message.currency !== "") {
      writer.uint32(42).string(message.currency);
    }
    if (message.refType !== 0) {
      writer.uint32(48).int32(message.refType);
    }
    if (message.refId !== "") {
      writer.uint32(58).string(message.refId);
    }
    if (message.idempotencyKey !== "") {
      writer.uint32(66).string(message.idempotencyKey);
    }
    if (message.reason !== "") {
      writer.uint32(74).string(message.reason);
    }
    if (message.createdAt !== 0) {
      writer.uint32(80).int64(message.createdAt);
    }
    return writer;
  },

  decode(input: BinaryReader | Uint8Array, length?: number): LedgerEntry {
    const reader = input instanceof BinaryReader ? input : new BinaryReader(input);
    const end = length === undefined ? reader.len : reader.pos + length;
    const message = createBaseLedgerEntry();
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
          if (tag !== 24) {
            break;
          }

          message.kind = reader.int32() as any;
          continue;
        }
        case 4: {
          if (tag !== 32) {
            break;
          }

          message.amount = longToNumber(reader.int64());
          continue;
        }
        case 5: {
          if (tag !== 42) {
            break;
          }

          message.currency = reader.string();
          continue;
        }
        case 6: {
          if (tag !== 48) {
            break;
          }

          message.refType = reader.int32() as any;
          continue;
        }
        case 7: {
          if (tag !== 58) {
            break;
          }

          message.refId = reader.string();
          continue;
        }
        case 8: {
          if (tag !== 66) {
            break;
          }

          message.idempotencyKey = reader.string();
          continue;
        }
        case 9: {
          if (tag !== 74) {
            break;
          }

          message.reason = reader.string();
          continue;
        }
        case 10: {
          if (tag !== 80) {
            break;
          }

          message.createdAt = longToNumber(reader.int64());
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

  fromJSON(object: any): LedgerEntry {
    return {
      id: isSet(object.id) ? globalThis.String(object.id) : "",
      userId: isSet(object.userId)
        ? globalThis.String(object.userId)
        : isSet(object.user_id)
        ? globalThis.String(object.user_id)
        : "",
      kind: isSet(object.kind) ? ledgerKindFromJSON(object.kind) : 0,
      amount: isSet(object.amount) ? globalThis.Number(object.amount) : 0,
      currency: isSet(object.currency) ? globalThis.String(object.currency) : "",
      refType: isSet(object.refType)
        ? ledgerRefFromJSON(object.refType)
        : isSet(object.ref_type)
        ? ledgerRefFromJSON(object.ref_type)
        : 0,
      refId: isSet(object.refId)
        ? globalThis.String(object.refId)
        : isSet(object.ref_id)
        ? globalThis.String(object.ref_id)
        : "",
      idempotencyKey: isSet(object.idempotencyKey)
        ? globalThis.String(object.idempotencyKey)
        : isSet(object.idempotency_key)
        ? globalThis.String(object.idempotency_key)
        : "",
      reason: isSet(object.reason) ? globalThis.String(object.reason) : "",
      createdAt: isSet(object.createdAt)
        ? globalThis.Number(object.createdAt)
        : isSet(object.created_at)
        ? globalThis.Number(object.created_at)
        : 0,
    };
  },

  toJSON(message: LedgerEntry): unknown {
    const obj: any = {};
    if (message.id !== "") {
      obj.id = message.id;
    }
    if (message.userId !== "") {
      obj.userId = message.userId;
    }
    if (message.kind !== 0) {
      obj.kind = ledgerKindToJSON(message.kind);
    }
    if (message.amount !== 0) {
      obj.amount = Math.round(message.amount);
    }
    if (message.currency !== "") {
      obj.currency = message.currency;
    }
    if (message.refType !== 0) {
      obj.refType = ledgerRefToJSON(message.refType);
    }
    if (message.refId !== "") {
      obj.refId = message.refId;
    }
    if (message.idempotencyKey !== "") {
      obj.idempotencyKey = message.idempotencyKey;
    }
    if (message.reason !== "") {
      obj.reason = message.reason;
    }
    if (message.createdAt !== 0) {
      obj.createdAt = Math.round(message.createdAt);
    }
    return obj;
  },

  create(base?: DeepPartial<LedgerEntry>): LedgerEntry {
    return LedgerEntry.fromPartial(base ?? {});
  },
  fromPartial(object: DeepPartial<LedgerEntry>): LedgerEntry {
    const message = createBaseLedgerEntry();
    message.id = object.id ?? "";
    message.userId = object.userId ?? "";
    message.kind = object.kind ?? 0;
    message.amount = object.amount ?? 0;
    message.currency = object.currency ?? "";
    message.refType = object.refType ?? 0;
    message.refId = object.refId ?? "";
    message.idempotencyKey = object.idempotencyKey ?? "";
    message.reason = object.reason ?? "";
    message.createdAt = object.createdAt ?? 0;
    return message;
  },
};

function createBaseGetBalanceRequest(): GetBalanceRequest {
  return { userId: "" };
}

export const GetBalanceRequest: MessageFns<GetBalanceRequest> = {
  encode(message: GetBalanceRequest, writer: BinaryWriter = new BinaryWriter()): BinaryWriter {
    if (message.userId !== "") {
      writer.uint32(10).string(message.userId);
    }
    return writer;
  },

  decode(input: BinaryReader | Uint8Array, length?: number): GetBalanceRequest {
    const reader = input instanceof BinaryReader ? input : new BinaryReader(input);
    const end = length === undefined ? reader.len : reader.pos + length;
    const message = createBaseGetBalanceRequest();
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
      }
      if ((tag & 7) === 4 || tag === 0) {
        break;
      }
      reader.skip(tag & 7);
    }
    return message;
  },

  fromJSON(object: any): GetBalanceRequest {
    return {
      userId: isSet(object.userId)
        ? globalThis.String(object.userId)
        : isSet(object.user_id)
        ? globalThis.String(object.user_id)
        : "",
    };
  },

  toJSON(message: GetBalanceRequest): unknown {
    const obj: any = {};
    if (message.userId !== "") {
      obj.userId = message.userId;
    }
    return obj;
  },

  create(base?: DeepPartial<GetBalanceRequest>): GetBalanceRequest {
    return GetBalanceRequest.fromPartial(base ?? {});
  },
  fromPartial(object: DeepPartial<GetBalanceRequest>): GetBalanceRequest {
    const message = createBaseGetBalanceRequest();
    message.userId = object.userId ?? "";
    return message;
  },
};

function createBaseGetLedgerRequest(): GetLedgerRequest {
  return { userId: "", page: 0, pageSize: 0 };
}

export const GetLedgerRequest: MessageFns<GetLedgerRequest> = {
  encode(message: GetLedgerRequest, writer: BinaryWriter = new BinaryWriter()): BinaryWriter {
    if (message.userId !== "") {
      writer.uint32(10).string(message.userId);
    }
    if (message.page !== 0) {
      writer.uint32(16).int32(message.page);
    }
    if (message.pageSize !== 0) {
      writer.uint32(24).int32(message.pageSize);
    }
    return writer;
  },

  decode(input: BinaryReader | Uint8Array, length?: number): GetLedgerRequest {
    const reader = input instanceof BinaryReader ? input : new BinaryReader(input);
    const end = length === undefined ? reader.len : reader.pos + length;
    const message = createBaseGetLedgerRequest();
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

  fromJSON(object: any): GetLedgerRequest {
    return {
      userId: isSet(object.userId)
        ? globalThis.String(object.userId)
        : isSet(object.user_id)
        ? globalThis.String(object.user_id)
        : "",
      page: isSet(object.page) ? globalThis.Number(object.page) : 0,
      pageSize: isSet(object.pageSize)
        ? globalThis.Number(object.pageSize)
        : isSet(object.page_size)
        ? globalThis.Number(object.page_size)
        : 0,
    };
  },

  toJSON(message: GetLedgerRequest): unknown {
    const obj: any = {};
    if (message.userId !== "") {
      obj.userId = message.userId;
    }
    if (message.page !== 0) {
      obj.page = Math.round(message.page);
    }
    if (message.pageSize !== 0) {
      obj.pageSize = Math.round(message.pageSize);
    }
    return obj;
  },

  create(base?: DeepPartial<GetLedgerRequest>): GetLedgerRequest {
    return GetLedgerRequest.fromPartial(base ?? {});
  },
  fromPartial(object: DeepPartial<GetLedgerRequest>): GetLedgerRequest {
    const message = createBaseGetLedgerRequest();
    message.userId = object.userId ?? "";
    message.page = object.page ?? 0;
    message.pageSize = object.pageSize ?? 0;
    return message;
  },
};

function createBaseLedgerPage(): LedgerPage {
  return { entries: [], page: 0, pageSize: 0, total: 0 };
}

export const LedgerPage: MessageFns<LedgerPage> = {
  encode(message: LedgerPage, writer: BinaryWriter = new BinaryWriter()): BinaryWriter {
    for (const v of message.entries) {
      LedgerEntry.encode(v!, writer.uint32(10).fork()).join();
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

  decode(input: BinaryReader | Uint8Array, length?: number): LedgerPage {
    const reader = input instanceof BinaryReader ? input : new BinaryReader(input);
    const end = length === undefined ? reader.len : reader.pos + length;
    const message = createBaseLedgerPage();
    while (reader.pos < end) {
      const tag = reader.uint32();
      switch (tag >>> 3) {
        case 1: {
          if (tag !== 10) {
            break;
          }

          message.entries.push(LedgerEntry.decode(reader, reader.uint32()));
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

  fromJSON(object: any): LedgerPage {
    return {
      entries: globalThis.Array.isArray(object?.entries) ? object.entries.map((e: any) => LedgerEntry.fromJSON(e)) : [],
      page: isSet(object.page) ? globalThis.Number(object.page) : 0,
      pageSize: isSet(object.pageSize)
        ? globalThis.Number(object.pageSize)
        : isSet(object.page_size)
        ? globalThis.Number(object.page_size)
        : 0,
      total: isSet(object.total) ? globalThis.Number(object.total) : 0,
    };
  },

  toJSON(message: LedgerPage): unknown {
    const obj: any = {};
    if (message.entries?.length) {
      obj.entries = message.entries.map((e) => LedgerEntry.toJSON(e));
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

  create(base?: DeepPartial<LedgerPage>): LedgerPage {
    return LedgerPage.fromPartial(base ?? {});
  },
  fromPartial(object: DeepPartial<LedgerPage>): LedgerPage {
    const message = createBaseLedgerPage();
    message.entries = object.entries?.map((e) => LedgerEntry.fromPartial(e)) || [];
    message.page = object.page ?? 0;
    message.pageSize = object.pageSize ?? 0;
    message.total = object.total ?? 0;
    return message;
  },
};

function createBaseGrantInitialBalanceRequest(): GrantInitialBalanceRequest {
  return { userId: "", amount: 0, currency: "" };
}

export const GrantInitialBalanceRequest: MessageFns<GrantInitialBalanceRequest> = {
  encode(message: GrantInitialBalanceRequest, writer: BinaryWriter = new BinaryWriter()): BinaryWriter {
    if (message.userId !== "") {
      writer.uint32(10).string(message.userId);
    }
    if (message.amount !== 0) {
      writer.uint32(16).int64(message.amount);
    }
    if (message.currency !== "") {
      writer.uint32(26).string(message.currency);
    }
    return writer;
  },

  decode(input: BinaryReader | Uint8Array, length?: number): GrantInitialBalanceRequest {
    const reader = input instanceof BinaryReader ? input : new BinaryReader(input);
    const end = length === undefined ? reader.len : reader.pos + length;
    const message = createBaseGrantInitialBalanceRequest();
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
          if (tag !== 16) {
            break;
          }

          message.amount = longToNumber(reader.int64());
          continue;
        }
        case 3: {
          if (tag !== 26) {
            break;
          }

          message.currency = reader.string();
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

  fromJSON(object: any): GrantInitialBalanceRequest {
    return {
      userId: isSet(object.userId)
        ? globalThis.String(object.userId)
        : isSet(object.user_id)
        ? globalThis.String(object.user_id)
        : "",
      amount: isSet(object.amount) ? globalThis.Number(object.amount) : 0,
      currency: isSet(object.currency) ? globalThis.String(object.currency) : "",
    };
  },

  toJSON(message: GrantInitialBalanceRequest): unknown {
    const obj: any = {};
    if (message.userId !== "") {
      obj.userId = message.userId;
    }
    if (message.amount !== 0) {
      obj.amount = Math.round(message.amount);
    }
    if (message.currency !== "") {
      obj.currency = message.currency;
    }
    return obj;
  },

  create(base?: DeepPartial<GrantInitialBalanceRequest>): GrantInitialBalanceRequest {
    return GrantInitialBalanceRequest.fromPartial(base ?? {});
  },
  fromPartial(object: DeepPartial<GrantInitialBalanceRequest>): GrantInitialBalanceRequest {
    const message = createBaseGrantInitialBalanceRequest();
    message.userId = object.userId ?? "";
    message.amount = object.amount ?? 0;
    message.currency = object.currency ?? "";
    return message;
  },
};

function createBaseRedeemCouponRequest(): RedeemCouponRequest {
  return { userId: "", code: "" };
}

export const RedeemCouponRequest: MessageFns<RedeemCouponRequest> = {
  encode(message: RedeemCouponRequest, writer: BinaryWriter = new BinaryWriter()): BinaryWriter {
    if (message.userId !== "") {
      writer.uint32(10).string(message.userId);
    }
    if (message.code !== "") {
      writer.uint32(18).string(message.code);
    }
    return writer;
  },

  decode(input: BinaryReader | Uint8Array, length?: number): RedeemCouponRequest {
    const reader = input instanceof BinaryReader ? input : new BinaryReader(input);
    const end = length === undefined ? reader.len : reader.pos + length;
    const message = createBaseRedeemCouponRequest();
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

          message.code = reader.string();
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

  fromJSON(object: any): RedeemCouponRequest {
    return {
      userId: isSet(object.userId)
        ? globalThis.String(object.userId)
        : isSet(object.user_id)
        ? globalThis.String(object.user_id)
        : "",
      code: isSet(object.code) ? globalThis.String(object.code) : "",
    };
  },

  toJSON(message: RedeemCouponRequest): unknown {
    const obj: any = {};
    if (message.userId !== "") {
      obj.userId = message.userId;
    }
    if (message.code !== "") {
      obj.code = message.code;
    }
    return obj;
  },

  create(base?: DeepPartial<RedeemCouponRequest>): RedeemCouponRequest {
    return RedeemCouponRequest.fromPartial(base ?? {});
  },
  fromPartial(object: DeepPartial<RedeemCouponRequest>): RedeemCouponRequest {
    const message = createBaseRedeemCouponRequest();
    message.userId = object.userId ?? "";
    message.code = object.code ?? "";
    return message;
  },
};

function createBaseDebitRequest(): DebitRequest {
  return { userId: "", amount: 0, currency: "", refType: 0, refId: "", idempotencyKey: "", reason: "" };
}

export const DebitRequest: MessageFns<DebitRequest> = {
  encode(message: DebitRequest, writer: BinaryWriter = new BinaryWriter()): BinaryWriter {
    if (message.userId !== "") {
      writer.uint32(10).string(message.userId);
    }
    if (message.amount !== 0) {
      writer.uint32(16).int64(message.amount);
    }
    if (message.currency !== "") {
      writer.uint32(26).string(message.currency);
    }
    if (message.refType !== 0) {
      writer.uint32(32).int32(message.refType);
    }
    if (message.refId !== "") {
      writer.uint32(42).string(message.refId);
    }
    if (message.idempotencyKey !== "") {
      writer.uint32(50).string(message.idempotencyKey);
    }
    if (message.reason !== "") {
      writer.uint32(58).string(message.reason);
    }
    return writer;
  },

  decode(input: BinaryReader | Uint8Array, length?: number): DebitRequest {
    const reader = input instanceof BinaryReader ? input : new BinaryReader(input);
    const end = length === undefined ? reader.len : reader.pos + length;
    const message = createBaseDebitRequest();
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
          if (tag !== 16) {
            break;
          }

          message.amount = longToNumber(reader.int64());
          continue;
        }
        case 3: {
          if (tag !== 26) {
            break;
          }

          message.currency = reader.string();
          continue;
        }
        case 4: {
          if (tag !== 32) {
            break;
          }

          message.refType = reader.int32() as any;
          continue;
        }
        case 5: {
          if (tag !== 42) {
            break;
          }

          message.refId = reader.string();
          continue;
        }
        case 6: {
          if (tag !== 50) {
            break;
          }

          message.idempotencyKey = reader.string();
          continue;
        }
        case 7: {
          if (tag !== 58) {
            break;
          }

          message.reason = reader.string();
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

  fromJSON(object: any): DebitRequest {
    return {
      userId: isSet(object.userId)
        ? globalThis.String(object.userId)
        : isSet(object.user_id)
        ? globalThis.String(object.user_id)
        : "",
      amount: isSet(object.amount) ? globalThis.Number(object.amount) : 0,
      currency: isSet(object.currency) ? globalThis.String(object.currency) : "",
      refType: isSet(object.refType)
        ? ledgerRefFromJSON(object.refType)
        : isSet(object.ref_type)
        ? ledgerRefFromJSON(object.ref_type)
        : 0,
      refId: isSet(object.refId)
        ? globalThis.String(object.refId)
        : isSet(object.ref_id)
        ? globalThis.String(object.ref_id)
        : "",
      idempotencyKey: isSet(object.idempotencyKey)
        ? globalThis.String(object.idempotencyKey)
        : isSet(object.idempotency_key)
        ? globalThis.String(object.idempotency_key)
        : "",
      reason: isSet(object.reason) ? globalThis.String(object.reason) : "",
    };
  },

  toJSON(message: DebitRequest): unknown {
    const obj: any = {};
    if (message.userId !== "") {
      obj.userId = message.userId;
    }
    if (message.amount !== 0) {
      obj.amount = Math.round(message.amount);
    }
    if (message.currency !== "") {
      obj.currency = message.currency;
    }
    if (message.refType !== 0) {
      obj.refType = ledgerRefToJSON(message.refType);
    }
    if (message.refId !== "") {
      obj.refId = message.refId;
    }
    if (message.idempotencyKey !== "") {
      obj.idempotencyKey = message.idempotencyKey;
    }
    if (message.reason !== "") {
      obj.reason = message.reason;
    }
    return obj;
  },

  create(base?: DeepPartial<DebitRequest>): DebitRequest {
    return DebitRequest.fromPartial(base ?? {});
  },
  fromPartial(object: DeepPartial<DebitRequest>): DebitRequest {
    const message = createBaseDebitRequest();
    message.userId = object.userId ?? "";
    message.amount = object.amount ?? 0;
    message.currency = object.currency ?? "";
    message.refType = object.refType ?? 0;
    message.refId = object.refId ?? "";
    message.idempotencyKey = object.idempotencyKey ?? "";
    message.reason = object.reason ?? "";
    return message;
  },
};

function createBaseCreditRequest(): CreditRequest {
  return { userId: "", amount: 0, currency: "", refType: 0, refId: "", idempotencyKey: "", reason: "" };
}

export const CreditRequest: MessageFns<CreditRequest> = {
  encode(message: CreditRequest, writer: BinaryWriter = new BinaryWriter()): BinaryWriter {
    if (message.userId !== "") {
      writer.uint32(10).string(message.userId);
    }
    if (message.amount !== 0) {
      writer.uint32(16).int64(message.amount);
    }
    if (message.currency !== "") {
      writer.uint32(26).string(message.currency);
    }
    if (message.refType !== 0) {
      writer.uint32(32).int32(message.refType);
    }
    if (message.refId !== "") {
      writer.uint32(42).string(message.refId);
    }
    if (message.idempotencyKey !== "") {
      writer.uint32(50).string(message.idempotencyKey);
    }
    if (message.reason !== "") {
      writer.uint32(58).string(message.reason);
    }
    return writer;
  },

  decode(input: BinaryReader | Uint8Array, length?: number): CreditRequest {
    const reader = input instanceof BinaryReader ? input : new BinaryReader(input);
    const end = length === undefined ? reader.len : reader.pos + length;
    const message = createBaseCreditRequest();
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
          if (tag !== 16) {
            break;
          }

          message.amount = longToNumber(reader.int64());
          continue;
        }
        case 3: {
          if (tag !== 26) {
            break;
          }

          message.currency = reader.string();
          continue;
        }
        case 4: {
          if (tag !== 32) {
            break;
          }

          message.refType = reader.int32() as any;
          continue;
        }
        case 5: {
          if (tag !== 42) {
            break;
          }

          message.refId = reader.string();
          continue;
        }
        case 6: {
          if (tag !== 50) {
            break;
          }

          message.idempotencyKey = reader.string();
          continue;
        }
        case 7: {
          if (tag !== 58) {
            break;
          }

          message.reason = reader.string();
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

  fromJSON(object: any): CreditRequest {
    return {
      userId: isSet(object.userId)
        ? globalThis.String(object.userId)
        : isSet(object.user_id)
        ? globalThis.String(object.user_id)
        : "",
      amount: isSet(object.amount) ? globalThis.Number(object.amount) : 0,
      currency: isSet(object.currency) ? globalThis.String(object.currency) : "",
      refType: isSet(object.refType)
        ? ledgerRefFromJSON(object.refType)
        : isSet(object.ref_type)
        ? ledgerRefFromJSON(object.ref_type)
        : 0,
      refId: isSet(object.refId)
        ? globalThis.String(object.refId)
        : isSet(object.ref_id)
        ? globalThis.String(object.ref_id)
        : "",
      idempotencyKey: isSet(object.idempotencyKey)
        ? globalThis.String(object.idempotencyKey)
        : isSet(object.idempotency_key)
        ? globalThis.String(object.idempotency_key)
        : "",
      reason: isSet(object.reason) ? globalThis.String(object.reason) : "",
    };
  },

  toJSON(message: CreditRequest): unknown {
    const obj: any = {};
    if (message.userId !== "") {
      obj.userId = message.userId;
    }
    if (message.amount !== 0) {
      obj.amount = Math.round(message.amount);
    }
    if (message.currency !== "") {
      obj.currency = message.currency;
    }
    if (message.refType !== 0) {
      obj.refType = ledgerRefToJSON(message.refType);
    }
    if (message.refId !== "") {
      obj.refId = message.refId;
    }
    if (message.idempotencyKey !== "") {
      obj.idempotencyKey = message.idempotencyKey;
    }
    if (message.reason !== "") {
      obj.reason = message.reason;
    }
    return obj;
  },

  create(base?: DeepPartial<CreditRequest>): CreditRequest {
    return CreditRequest.fromPartial(base ?? {});
  },
  fromPartial(object: DeepPartial<CreditRequest>): CreditRequest {
    const message = createBaseCreditRequest();
    message.userId = object.userId ?? "";
    message.amount = object.amount ?? 0;
    message.currency = object.currency ?? "";
    message.refType = object.refType ?? 0;
    message.refId = object.refId ?? "";
    message.idempotencyKey = object.idempotencyKey ?? "";
    message.reason = object.reason ?? "";
    return message;
  },
};

export interface WalletService {
  Ping(request: DeepPartial<Empty>, metadata?: grpc.Metadata): Promise<PingResponse>;
   
  GetBalance(request: DeepPartial<GetBalanceRequest>, metadata?: grpc.Metadata): Promise<Balance>;
  GetLedger(request: DeepPartial<GetLedgerRequest>, metadata?: grpc.Metadata): Promise<LedgerPage>;
   
  GrantInitialBalance(request: DeepPartial<GrantInitialBalanceRequest>, metadata?: grpc.Metadata): Promise<LedgerEntry>;
   
  RedeemCoupon(request: DeepPartial<RedeemCouponRequest>, metadata?: grpc.Metadata): Promise<LedgerEntry>;
  Debit(request: DeepPartial<DebitRequest>, metadata?: grpc.Metadata): Promise<LedgerEntry>;
  Credit(request: DeepPartial<CreditRequest>, metadata?: grpc.Metadata): Promise<LedgerEntry>;
}

export class WalletServiceClientImpl implements WalletService {
  private readonly rpc: Rpc;

  constructor(rpc: Rpc) {
    this.rpc = rpc;
    this.Ping = this.Ping.bind(this);
    this.GetBalance = this.GetBalance.bind(this);
    this.GetLedger = this.GetLedger.bind(this);
    this.GrantInitialBalance = this.GrantInitialBalance.bind(this);
    this.RedeemCoupon = this.RedeemCoupon.bind(this);
    this.Debit = this.Debit.bind(this);
    this.Credit = this.Credit.bind(this);
  }

  Ping(request: DeepPartial<Empty>, metadata?: grpc.Metadata): Promise<PingResponse> {
    return this.rpc.unary(WalletServicePingDesc, Empty.fromPartial(request), metadata);
  }

  GetBalance(request: DeepPartial<GetBalanceRequest>, metadata?: grpc.Metadata): Promise<Balance> {
    return this.rpc.unary(WalletServiceGetBalanceDesc, GetBalanceRequest.fromPartial(request), metadata);
  }

  GetLedger(request: DeepPartial<GetLedgerRequest>, metadata?: grpc.Metadata): Promise<LedgerPage> {
    return this.rpc.unary(WalletServiceGetLedgerDesc, GetLedgerRequest.fromPartial(request), metadata);
  }

  GrantInitialBalance(
    request: DeepPartial<GrantInitialBalanceRequest>,
    metadata?: grpc.Metadata,
  ): Promise<LedgerEntry> {
    return this.rpc.unary(
      WalletServiceGrantInitialBalanceDesc,
      GrantInitialBalanceRequest.fromPartial(request),
      metadata,
    );
  }

  RedeemCoupon(request: DeepPartial<RedeemCouponRequest>, metadata?: grpc.Metadata): Promise<LedgerEntry> {
    return this.rpc.unary(WalletServiceRedeemCouponDesc, RedeemCouponRequest.fromPartial(request), metadata);
  }

  Debit(request: DeepPartial<DebitRequest>, metadata?: grpc.Metadata): Promise<LedgerEntry> {
    return this.rpc.unary(WalletServiceDebitDesc, DebitRequest.fromPartial(request), metadata);
  }

  Credit(request: DeepPartial<CreditRequest>, metadata?: grpc.Metadata): Promise<LedgerEntry> {
    return this.rpc.unary(WalletServiceCreditDesc, CreditRequest.fromPartial(request), metadata);
  }
}

export const WalletServiceDesc = { serviceName: "travelohi.wallet.WalletService" };

export const WalletServicePingDesc: UnaryMethodDefinitionish = {
  methodName: "Ping",
  service: WalletServiceDesc,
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

export const WalletServiceGetBalanceDesc: UnaryMethodDefinitionish = {
  methodName: "GetBalance",
  service: WalletServiceDesc,
  requestStream: false,
  responseStream: false,
  requestType: {
    serializeBinary() {
      return GetBalanceRequest.encode(this).finish();
    },
  } as any,
  responseType: {
    deserializeBinary(data: Uint8Array) {
      const value = Balance.decode(data);
      return {
        ...value,
        toObject() {
          return value;
        },
      };
    },
  } as any,
};

export const WalletServiceGetLedgerDesc: UnaryMethodDefinitionish = {
  methodName: "GetLedger",
  service: WalletServiceDesc,
  requestStream: false,
  responseStream: false,
  requestType: {
    serializeBinary() {
      return GetLedgerRequest.encode(this).finish();
    },
  } as any,
  responseType: {
    deserializeBinary(data: Uint8Array) {
      const value = LedgerPage.decode(data);
      return {
        ...value,
        toObject() {
          return value;
        },
      };
    },
  } as any,
};

export const WalletServiceGrantInitialBalanceDesc: UnaryMethodDefinitionish = {
  methodName: "GrantInitialBalance",
  service: WalletServiceDesc,
  requestStream: false,
  responseStream: false,
  requestType: {
    serializeBinary() {
      return GrantInitialBalanceRequest.encode(this).finish();
    },
  } as any,
  responseType: {
    deserializeBinary(data: Uint8Array) {
      const value = LedgerEntry.decode(data);
      return {
        ...value,
        toObject() {
          return value;
        },
      };
    },
  } as any,
};

export const WalletServiceRedeemCouponDesc: UnaryMethodDefinitionish = {
  methodName: "RedeemCoupon",
  service: WalletServiceDesc,
  requestStream: false,
  responseStream: false,
  requestType: {
    serializeBinary() {
      return RedeemCouponRequest.encode(this).finish();
    },
  } as any,
  responseType: {
    deserializeBinary(data: Uint8Array) {
      const value = LedgerEntry.decode(data);
      return {
        ...value,
        toObject() {
          return value;
        },
      };
    },
  } as any,
};

export const WalletServiceDebitDesc: UnaryMethodDefinitionish = {
  methodName: "Debit",
  service: WalletServiceDesc,
  requestStream: false,
  responseStream: false,
  requestType: {
    serializeBinary() {
      return DebitRequest.encode(this).finish();
    },
  } as any,
  responseType: {
    deserializeBinary(data: Uint8Array) {
      const value = LedgerEntry.decode(data);
      return {
        ...value,
        toObject() {
          return value;
        },
      };
    },
  } as any,
};

export const WalletServiceCreditDesc: UnaryMethodDefinitionish = {
  methodName: "Credit",
  service: WalletServiceDesc,
  requestStream: false,
  responseStream: false,
  requestType: {
    serializeBinary() {
      return CreditRequest.encode(this).finish();
    },
  } as any,
  responseType: {
    deserializeBinary(data: Uint8Array) {
      const value = LedgerEntry.decode(data);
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
}

export class GrpcWebImpl {
  private host: string;
  private options: {
    transport?: grpc.TransportFactory;

    debug?: boolean;
    metadata?: grpc.Metadata;
    upStreamRetryCodes?: number[];
  };

  constructor(
    host: string,
    options: {
      transport?: grpc.TransportFactory;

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
