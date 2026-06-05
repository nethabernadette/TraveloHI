

import { BinaryReader, BinaryWriter } from "@bufbuild/protobuf/wire";
import { grpc } from "@improbable-eng/grpc-web";
import { BrowserHeaders } from "browser-headers";
import { Empty } from "./common";

export const protobufPackage = "travelohi.booking";

export enum ItemKind {
  ITEM_KIND_UNSPECIFIED = 0,
  FLIGHT_ITEM = 1,
  HOTEL_ITEM = 2,
  UNRECOGNIZED = -1,
}

export function itemKindFromJSON(object: any): ItemKind {
  switch (object) {
    case 0:
    case "ITEM_KIND_UNSPECIFIED":
      return ItemKind.ITEM_KIND_UNSPECIFIED;
    case 1:
    case "FLIGHT_ITEM":
      return ItemKind.FLIGHT_ITEM;
    case 2:
    case "HOTEL_ITEM":
      return ItemKind.HOTEL_ITEM;
    case -1:
    case "UNRECOGNIZED":
    default:
      return ItemKind.UNRECOGNIZED;
  }
}

export function itemKindToJSON(object: ItemKind): string {
  switch (object) {
    case ItemKind.ITEM_KIND_UNSPECIFIED:
      return "ITEM_KIND_UNSPECIFIED";
    case ItemKind.FLIGHT_ITEM:
      return "FLIGHT_ITEM";
    case ItemKind.HOTEL_ITEM:
      return "HOTEL_ITEM";
    case ItemKind.UNRECOGNIZED:
    default:
      return "UNRECOGNIZED";
  }
}

export enum PaymentMethod {
  PAYMENT_METHOD_UNSPECIFIED = 0,
  WALLET = 1,
  CARD = 2,
  UNRECOGNIZED = -1,
}

export function paymentMethodFromJSON(object: any): PaymentMethod {
  switch (object) {
    case 0:
    case "PAYMENT_METHOD_UNSPECIFIED":
      return PaymentMethod.PAYMENT_METHOD_UNSPECIFIED;
    case 1:
    case "WALLET":
      return PaymentMethod.WALLET;
    case 2:
    case "CARD":
      return PaymentMethod.CARD;
    case -1:
    case "UNRECOGNIZED":
    default:
      return PaymentMethod.UNRECOGNIZED;
  }
}

export function paymentMethodToJSON(object: PaymentMethod): string {
  switch (object) {
    case PaymentMethod.PAYMENT_METHOD_UNSPECIFIED:
      return "PAYMENT_METHOD_UNSPECIFIED";
    case PaymentMethod.WALLET:
      return "WALLET";
    case PaymentMethod.CARD:
      return "CARD";
    case PaymentMethod.UNRECOGNIZED:
    default:
      return "UNRECOGNIZED";
  }
}

export enum OrderStatus {
  ORDER_STATUS_UNSPECIFIED = 0,
  PENDING = 1,
  CONFIRMED = 2,
  EXPIRED = 3,
  CANCELLED = 4,
  UNRECOGNIZED = -1,
}

export function orderStatusFromJSON(object: any): OrderStatus {
  switch (object) {
    case 0:
    case "ORDER_STATUS_UNSPECIFIED":
      return OrderStatus.ORDER_STATUS_UNSPECIFIED;
    case 1:
    case "PENDING":
      return OrderStatus.PENDING;
    case 2:
    case "CONFIRMED":
      return OrderStatus.CONFIRMED;
    case 3:
    case "EXPIRED":
      return OrderStatus.EXPIRED;
    case 4:
    case "CANCELLED":
      return OrderStatus.CANCELLED;
    case -1:
    case "UNRECOGNIZED":
    default:
      return OrderStatus.UNRECOGNIZED;
  }
}

export function orderStatusToJSON(object: OrderStatus): string {
  switch (object) {
    case OrderStatus.ORDER_STATUS_UNSPECIFIED:
      return "ORDER_STATUS_UNSPECIFIED";
    case OrderStatus.PENDING:
      return "PENDING";
    case OrderStatus.CONFIRMED:
      return "CONFIRMED";
    case OrderStatus.EXPIRED:
      return "EXPIRED";
    case OrderStatus.CANCELLED:
      return "CANCELLED";
    case OrderStatus.UNRECOGNIZED:
    default:
      return "UNRECOGNIZED";
  }
}

export interface PingResponse {
  message: string;
}


export interface CartItem {
   
  id: string;
  kind: ItemKind;
   
  refId: string;
   
  displayName: string;
  quantity: number;
   
  unitPrice: number;
  currency: string;
   
  expiresAt: number;
  addedAt: number;


  checkInDate: string;
  checkOutDate: string;
}

export interface Cart {
  userId: string;
  items: CartItem[];
  promoCode: string;
   
  discount: number;
   
  subtotal: number;
   
  total: number;
  currency: string;
   
  hasExpiredItems: boolean;
}

export interface AddToCartRequest {
  kind: ItemKind;
  refId: string;
  quantity: number;


  seatId: string;


  luggageAddonId: string;


  checkInDate: string;
  checkOutDate: string;
}

export interface UpdateCartItemRequest {
  itemId: string;
   
  quantity: number;


  checkInDate: string;
  checkOutDate: string;
}

export interface RemoveCartItemRequest {
  itemId: string;
}

export interface PromoCode {
  code: string;
   
  discountAmount: number;
  currency: string;
   
  expiresAt: number;
  maxRedemptions: number;
  redeemedCount: number;
}

export interface ListPromoCodesResponse {
  codes: PromoCode[];
}

export interface CreatePromoCodeRequest {
  code: string;
  discountAmount: number;
  currency: string;
  expiresAt: number;
  maxRedemptions: number;
}

export interface UpdatePromoCodeRequest {
   
  code: string;
  discountAmount: number;
  expiresAt: number;
  maxRedemptions: number;
}

export interface ApplyPromoRequest {
  code: string;
}

export interface CheckoutRequest {
  paymentMethod: PaymentMethod;
   
  idempotencyKey: string;


  paymentMethodId: string;
}

export interface OrderItem {
  id: string;
  kind: ItemKind;
  refId: string;
  displayName: string;
  quantity: number;
  unitPrice: number;
}

export interface Order {
  id: string;
  userId: string;
  status: OrderStatus;
  paymentMethod: PaymentMethod;
  promoCode: string;
  discount: number;
  subtotal: number;
  total: number;
  currency: string;
  createdAt: number;
  items: OrderItem[];


  reservationDate: number;
}

export interface GetOrdersRequest {
  page: number;
  pageSize: number;
}

export interface GetOrderRequest {
  id: string;
}

export interface OrdersPage {
  orders: Order[];
  page: number;
  pageSize: number;
  total: number;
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

function createBaseCartItem(): CartItem {
  return {
    id: "",
    kind: 0,
    refId: "",
    displayName: "",
    quantity: 0,
    unitPrice: 0,
    currency: "",
    expiresAt: 0,
    addedAt: 0,
    checkInDate: "",
    checkOutDate: "",
  };
}

export const CartItem: MessageFns<CartItem> = {
  encode(message: CartItem, writer: BinaryWriter = new BinaryWriter()): BinaryWriter {
    if (message.id !== "") {
      writer.uint32(10).string(message.id);
    }
    if (message.kind !== 0) {
      writer.uint32(16).int32(message.kind);
    }
    if (message.refId !== "") {
      writer.uint32(26).string(message.refId);
    }
    if (message.displayName !== "") {
      writer.uint32(34).string(message.displayName);
    }
    if (message.quantity !== 0) {
      writer.uint32(40).int32(message.quantity);
    }
    if (message.unitPrice !== 0) {
      writer.uint32(48).int64(message.unitPrice);
    }
    if (message.currency !== "") {
      writer.uint32(58).string(message.currency);
    }
    if (message.expiresAt !== 0) {
      writer.uint32(64).int64(message.expiresAt);
    }
    if (message.addedAt !== 0) {
      writer.uint32(72).int64(message.addedAt);
    }
    if (message.checkInDate !== "") {
      writer.uint32(82).string(message.checkInDate);
    }
    if (message.checkOutDate !== "") {
      writer.uint32(90).string(message.checkOutDate);
    }
    return writer;
  },

  decode(input: BinaryReader | Uint8Array, length?: number): CartItem {
    const reader = input instanceof BinaryReader ? input : new BinaryReader(input);
    const end = length === undefined ? reader.len : reader.pos + length;
    const message = createBaseCartItem();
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
          if (tag !== 16) {
            break;
          }

          message.kind = reader.int32() as any;
          continue;
        }
        case 3: {
          if (tag !== 26) {
            break;
          }

          message.refId = reader.string();
          continue;
        }
        case 4: {
          if (tag !== 34) {
            break;
          }

          message.displayName = reader.string();
          continue;
        }
        case 5: {
          if (tag !== 40) {
            break;
          }

          message.quantity = reader.int32();
          continue;
        }
        case 6: {
          if (tag !== 48) {
            break;
          }

          message.unitPrice = longToNumber(reader.int64());
          continue;
        }
        case 7: {
          if (tag !== 58) {
            break;
          }

          message.currency = reader.string();
          continue;
        }
        case 8: {
          if (tag !== 64) {
            break;
          }

          message.expiresAt = longToNumber(reader.int64());
          continue;
        }
        case 9: {
          if (tag !== 72) {
            break;
          }

          message.addedAt = longToNumber(reader.int64());
          continue;
        }
        case 10: {
          if (tag !== 82) {
            break;
          }

          message.checkInDate = reader.string();
          continue;
        }
        case 11: {
          if (tag !== 90) {
            break;
          }

          message.checkOutDate = reader.string();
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

  fromJSON(object: any): CartItem {
    return {
      id: isSet(object.id) ? globalThis.String(object.id) : "",
      kind: isSet(object.kind) ? itemKindFromJSON(object.kind) : 0,
      refId: isSet(object.refId)
        ? globalThis.String(object.refId)
        : isSet(object.ref_id)
        ? globalThis.String(object.ref_id)
        : "",
      displayName: isSet(object.displayName)
        ? globalThis.String(object.displayName)
        : isSet(object.display_name)
        ? globalThis.String(object.display_name)
        : "",
      quantity: isSet(object.quantity) ? globalThis.Number(object.quantity) : 0,
      unitPrice: isSet(object.unitPrice)
        ? globalThis.Number(object.unitPrice)
        : isSet(object.unit_price)
        ? globalThis.Number(object.unit_price)
        : 0,
      currency: isSet(object.currency) ? globalThis.String(object.currency) : "",
      expiresAt: isSet(object.expiresAt)
        ? globalThis.Number(object.expiresAt)
        : isSet(object.expires_at)
        ? globalThis.Number(object.expires_at)
        : 0,
      addedAt: isSet(object.addedAt)
        ? globalThis.Number(object.addedAt)
        : isSet(object.added_at)
        ? globalThis.Number(object.added_at)
        : 0,
      checkInDate: isSet(object.checkInDate)
        ? globalThis.String(object.checkInDate)
        : isSet(object.check_in_date)
        ? globalThis.String(object.check_in_date)
        : "",
      checkOutDate: isSet(object.checkOutDate)
        ? globalThis.String(object.checkOutDate)
        : isSet(object.check_out_date)
        ? globalThis.String(object.check_out_date)
        : "",
    };
  },

  toJSON(message: CartItem): unknown {
    const obj: any = {};
    if (message.id !== "") {
      obj.id = message.id;
    }
    if (message.kind !== 0) {
      obj.kind = itemKindToJSON(message.kind);
    }
    if (message.refId !== "") {
      obj.refId = message.refId;
    }
    if (message.displayName !== "") {
      obj.displayName = message.displayName;
    }
    if (message.quantity !== 0) {
      obj.quantity = Math.round(message.quantity);
    }
    if (message.unitPrice !== 0) {
      obj.unitPrice = Math.round(message.unitPrice);
    }
    if (message.currency !== "") {
      obj.currency = message.currency;
    }
    if (message.expiresAt !== 0) {
      obj.expiresAt = Math.round(message.expiresAt);
    }
    if (message.addedAt !== 0) {
      obj.addedAt = Math.round(message.addedAt);
    }
    if (message.checkInDate !== "") {
      obj.checkInDate = message.checkInDate;
    }
    if (message.checkOutDate !== "") {
      obj.checkOutDate = message.checkOutDate;
    }
    return obj;
  },

  create(base?: DeepPartial<CartItem>): CartItem {
    return CartItem.fromPartial(base ?? {});
  },
  fromPartial(object: DeepPartial<CartItem>): CartItem {
    const message = createBaseCartItem();
    message.id = object.id ?? "";
    message.kind = object.kind ?? 0;
    message.refId = object.refId ?? "";
    message.displayName = object.displayName ?? "";
    message.quantity = object.quantity ?? 0;
    message.unitPrice = object.unitPrice ?? 0;
    message.currency = object.currency ?? "";
    message.expiresAt = object.expiresAt ?? 0;
    message.addedAt = object.addedAt ?? 0;
    message.checkInDate = object.checkInDate ?? "";
    message.checkOutDate = object.checkOutDate ?? "";
    return message;
  },
};

function createBaseCart(): Cart {
  return {
    userId: "",
    items: [],
    promoCode: "",
    discount: 0,
    subtotal: 0,
    total: 0,
    currency: "",
    hasExpiredItems: false,
  };
}

export const Cart: MessageFns<Cart> = {
  encode(message: Cart, writer: BinaryWriter = new BinaryWriter()): BinaryWriter {
    if (message.userId !== "") {
      writer.uint32(10).string(message.userId);
    }
    for (const v of message.items) {
      CartItem.encode(v!, writer.uint32(18).fork()).join();
    }
    if (message.promoCode !== "") {
      writer.uint32(26).string(message.promoCode);
    }
    if (message.discount !== 0) {
      writer.uint32(32).int64(message.discount);
    }
    if (message.subtotal !== 0) {
      writer.uint32(40).int64(message.subtotal);
    }
    if (message.total !== 0) {
      writer.uint32(48).int64(message.total);
    }
    if (message.currency !== "") {
      writer.uint32(58).string(message.currency);
    }
    if (message.hasExpiredItems !== false) {
      writer.uint32(64).bool(message.hasExpiredItems);
    }
    return writer;
  },

  decode(input: BinaryReader | Uint8Array, length?: number): Cart {
    const reader = input instanceof BinaryReader ? input : new BinaryReader(input);
    const end = length === undefined ? reader.len : reader.pos + length;
    const message = createBaseCart();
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

          message.items.push(CartItem.decode(reader, reader.uint32()));
          continue;
        }
        case 3: {
          if (tag !== 26) {
            break;
          }

          message.promoCode = reader.string();
          continue;
        }
        case 4: {
          if (tag !== 32) {
            break;
          }

          message.discount = longToNumber(reader.int64());
          continue;
        }
        case 5: {
          if (tag !== 40) {
            break;
          }

          message.subtotal = longToNumber(reader.int64());
          continue;
        }
        case 6: {
          if (tag !== 48) {
            break;
          }

          message.total = longToNumber(reader.int64());
          continue;
        }
        case 7: {
          if (tag !== 58) {
            break;
          }

          message.currency = reader.string();
          continue;
        }
        case 8: {
          if (tag !== 64) {
            break;
          }

          message.hasExpiredItems = reader.bool();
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

  fromJSON(object: any): Cart {
    return {
      userId: isSet(object.userId)
        ? globalThis.String(object.userId)
        : isSet(object.user_id)
        ? globalThis.String(object.user_id)
        : "",
      items: globalThis.Array.isArray(object?.items) ? object.items.map((e: any) => CartItem.fromJSON(e)) : [],
      promoCode: isSet(object.promoCode)
        ? globalThis.String(object.promoCode)
        : isSet(object.promo_code)
        ? globalThis.String(object.promo_code)
        : "",
      discount: isSet(object.discount) ? globalThis.Number(object.discount) : 0,
      subtotal: isSet(object.subtotal) ? globalThis.Number(object.subtotal) : 0,
      total: isSet(object.total) ? globalThis.Number(object.total) : 0,
      currency: isSet(object.currency) ? globalThis.String(object.currency) : "",
      hasExpiredItems: isSet(object.hasExpiredItems)
        ? globalThis.Boolean(object.hasExpiredItems)
        : isSet(object.has_expired_items)
        ? globalThis.Boolean(object.has_expired_items)
        : false,
    };
  },

  toJSON(message: Cart): unknown {
    const obj: any = {};
    if (message.userId !== "") {
      obj.userId = message.userId;
    }
    if (message.items?.length) {
      obj.items = message.items.map((e) => CartItem.toJSON(e));
    }
    if (message.promoCode !== "") {
      obj.promoCode = message.promoCode;
    }
    if (message.discount !== 0) {
      obj.discount = Math.round(message.discount);
    }
    if (message.subtotal !== 0) {
      obj.subtotal = Math.round(message.subtotal);
    }
    if (message.total !== 0) {
      obj.total = Math.round(message.total);
    }
    if (message.currency !== "") {
      obj.currency = message.currency;
    }
    if (message.hasExpiredItems !== false) {
      obj.hasExpiredItems = message.hasExpiredItems;
    }
    return obj;
  },

  create(base?: DeepPartial<Cart>): Cart {
    return Cart.fromPartial(base ?? {});
  },
  fromPartial(object: DeepPartial<Cart>): Cart {
    const message = createBaseCart();
    message.userId = object.userId ?? "";
    message.items = object.items?.map((e) => CartItem.fromPartial(e)) || [];
    message.promoCode = object.promoCode ?? "";
    message.discount = object.discount ?? 0;
    message.subtotal = object.subtotal ?? 0;
    message.total = object.total ?? 0;
    message.currency = object.currency ?? "";
    message.hasExpiredItems = object.hasExpiredItems ?? false;
    return message;
  },
};

function createBaseAddToCartRequest(): AddToCartRequest {
  return { kind: 0, refId: "", quantity: 0, seatId: "", luggageAddonId: "", checkInDate: "", checkOutDate: "" };
}

export const AddToCartRequest: MessageFns<AddToCartRequest> = {
  encode(message: AddToCartRequest, writer: BinaryWriter = new BinaryWriter()): BinaryWriter {
    if (message.kind !== 0) {
      writer.uint32(8).int32(message.kind);
    }
    if (message.refId !== "") {
      writer.uint32(18).string(message.refId);
    }
    if (message.quantity !== 0) {
      writer.uint32(24).int32(message.quantity);
    }
    if (message.seatId !== "") {
      writer.uint32(34).string(message.seatId);
    }
    if (message.luggageAddonId !== "") {
      writer.uint32(42).string(message.luggageAddonId);
    }
    if (message.checkInDate !== "") {
      writer.uint32(50).string(message.checkInDate);
    }
    if (message.checkOutDate !== "") {
      writer.uint32(58).string(message.checkOutDate);
    }
    return writer;
  },

  decode(input: BinaryReader | Uint8Array, length?: number): AddToCartRequest {
    const reader = input instanceof BinaryReader ? input : new BinaryReader(input);
    const end = length === undefined ? reader.len : reader.pos + length;
    const message = createBaseAddToCartRequest();
    while (reader.pos < end) {
      const tag = reader.uint32();
      switch (tag >>> 3) {
        case 1: {
          if (tag !== 8) {
            break;
          }

          message.kind = reader.int32() as any;
          continue;
        }
        case 2: {
          if (tag !== 18) {
            break;
          }

          message.refId = reader.string();
          continue;
        }
        case 3: {
          if (tag !== 24) {
            break;
          }

          message.quantity = reader.int32();
          continue;
        }
        case 4: {
          if (tag !== 34) {
            break;
          }

          message.seatId = reader.string();
          continue;
        }
        case 5: {
          if (tag !== 42) {
            break;
          }

          message.luggageAddonId = reader.string();
          continue;
        }
        case 6: {
          if (tag !== 50) {
            break;
          }

          message.checkInDate = reader.string();
          continue;
        }
        case 7: {
          if (tag !== 58) {
            break;
          }

          message.checkOutDate = reader.string();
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

  fromJSON(object: any): AddToCartRequest {
    return {
      kind: isSet(object.kind) ? itemKindFromJSON(object.kind) : 0,
      refId: isSet(object.refId)
        ? globalThis.String(object.refId)
        : isSet(object.ref_id)
        ? globalThis.String(object.ref_id)
        : "",
      quantity: isSet(object.quantity) ? globalThis.Number(object.quantity) : 0,
      seatId: isSet(object.seatId)
        ? globalThis.String(object.seatId)
        : isSet(object.seat_id)
        ? globalThis.String(object.seat_id)
        : "",
      luggageAddonId: isSet(object.luggageAddonId)
        ? globalThis.String(object.luggageAddonId)
        : isSet(object.luggage_addon_id)
        ? globalThis.String(object.luggage_addon_id)
        : "",
      checkInDate: isSet(object.checkInDate)
        ? globalThis.String(object.checkInDate)
        : isSet(object.check_in_date)
        ? globalThis.String(object.check_in_date)
        : "",
      checkOutDate: isSet(object.checkOutDate)
        ? globalThis.String(object.checkOutDate)
        : isSet(object.check_out_date)
        ? globalThis.String(object.check_out_date)
        : "",
    };
  },

  toJSON(message: AddToCartRequest): unknown {
    const obj: any = {};
    if (message.kind !== 0) {
      obj.kind = itemKindToJSON(message.kind);
    }
    if (message.refId !== "") {
      obj.refId = message.refId;
    }
    if (message.quantity !== 0) {
      obj.quantity = Math.round(message.quantity);
    }
    if (message.seatId !== "") {
      obj.seatId = message.seatId;
    }
    if (message.luggageAddonId !== "") {
      obj.luggageAddonId = message.luggageAddonId;
    }
    if (message.checkInDate !== "") {
      obj.checkInDate = message.checkInDate;
    }
    if (message.checkOutDate !== "") {
      obj.checkOutDate = message.checkOutDate;
    }
    return obj;
  },

  create(base?: DeepPartial<AddToCartRequest>): AddToCartRequest {
    return AddToCartRequest.fromPartial(base ?? {});
  },
  fromPartial(object: DeepPartial<AddToCartRequest>): AddToCartRequest {
    const message = createBaseAddToCartRequest();
    message.kind = object.kind ?? 0;
    message.refId = object.refId ?? "";
    message.quantity = object.quantity ?? 0;
    message.seatId = object.seatId ?? "";
    message.luggageAddonId = object.luggageAddonId ?? "";
    message.checkInDate = object.checkInDate ?? "";
    message.checkOutDate = object.checkOutDate ?? "";
    return message;
  },
};

function createBaseUpdateCartItemRequest(): UpdateCartItemRequest {
  return { itemId: "", quantity: 0, checkInDate: "", checkOutDate: "" };
}

export const UpdateCartItemRequest: MessageFns<UpdateCartItemRequest> = {
  encode(message: UpdateCartItemRequest, writer: BinaryWriter = new BinaryWriter()): BinaryWriter {
    if (message.itemId !== "") {
      writer.uint32(10).string(message.itemId);
    }
    if (message.quantity !== 0) {
      writer.uint32(16).int32(message.quantity);
    }
    if (message.checkInDate !== "") {
      writer.uint32(26).string(message.checkInDate);
    }
    if (message.checkOutDate !== "") {
      writer.uint32(34).string(message.checkOutDate);
    }
    return writer;
  },

  decode(input: BinaryReader | Uint8Array, length?: number): UpdateCartItemRequest {
    const reader = input instanceof BinaryReader ? input : new BinaryReader(input);
    const end = length === undefined ? reader.len : reader.pos + length;
    const message = createBaseUpdateCartItemRequest();
    while (reader.pos < end) {
      const tag = reader.uint32();
      switch (tag >>> 3) {
        case 1: {
          if (tag !== 10) {
            break;
          }

          message.itemId = reader.string();
          continue;
        }
        case 2: {
          if (tag !== 16) {
            break;
          }

          message.quantity = reader.int32();
          continue;
        }
        case 3: {
          if (tag !== 26) {
            break;
          }

          message.checkInDate = reader.string();
          continue;
        }
        case 4: {
          if (tag !== 34) {
            break;
          }

          message.checkOutDate = reader.string();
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

  fromJSON(object: any): UpdateCartItemRequest {
    return {
      itemId: isSet(object.itemId)
        ? globalThis.String(object.itemId)
        : isSet(object.item_id)
        ? globalThis.String(object.item_id)
        : "",
      quantity: isSet(object.quantity) ? globalThis.Number(object.quantity) : 0,
      checkInDate: isSet(object.checkInDate)
        ? globalThis.String(object.checkInDate)
        : isSet(object.check_in_date)
        ? globalThis.String(object.check_in_date)
        : "",
      checkOutDate: isSet(object.checkOutDate)
        ? globalThis.String(object.checkOutDate)
        : isSet(object.check_out_date)
        ? globalThis.String(object.check_out_date)
        : "",
    };
  },

  toJSON(message: UpdateCartItemRequest): unknown {
    const obj: any = {};
    if (message.itemId !== "") {
      obj.itemId = message.itemId;
    }
    if (message.quantity !== 0) {
      obj.quantity = Math.round(message.quantity);
    }
    if (message.checkInDate !== "") {
      obj.checkInDate = message.checkInDate;
    }
    if (message.checkOutDate !== "") {
      obj.checkOutDate = message.checkOutDate;
    }
    return obj;
  },

  create(base?: DeepPartial<UpdateCartItemRequest>): UpdateCartItemRequest {
    return UpdateCartItemRequest.fromPartial(base ?? {});
  },
  fromPartial(object: DeepPartial<UpdateCartItemRequest>): UpdateCartItemRequest {
    const message = createBaseUpdateCartItemRequest();
    message.itemId = object.itemId ?? "";
    message.quantity = object.quantity ?? 0;
    message.checkInDate = object.checkInDate ?? "";
    message.checkOutDate = object.checkOutDate ?? "";
    return message;
  },
};

function createBaseRemoveCartItemRequest(): RemoveCartItemRequest {
  return { itemId: "" };
}

export const RemoveCartItemRequest: MessageFns<RemoveCartItemRequest> = {
  encode(message: RemoveCartItemRequest, writer: BinaryWriter = new BinaryWriter()): BinaryWriter {
    if (message.itemId !== "") {
      writer.uint32(10).string(message.itemId);
    }
    return writer;
  },

  decode(input: BinaryReader | Uint8Array, length?: number): RemoveCartItemRequest {
    const reader = input instanceof BinaryReader ? input : new BinaryReader(input);
    const end = length === undefined ? reader.len : reader.pos + length;
    const message = createBaseRemoveCartItemRequest();
    while (reader.pos < end) {
      const tag = reader.uint32();
      switch (tag >>> 3) {
        case 1: {
          if (tag !== 10) {
            break;
          }

          message.itemId = reader.string();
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

  fromJSON(object: any): RemoveCartItemRequest {
    return {
      itemId: isSet(object.itemId)
        ? globalThis.String(object.itemId)
        : isSet(object.item_id)
        ? globalThis.String(object.item_id)
        : "",
    };
  },

  toJSON(message: RemoveCartItemRequest): unknown {
    const obj: any = {};
    if (message.itemId !== "") {
      obj.itemId = message.itemId;
    }
    return obj;
  },

  create(base?: DeepPartial<RemoveCartItemRequest>): RemoveCartItemRequest {
    return RemoveCartItemRequest.fromPartial(base ?? {});
  },
  fromPartial(object: DeepPartial<RemoveCartItemRequest>): RemoveCartItemRequest {
    const message = createBaseRemoveCartItemRequest();
    message.itemId = object.itemId ?? "";
    return message;
  },
};

function createBasePromoCode(): PromoCode {
  return { code: "", discountAmount: 0, currency: "", expiresAt: 0, maxRedemptions: 0, redeemedCount: 0 };
}

export const PromoCode: MessageFns<PromoCode> = {
  encode(message: PromoCode, writer: BinaryWriter = new BinaryWriter()): BinaryWriter {
    if (message.code !== "") {
      writer.uint32(10).string(message.code);
    }
    if (message.discountAmount !== 0) {
      writer.uint32(16).int64(message.discountAmount);
    }
    if (message.currency !== "") {
      writer.uint32(26).string(message.currency);
    }
    if (message.expiresAt !== 0) {
      writer.uint32(32).int64(message.expiresAt);
    }
    if (message.maxRedemptions !== 0) {
      writer.uint32(40).int32(message.maxRedemptions);
    }
    if (message.redeemedCount !== 0) {
      writer.uint32(48).int32(message.redeemedCount);
    }
    return writer;
  },

  decode(input: BinaryReader | Uint8Array, length?: number): PromoCode {
    const reader = input instanceof BinaryReader ? input : new BinaryReader(input);
    const end = length === undefined ? reader.len : reader.pos + length;
    const message = createBasePromoCode();
    while (reader.pos < end) {
      const tag = reader.uint32();
      switch (tag >>> 3) {
        case 1: {
          if (tag !== 10) {
            break;
          }

          message.code = reader.string();
          continue;
        }
        case 2: {
          if (tag !== 16) {
            break;
          }

          message.discountAmount = longToNumber(reader.int64());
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

          message.expiresAt = longToNumber(reader.int64());
          continue;
        }
        case 5: {
          if (tag !== 40) {
            break;
          }

          message.maxRedemptions = reader.int32();
          continue;
        }
        case 6: {
          if (tag !== 48) {
            break;
          }

          message.redeemedCount = reader.int32();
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

  fromJSON(object: any): PromoCode {
    return {
      code: isSet(object.code) ? globalThis.String(object.code) : "",
      discountAmount: isSet(object.discountAmount)
        ? globalThis.Number(object.discountAmount)
        : isSet(object.discount_amount)
        ? globalThis.Number(object.discount_amount)
        : 0,
      currency: isSet(object.currency) ? globalThis.String(object.currency) : "",
      expiresAt: isSet(object.expiresAt)
        ? globalThis.Number(object.expiresAt)
        : isSet(object.expires_at)
        ? globalThis.Number(object.expires_at)
        : 0,
      maxRedemptions: isSet(object.maxRedemptions)
        ? globalThis.Number(object.maxRedemptions)
        : isSet(object.max_redemptions)
        ? globalThis.Number(object.max_redemptions)
        : 0,
      redeemedCount: isSet(object.redeemedCount)
        ? globalThis.Number(object.redeemedCount)
        : isSet(object.redeemed_count)
        ? globalThis.Number(object.redeemed_count)
        : 0,
    };
  },

  toJSON(message: PromoCode): unknown {
    const obj: any = {};
    if (message.code !== "") {
      obj.code = message.code;
    }
    if (message.discountAmount !== 0) {
      obj.discountAmount = Math.round(message.discountAmount);
    }
    if (message.currency !== "") {
      obj.currency = message.currency;
    }
    if (message.expiresAt !== 0) {
      obj.expiresAt = Math.round(message.expiresAt);
    }
    if (message.maxRedemptions !== 0) {
      obj.maxRedemptions = Math.round(message.maxRedemptions);
    }
    if (message.redeemedCount !== 0) {
      obj.redeemedCount = Math.round(message.redeemedCount);
    }
    return obj;
  },

  create(base?: DeepPartial<PromoCode>): PromoCode {
    return PromoCode.fromPartial(base ?? {});
  },
  fromPartial(object: DeepPartial<PromoCode>): PromoCode {
    const message = createBasePromoCode();
    message.code = object.code ?? "";
    message.discountAmount = object.discountAmount ?? 0;
    message.currency = object.currency ?? "";
    message.expiresAt = object.expiresAt ?? 0;
    message.maxRedemptions = object.maxRedemptions ?? 0;
    message.redeemedCount = object.redeemedCount ?? 0;
    return message;
  },
};

function createBaseListPromoCodesResponse(): ListPromoCodesResponse {
  return { codes: [] };
}

export const ListPromoCodesResponse: MessageFns<ListPromoCodesResponse> = {
  encode(message: ListPromoCodesResponse, writer: BinaryWriter = new BinaryWriter()): BinaryWriter {
    for (const v of message.codes) {
      PromoCode.encode(v!, writer.uint32(10).fork()).join();
    }
    return writer;
  },

  decode(input: BinaryReader | Uint8Array, length?: number): ListPromoCodesResponse {
    const reader = input instanceof BinaryReader ? input : new BinaryReader(input);
    const end = length === undefined ? reader.len : reader.pos + length;
    const message = createBaseListPromoCodesResponse();
    while (reader.pos < end) {
      const tag = reader.uint32();
      switch (tag >>> 3) {
        case 1: {
          if (tag !== 10) {
            break;
          }

          message.codes.push(PromoCode.decode(reader, reader.uint32()));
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

  fromJSON(object: any): ListPromoCodesResponse {
    return {
      codes: globalThis.Array.isArray(object?.codes) ? object.codes.map((e: any) => PromoCode.fromJSON(e)) : [],
    };
  },

  toJSON(message: ListPromoCodesResponse): unknown {
    const obj: any = {};
    if (message.codes?.length) {
      obj.codes = message.codes.map((e) => PromoCode.toJSON(e));
    }
    return obj;
  },

  create(base?: DeepPartial<ListPromoCodesResponse>): ListPromoCodesResponse {
    return ListPromoCodesResponse.fromPartial(base ?? {});
  },
  fromPartial(object: DeepPartial<ListPromoCodesResponse>): ListPromoCodesResponse {
    const message = createBaseListPromoCodesResponse();
    message.codes = object.codes?.map((e) => PromoCode.fromPartial(e)) || [];
    return message;
  },
};

function createBaseCreatePromoCodeRequest(): CreatePromoCodeRequest {
  return { code: "", discountAmount: 0, currency: "", expiresAt: 0, maxRedemptions: 0 };
}

export const CreatePromoCodeRequest: MessageFns<CreatePromoCodeRequest> = {
  encode(message: CreatePromoCodeRequest, writer: BinaryWriter = new BinaryWriter()): BinaryWriter {
    if (message.code !== "") {
      writer.uint32(10).string(message.code);
    }
    if (message.discountAmount !== 0) {
      writer.uint32(16).int64(message.discountAmount);
    }
    if (message.currency !== "") {
      writer.uint32(26).string(message.currency);
    }
    if (message.expiresAt !== 0) {
      writer.uint32(32).int64(message.expiresAt);
    }
    if (message.maxRedemptions !== 0) {
      writer.uint32(40).int32(message.maxRedemptions);
    }
    return writer;
  },

  decode(input: BinaryReader | Uint8Array, length?: number): CreatePromoCodeRequest {
    const reader = input instanceof BinaryReader ? input : new BinaryReader(input);
    const end = length === undefined ? reader.len : reader.pos + length;
    const message = createBaseCreatePromoCodeRequest();
    while (reader.pos < end) {
      const tag = reader.uint32();
      switch (tag >>> 3) {
        case 1: {
          if (tag !== 10) {
            break;
          }

          message.code = reader.string();
          continue;
        }
        case 2: {
          if (tag !== 16) {
            break;
          }

          message.discountAmount = longToNumber(reader.int64());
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

          message.expiresAt = longToNumber(reader.int64());
          continue;
        }
        case 5: {
          if (tag !== 40) {
            break;
          }

          message.maxRedemptions = reader.int32();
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

  fromJSON(object: any): CreatePromoCodeRequest {
    return {
      code: isSet(object.code) ? globalThis.String(object.code) : "",
      discountAmount: isSet(object.discountAmount)
        ? globalThis.Number(object.discountAmount)
        : isSet(object.discount_amount)
        ? globalThis.Number(object.discount_amount)
        : 0,
      currency: isSet(object.currency) ? globalThis.String(object.currency) : "",
      expiresAt: isSet(object.expiresAt)
        ? globalThis.Number(object.expiresAt)
        : isSet(object.expires_at)
        ? globalThis.Number(object.expires_at)
        : 0,
      maxRedemptions: isSet(object.maxRedemptions)
        ? globalThis.Number(object.maxRedemptions)
        : isSet(object.max_redemptions)
        ? globalThis.Number(object.max_redemptions)
        : 0,
    };
  },

  toJSON(message: CreatePromoCodeRequest): unknown {
    const obj: any = {};
    if (message.code !== "") {
      obj.code = message.code;
    }
    if (message.discountAmount !== 0) {
      obj.discountAmount = Math.round(message.discountAmount);
    }
    if (message.currency !== "") {
      obj.currency = message.currency;
    }
    if (message.expiresAt !== 0) {
      obj.expiresAt = Math.round(message.expiresAt);
    }
    if (message.maxRedemptions !== 0) {
      obj.maxRedemptions = Math.round(message.maxRedemptions);
    }
    return obj;
  },

  create(base?: DeepPartial<CreatePromoCodeRequest>): CreatePromoCodeRequest {
    return CreatePromoCodeRequest.fromPartial(base ?? {});
  },
  fromPartial(object: DeepPartial<CreatePromoCodeRequest>): CreatePromoCodeRequest {
    const message = createBaseCreatePromoCodeRequest();
    message.code = object.code ?? "";
    message.discountAmount = object.discountAmount ?? 0;
    message.currency = object.currency ?? "";
    message.expiresAt = object.expiresAt ?? 0;
    message.maxRedemptions = object.maxRedemptions ?? 0;
    return message;
  },
};

function createBaseUpdatePromoCodeRequest(): UpdatePromoCodeRequest {
  return { code: "", discountAmount: 0, expiresAt: 0, maxRedemptions: 0 };
}

export const UpdatePromoCodeRequest: MessageFns<UpdatePromoCodeRequest> = {
  encode(message: UpdatePromoCodeRequest, writer: BinaryWriter = new BinaryWriter()): BinaryWriter {
    if (message.code !== "") {
      writer.uint32(10).string(message.code);
    }
    if (message.discountAmount !== 0) {
      writer.uint32(16).int64(message.discountAmount);
    }
    if (message.expiresAt !== 0) {
      writer.uint32(24).int64(message.expiresAt);
    }
    if (message.maxRedemptions !== 0) {
      writer.uint32(32).int32(message.maxRedemptions);
    }
    return writer;
  },

  decode(input: BinaryReader | Uint8Array, length?: number): UpdatePromoCodeRequest {
    const reader = input instanceof BinaryReader ? input : new BinaryReader(input);
    const end = length === undefined ? reader.len : reader.pos + length;
    const message = createBaseUpdatePromoCodeRequest();
    while (reader.pos < end) {
      const tag = reader.uint32();
      switch (tag >>> 3) {
        case 1: {
          if (tag !== 10) {
            break;
          }

          message.code = reader.string();
          continue;
        }
        case 2: {
          if (tag !== 16) {
            break;
          }

          message.discountAmount = longToNumber(reader.int64());
          continue;
        }
        case 3: {
          if (tag !== 24) {
            break;
          }

          message.expiresAt = longToNumber(reader.int64());
          continue;
        }
        case 4: {
          if (tag !== 32) {
            break;
          }

          message.maxRedemptions = reader.int32();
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

  fromJSON(object: any): UpdatePromoCodeRequest {
    return {
      code: isSet(object.code) ? globalThis.String(object.code) : "",
      discountAmount: isSet(object.discountAmount)
        ? globalThis.Number(object.discountAmount)
        : isSet(object.discount_amount)
        ? globalThis.Number(object.discount_amount)
        : 0,
      expiresAt: isSet(object.expiresAt)
        ? globalThis.Number(object.expiresAt)
        : isSet(object.expires_at)
        ? globalThis.Number(object.expires_at)
        : 0,
      maxRedemptions: isSet(object.maxRedemptions)
        ? globalThis.Number(object.maxRedemptions)
        : isSet(object.max_redemptions)
        ? globalThis.Number(object.max_redemptions)
        : 0,
    };
  },

  toJSON(message: UpdatePromoCodeRequest): unknown {
    const obj: any = {};
    if (message.code !== "") {
      obj.code = message.code;
    }
    if (message.discountAmount !== 0) {
      obj.discountAmount = Math.round(message.discountAmount);
    }
    if (message.expiresAt !== 0) {
      obj.expiresAt = Math.round(message.expiresAt);
    }
    if (message.maxRedemptions !== 0) {
      obj.maxRedemptions = Math.round(message.maxRedemptions);
    }
    return obj;
  },

  create(base?: DeepPartial<UpdatePromoCodeRequest>): UpdatePromoCodeRequest {
    return UpdatePromoCodeRequest.fromPartial(base ?? {});
  },
  fromPartial(object: DeepPartial<UpdatePromoCodeRequest>): UpdatePromoCodeRequest {
    const message = createBaseUpdatePromoCodeRequest();
    message.code = object.code ?? "";
    message.discountAmount = object.discountAmount ?? 0;
    message.expiresAt = object.expiresAt ?? 0;
    message.maxRedemptions = object.maxRedemptions ?? 0;
    return message;
  },
};

function createBaseApplyPromoRequest(): ApplyPromoRequest {
  return { code: "" };
}

export const ApplyPromoRequest: MessageFns<ApplyPromoRequest> = {
  encode(message: ApplyPromoRequest, writer: BinaryWriter = new BinaryWriter()): BinaryWriter {
    if (message.code !== "") {
      writer.uint32(10).string(message.code);
    }
    return writer;
  },

  decode(input: BinaryReader | Uint8Array, length?: number): ApplyPromoRequest {
    const reader = input instanceof BinaryReader ? input : new BinaryReader(input);
    const end = length === undefined ? reader.len : reader.pos + length;
    const message = createBaseApplyPromoRequest();
    while (reader.pos < end) {
      const tag = reader.uint32();
      switch (tag >>> 3) {
        case 1: {
          if (tag !== 10) {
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

  fromJSON(object: any): ApplyPromoRequest {
    return { code: isSet(object.code) ? globalThis.String(object.code) : "" };
  },

  toJSON(message: ApplyPromoRequest): unknown {
    const obj: any = {};
    if (message.code !== "") {
      obj.code = message.code;
    }
    return obj;
  },

  create(base?: DeepPartial<ApplyPromoRequest>): ApplyPromoRequest {
    return ApplyPromoRequest.fromPartial(base ?? {});
  },
  fromPartial(object: DeepPartial<ApplyPromoRequest>): ApplyPromoRequest {
    const message = createBaseApplyPromoRequest();
    message.code = object.code ?? "";
    return message;
  },
};

function createBaseCheckoutRequest(): CheckoutRequest {
  return { paymentMethod: 0, idempotencyKey: "", paymentMethodId: "" };
}

export const CheckoutRequest: MessageFns<CheckoutRequest> = {
  encode(message: CheckoutRequest, writer: BinaryWriter = new BinaryWriter()): BinaryWriter {
    if (message.paymentMethod !== 0) {
      writer.uint32(8).int32(message.paymentMethod);
    }
    if (message.idempotencyKey !== "") {
      writer.uint32(18).string(message.idempotencyKey);
    }
    if (message.paymentMethodId !== "") {
      writer.uint32(26).string(message.paymentMethodId);
    }
    return writer;
  },

  decode(input: BinaryReader | Uint8Array, length?: number): CheckoutRequest {
    const reader = input instanceof BinaryReader ? input : new BinaryReader(input);
    const end = length === undefined ? reader.len : reader.pos + length;
    const message = createBaseCheckoutRequest();
    while (reader.pos < end) {
      const tag = reader.uint32();
      switch (tag >>> 3) {
        case 1: {
          if (tag !== 8) {
            break;
          }

          message.paymentMethod = reader.int32() as any;
          continue;
        }
        case 2: {
          if (tag !== 18) {
            break;
          }

          message.idempotencyKey = reader.string();
          continue;
        }
        case 3: {
          if (tag !== 26) {
            break;
          }

          message.paymentMethodId = reader.string();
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

  fromJSON(object: any): CheckoutRequest {
    return {
      paymentMethod: isSet(object.paymentMethod)
        ? paymentMethodFromJSON(object.paymentMethod)
        : isSet(object.payment_method)
        ? paymentMethodFromJSON(object.payment_method)
        : 0,
      idempotencyKey: isSet(object.idempotencyKey)
        ? globalThis.String(object.idempotencyKey)
        : isSet(object.idempotency_key)
        ? globalThis.String(object.idempotency_key)
        : "",
      paymentMethodId: isSet(object.paymentMethodId)
        ? globalThis.String(object.paymentMethodId)
        : isSet(object.payment_method_id)
        ? globalThis.String(object.payment_method_id)
        : "",
    };
  },

  toJSON(message: CheckoutRequest): unknown {
    const obj: any = {};
    if (message.paymentMethod !== 0) {
      obj.paymentMethod = paymentMethodToJSON(message.paymentMethod);
    }
    if (message.idempotencyKey !== "") {
      obj.idempotencyKey = message.idempotencyKey;
    }
    if (message.paymentMethodId !== "") {
      obj.paymentMethodId = message.paymentMethodId;
    }
    return obj;
  },

  create(base?: DeepPartial<CheckoutRequest>): CheckoutRequest {
    return CheckoutRequest.fromPartial(base ?? {});
  },
  fromPartial(object: DeepPartial<CheckoutRequest>): CheckoutRequest {
    const message = createBaseCheckoutRequest();
    message.paymentMethod = object.paymentMethod ?? 0;
    message.idempotencyKey = object.idempotencyKey ?? "";
    message.paymentMethodId = object.paymentMethodId ?? "";
    return message;
  },
};

function createBaseOrderItem(): OrderItem {
  return { id: "", kind: 0, refId: "", displayName: "", quantity: 0, unitPrice: 0 };
}

export const OrderItem: MessageFns<OrderItem> = {
  encode(message: OrderItem, writer: BinaryWriter = new BinaryWriter()): BinaryWriter {
    if (message.id !== "") {
      writer.uint32(10).string(message.id);
    }
    if (message.kind !== 0) {
      writer.uint32(16).int32(message.kind);
    }
    if (message.refId !== "") {
      writer.uint32(26).string(message.refId);
    }
    if (message.displayName !== "") {
      writer.uint32(34).string(message.displayName);
    }
    if (message.quantity !== 0) {
      writer.uint32(40).int32(message.quantity);
    }
    if (message.unitPrice !== 0) {
      writer.uint32(48).int64(message.unitPrice);
    }
    return writer;
  },

  decode(input: BinaryReader | Uint8Array, length?: number): OrderItem {
    const reader = input instanceof BinaryReader ? input : new BinaryReader(input);
    const end = length === undefined ? reader.len : reader.pos + length;
    const message = createBaseOrderItem();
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
          if (tag !== 16) {
            break;
          }

          message.kind = reader.int32() as any;
          continue;
        }
        case 3: {
          if (tag !== 26) {
            break;
          }

          message.refId = reader.string();
          continue;
        }
        case 4: {
          if (tag !== 34) {
            break;
          }

          message.displayName = reader.string();
          continue;
        }
        case 5: {
          if (tag !== 40) {
            break;
          }

          message.quantity = reader.int32();
          continue;
        }
        case 6: {
          if (tag !== 48) {
            break;
          }

          message.unitPrice = longToNumber(reader.int64());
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

  fromJSON(object: any): OrderItem {
    return {
      id: isSet(object.id) ? globalThis.String(object.id) : "",
      kind: isSet(object.kind) ? itemKindFromJSON(object.kind) : 0,
      refId: isSet(object.refId)
        ? globalThis.String(object.refId)
        : isSet(object.ref_id)
        ? globalThis.String(object.ref_id)
        : "",
      displayName: isSet(object.displayName)
        ? globalThis.String(object.displayName)
        : isSet(object.display_name)
        ? globalThis.String(object.display_name)
        : "",
      quantity: isSet(object.quantity) ? globalThis.Number(object.quantity) : 0,
      unitPrice: isSet(object.unitPrice)
        ? globalThis.Number(object.unitPrice)
        : isSet(object.unit_price)
        ? globalThis.Number(object.unit_price)
        : 0,
    };
  },

  toJSON(message: OrderItem): unknown {
    const obj: any = {};
    if (message.id !== "") {
      obj.id = message.id;
    }
    if (message.kind !== 0) {
      obj.kind = itemKindToJSON(message.kind);
    }
    if (message.refId !== "") {
      obj.refId = message.refId;
    }
    if (message.displayName !== "") {
      obj.displayName = message.displayName;
    }
    if (message.quantity !== 0) {
      obj.quantity = Math.round(message.quantity);
    }
    if (message.unitPrice !== 0) {
      obj.unitPrice = Math.round(message.unitPrice);
    }
    return obj;
  },

  create(base?: DeepPartial<OrderItem>): OrderItem {
    return OrderItem.fromPartial(base ?? {});
  },
  fromPartial(object: DeepPartial<OrderItem>): OrderItem {
    const message = createBaseOrderItem();
    message.id = object.id ?? "";
    message.kind = object.kind ?? 0;
    message.refId = object.refId ?? "";
    message.displayName = object.displayName ?? "";
    message.quantity = object.quantity ?? 0;
    message.unitPrice = object.unitPrice ?? 0;
    return message;
  },
};

function createBaseOrder(): Order {
  return {
    id: "",
    userId: "",
    status: 0,
    paymentMethod: 0,
    promoCode: "",
    discount: 0,
    subtotal: 0,
    total: 0,
    currency: "",
    createdAt: 0,
    items: [],
    reservationDate: 0,
  };
}

export const Order: MessageFns<Order> = {
  encode(message: Order, writer: BinaryWriter = new BinaryWriter()): BinaryWriter {
    if (message.id !== "") {
      writer.uint32(10).string(message.id);
    }
    if (message.userId !== "") {
      writer.uint32(18).string(message.userId);
    }
    if (message.status !== 0) {
      writer.uint32(24).int32(message.status);
    }
    if (message.paymentMethod !== 0) {
      writer.uint32(32).int32(message.paymentMethod);
    }
    if (message.promoCode !== "") {
      writer.uint32(42).string(message.promoCode);
    }
    if (message.discount !== 0) {
      writer.uint32(48).int64(message.discount);
    }
    if (message.subtotal !== 0) {
      writer.uint32(56).int64(message.subtotal);
    }
    if (message.total !== 0) {
      writer.uint32(64).int64(message.total);
    }
    if (message.currency !== "") {
      writer.uint32(74).string(message.currency);
    }
    if (message.createdAt !== 0) {
      writer.uint32(80).int64(message.createdAt);
    }
    for (const v of message.items) {
      OrderItem.encode(v!, writer.uint32(90).fork()).join();
    }
    if (message.reservationDate !== 0) {
      writer.uint32(96).int64(message.reservationDate);
    }
    return writer;
  },

  decode(input: BinaryReader | Uint8Array, length?: number): Order {
    const reader = input instanceof BinaryReader ? input : new BinaryReader(input);
    const end = length === undefined ? reader.len : reader.pos + length;
    const message = createBaseOrder();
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

          message.status = reader.int32() as any;
          continue;
        }
        case 4: {
          if (tag !== 32) {
            break;
          }

          message.paymentMethod = reader.int32() as any;
          continue;
        }
        case 5: {
          if (tag !== 42) {
            break;
          }

          message.promoCode = reader.string();
          continue;
        }
        case 6: {
          if (tag !== 48) {
            break;
          }

          message.discount = longToNumber(reader.int64());
          continue;
        }
        case 7: {
          if (tag !== 56) {
            break;
          }

          message.subtotal = longToNumber(reader.int64());
          continue;
        }
        case 8: {
          if (tag !== 64) {
            break;
          }

          message.total = longToNumber(reader.int64());
          continue;
        }
        case 9: {
          if (tag !== 74) {
            break;
          }

          message.currency = reader.string();
          continue;
        }
        case 10: {
          if (tag !== 80) {
            break;
          }

          message.createdAt = longToNumber(reader.int64());
          continue;
        }
        case 11: {
          if (tag !== 90) {
            break;
          }

          message.items.push(OrderItem.decode(reader, reader.uint32()));
          continue;
        }
        case 12: {
          if (tag !== 96) {
            break;
          }

          message.reservationDate = longToNumber(reader.int64());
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

  fromJSON(object: any): Order {
    return {
      id: isSet(object.id) ? globalThis.String(object.id) : "",
      userId: isSet(object.userId)
        ? globalThis.String(object.userId)
        : isSet(object.user_id)
        ? globalThis.String(object.user_id)
        : "",
      status: isSet(object.status) ? orderStatusFromJSON(object.status) : 0,
      paymentMethod: isSet(object.paymentMethod)
        ? paymentMethodFromJSON(object.paymentMethod)
        : isSet(object.payment_method)
        ? paymentMethodFromJSON(object.payment_method)
        : 0,
      promoCode: isSet(object.promoCode)
        ? globalThis.String(object.promoCode)
        : isSet(object.promo_code)
        ? globalThis.String(object.promo_code)
        : "",
      discount: isSet(object.discount) ? globalThis.Number(object.discount) : 0,
      subtotal: isSet(object.subtotal) ? globalThis.Number(object.subtotal) : 0,
      total: isSet(object.total) ? globalThis.Number(object.total) : 0,
      currency: isSet(object.currency) ? globalThis.String(object.currency) : "",
      createdAt: isSet(object.createdAt)
        ? globalThis.Number(object.createdAt)
        : isSet(object.created_at)
        ? globalThis.Number(object.created_at)
        : 0,
      items: globalThis.Array.isArray(object?.items)
        ? object.items.map((e: any) => OrderItem.fromJSON(e))
        : [],
      reservationDate: isSet(object.reservationDate)
        ? globalThis.Number(object.reservationDate)
        : isSet(object.reservation_date)
        ? globalThis.Number(object.reservation_date)
        : 0,
    };
  },

  toJSON(message: Order): unknown {
    const obj: any = {};
    if (message.id !== "") {
      obj.id = message.id;
    }
    if (message.userId !== "") {
      obj.userId = message.userId;
    }
    if (message.status !== 0) {
      obj.status = orderStatusToJSON(message.status);
    }
    if (message.paymentMethod !== 0) {
      obj.paymentMethod = paymentMethodToJSON(message.paymentMethod);
    }
    if (message.promoCode !== "") {
      obj.promoCode = message.promoCode;
    }
    if (message.discount !== 0) {
      obj.discount = Math.round(message.discount);
    }
    if (message.subtotal !== 0) {
      obj.subtotal = Math.round(message.subtotal);
    }
    if (message.total !== 0) {
      obj.total = Math.round(message.total);
    }
    if (message.currency !== "") {
      obj.currency = message.currency;
    }
    if (message.createdAt !== 0) {
      obj.createdAt = Math.round(message.createdAt);
    }
    if (message.items?.length) {
      obj.items = message.items.map((e) => OrderItem.toJSON(e));
    }
    if (message.reservationDate !== 0) {
      obj.reservationDate = Math.round(message.reservationDate);
    }
    return obj;
  },

  create(base?: DeepPartial<Order>): Order {
    return Order.fromPartial(base ?? {});
  },
  fromPartial(object: DeepPartial<Order>): Order {
    const message = createBaseOrder();
    message.id = object.id ?? "";
    message.userId = object.userId ?? "";
    message.status = object.status ?? 0;
    message.paymentMethod = object.paymentMethod ?? 0;
    message.promoCode = object.promoCode ?? "";
    message.discount = object.discount ?? 0;
    message.subtotal = object.subtotal ?? 0;
    message.total = object.total ?? 0;
    message.currency = object.currency ?? "";
    message.createdAt = object.createdAt ?? 0;
    message.items = object.items?.map((e) => OrderItem.fromPartial(e)) || [];
    message.reservationDate = object.reservationDate ?? 0;
    return message;
  },
};

function createBaseGetOrdersRequest(): GetOrdersRequest {
  return { page: 0, pageSize: 0 };
}

export const GetOrdersRequest: MessageFns<GetOrdersRequest> = {
  encode(message: GetOrdersRequest, writer: BinaryWriter = new BinaryWriter()): BinaryWriter {
    if (message.page !== 0) {
      writer.uint32(8).int32(message.page);
    }
    if (message.pageSize !== 0) {
      writer.uint32(16).int32(message.pageSize);
    }
    return writer;
  },

  decode(input: BinaryReader | Uint8Array, length?: number): GetOrdersRequest {
    const reader = input instanceof BinaryReader ? input : new BinaryReader(input);
    const end = length === undefined ? reader.len : reader.pos + length;
    const message = createBaseGetOrdersRequest();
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
      }
      if ((tag & 7) === 4 || tag === 0) {
        break;
      }
      reader.skip(tag & 7);
    }
    return message;
  },

  fromJSON(object: any): GetOrdersRequest {
    return {
      page: isSet(object.page) ? globalThis.Number(object.page) : 0,
      pageSize: isSet(object.pageSize)
        ? globalThis.Number(object.pageSize)
        : isSet(object.page_size)
        ? globalThis.Number(object.page_size)
        : 0,
    };
  },

  toJSON(message: GetOrdersRequest): unknown {
    const obj: any = {};
    if (message.page !== 0) {
      obj.page = Math.round(message.page);
    }
    if (message.pageSize !== 0) {
      obj.pageSize = Math.round(message.pageSize);
    }
    return obj;
  },

  create(base?: DeepPartial<GetOrdersRequest>): GetOrdersRequest {
    return GetOrdersRequest.fromPartial(base ?? {});
  },
  fromPartial(object: DeepPartial<GetOrdersRequest>): GetOrdersRequest {
    const message = createBaseGetOrdersRequest();
    message.page = object.page ?? 0;
    message.pageSize = object.pageSize ?? 0;
    return message;
  },
};

function createBaseGetOrderRequest(): GetOrderRequest {
  return { id: "" };
}

export const GetOrderRequest: MessageFns<GetOrderRequest> = {
  encode(message: GetOrderRequest, writer: BinaryWriter = new BinaryWriter()): BinaryWriter {
    if (message.id !== "") {
      writer.uint32(10).string(message.id);
    }
    return writer;
  },

  decode(input: BinaryReader | Uint8Array, length?: number): GetOrderRequest {
    const reader = input instanceof BinaryReader ? input : new BinaryReader(input);
    const end = length === undefined ? reader.len : reader.pos + length;
    const message = createBaseGetOrderRequest();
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
      }
      if ((tag & 7) === 4 || tag === 0) {
        break;
      }
      reader.skip(tag & 7);
    }
    return message;
  },

  fromJSON(object: any): GetOrderRequest {
    return { id: isSet(object.id) ? globalThis.String(object.id) : "" };
  },

  toJSON(message: GetOrderRequest): unknown {
    const obj: any = {};
    if (message.id !== "") {
      obj.id = message.id;
    }
    return obj;
  },

  create(base?: DeepPartial<GetOrderRequest>): GetOrderRequest {
    return GetOrderRequest.fromPartial(base ?? {});
  },
  fromPartial(object: DeepPartial<GetOrderRequest>): GetOrderRequest {
    const message = createBaseGetOrderRequest();
    message.id = object.id ?? "";
    return message;
  },
};

function createBaseOrdersPage(): OrdersPage {
  return { orders: [], page: 0, pageSize: 0, total: 0 };
}

export const OrdersPage: MessageFns<OrdersPage> = {
  encode(message: OrdersPage, writer: BinaryWriter = new BinaryWriter()): BinaryWriter {
    for (const v of message.orders) {
      Order.encode(v!, writer.uint32(10).fork()).join();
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

  decode(input: BinaryReader | Uint8Array, length?: number): OrdersPage {
    const reader = input instanceof BinaryReader ? input : new BinaryReader(input);
    const end = length === undefined ? reader.len : reader.pos + length;
    const message = createBaseOrdersPage();
    while (reader.pos < end) {
      const tag = reader.uint32();
      switch (tag >>> 3) {
        case 1: {
          if (tag !== 10) {
            break;
          }

          message.orders.push(Order.decode(reader, reader.uint32()));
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

  fromJSON(object: any): OrdersPage {
    return {
      orders: globalThis.Array.isArray(object?.orders) ? object.orders.map((e: any) => Order.fromJSON(e)) : [],
      page: isSet(object.page) ? globalThis.Number(object.page) : 0,
      pageSize: isSet(object.pageSize)
        ? globalThis.Number(object.pageSize)
        : isSet(object.page_size)
        ? globalThis.Number(object.page_size)
        : 0,
      total: isSet(object.total) ? globalThis.Number(object.total) : 0,
    };
  },

  toJSON(message: OrdersPage): unknown {
    const obj: any = {};
    if (message.orders?.length) {
      obj.orders = message.orders.map((e) => Order.toJSON(e));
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

  create(base?: DeepPartial<OrdersPage>): OrdersPage {
    return OrdersPage.fromPartial(base ?? {});
  },
  fromPartial(object: DeepPartial<OrdersPage>): OrdersPage {
    const message = createBaseOrdersPage();
    message.orders = object.orders?.map((e) => Order.fromPartial(e)) || [];
    message.page = object.page ?? 0;
    message.pageSize = object.pageSize ?? 0;
    message.total = object.total ?? 0;
    return message;
  },
};

export interface BookingService {
  Ping(request: DeepPartial<Empty>, metadata?: grpc.Metadata): Promise<PingResponse>;
   
  AddToCart(request: DeepPartial<AddToCartRequest>, metadata?: grpc.Metadata): Promise<Cart>;
  GetCart(request: DeepPartial<Empty>, metadata?: grpc.Metadata): Promise<Cart>;
  UpdateCartItem(request: DeepPartial<UpdateCartItemRequest>, metadata?: grpc.Metadata): Promise<Cart>;
  RemoveCartItem(request: DeepPartial<RemoveCartItemRequest>, metadata?: grpc.Metadata): Promise<Cart>;
   
  ListPromoCodes(request: DeepPartial<Empty>, metadata?: grpc.Metadata): Promise<ListPromoCodesResponse>;
   
  CreatePromoCode(request: DeepPartial<CreatePromoCodeRequest>, metadata?: grpc.Metadata): Promise<PromoCode>;
   
  UpdatePromoCode(request: DeepPartial<UpdatePromoCodeRequest>, metadata?: grpc.Metadata): Promise<PromoCode>;
   
  ApplyPromo(request: DeepPartial<ApplyPromoRequest>, metadata?: grpc.Metadata): Promise<Cart>;
   
  Checkout(request: DeepPartial<CheckoutRequest>, metadata?: grpc.Metadata): Promise<Order>;
   
  GetOrders(request: DeepPartial<GetOrdersRequest>, metadata?: grpc.Metadata): Promise<OrdersPage>;
  GetOrder(request: DeepPartial<GetOrderRequest>, metadata?: grpc.Metadata): Promise<Order>;
}

export class BookingServiceClientImpl implements BookingService {
  private readonly rpc: Rpc;

  constructor(rpc: Rpc) {
    this.rpc = rpc;
    this.Ping = this.Ping.bind(this);
    this.AddToCart = this.AddToCart.bind(this);
    this.GetCart = this.GetCart.bind(this);
    this.UpdateCartItem = this.UpdateCartItem.bind(this);
    this.RemoveCartItem = this.RemoveCartItem.bind(this);
    this.ListPromoCodes = this.ListPromoCodes.bind(this);
    this.CreatePromoCode = this.CreatePromoCode.bind(this);
    this.UpdatePromoCode = this.UpdatePromoCode.bind(this);
    this.ApplyPromo = this.ApplyPromo.bind(this);
    this.Checkout = this.Checkout.bind(this);
    this.GetOrders = this.GetOrders.bind(this);
    this.GetOrder = this.GetOrder.bind(this);
  }

  Ping(request: DeepPartial<Empty>, metadata?: grpc.Metadata): Promise<PingResponse> {
    return this.rpc.unary(BookingServicePingDesc, Empty.fromPartial(request), metadata);
  }

  AddToCart(request: DeepPartial<AddToCartRequest>, metadata?: grpc.Metadata): Promise<Cart> {
    return this.rpc.unary(BookingServiceAddToCartDesc, AddToCartRequest.fromPartial(request), metadata);
  }

  GetCart(request: DeepPartial<Empty>, metadata?: grpc.Metadata): Promise<Cart> {
    return this.rpc.unary(BookingServiceGetCartDesc, Empty.fromPartial(request), metadata);
  }

  UpdateCartItem(request: DeepPartial<UpdateCartItemRequest>, metadata?: grpc.Metadata): Promise<Cart> {
    return this.rpc.unary(BookingServiceUpdateCartItemDesc, UpdateCartItemRequest.fromPartial(request), metadata);
  }

  RemoveCartItem(request: DeepPartial<RemoveCartItemRequest>, metadata?: grpc.Metadata): Promise<Cart> {
    return this.rpc.unary(BookingServiceRemoveCartItemDesc, RemoveCartItemRequest.fromPartial(request), metadata);
  }

  ListPromoCodes(request: DeepPartial<Empty>, metadata?: grpc.Metadata): Promise<ListPromoCodesResponse> {
    return this.rpc.unary(BookingServiceListPromoCodesDesc, Empty.fromPartial(request), metadata);
  }

  CreatePromoCode(request: DeepPartial<CreatePromoCodeRequest>, metadata?: grpc.Metadata): Promise<PromoCode> {
    return this.rpc.unary(BookingServiceCreatePromoCodeDesc, CreatePromoCodeRequest.fromPartial(request), metadata);
  }

  UpdatePromoCode(request: DeepPartial<UpdatePromoCodeRequest>, metadata?: grpc.Metadata): Promise<PromoCode> {
    return this.rpc.unary(BookingServiceUpdatePromoCodeDesc, UpdatePromoCodeRequest.fromPartial(request), metadata);
  }

  ApplyPromo(request: DeepPartial<ApplyPromoRequest>, metadata?: grpc.Metadata): Promise<Cart> {
    return this.rpc.unary(BookingServiceApplyPromoDesc, ApplyPromoRequest.fromPartial(request), metadata);
  }

  Checkout(request: DeepPartial<CheckoutRequest>, metadata?: grpc.Metadata): Promise<Order> {
    return this.rpc.unary(BookingServiceCheckoutDesc, CheckoutRequest.fromPartial(request), metadata);
  }

  GetOrders(request: DeepPartial<GetOrdersRequest>, metadata?: grpc.Metadata): Promise<OrdersPage> {
    return this.rpc.unary(BookingServiceGetOrdersDesc, GetOrdersRequest.fromPartial(request), metadata);
  }

  GetOrder(request: DeepPartial<GetOrderRequest>, metadata?: grpc.Metadata): Promise<Order> {
    return this.rpc.unary(BookingServiceGetOrderDesc, GetOrderRequest.fromPartial(request), metadata);
  }
}

export const BookingServiceDesc = { serviceName: "travelohi.booking.BookingService" };

export const BookingServicePingDesc: UnaryMethodDefinitionish = {
  methodName: "Ping",
  service: BookingServiceDesc,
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

export const BookingServiceAddToCartDesc: UnaryMethodDefinitionish = {
  methodName: "AddToCart",
  service: BookingServiceDesc,
  requestStream: false,
  responseStream: false,
  requestType: {
    serializeBinary() {
      return AddToCartRequest.encode(this).finish();
    },
  } as any,
  responseType: {
    deserializeBinary(data: Uint8Array) {
      const value = Cart.decode(data);
      return {
        ...value,
        toObject() {
          return value;
        },
      };
    },
  } as any,
};

export const BookingServiceGetCartDesc: UnaryMethodDefinitionish = {
  methodName: "GetCart",
  service: BookingServiceDesc,
  requestStream: false,
  responseStream: false,
  requestType: {
    serializeBinary() {
      return Empty.encode(this).finish();
    },
  } as any,
  responseType: {
    deserializeBinary(data: Uint8Array) {
      const value = Cart.decode(data);
      return {
        ...value,
        toObject() {
          return value;
        },
      };
    },
  } as any,
};

export const BookingServiceUpdateCartItemDesc: UnaryMethodDefinitionish = {
  methodName: "UpdateCartItem",
  service: BookingServiceDesc,
  requestStream: false,
  responseStream: false,
  requestType: {
    serializeBinary() {
      return UpdateCartItemRequest.encode(this).finish();
    },
  } as any,
  responseType: {
    deserializeBinary(data: Uint8Array) {
      const value = Cart.decode(data);
      return {
        ...value,
        toObject() {
          return value;
        },
      };
    },
  } as any,
};

export const BookingServiceRemoveCartItemDesc: UnaryMethodDefinitionish = {
  methodName: "RemoveCartItem",
  service: BookingServiceDesc,
  requestStream: false,
  responseStream: false,
  requestType: {
    serializeBinary() {
      return RemoveCartItemRequest.encode(this).finish();
    },
  } as any,
  responseType: {
    deserializeBinary(data: Uint8Array) {
      const value = Cart.decode(data);
      return {
        ...value,
        toObject() {
          return value;
        },
      };
    },
  } as any,
};

export const BookingServiceListPromoCodesDesc: UnaryMethodDefinitionish = {
  methodName: "ListPromoCodes",
  service: BookingServiceDesc,
  requestStream: false,
  responseStream: false,
  requestType: {
    serializeBinary() {
      return Empty.encode(this).finish();
    },
  } as any,
  responseType: {
    deserializeBinary(data: Uint8Array) {
      const value = ListPromoCodesResponse.decode(data);
      return {
        ...value,
        toObject() {
          return value;
        },
      };
    },
  } as any,
};

export const BookingServiceCreatePromoCodeDesc: UnaryMethodDefinitionish = {
  methodName: "CreatePromoCode",
  service: BookingServiceDesc,
  requestStream: false,
  responseStream: false,
  requestType: {
    serializeBinary() {
      return CreatePromoCodeRequest.encode(this).finish();
    },
  } as any,
  responseType: {
    deserializeBinary(data: Uint8Array) {
      const value = PromoCode.decode(data);
      return {
        ...value,
        toObject() {
          return value;
        },
      };
    },
  } as any,
};

export const BookingServiceUpdatePromoCodeDesc: UnaryMethodDefinitionish = {
  methodName: "UpdatePromoCode",
  service: BookingServiceDesc,
  requestStream: false,
  responseStream: false,
  requestType: {
    serializeBinary() {
      return UpdatePromoCodeRequest.encode(this).finish();
    },
  } as any,
  responseType: {
    deserializeBinary(data: Uint8Array) {
      const value = PromoCode.decode(data);
      return {
        ...value,
        toObject() {
          return value;
        },
      };
    },
  } as any,
};

export const BookingServiceApplyPromoDesc: UnaryMethodDefinitionish = {
  methodName: "ApplyPromo",
  service: BookingServiceDesc,
  requestStream: false,
  responseStream: false,
  requestType: {
    serializeBinary() {
      return ApplyPromoRequest.encode(this).finish();
    },
  } as any,
  responseType: {
    deserializeBinary(data: Uint8Array) {
      const value = Cart.decode(data);
      return {
        ...value,
        toObject() {
          return value;
        },
      };
    },
  } as any,
};

export const BookingServiceCheckoutDesc: UnaryMethodDefinitionish = {
  methodName: "Checkout",
  service: BookingServiceDesc,
  requestStream: false,
  responseStream: false,
  requestType: {
    serializeBinary() {
      return CheckoutRequest.encode(this).finish();
    },
  } as any,
  responseType: {
    deserializeBinary(data: Uint8Array) {
      const value = Order.decode(data);
      return {
        ...value,
        toObject() {
          return value;
        },
      };
    },
  } as any,
};

export const BookingServiceGetOrdersDesc: UnaryMethodDefinitionish = {
  methodName: "GetOrders",
  service: BookingServiceDesc,
  requestStream: false,
  responseStream: false,
  requestType: {
    serializeBinary() {
      return GetOrdersRequest.encode(this).finish();
    },
  } as any,
  responseType: {
    deserializeBinary(data: Uint8Array) {
      const value = OrdersPage.decode(data);
      return {
        ...value,
        toObject() {
          return value;
        },
      };
    },
  } as any,
};

export const BookingServiceGetOrderDesc: UnaryMethodDefinitionish = {
  methodName: "GetOrder",
  service: BookingServiceDesc,
  requestStream: false,
  responseStream: false,
  requestType: {
    serializeBinary() {
      return GetOrderRequest.encode(this).finish();
    },
  } as any,
  responseType: {
    deserializeBinary(data: Uint8Array) {
      const value = Order.decode(data);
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
