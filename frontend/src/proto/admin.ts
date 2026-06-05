

import { BinaryReader, BinaryWriter } from "@bufbuild/protobuf/wire";
import { grpc } from "@improbable-eng/grpc-web";
import { BrowserHeaders } from "browser-headers";
import { Empty } from "./common";

export const protobufPackage = "travelohi.admin";

export interface UpdatePromoCodeRequest {
  code: string;
  discountAmount: number;
  expiresAt: number;
  maxRedemptions: number;
}

export interface InsertHotelRequest {
  name: string;
  city: string;
  country: string;
  description: string;
  starRating: number;
   
  images: string[];
  facilityIds: string[];
   
  imageData: Uint8Array[];
  imageContentTypes: string[];
}

export interface InsertHotelResponse {
  hotelId: string;
  name: string;
}

export interface InsertAirlineRequest {
  code: string;
  name: string;
   
  logoUrl: string;


  logoData: Uint8Array;
  logoContentType: string;
}

export interface InsertAirlineResponse {
  airlineId: string;
  code: string;
}

export interface PingResponse {
  message: string;
}

export interface AdminUser {
  userId: string;
  email: string;
  role: string;
  isBanned: boolean;
  createdAt: number;
}

export interface ListUsersRequest {
  page: number;
  pageSize: number;
   
  emailContains: string;
}

export interface ListUsersResponse {
  users: AdminUser[];
  page: number;
  pageSize: number;
  total: number;
}

export interface BanUserRequest {
  userId: string;
  reason: string;
}

export interface UnbanUserRequest {
  userId: string;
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

export interface InsertPromoCodeRequest {
  code: string;
  discountAmount: number;
  currency: string;
  expiresAt: number;
  maxRedemptions: number;
}

export interface SendNewsletterRequest {
  subject: string;
  bodyHtml: string;
   
  subscribersOnly: boolean;
}

export interface SendNewsletterResponse {
  sentCount: number;
  failedCount: number;
}

export interface GetAuditLogRequest {
  page: number;
  pageSize: number;
}

export interface AuditLogEntry {
  id: string;
  adminUserId: string;
   
  action: string;
   
  target: string;
   
  metadataJson: string;
  createdAt: number;
}

export interface AuditLogPage {
  entries: AuditLogEntry[];
  page: number;
  pageSize: number;
  total: number;
}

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

function createBaseInsertHotelRequest(): InsertHotelRequest {
  return {
    name: "",
    city: "",
    country: "",
    description: "",
    starRating: 0,
    images: [],
    facilityIds: [],
    imageData: [],
    imageContentTypes: [],
  };
}

export const InsertHotelRequest: MessageFns<InsertHotelRequest> = {
  encode(message: InsertHotelRequest, writer: BinaryWriter = new BinaryWriter()): BinaryWriter {
    if (message.name !== "") {
      writer.uint32(10).string(message.name);
    }
    if (message.city !== "") {
      writer.uint32(18).string(message.city);
    }
    if (message.country !== "") {
      writer.uint32(26).string(message.country);
    }
    if (message.description !== "") {
      writer.uint32(34).string(message.description);
    }
    if (message.starRating !== 0) {
      writer.uint32(40).int32(message.starRating);
    }
    for (const v of message.images) {
      writer.uint32(50).string(v!);
    }
    for (const v of message.facilityIds) {
      writer.uint32(58).string(v!);
    }
    for (const v of message.imageData) {
      writer.uint32(66).bytes(v!);
    }
    for (const v of message.imageContentTypes) {
      writer.uint32(74).string(v!);
    }
    return writer;
  },

  decode(input: BinaryReader | Uint8Array, length?: number): InsertHotelRequest {
    const reader = input instanceof BinaryReader ? input : new BinaryReader(input);
    const end = length === undefined ? reader.len : reader.pos + length;
    const message = createBaseInsertHotelRequest();
    while (reader.pos < end) {
      const tag = reader.uint32();
      switch (tag >>> 3) {
        case 1: {
          if (tag !== 10) {
            break;
          }

          message.name = reader.string();
          continue;
        }
        case 2: {
          if (tag !== 18) {
            break;
          }

          message.city = reader.string();
          continue;
        }
        case 3: {
          if (tag !== 26) {
            break;
          }

          message.country = reader.string();
          continue;
        }
        case 4: {
          if (tag !== 34) {
            break;
          }

          message.description = reader.string();
          continue;
        }
        case 5: {
          if (tag !== 40) {
            break;
          }

          message.starRating = reader.int32();
          continue;
        }
        case 6: {
          if (tag !== 50) {
            break;
          }

          message.images.push(reader.string());
          continue;
        }
        case 7: {
          if (tag !== 58) {
            break;
          }

          message.facilityIds.push(reader.string());
          continue;
        }
        case 8: {
          if (tag !== 66) {
            break;
          }

          message.imageData.push(reader.bytes());
          continue;
        }
        case 9: {
          if (tag !== 74) {
            break;
          }

          message.imageContentTypes.push(reader.string());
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

  fromJSON(object: any): InsertHotelRequest {
    return {
      name: isSet(object.name) ? globalThis.String(object.name) : "",
      city: isSet(object.city) ? globalThis.String(object.city) : "",
      country: isSet(object.country) ? globalThis.String(object.country) : "",
      description: isSet(object.description) ? globalThis.String(object.description) : "",
      starRating: isSet(object.starRating)
        ? globalThis.Number(object.starRating)
        : isSet(object.star_rating)
        ? globalThis.Number(object.star_rating)
        : 0,
      images: globalThis.Array.isArray(object?.images) ? object.images.map((e: any) => globalThis.String(e)) : [],
      facilityIds: globalThis.Array.isArray(object?.facilityIds)
        ? object.facilityIds.map((e: any) => globalThis.String(e))
        : globalThis.Array.isArray(object?.facility_ids)
        ? object.facility_ids.map((e: any) => globalThis.String(e))
        : [],
      imageData: globalThis.Array.isArray(object?.imageData)
        ? object.imageData.map((e: any) => bytesFromBase64(e))
        : globalThis.Array.isArray(object?.image_data)
        ? object.image_data.map((e: any) => bytesFromBase64(e))
        : [],
      imageContentTypes: globalThis.Array.isArray(object?.imageContentTypes)
        ? object.imageContentTypes.map((e: any) => globalThis.String(e))
        : globalThis.Array.isArray(object?.image_content_types)
        ? object.image_content_types.map((e: any) => globalThis.String(e))
        : [],
    };
  },

  toJSON(message: InsertHotelRequest): unknown {
    const obj: any = {};
    if (message.name !== "") {
      obj.name = message.name;
    }
    if (message.city !== "") {
      obj.city = message.city;
    }
    if (message.country !== "") {
      obj.country = message.country;
    }
    if (message.description !== "") {
      obj.description = message.description;
    }
    if (message.starRating !== 0) {
      obj.starRating = Math.round(message.starRating);
    }
    if (message.images?.length) {
      obj.images = message.images;
    }
    if (message.facilityIds?.length) {
      obj.facilityIds = message.facilityIds;
    }
    if (message.imageData?.length) {
      obj.imageData = message.imageData.map((e) => base64FromBytes(e));
    }
    if (message.imageContentTypes?.length) {
      obj.imageContentTypes = message.imageContentTypes;
    }
    return obj;
  },

  create(base?: DeepPartial<InsertHotelRequest>): InsertHotelRequest {
    return InsertHotelRequest.fromPartial(base ?? {});
  },
  fromPartial(object: DeepPartial<InsertHotelRequest>): InsertHotelRequest {
    const message = createBaseInsertHotelRequest();
    message.name = object.name ?? "";
    message.city = object.city ?? "";
    message.country = object.country ?? "";
    message.description = object.description ?? "";
    message.starRating = object.starRating ?? 0;
    message.images = object.images?.map((e) => e) || [];
    message.facilityIds = object.facilityIds?.map((e) => e) || [];
    message.imageData = object.imageData?.map((e) => e) || [];
    message.imageContentTypes = object.imageContentTypes?.map((e) => e) || [];
    return message;
  },
};

function createBaseInsertHotelResponse(): InsertHotelResponse {
  return { hotelId: "", name: "" };
}

export const InsertHotelResponse: MessageFns<InsertHotelResponse> = {
  encode(message: InsertHotelResponse, writer: BinaryWriter = new BinaryWriter()): BinaryWriter {
    if (message.hotelId !== "") {
      writer.uint32(10).string(message.hotelId);
    }
    if (message.name !== "") {
      writer.uint32(18).string(message.name);
    }
    return writer;
  },

  decode(input: BinaryReader | Uint8Array, length?: number): InsertHotelResponse {
    const reader = input instanceof BinaryReader ? input : new BinaryReader(input);
    const end = length === undefined ? reader.len : reader.pos + length;
    const message = createBaseInsertHotelResponse();
    while (reader.pos < end) {
      const tag = reader.uint32();
      switch (tag >>> 3) {
        case 1: {
          if (tag !== 10) {
            break;
          }

          message.hotelId = reader.string();
          continue;
        }
        case 2: {
          if (tag !== 18) {
            break;
          }

          message.name = reader.string();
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

  fromJSON(object: any): InsertHotelResponse {
    return {
      hotelId: isSet(object.hotelId)
        ? globalThis.String(object.hotelId)
        : isSet(object.hotel_id)
        ? globalThis.String(object.hotel_id)
        : "",
      name: isSet(object.name) ? globalThis.String(object.name) : "",
    };
  },

  toJSON(message: InsertHotelResponse): unknown {
    const obj: any = {};
    if (message.hotelId !== "") {
      obj.hotelId = message.hotelId;
    }
    if (message.name !== "") {
      obj.name = message.name;
    }
    return obj;
  },

  create(base?: DeepPartial<InsertHotelResponse>): InsertHotelResponse {
    return InsertHotelResponse.fromPartial(base ?? {});
  },
  fromPartial(object: DeepPartial<InsertHotelResponse>): InsertHotelResponse {
    const message = createBaseInsertHotelResponse();
    message.hotelId = object.hotelId ?? "";
    message.name = object.name ?? "";
    return message;
  },
};

function createBaseInsertAirlineRequest(): InsertAirlineRequest {
  return { code: "", name: "", logoUrl: "", logoData: new Uint8Array(0), logoContentType: "" };
}

export const InsertAirlineRequest: MessageFns<InsertAirlineRequest> = {
  encode(message: InsertAirlineRequest, writer: BinaryWriter = new BinaryWriter()): BinaryWriter {
    if (message.code !== "") {
      writer.uint32(10).string(message.code);
    }
    if (message.name !== "") {
      writer.uint32(18).string(message.name);
    }
    if (message.logoUrl !== "") {
      writer.uint32(26).string(message.logoUrl);
    }
    if (message.logoData.length !== 0) {
      writer.uint32(34).bytes(message.logoData);
    }
    if (message.logoContentType !== "") {
      writer.uint32(42).string(message.logoContentType);
    }
    return writer;
  },

  decode(input: BinaryReader | Uint8Array, length?: number): InsertAirlineRequest {
    const reader = input instanceof BinaryReader ? input : new BinaryReader(input);
    const end = length === undefined ? reader.len : reader.pos + length;
    const message = createBaseInsertAirlineRequest();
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
          if (tag !== 18) {
            break;
          }

          message.name = reader.string();
          continue;
        }
        case 3: {
          if (tag !== 26) {
            break;
          }

          message.logoUrl = reader.string();
          continue;
        }
        case 4: {
          if (tag !== 34) {
            break;
          }

          message.logoData = reader.bytes();
          continue;
        }
        case 5: {
          if (tag !== 42) {
            break;
          }

          message.logoContentType = reader.string();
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

  fromJSON(object: any): InsertAirlineRequest {
    return {
      code: isSet(object.code) ? globalThis.String(object.code) : "",
      name: isSet(object.name) ? globalThis.String(object.name) : "",
      logoUrl: isSet(object.logoUrl)
        ? globalThis.String(object.logoUrl)
        : isSet(object.logo_url)
        ? globalThis.String(object.logo_url)
        : "",
      logoData: isSet(object.logoData)
        ? bytesFromBase64(object.logoData)
        : isSet(object.logo_data)
        ? bytesFromBase64(object.logo_data)
        : new Uint8Array(0),
      logoContentType: isSet(object.logoContentType)
        ? globalThis.String(object.logoContentType)
        : isSet(object.logo_content_type)
        ? globalThis.String(object.logo_content_type)
        : "",
    };
  },

  toJSON(message: InsertAirlineRequest): unknown {
    const obj: any = {};
    if (message.code !== "") {
      obj.code = message.code;
    }
    if (message.name !== "") {
      obj.name = message.name;
    }
    if (message.logoUrl !== "") {
      obj.logoUrl = message.logoUrl;
    }
    if (message.logoData.length !== 0) {
      obj.logoData = base64FromBytes(message.logoData);
    }
    if (message.logoContentType !== "") {
      obj.logoContentType = message.logoContentType;
    }
    return obj;
  },

  create(base?: DeepPartial<InsertAirlineRequest>): InsertAirlineRequest {
    return InsertAirlineRequest.fromPartial(base ?? {});
  },
  fromPartial(object: DeepPartial<InsertAirlineRequest>): InsertAirlineRequest {
    const message = createBaseInsertAirlineRequest();
    message.code = object.code ?? "";
    message.name = object.name ?? "";
    message.logoUrl = object.logoUrl ?? "";
    message.logoData = object.logoData ?? new Uint8Array(0);
    message.logoContentType = object.logoContentType ?? "";
    return message;
  },
};

function createBaseInsertAirlineResponse(): InsertAirlineResponse {
  return { airlineId: "", code: "" };
}

export const InsertAirlineResponse: MessageFns<InsertAirlineResponse> = {
  encode(message: InsertAirlineResponse, writer: BinaryWriter = new BinaryWriter()): BinaryWriter {
    if (message.airlineId !== "") {
      writer.uint32(10).string(message.airlineId);
    }
    if (message.code !== "") {
      writer.uint32(18).string(message.code);
    }
    return writer;
  },

  decode(input: BinaryReader | Uint8Array, length?: number): InsertAirlineResponse {
    const reader = input instanceof BinaryReader ? input : new BinaryReader(input);
    const end = length === undefined ? reader.len : reader.pos + length;
    const message = createBaseInsertAirlineResponse();
    while (reader.pos < end) {
      const tag = reader.uint32();
      switch (tag >>> 3) {
        case 1: {
          if (tag !== 10) {
            break;
          }

          message.airlineId = reader.string();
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

  fromJSON(object: any): InsertAirlineResponse {
    return {
      airlineId: isSet(object.airlineId)
        ? globalThis.String(object.airlineId)
        : isSet(object.airline_id)
        ? globalThis.String(object.airline_id)
        : "",
      code: isSet(object.code) ? globalThis.String(object.code) : "",
    };
  },

  toJSON(message: InsertAirlineResponse): unknown {
    const obj: any = {};
    if (message.airlineId !== "") {
      obj.airlineId = message.airlineId;
    }
    if (message.code !== "") {
      obj.code = message.code;
    }
    return obj;
  },

  create(base?: DeepPartial<InsertAirlineResponse>): InsertAirlineResponse {
    return InsertAirlineResponse.fromPartial(base ?? {});
  },
  fromPartial(object: DeepPartial<InsertAirlineResponse>): InsertAirlineResponse {
    const message = createBaseInsertAirlineResponse();
    message.airlineId = object.airlineId ?? "";
    message.code = object.code ?? "";
    return message;
  },
};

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

function createBaseAdminUser(): AdminUser {
  return { userId: "", email: "", role: "", isBanned: false, createdAt: 0 };
}

export const AdminUser: MessageFns<AdminUser> = {
  encode(message: AdminUser, writer: BinaryWriter = new BinaryWriter()): BinaryWriter {
    if (message.userId !== "") {
      writer.uint32(10).string(message.userId);
    }
    if (message.email !== "") {
      writer.uint32(18).string(message.email);
    }
    if (message.role !== "") {
      writer.uint32(26).string(message.role);
    }
    if (message.isBanned !== false) {
      writer.uint32(32).bool(message.isBanned);
    }
    if (message.createdAt !== 0) {
      writer.uint32(40).int64(message.createdAt);
    }
    return writer;
  },

  decode(input: BinaryReader | Uint8Array, length?: number): AdminUser {
    const reader = input instanceof BinaryReader ? input : new BinaryReader(input);
    const end = length === undefined ? reader.len : reader.pos + length;
    const message = createBaseAdminUser();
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

          message.email = reader.string();
          continue;
        }
        case 3: {
          if (tag !== 26) {
            break;
          }

          message.role = reader.string();
          continue;
        }
        case 4: {
          if (tag !== 32) {
            break;
          }

          message.isBanned = reader.bool();
          continue;
        }
        case 5: {
          if (tag !== 40) {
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

  fromJSON(object: any): AdminUser {
    return {
      userId: isSet(object.userId)
        ? globalThis.String(object.userId)
        : isSet(object.user_id)
        ? globalThis.String(object.user_id)
        : "",
      email: isSet(object.email) ? globalThis.String(object.email) : "",
      role: isSet(object.role) ? globalThis.String(object.role) : "",
      isBanned: isSet(object.isBanned)
        ? globalThis.Boolean(object.isBanned)
        : isSet(object.is_banned)
        ? globalThis.Boolean(object.is_banned)
        : false,
      createdAt: isSet(object.createdAt)
        ? globalThis.Number(object.createdAt)
        : isSet(object.created_at)
        ? globalThis.Number(object.created_at)
        : 0,
    };
  },

  toJSON(message: AdminUser): unknown {
    const obj: any = {};
    if (message.userId !== "") {
      obj.userId = message.userId;
    }
    if (message.email !== "") {
      obj.email = message.email;
    }
    if (message.role !== "") {
      obj.role = message.role;
    }
    if (message.isBanned !== false) {
      obj.isBanned = message.isBanned;
    }
    if (message.createdAt !== 0) {
      obj.createdAt = Math.round(message.createdAt);
    }
    return obj;
  },

  create(base?: DeepPartial<AdminUser>): AdminUser {
    return AdminUser.fromPartial(base ?? {});
  },
  fromPartial(object: DeepPartial<AdminUser>): AdminUser {
    const message = createBaseAdminUser();
    message.userId = object.userId ?? "";
    message.email = object.email ?? "";
    message.role = object.role ?? "";
    message.isBanned = object.isBanned ?? false;
    message.createdAt = object.createdAt ?? 0;
    return message;
  },
};

function createBaseListUsersRequest(): ListUsersRequest {
  return { page: 0, pageSize: 0, emailContains: "" };
}

export const ListUsersRequest: MessageFns<ListUsersRequest> = {
  encode(message: ListUsersRequest, writer: BinaryWriter = new BinaryWriter()): BinaryWriter {
    if (message.page !== 0) {
      writer.uint32(8).int32(message.page);
    }
    if (message.pageSize !== 0) {
      writer.uint32(16).int32(message.pageSize);
    }
    if (message.emailContains !== "") {
      writer.uint32(26).string(message.emailContains);
    }
    return writer;
  },

  decode(input: BinaryReader | Uint8Array, length?: number): ListUsersRequest {
    const reader = input instanceof BinaryReader ? input : new BinaryReader(input);
    const end = length === undefined ? reader.len : reader.pos + length;
    const message = createBaseListUsersRequest();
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

  fromJSON(object: any): ListUsersRequest {
    return {
      page: isSet(object.page) ? globalThis.Number(object.page) : 0,
      pageSize: isSet(object.pageSize)
        ? globalThis.Number(object.pageSize)
        : isSet(object.page_size)
        ? globalThis.Number(object.page_size)
        : 0,
      emailContains: isSet(object.emailContains)
        ? globalThis.String(object.emailContains)
        : isSet(object.email_contains)
        ? globalThis.String(object.email_contains)
        : "",
    };
  },

  toJSON(message: ListUsersRequest): unknown {
    const obj: any = {};
    if (message.page !== 0) {
      obj.page = Math.round(message.page);
    }
    if (message.pageSize !== 0) {
      obj.pageSize = Math.round(message.pageSize);
    }
    if (message.emailContains !== "") {
      obj.emailContains = message.emailContains;
    }
    return obj;
  },

  create(base?: DeepPartial<ListUsersRequest>): ListUsersRequest {
    return ListUsersRequest.fromPartial(base ?? {});
  },
  fromPartial(object: DeepPartial<ListUsersRequest>): ListUsersRequest {
    const message = createBaseListUsersRequest();
    message.page = object.page ?? 0;
    message.pageSize = object.pageSize ?? 0;
    message.emailContains = object.emailContains ?? "";
    return message;
  },
};

function createBaseListUsersResponse(): ListUsersResponse {
  return { users: [], page: 0, pageSize: 0, total: 0 };
}

export const ListUsersResponse: MessageFns<ListUsersResponse> = {
  encode(message: ListUsersResponse, writer: BinaryWriter = new BinaryWriter()): BinaryWriter {
    for (const v of message.users) {
      AdminUser.encode(v!, writer.uint32(10).fork()).join();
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

  decode(input: BinaryReader | Uint8Array, length?: number): ListUsersResponse {
    const reader = input instanceof BinaryReader ? input : new BinaryReader(input);
    const end = length === undefined ? reader.len : reader.pos + length;
    const message = createBaseListUsersResponse();
    while (reader.pos < end) {
      const tag = reader.uint32();
      switch (tag >>> 3) {
        case 1: {
          if (tag !== 10) {
            break;
          }

          message.users.push(AdminUser.decode(reader, reader.uint32()));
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

  fromJSON(object: any): ListUsersResponse {
    return {
      users: globalThis.Array.isArray(object?.users) ? object.users.map((e: any) => AdminUser.fromJSON(e)) : [],
      page: isSet(object.page) ? globalThis.Number(object.page) : 0,
      pageSize: isSet(object.pageSize)
        ? globalThis.Number(object.pageSize)
        : isSet(object.page_size)
        ? globalThis.Number(object.page_size)
        : 0,
      total: isSet(object.total) ? globalThis.Number(object.total) : 0,
    };
  },

  toJSON(message: ListUsersResponse): unknown {
    const obj: any = {};
    if (message.users?.length) {
      obj.users = message.users.map((e) => AdminUser.toJSON(e));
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

  create(base?: DeepPartial<ListUsersResponse>): ListUsersResponse {
    return ListUsersResponse.fromPartial(base ?? {});
  },
  fromPartial(object: DeepPartial<ListUsersResponse>): ListUsersResponse {
    const message = createBaseListUsersResponse();
    message.users = object.users?.map((e) => AdminUser.fromPartial(e)) || [];
    message.page = object.page ?? 0;
    message.pageSize = object.pageSize ?? 0;
    message.total = object.total ?? 0;
    return message;
  },
};

function createBaseBanUserRequest(): BanUserRequest {
  return { userId: "", reason: "" };
}

export const BanUserRequest: MessageFns<BanUserRequest> = {
  encode(message: BanUserRequest, writer: BinaryWriter = new BinaryWriter()): BinaryWriter {
    if (message.userId !== "") {
      writer.uint32(10).string(message.userId);
    }
    if (message.reason !== "") {
      writer.uint32(18).string(message.reason);
    }
    return writer;
  },

  decode(input: BinaryReader | Uint8Array, length?: number): BanUserRequest {
    const reader = input instanceof BinaryReader ? input : new BinaryReader(input);
    const end = length === undefined ? reader.len : reader.pos + length;
    const message = createBaseBanUserRequest();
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

  fromJSON(object: any): BanUserRequest {
    return {
      userId: isSet(object.userId)
        ? globalThis.String(object.userId)
        : isSet(object.user_id)
        ? globalThis.String(object.user_id)
        : "",
      reason: isSet(object.reason) ? globalThis.String(object.reason) : "",
    };
  },

  toJSON(message: BanUserRequest): unknown {
    const obj: any = {};
    if (message.userId !== "") {
      obj.userId = message.userId;
    }
    if (message.reason !== "") {
      obj.reason = message.reason;
    }
    return obj;
  },

  create(base?: DeepPartial<BanUserRequest>): BanUserRequest {
    return BanUserRequest.fromPartial(base ?? {});
  },
  fromPartial(object: DeepPartial<BanUserRequest>): BanUserRequest {
    const message = createBaseBanUserRequest();
    message.userId = object.userId ?? "";
    message.reason = object.reason ?? "";
    return message;
  },
};

function createBaseUnbanUserRequest(): UnbanUserRequest {
  return { userId: "" };
}

export const UnbanUserRequest: MessageFns<UnbanUserRequest> = {
  encode(message: UnbanUserRequest, writer: BinaryWriter = new BinaryWriter()): BinaryWriter {
    if (message.userId !== "") {
      writer.uint32(10).string(message.userId);
    }
    return writer;
  },

  decode(input: BinaryReader | Uint8Array, length?: number): UnbanUserRequest {
    const reader = input instanceof BinaryReader ? input : new BinaryReader(input);
    const end = length === undefined ? reader.len : reader.pos + length;
    const message = createBaseUnbanUserRequest();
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

  fromJSON(object: any): UnbanUserRequest {
    return {
      userId: isSet(object.userId)
        ? globalThis.String(object.userId)
        : isSet(object.user_id)
        ? globalThis.String(object.user_id)
        : "",
    };
  },

  toJSON(message: UnbanUserRequest): unknown {
    const obj: any = {};
    if (message.userId !== "") {
      obj.userId = message.userId;
    }
    return obj;
  },

  create(base?: DeepPartial<UnbanUserRequest>): UnbanUserRequest {
    return UnbanUserRequest.fromPartial(base ?? {});
  },
  fromPartial(object: DeepPartial<UnbanUserRequest>): UnbanUserRequest {
    const message = createBaseUnbanUserRequest();
    message.userId = object.userId ?? "";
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

function createBaseInsertPromoCodeRequest(): InsertPromoCodeRequest {
  return { code: "", discountAmount: 0, currency: "", expiresAt: 0, maxRedemptions: 0 };
}

export const InsertPromoCodeRequest: MessageFns<InsertPromoCodeRequest> = {
  encode(message: InsertPromoCodeRequest, writer: BinaryWriter = new BinaryWriter()): BinaryWriter {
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

  decode(input: BinaryReader | Uint8Array, length?: number): InsertPromoCodeRequest {
    const reader = input instanceof BinaryReader ? input : new BinaryReader(input);
    const end = length === undefined ? reader.len : reader.pos + length;
    const message = createBaseInsertPromoCodeRequest();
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

  fromJSON(object: any): InsertPromoCodeRequest {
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

  toJSON(message: InsertPromoCodeRequest): unknown {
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

  create(base?: DeepPartial<InsertPromoCodeRequest>): InsertPromoCodeRequest {
    return InsertPromoCodeRequest.fromPartial(base ?? {});
  },
  fromPartial(object: DeepPartial<InsertPromoCodeRequest>): InsertPromoCodeRequest {
    const message = createBaseInsertPromoCodeRequest();
    message.code = object.code ?? "";
    message.discountAmount = object.discountAmount ?? 0;
    message.currency = object.currency ?? "";
    message.expiresAt = object.expiresAt ?? 0;
    message.maxRedemptions = object.maxRedemptions ?? 0;
    return message;
  },
};

function createBaseSendNewsletterRequest(): SendNewsletterRequest {
  return { subject: "", bodyHtml: "", subscribersOnly: false };
}

export const SendNewsletterRequest: MessageFns<SendNewsletterRequest> = {
  encode(message: SendNewsletterRequest, writer: BinaryWriter = new BinaryWriter()): BinaryWriter {
    if (message.subject !== "") {
      writer.uint32(10).string(message.subject);
    }
    if (message.bodyHtml !== "") {
      writer.uint32(18).string(message.bodyHtml);
    }
    if (message.subscribersOnly !== false) {
      writer.uint32(24).bool(message.subscribersOnly);
    }
    return writer;
  },

  decode(input: BinaryReader | Uint8Array, length?: number): SendNewsletterRequest {
    const reader = input instanceof BinaryReader ? input : new BinaryReader(input);
    const end = length === undefined ? reader.len : reader.pos + length;
    const message = createBaseSendNewsletterRequest();
    while (reader.pos < end) {
      const tag = reader.uint32();
      switch (tag >>> 3) {
        case 1: {
          if (tag !== 10) {
            break;
          }

          message.subject = reader.string();
          continue;
        }
        case 2: {
          if (tag !== 18) {
            break;
          }

          message.bodyHtml = reader.string();
          continue;
        }
        case 3: {
          if (tag !== 24) {
            break;
          }

          message.subscribersOnly = reader.bool();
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

  fromJSON(object: any): SendNewsletterRequest {
    return {
      subject: isSet(object.subject) ? globalThis.String(object.subject) : "",
      bodyHtml: isSet(object.bodyHtml)
        ? globalThis.String(object.bodyHtml)
        : isSet(object.body_html)
        ? globalThis.String(object.body_html)
        : "",
      subscribersOnly: isSet(object.subscribersOnly)
        ? globalThis.Boolean(object.subscribersOnly)
        : isSet(object.subscribers_only)
        ? globalThis.Boolean(object.subscribers_only)
        : false,
    };
  },

  toJSON(message: SendNewsletterRequest): unknown {
    const obj: any = {};
    if (message.subject !== "") {
      obj.subject = message.subject;
    }
    if (message.bodyHtml !== "") {
      obj.bodyHtml = message.bodyHtml;
    }
    if (message.subscribersOnly !== false) {
      obj.subscribersOnly = message.subscribersOnly;
    }
    return obj;
  },

  create(base?: DeepPartial<SendNewsletterRequest>): SendNewsletterRequest {
    return SendNewsletterRequest.fromPartial(base ?? {});
  },
  fromPartial(object: DeepPartial<SendNewsletterRequest>): SendNewsletterRequest {
    const message = createBaseSendNewsletterRequest();
    message.subject = object.subject ?? "";
    message.bodyHtml = object.bodyHtml ?? "";
    message.subscribersOnly = object.subscribersOnly ?? false;
    return message;
  },
};

function createBaseSendNewsletterResponse(): SendNewsletterResponse {
  return { sentCount: 0, failedCount: 0 };
}

export const SendNewsletterResponse: MessageFns<SendNewsletterResponse> = {
  encode(message: SendNewsletterResponse, writer: BinaryWriter = new BinaryWriter()): BinaryWriter {
    if (message.sentCount !== 0) {
      writer.uint32(8).int32(message.sentCount);
    }
    if (message.failedCount !== 0) {
      writer.uint32(16).int32(message.failedCount);
    }
    return writer;
  },

  decode(input: BinaryReader | Uint8Array, length?: number): SendNewsletterResponse {
    const reader = input instanceof BinaryReader ? input : new BinaryReader(input);
    const end = length === undefined ? reader.len : reader.pos + length;
    const message = createBaseSendNewsletterResponse();
    while (reader.pos < end) {
      const tag = reader.uint32();
      switch (tag >>> 3) {
        case 1: {
          if (tag !== 8) {
            break;
          }

          message.sentCount = reader.int32();
          continue;
        }
        case 2: {
          if (tag !== 16) {
            break;
          }

          message.failedCount = reader.int32();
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

  fromJSON(object: any): SendNewsletterResponse {
    return {
      sentCount: isSet(object.sentCount)
        ? globalThis.Number(object.sentCount)
        : isSet(object.sent_count)
        ? globalThis.Number(object.sent_count)
        : 0,
      failedCount: isSet(object.failedCount)
        ? globalThis.Number(object.failedCount)
        : isSet(object.failed_count)
        ? globalThis.Number(object.failed_count)
        : 0,
    };
  },

  toJSON(message: SendNewsletterResponse): unknown {
    const obj: any = {};
    if (message.sentCount !== 0) {
      obj.sentCount = Math.round(message.sentCount);
    }
    if (message.failedCount !== 0) {
      obj.failedCount = Math.round(message.failedCount);
    }
    return obj;
  },

  create(base?: DeepPartial<SendNewsletterResponse>): SendNewsletterResponse {
    return SendNewsletterResponse.fromPartial(base ?? {});
  },
  fromPartial(object: DeepPartial<SendNewsletterResponse>): SendNewsletterResponse {
    const message = createBaseSendNewsletterResponse();
    message.sentCount = object.sentCount ?? 0;
    message.failedCount = object.failedCount ?? 0;
    return message;
  },
};

function createBaseGetAuditLogRequest(): GetAuditLogRequest {
  return { page: 0, pageSize: 0 };
}

export const GetAuditLogRequest: MessageFns<GetAuditLogRequest> = {
  encode(message: GetAuditLogRequest, writer: BinaryWriter = new BinaryWriter()): BinaryWriter {
    if (message.page !== 0) {
      writer.uint32(8).int32(message.page);
    }
    if (message.pageSize !== 0) {
      writer.uint32(16).int32(message.pageSize);
    }
    return writer;
  },

  decode(input: BinaryReader | Uint8Array, length?: number): GetAuditLogRequest {
    const reader = input instanceof BinaryReader ? input : new BinaryReader(input);
    const end = length === undefined ? reader.len : reader.pos + length;
    const message = createBaseGetAuditLogRequest();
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

  fromJSON(object: any): GetAuditLogRequest {
    return {
      page: isSet(object.page) ? globalThis.Number(object.page) : 0,
      pageSize: isSet(object.pageSize)
        ? globalThis.Number(object.pageSize)
        : isSet(object.page_size)
        ? globalThis.Number(object.page_size)
        : 0,
    };
  },

  toJSON(message: GetAuditLogRequest): unknown {
    const obj: any = {};
    if (message.page !== 0) {
      obj.page = Math.round(message.page);
    }
    if (message.pageSize !== 0) {
      obj.pageSize = Math.round(message.pageSize);
    }
    return obj;
  },

  create(base?: DeepPartial<GetAuditLogRequest>): GetAuditLogRequest {
    return GetAuditLogRequest.fromPartial(base ?? {});
  },
  fromPartial(object: DeepPartial<GetAuditLogRequest>): GetAuditLogRequest {
    const message = createBaseGetAuditLogRequest();
    message.page = object.page ?? 0;
    message.pageSize = object.pageSize ?? 0;
    return message;
  },
};

function createBaseAuditLogEntry(): AuditLogEntry {
  return { id: "", adminUserId: "", action: "", target: "", metadataJson: "", createdAt: 0 };
}

export const AuditLogEntry: MessageFns<AuditLogEntry> = {
  encode(message: AuditLogEntry, writer: BinaryWriter = new BinaryWriter()): BinaryWriter {
    if (message.id !== "") {
      writer.uint32(10).string(message.id);
    }
    if (message.adminUserId !== "") {
      writer.uint32(18).string(message.adminUserId);
    }
    if (message.action !== "") {
      writer.uint32(26).string(message.action);
    }
    if (message.target !== "") {
      writer.uint32(34).string(message.target);
    }
    if (message.metadataJson !== "") {
      writer.uint32(42).string(message.metadataJson);
    }
    if (message.createdAt !== 0) {
      writer.uint32(48).int64(message.createdAt);
    }
    return writer;
  },

  decode(input: BinaryReader | Uint8Array, length?: number): AuditLogEntry {
    const reader = input instanceof BinaryReader ? input : new BinaryReader(input);
    const end = length === undefined ? reader.len : reader.pos + length;
    const message = createBaseAuditLogEntry();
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

          message.adminUserId = reader.string();
          continue;
        }
        case 3: {
          if (tag !== 26) {
            break;
          }

          message.action = reader.string();
          continue;
        }
        case 4: {
          if (tag !== 34) {
            break;
          }

          message.target = reader.string();
          continue;
        }
        case 5: {
          if (tag !== 42) {
            break;
          }

          message.metadataJson = reader.string();
          continue;
        }
        case 6: {
          if (tag !== 48) {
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

  fromJSON(object: any): AuditLogEntry {
    return {
      id: isSet(object.id) ? globalThis.String(object.id) : "",
      adminUserId: isSet(object.adminUserId)
        ? globalThis.String(object.adminUserId)
        : isSet(object.admin_user_id)
        ? globalThis.String(object.admin_user_id)
        : "",
      action: isSet(object.action) ? globalThis.String(object.action) : "",
      target: isSet(object.target) ? globalThis.String(object.target) : "",
      metadataJson: isSet(object.metadataJson)
        ? globalThis.String(object.metadataJson)
        : isSet(object.metadata_json)
        ? globalThis.String(object.metadata_json)
        : "",
      createdAt: isSet(object.createdAt)
        ? globalThis.Number(object.createdAt)
        : isSet(object.created_at)
        ? globalThis.Number(object.created_at)
        : 0,
    };
  },

  toJSON(message: AuditLogEntry): unknown {
    const obj: any = {};
    if (message.id !== "") {
      obj.id = message.id;
    }
    if (message.adminUserId !== "") {
      obj.adminUserId = message.adminUserId;
    }
    if (message.action !== "") {
      obj.action = message.action;
    }
    if (message.target !== "") {
      obj.target = message.target;
    }
    if (message.metadataJson !== "") {
      obj.metadataJson = message.metadataJson;
    }
    if (message.createdAt !== 0) {
      obj.createdAt = Math.round(message.createdAt);
    }
    return obj;
  },

  create(base?: DeepPartial<AuditLogEntry>): AuditLogEntry {
    return AuditLogEntry.fromPartial(base ?? {});
  },
  fromPartial(object: DeepPartial<AuditLogEntry>): AuditLogEntry {
    const message = createBaseAuditLogEntry();
    message.id = object.id ?? "";
    message.adminUserId = object.adminUserId ?? "";
    message.action = object.action ?? "";
    message.target = object.target ?? "";
    message.metadataJson = object.metadataJson ?? "";
    message.createdAt = object.createdAt ?? 0;
    return message;
  },
};

function createBaseAuditLogPage(): AuditLogPage {
  return { entries: [], page: 0, pageSize: 0, total: 0 };
}

export const AuditLogPage: MessageFns<AuditLogPage> = {
  encode(message: AuditLogPage, writer: BinaryWriter = new BinaryWriter()): BinaryWriter {
    for (const v of message.entries) {
      AuditLogEntry.encode(v!, writer.uint32(10).fork()).join();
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

  decode(input: BinaryReader | Uint8Array, length?: number): AuditLogPage {
    const reader = input instanceof BinaryReader ? input : new BinaryReader(input);
    const end = length === undefined ? reader.len : reader.pos + length;
    const message = createBaseAuditLogPage();
    while (reader.pos < end) {
      const tag = reader.uint32();
      switch (tag >>> 3) {
        case 1: {
          if (tag !== 10) {
            break;
          }

          message.entries.push(AuditLogEntry.decode(reader, reader.uint32()));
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

  fromJSON(object: any): AuditLogPage {
    return {
      entries: globalThis.Array.isArray(object?.entries)
        ? object.entries.map((e: any) => AuditLogEntry.fromJSON(e))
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

  toJSON(message: AuditLogPage): unknown {
    const obj: any = {};
    if (message.entries?.length) {
      obj.entries = message.entries.map((e) => AuditLogEntry.toJSON(e));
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

  create(base?: DeepPartial<AuditLogPage>): AuditLogPage {
    return AuditLogPage.fromPartial(base ?? {});
  },
  fromPartial(object: DeepPartial<AuditLogPage>): AuditLogPage {
    const message = createBaseAuditLogPage();
    message.entries = object.entries?.map((e) => AuditLogEntry.fromPartial(e)) || [];
    message.page = object.page ?? 0;
    message.pageSize = object.pageSize ?? 0;
    message.total = object.total ?? 0;
    return message;
  },
};


export interface AdminService {
  Ping(request: DeepPartial<Empty>, metadata?: grpc.Metadata): Promise<PingResponse>;
   
  ListUsers(request: DeepPartial<ListUsersRequest>, metadata?: grpc.Metadata): Promise<ListUsersResponse>;
  BanUser(request: DeepPartial<BanUserRequest>, metadata?: grpc.Metadata): Promise<Empty>;
  UnbanUser(request: DeepPartial<UnbanUserRequest>, metadata?: grpc.Metadata): Promise<Empty>;
   
  ListPromoCodes(request: DeepPartial<Empty>, metadata?: grpc.Metadata): Promise<ListPromoCodesResponse>;
  InsertPromoCode(request: DeepPartial<InsertPromoCodeRequest>, metadata?: grpc.Metadata): Promise<PromoCode>;
  UpdatePromoCode(request: DeepPartial<UpdatePromoCodeRequest>, metadata?: grpc.Metadata): Promise<PromoCode>;
   
  InsertHotel(request: DeepPartial<InsertHotelRequest>, metadata?: grpc.Metadata): Promise<InsertHotelResponse>;
  InsertAirline(request: DeepPartial<InsertAirlineRequest>, metadata?: grpc.Metadata): Promise<InsertAirlineResponse>;
   
  SendNewsletter(
    request: DeepPartial<SendNewsletterRequest>,
    metadata?: grpc.Metadata,
  ): Promise<SendNewsletterResponse>;
   
  GetAuditLog(request: DeepPartial<GetAuditLogRequest>, metadata?: grpc.Metadata): Promise<AuditLogPage>;
}

export class AdminServiceClientImpl implements AdminService {
  private readonly rpc: Rpc;

  constructor(rpc: Rpc) {
    this.rpc = rpc;
    this.Ping = this.Ping.bind(this);
    this.ListUsers = this.ListUsers.bind(this);
    this.BanUser = this.BanUser.bind(this);
    this.UnbanUser = this.UnbanUser.bind(this);
    this.ListPromoCodes = this.ListPromoCodes.bind(this);
    this.InsertPromoCode = this.InsertPromoCode.bind(this);
    this.UpdatePromoCode = this.UpdatePromoCode.bind(this);
    this.InsertHotel = this.InsertHotel.bind(this);
    this.InsertAirline = this.InsertAirline.bind(this);
    this.SendNewsletter = this.SendNewsletter.bind(this);
    this.GetAuditLog = this.GetAuditLog.bind(this);
  }

  Ping(request: DeepPartial<Empty>, metadata?: grpc.Metadata): Promise<PingResponse> {
    return this.rpc.unary(AdminServicePingDesc, Empty.fromPartial(request), metadata);
  }

  ListUsers(request: DeepPartial<ListUsersRequest>, metadata?: grpc.Metadata): Promise<ListUsersResponse> {
    return this.rpc.unary(AdminServiceListUsersDesc, ListUsersRequest.fromPartial(request), metadata);
  }

  BanUser(request: DeepPartial<BanUserRequest>, metadata?: grpc.Metadata): Promise<Empty> {
    return this.rpc.unary(AdminServiceBanUserDesc, BanUserRequest.fromPartial(request), metadata);
  }

  UnbanUser(request: DeepPartial<UnbanUserRequest>, metadata?: grpc.Metadata): Promise<Empty> {
    return this.rpc.unary(AdminServiceUnbanUserDesc, UnbanUserRequest.fromPartial(request), metadata);
  }

  ListPromoCodes(request: DeepPartial<Empty>, metadata?: grpc.Metadata): Promise<ListPromoCodesResponse> {
    return this.rpc.unary(AdminServiceListPromoCodesDesc, Empty.fromPartial(request), metadata);
  }

  InsertPromoCode(request: DeepPartial<InsertPromoCodeRequest>, metadata?: grpc.Metadata): Promise<PromoCode> {
    return this.rpc.unary(AdminServiceInsertPromoCodeDesc, InsertPromoCodeRequest.fromPartial(request), metadata);
  }

  UpdatePromoCode(request: DeepPartial<UpdatePromoCodeRequest>, metadata?: grpc.Metadata): Promise<PromoCode> {
    return this.rpc.unary(AdminServiceUpdatePromoCodeDesc, UpdatePromoCodeRequest.fromPartial(request), metadata);
  }

  InsertHotel(request: DeepPartial<InsertHotelRequest>, metadata?: grpc.Metadata): Promise<InsertHotelResponse> {
    return this.rpc.unary(AdminServiceInsertHotelDesc, InsertHotelRequest.fromPartial(request), metadata);
  }

  InsertAirline(request: DeepPartial<InsertAirlineRequest>, metadata?: grpc.Metadata): Promise<InsertAirlineResponse> {
    return this.rpc.unary(AdminServiceInsertAirlineDesc, InsertAirlineRequest.fromPartial(request), metadata);
  }

  SendNewsletter(
    request: DeepPartial<SendNewsletterRequest>,
    metadata?: grpc.Metadata,
  ): Promise<SendNewsletterResponse> {
    return this.rpc.unary(AdminServiceSendNewsletterDesc, SendNewsletterRequest.fromPartial(request), metadata);
  }

  GetAuditLog(request: DeepPartial<GetAuditLogRequest>, metadata?: grpc.Metadata): Promise<AuditLogPage> {
    return this.rpc.unary(AdminServiceGetAuditLogDesc, GetAuditLogRequest.fromPartial(request), metadata);
  }
}

export const AdminServiceDesc = { serviceName: "travelohi.admin.AdminService" };

export const AdminServicePingDesc: UnaryMethodDefinitionish = {
  methodName: "Ping",
  service: AdminServiceDesc,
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

export const AdminServiceListUsersDesc: UnaryMethodDefinitionish = {
  methodName: "ListUsers",
  service: AdminServiceDesc,
  requestStream: false,
  responseStream: false,
  requestType: {
    serializeBinary() {
      return ListUsersRequest.encode(this).finish();
    },
  } as any,
  responseType: {
    deserializeBinary(data: Uint8Array) {
      const value = ListUsersResponse.decode(data);
      return {
        ...value,
        toObject() {
          return value;
        },
      };
    },
  } as any,
};

export const AdminServiceBanUserDesc: UnaryMethodDefinitionish = {
  methodName: "BanUser",
  service: AdminServiceDesc,
  requestStream: false,
  responseStream: false,
  requestType: {
    serializeBinary() {
      return BanUserRequest.encode(this).finish();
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

export const AdminServiceUnbanUserDesc: UnaryMethodDefinitionish = {
  methodName: "UnbanUser",
  service: AdminServiceDesc,
  requestStream: false,
  responseStream: false,
  requestType: {
    serializeBinary() {
      return UnbanUserRequest.encode(this).finish();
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

export const AdminServiceListPromoCodesDesc: UnaryMethodDefinitionish = {
  methodName: "ListPromoCodes",
  service: AdminServiceDesc,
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

export const AdminServiceInsertPromoCodeDesc: UnaryMethodDefinitionish = {
  methodName: "InsertPromoCode",
  service: AdminServiceDesc,
  requestStream: false,
  responseStream: false,
  requestType: {
    serializeBinary() {
      return InsertPromoCodeRequest.encode(this).finish();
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

export const AdminServiceUpdatePromoCodeDesc: UnaryMethodDefinitionish = {
  methodName: "UpdatePromoCode",
  service: AdminServiceDesc,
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

export const AdminServiceInsertHotelDesc: UnaryMethodDefinitionish = {
  methodName: "InsertHotel",
  service: AdminServiceDesc,
  requestStream: false,
  responseStream: false,
  requestType: {
    serializeBinary() {
      return InsertHotelRequest.encode(this).finish();
    },
  } as any,
  responseType: {
    deserializeBinary(data: Uint8Array) {
      const value = InsertHotelResponse.decode(data);
      return {
        ...value,
        toObject() {
          return value;
        },
      };
    },
  } as any,
};

export const AdminServiceInsertAirlineDesc: UnaryMethodDefinitionish = {
  methodName: "InsertAirline",
  service: AdminServiceDesc,
  requestStream: false,
  responseStream: false,
  requestType: {
    serializeBinary() {
      return InsertAirlineRequest.encode(this).finish();
    },
  } as any,
  responseType: {
    deserializeBinary(data: Uint8Array) {
      const value = InsertAirlineResponse.decode(data);
      return {
        ...value,
        toObject() {
          return value;
        },
      };
    },
  } as any,
};

export const AdminServiceSendNewsletterDesc: UnaryMethodDefinitionish = {
  methodName: "SendNewsletter",
  service: AdminServiceDesc,
  requestStream: false,
  responseStream: false,
  requestType: {
    serializeBinary() {
      return SendNewsletterRequest.encode(this).finish();
    },
  } as any,
  responseType: {
    deserializeBinary(data: Uint8Array) {
      const value = SendNewsletterResponse.decode(data);
      return {
        ...value,
        toObject() {
          return value;
        },
      };
    },
  } as any,
};

export const AdminServiceGetAuditLogDesc: UnaryMethodDefinitionish = {
  methodName: "GetAuditLog",
  service: AdminServiceDesc,
  requestStream: false,
  responseStream: false,
  requestType: {
    serializeBinary() {
      return GetAuditLogRequest.encode(this).finish();
    },
  } as any,
  responseType: {
    deserializeBinary(data: Uint8Array) {
      const value = AuditLogPage.decode(data);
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

function bytesFromBase64(b64: string): Uint8Array {
  if ((globalThis as any).Buffer) {
    return Uint8Array.from((globalThis as any).Buffer.from(b64, "base64"));
  } else {
    const bin = globalThis.atob(b64);
    const arr = new Uint8Array(bin.length);
    for (let i = 0; i < bin.length; ++i) {
      arr[i] = bin.charCodeAt(i);
    }
    return arr;
  }
}

function base64FromBytes(arr: Uint8Array): string {
  if ((globalThis as any).Buffer) {
    return (globalThis as any).Buffer.from(arr).toString("base64");
  } else {
    const bin: string[] = [];
    arr.forEach((byte) => {
      bin.push(globalThis.String.fromCharCode(byte));
    });
    return globalThis.btoa(bin.join(""));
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
