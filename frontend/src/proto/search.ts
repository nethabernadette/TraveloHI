

import { BinaryReader, BinaryWriter } from "@bufbuild/protobuf/wire";
import { grpc } from "@improbable-eng/grpc-web";
import { BrowserHeaders } from "browser-headers";
import { Empty } from "./common";

export const protobufPackage = "travelohi.search";

 
export enum SearchKind {
  SEARCH_KIND_UNSPECIFIED = 0,
  ALL = 1,
  FLIGHT = 2,
  HOTEL = 3,
  UNRECOGNIZED = -1,
}

export function searchKindFromJSON(object: any): SearchKind {
  switch (object) {
    case 0:
    case "SEARCH_KIND_UNSPECIFIED":
      return SearchKind.SEARCH_KIND_UNSPECIFIED;
    case 1:
    case "ALL":
      return SearchKind.ALL;
    case 2:
    case "FLIGHT":
      return SearchKind.FLIGHT;
    case 3:
    case "HOTEL":
      return SearchKind.HOTEL;
    case -1:
    case "UNRECOGNIZED":
    default:
      return SearchKind.UNRECOGNIZED;
  }
}

export function searchKindToJSON(object: SearchKind): string {
  switch (object) {
    case SearchKind.SEARCH_KIND_UNSPECIFIED:
      return "SEARCH_KIND_UNSPECIFIED";
    case SearchKind.ALL:
      return "ALL";
    case SearchKind.FLIGHT:
      return "FLIGHT";
    case SearchKind.HOTEL:
      return "HOTEL";
    case SearchKind.UNRECOGNIZED:
    default:
      return "UNRECOGNIZED";
  }
}

export interface PingResponse {
  message: string;
}

export interface FlightHit {
  id: string;
  airlineCode: string;
  flightNumber: string;
  originCode: string;
  destinationCode: string;
   
  departureAt: number;
  basePrice: number;
  currency: string;
  transitCount: number;
}

export interface HotelHit {
  id: string;
  name: string;
  city: string;
  country: string;
  starRating: number;
  minRoomPrice: number;
  currency: string;
}

export interface SearchRequest {
   
  query: string;
  kind: SearchKind;
   
  pageSize: number;
}

export interface SearchResponse {
  flights: FlightHit[];
  hotels: HotelHit[];
  flightTotal: number;
  hotelTotal: number;
}

export interface RecordSearchRequest {
  query: string;
  kind: SearchKind;
}

export interface GetPopularSearchesRequest {
  limit: number;
}

export interface PopularTerm {
  query: string;
  count: number;
}

export interface PopularSearchesResponse {
  terms: PopularTerm[];
}

export interface GetUserHistoryRequest {
  limit: number;
}

export interface UserHistoryEntry {
  query: string;
  kind: SearchKind;
  createdAt: number;
}

export interface UserHistoryResponse {
  entries: UserHistoryEntry[];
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

function createBaseFlightHit(): FlightHit {
  return {
    id: "",
    airlineCode: "",
    flightNumber: "",
    originCode: "",
    destinationCode: "",
    departureAt: 0,
    basePrice: 0,
    currency: "",
    transitCount: 0,
  };
}

export const FlightHit: MessageFns<FlightHit> = {
  encode(message: FlightHit, writer: BinaryWriter = new BinaryWriter()): BinaryWriter {
    if (message.id !== "") {
      writer.uint32(10).string(message.id);
    }
    if (message.airlineCode !== "") {
      writer.uint32(18).string(message.airlineCode);
    }
    if (message.flightNumber !== "") {
      writer.uint32(26).string(message.flightNumber);
    }
    if (message.originCode !== "") {
      writer.uint32(34).string(message.originCode);
    }
    if (message.destinationCode !== "") {
      writer.uint32(42).string(message.destinationCode);
    }
    if (message.departureAt !== 0) {
      writer.uint32(48).int64(message.departureAt);
    }
    if (message.basePrice !== 0) {
      writer.uint32(56).int64(message.basePrice);
    }
    if (message.currency !== "") {
      writer.uint32(66).string(message.currency);
    }
    if (message.transitCount !== 0) {
      writer.uint32(72).int32(message.transitCount);
    }
    return writer;
  },

  decode(input: BinaryReader | Uint8Array, length?: number): FlightHit {
    const reader = input instanceof BinaryReader ? input : new BinaryReader(input);
    const end = length === undefined ? reader.len : reader.pos + length;
    const message = createBaseFlightHit();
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

          message.airlineCode = reader.string();
          continue;
        }
        case 3: {
          if (tag !== 26) {
            break;
          }

          message.flightNumber = reader.string();
          continue;
        }
        case 4: {
          if (tag !== 34) {
            break;
          }

          message.originCode = reader.string();
          continue;
        }
        case 5: {
          if (tag !== 42) {
            break;
          }

          message.destinationCode = reader.string();
          continue;
        }
        case 6: {
          if (tag !== 48) {
            break;
          }

          message.departureAt = longToNumber(reader.int64());
          continue;
        }
        case 7: {
          if (tag !== 56) {
            break;
          }

          message.basePrice = longToNumber(reader.int64());
          continue;
        }
        case 8: {
          if (tag !== 66) {
            break;
          }

          message.currency = reader.string();
          continue;
        }
        case 9: {
          if (tag !== 72) {
            break;
          }

          message.transitCount = reader.int32();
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

  fromJSON(object: any): FlightHit {
    return {
      id: isSet(object.id) ? globalThis.String(object.id) : "",
      airlineCode: isSet(object.airlineCode)
        ? globalThis.String(object.airlineCode)
        : isSet(object.airline_code)
        ? globalThis.String(object.airline_code)
        : "",
      flightNumber: isSet(object.flightNumber)
        ? globalThis.String(object.flightNumber)
        : isSet(object.flight_number)
        ? globalThis.String(object.flight_number)
        : "",
      originCode: isSet(object.originCode)
        ? globalThis.String(object.originCode)
        : isSet(object.origin_code)
        ? globalThis.String(object.origin_code)
        : "",
      destinationCode: isSet(object.destinationCode)
        ? globalThis.String(object.destinationCode)
        : isSet(object.destination_code)
        ? globalThis.String(object.destination_code)
        : "",
      departureAt: isSet(object.departureAt)
        ? globalThis.Number(object.departureAt)
        : isSet(object.departure_at)
        ? globalThis.Number(object.departure_at)
        : 0,
      basePrice: isSet(object.basePrice)
        ? globalThis.Number(object.basePrice)
        : isSet(object.base_price)
        ? globalThis.Number(object.base_price)
        : 0,
      currency: isSet(object.currency) ? globalThis.String(object.currency) : "",
      transitCount: isSet(object.transitCount)
        ? globalThis.Number(object.transitCount)
        : isSet(object.transit_count)
        ? globalThis.Number(object.transit_count)
        : 0,
    };
  },

  toJSON(message: FlightHit): unknown {
    const obj: any = {};
    if (message.id !== "") {
      obj.id = message.id;
    }
    if (message.airlineCode !== "") {
      obj.airlineCode = message.airlineCode;
    }
    if (message.flightNumber !== "") {
      obj.flightNumber = message.flightNumber;
    }
    if (message.originCode !== "") {
      obj.originCode = message.originCode;
    }
    if (message.destinationCode !== "") {
      obj.destinationCode = message.destinationCode;
    }
    if (message.departureAt !== 0) {
      obj.departureAt = Math.round(message.departureAt);
    }
    if (message.basePrice !== 0) {
      obj.basePrice = Math.round(message.basePrice);
    }
    if (message.currency !== "") {
      obj.currency = message.currency;
    }
    if (message.transitCount !== 0) {
      obj.transitCount = Math.round(message.transitCount);
    }
    return obj;
  },

  create(base?: DeepPartial<FlightHit>): FlightHit {
    return FlightHit.fromPartial(base ?? {});
  },
  fromPartial(object: DeepPartial<FlightHit>): FlightHit {
    const message = createBaseFlightHit();
    message.id = object.id ?? "";
    message.airlineCode = object.airlineCode ?? "";
    message.flightNumber = object.flightNumber ?? "";
    message.originCode = object.originCode ?? "";
    message.destinationCode = object.destinationCode ?? "";
    message.departureAt = object.departureAt ?? 0;
    message.basePrice = object.basePrice ?? 0;
    message.currency = object.currency ?? "";
    message.transitCount = object.transitCount ?? 0;
    return message;
  },
};

function createBaseHotelHit(): HotelHit {
  return { id: "", name: "", city: "", country: "", starRating: 0, minRoomPrice: 0, currency: "" };
}

export const HotelHit: MessageFns<HotelHit> = {
  encode(message: HotelHit, writer: BinaryWriter = new BinaryWriter()): BinaryWriter {
    if (message.id !== "") {
      writer.uint32(10).string(message.id);
    }
    if (message.name !== "") {
      writer.uint32(18).string(message.name);
    }
    if (message.city !== "") {
      writer.uint32(26).string(message.city);
    }
    if (message.country !== "") {
      writer.uint32(34).string(message.country);
    }
    if (message.starRating !== 0) {
      writer.uint32(40).int32(message.starRating);
    }
    if (message.minRoomPrice !== 0) {
      writer.uint32(48).int64(message.minRoomPrice);
    }
    if (message.currency !== "") {
      writer.uint32(58).string(message.currency);
    }
    return writer;
  },

  decode(input: BinaryReader | Uint8Array, length?: number): HotelHit {
    const reader = input instanceof BinaryReader ? input : new BinaryReader(input);
    const end = length === undefined ? reader.len : reader.pos + length;
    const message = createBaseHotelHit();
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

          message.name = reader.string();
          continue;
        }
        case 3: {
          if (tag !== 26) {
            break;
          }

          message.city = reader.string();
          continue;
        }
        case 4: {
          if (tag !== 34) {
            break;
          }

          message.country = reader.string();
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
          if (tag !== 48) {
            break;
          }

          message.minRoomPrice = longToNumber(reader.int64());
          continue;
        }
        case 7: {
          if (tag !== 58) {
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

  fromJSON(object: any): HotelHit {
    return {
      id: isSet(object.id) ? globalThis.String(object.id) : "",
      name: isSet(object.name) ? globalThis.String(object.name) : "",
      city: isSet(object.city) ? globalThis.String(object.city) : "",
      country: isSet(object.country) ? globalThis.String(object.country) : "",
      starRating: isSet(object.starRating)
        ? globalThis.Number(object.starRating)
        : isSet(object.star_rating)
        ? globalThis.Number(object.star_rating)
        : 0,
      minRoomPrice: isSet(object.minRoomPrice)
        ? globalThis.Number(object.minRoomPrice)
        : isSet(object.min_room_price)
        ? globalThis.Number(object.min_room_price)
        : 0,
      currency: isSet(object.currency) ? globalThis.String(object.currency) : "",
    };
  },

  toJSON(message: HotelHit): unknown {
    const obj: any = {};
    if (message.id !== "") {
      obj.id = message.id;
    }
    if (message.name !== "") {
      obj.name = message.name;
    }
    if (message.city !== "") {
      obj.city = message.city;
    }
    if (message.country !== "") {
      obj.country = message.country;
    }
    if (message.starRating !== 0) {
      obj.starRating = Math.round(message.starRating);
    }
    if (message.minRoomPrice !== 0) {
      obj.minRoomPrice = Math.round(message.minRoomPrice);
    }
    if (message.currency !== "") {
      obj.currency = message.currency;
    }
    return obj;
  },

  create(base?: DeepPartial<HotelHit>): HotelHit {
    return HotelHit.fromPartial(base ?? {});
  },
  fromPartial(object: DeepPartial<HotelHit>): HotelHit {
    const message = createBaseHotelHit();
    message.id = object.id ?? "";
    message.name = object.name ?? "";
    message.city = object.city ?? "";
    message.country = object.country ?? "";
    message.starRating = object.starRating ?? 0;
    message.minRoomPrice = object.minRoomPrice ?? 0;
    message.currency = object.currency ?? "";
    return message;
  },
};

function createBaseSearchRequest(): SearchRequest {
  return { query: "", kind: 0, pageSize: 0 };
}

export const SearchRequest: MessageFns<SearchRequest> = {
  encode(message: SearchRequest, writer: BinaryWriter = new BinaryWriter()): BinaryWriter {
    if (message.query !== "") {
      writer.uint32(10).string(message.query);
    }
    if (message.kind !== 0) {
      writer.uint32(16).int32(message.kind);
    }
    if (message.pageSize !== 0) {
      writer.uint32(24).int32(message.pageSize);
    }
    return writer;
  },

  decode(input: BinaryReader | Uint8Array, length?: number): SearchRequest {
    const reader = input instanceof BinaryReader ? input : new BinaryReader(input);
    const end = length === undefined ? reader.len : reader.pos + length;
    const message = createBaseSearchRequest();
    while (reader.pos < end) {
      const tag = reader.uint32();
      switch (tag >>> 3) {
        case 1: {
          if (tag !== 10) {
            break;
          }

          message.query = reader.string();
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

  fromJSON(object: any): SearchRequest {
    return {
      query: isSet(object.query) ? globalThis.String(object.query) : "",
      kind: isSet(object.kind) ? searchKindFromJSON(object.kind) : 0,
      pageSize: isSet(object.pageSize)
        ? globalThis.Number(object.pageSize)
        : isSet(object.page_size)
        ? globalThis.Number(object.page_size)
        : 0,
    };
  },

  toJSON(message: SearchRequest): unknown {
    const obj: any = {};
    if (message.query !== "") {
      obj.query = message.query;
    }
    if (message.kind !== 0) {
      obj.kind = searchKindToJSON(message.kind);
    }
    if (message.pageSize !== 0) {
      obj.pageSize = Math.round(message.pageSize);
    }
    return obj;
  },

  create(base?: DeepPartial<SearchRequest>): SearchRequest {
    return SearchRequest.fromPartial(base ?? {});
  },
  fromPartial(object: DeepPartial<SearchRequest>): SearchRequest {
    const message = createBaseSearchRequest();
    message.query = object.query ?? "";
    message.kind = object.kind ?? 0;
    message.pageSize = object.pageSize ?? 0;
    return message;
  },
};

function createBaseSearchResponse(): SearchResponse {
  return { flights: [], hotels: [], flightTotal: 0, hotelTotal: 0 };
}

export const SearchResponse: MessageFns<SearchResponse> = {
  encode(message: SearchResponse, writer: BinaryWriter = new BinaryWriter()): BinaryWriter {
    for (const v of message.flights) {
      FlightHit.encode(v!, writer.uint32(10).fork()).join();
    }
    for (const v of message.hotels) {
      HotelHit.encode(v!, writer.uint32(18).fork()).join();
    }
    if (message.flightTotal !== 0) {
      writer.uint32(24).int32(message.flightTotal);
    }
    if (message.hotelTotal !== 0) {
      writer.uint32(32).int32(message.hotelTotal);
    }
    return writer;
  },

  decode(input: BinaryReader | Uint8Array, length?: number): SearchResponse {
    const reader = input instanceof BinaryReader ? input : new BinaryReader(input);
    const end = length === undefined ? reader.len : reader.pos + length;
    const message = createBaseSearchResponse();
    while (reader.pos < end) {
      const tag = reader.uint32();
      switch (tag >>> 3) {
        case 1: {
          if (tag !== 10) {
            break;
          }

          message.flights.push(FlightHit.decode(reader, reader.uint32()));
          continue;
        }
        case 2: {
          if (tag !== 18) {
            break;
          }

          message.hotels.push(HotelHit.decode(reader, reader.uint32()));
          continue;
        }
        case 3: {
          if (tag !== 24) {
            break;
          }

          message.flightTotal = reader.int32();
          continue;
        }
        case 4: {
          if (tag !== 32) {
            break;
          }

          message.hotelTotal = reader.int32();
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

  fromJSON(object: any): SearchResponse {
    return {
      flights: globalThis.Array.isArray(object?.flights) ? object.flights.map((e: any) => FlightHit.fromJSON(e)) : [],
      hotels: globalThis.Array.isArray(object?.hotels) ? object.hotels.map((e: any) => HotelHit.fromJSON(e)) : [],
      flightTotal: isSet(object.flightTotal)
        ? globalThis.Number(object.flightTotal)
        : isSet(object.flight_total)
        ? globalThis.Number(object.flight_total)
        : 0,
      hotelTotal: isSet(object.hotelTotal)
        ? globalThis.Number(object.hotelTotal)
        : isSet(object.hotel_total)
        ? globalThis.Number(object.hotel_total)
        : 0,
    };
  },

  toJSON(message: SearchResponse): unknown {
    const obj: any = {};
    if (message.flights?.length) {
      obj.flights = message.flights.map((e) => FlightHit.toJSON(e));
    }
    if (message.hotels?.length) {
      obj.hotels = message.hotels.map((e) => HotelHit.toJSON(e));
    }
    if (message.flightTotal !== 0) {
      obj.flightTotal = Math.round(message.flightTotal);
    }
    if (message.hotelTotal !== 0) {
      obj.hotelTotal = Math.round(message.hotelTotal);
    }
    return obj;
  },

  create(base?: DeepPartial<SearchResponse>): SearchResponse {
    return SearchResponse.fromPartial(base ?? {});
  },
  fromPartial(object: DeepPartial<SearchResponse>): SearchResponse {
    const message = createBaseSearchResponse();
    message.flights = object.flights?.map((e) => FlightHit.fromPartial(e)) || [];
    message.hotels = object.hotels?.map((e) => HotelHit.fromPartial(e)) || [];
    message.flightTotal = object.flightTotal ?? 0;
    message.hotelTotal = object.hotelTotal ?? 0;
    return message;
  },
};

function createBaseRecordSearchRequest(): RecordSearchRequest {
  return { query: "", kind: 0 };
}

export const RecordSearchRequest: MessageFns<RecordSearchRequest> = {
  encode(message: RecordSearchRequest, writer: BinaryWriter = new BinaryWriter()): BinaryWriter {
    if (message.query !== "") {
      writer.uint32(10).string(message.query);
    }
    if (message.kind !== 0) {
      writer.uint32(16).int32(message.kind);
    }
    return writer;
  },

  decode(input: BinaryReader | Uint8Array, length?: number): RecordSearchRequest {
    const reader = input instanceof BinaryReader ? input : new BinaryReader(input);
    const end = length === undefined ? reader.len : reader.pos + length;
    const message = createBaseRecordSearchRequest();
    while (reader.pos < end) {
      const tag = reader.uint32();
      switch (tag >>> 3) {
        case 1: {
          if (tag !== 10) {
            break;
          }

          message.query = reader.string();
          continue;
        }
        case 2: {
          if (tag !== 16) {
            break;
          }

          message.kind = reader.int32() as any;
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

  fromJSON(object: any): RecordSearchRequest {
    return {
      query: isSet(object.query) ? globalThis.String(object.query) : "",
      kind: isSet(object.kind) ? searchKindFromJSON(object.kind) : 0,
    };
  },

  toJSON(message: RecordSearchRequest): unknown {
    const obj: any = {};
    if (message.query !== "") {
      obj.query = message.query;
    }
    if (message.kind !== 0) {
      obj.kind = searchKindToJSON(message.kind);
    }
    return obj;
  },

  create(base?: DeepPartial<RecordSearchRequest>): RecordSearchRequest {
    return RecordSearchRequest.fromPartial(base ?? {});
  },
  fromPartial(object: DeepPartial<RecordSearchRequest>): RecordSearchRequest {
    const message = createBaseRecordSearchRequest();
    message.query = object.query ?? "";
    message.kind = object.kind ?? 0;
    return message;
  },
};

function createBaseGetPopularSearchesRequest(): GetPopularSearchesRequest {
  return { limit: 0 };
}

export const GetPopularSearchesRequest: MessageFns<GetPopularSearchesRequest> = {
  encode(message: GetPopularSearchesRequest, writer: BinaryWriter = new BinaryWriter()): BinaryWriter {
    if (message.limit !== 0) {
      writer.uint32(8).int32(message.limit);
    }
    return writer;
  },

  decode(input: BinaryReader | Uint8Array, length?: number): GetPopularSearchesRequest {
    const reader = input instanceof BinaryReader ? input : new BinaryReader(input);
    const end = length === undefined ? reader.len : reader.pos + length;
    const message = createBaseGetPopularSearchesRequest();
    while (reader.pos < end) {
      const tag = reader.uint32();
      switch (tag >>> 3) {
        case 1: {
          if (tag !== 8) {
            break;
          }

          message.limit = reader.int32();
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

  fromJSON(object: any): GetPopularSearchesRequest {
    return { limit: isSet(object.limit) ? globalThis.Number(object.limit) : 0 };
  },

  toJSON(message: GetPopularSearchesRequest): unknown {
    const obj: any = {};
    if (message.limit !== 0) {
      obj.limit = Math.round(message.limit);
    }
    return obj;
  },

  create(base?: DeepPartial<GetPopularSearchesRequest>): GetPopularSearchesRequest {
    return GetPopularSearchesRequest.fromPartial(base ?? {});
  },
  fromPartial(object: DeepPartial<GetPopularSearchesRequest>): GetPopularSearchesRequest {
    const message = createBaseGetPopularSearchesRequest();
    message.limit = object.limit ?? 0;
    return message;
  },
};

function createBasePopularTerm(): PopularTerm {
  return { query: "", count: 0 };
}

export const PopularTerm: MessageFns<PopularTerm> = {
  encode(message: PopularTerm, writer: BinaryWriter = new BinaryWriter()): BinaryWriter {
    if (message.query !== "") {
      writer.uint32(10).string(message.query);
    }
    if (message.count !== 0) {
      writer.uint32(16).int32(message.count);
    }
    return writer;
  },

  decode(input: BinaryReader | Uint8Array, length?: number): PopularTerm {
    const reader = input instanceof BinaryReader ? input : new BinaryReader(input);
    const end = length === undefined ? reader.len : reader.pos + length;
    const message = createBasePopularTerm();
    while (reader.pos < end) {
      const tag = reader.uint32();
      switch (tag >>> 3) {
        case 1: {
          if (tag !== 10) {
            break;
          }

          message.query = reader.string();
          continue;
        }
        case 2: {
          if (tag !== 16) {
            break;
          }

          message.count = reader.int32();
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

  fromJSON(object: any): PopularTerm {
    return {
      query: isSet(object.query) ? globalThis.String(object.query) : "",
      count: isSet(object.count) ? globalThis.Number(object.count) : 0,
    };
  },

  toJSON(message: PopularTerm): unknown {
    const obj: any = {};
    if (message.query !== "") {
      obj.query = message.query;
    }
    if (message.count !== 0) {
      obj.count = Math.round(message.count);
    }
    return obj;
  },

  create(base?: DeepPartial<PopularTerm>): PopularTerm {
    return PopularTerm.fromPartial(base ?? {});
  },
  fromPartial(object: DeepPartial<PopularTerm>): PopularTerm {
    const message = createBasePopularTerm();
    message.query = object.query ?? "";
    message.count = object.count ?? 0;
    return message;
  },
};

function createBasePopularSearchesResponse(): PopularSearchesResponse {
  return { terms: [] };
}

export const PopularSearchesResponse: MessageFns<PopularSearchesResponse> = {
  encode(message: PopularSearchesResponse, writer: BinaryWriter = new BinaryWriter()): BinaryWriter {
    for (const v of message.terms) {
      PopularTerm.encode(v!, writer.uint32(10).fork()).join();
    }
    return writer;
  },

  decode(input: BinaryReader | Uint8Array, length?: number): PopularSearchesResponse {
    const reader = input instanceof BinaryReader ? input : new BinaryReader(input);
    const end = length === undefined ? reader.len : reader.pos + length;
    const message = createBasePopularSearchesResponse();
    while (reader.pos < end) {
      const tag = reader.uint32();
      switch (tag >>> 3) {
        case 1: {
          if (tag !== 10) {
            break;
          }

          message.terms.push(PopularTerm.decode(reader, reader.uint32()));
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

  fromJSON(object: any): PopularSearchesResponse {
    return {
      terms: globalThis.Array.isArray(object?.terms) ? object.terms.map((e: any) => PopularTerm.fromJSON(e)) : [],
    };
  },

  toJSON(message: PopularSearchesResponse): unknown {
    const obj: any = {};
    if (message.terms?.length) {
      obj.terms = message.terms.map((e) => PopularTerm.toJSON(e));
    }
    return obj;
  },

  create(base?: DeepPartial<PopularSearchesResponse>): PopularSearchesResponse {
    return PopularSearchesResponse.fromPartial(base ?? {});
  },
  fromPartial(object: DeepPartial<PopularSearchesResponse>): PopularSearchesResponse {
    const message = createBasePopularSearchesResponse();
    message.terms = object.terms?.map((e) => PopularTerm.fromPartial(e)) || [];
    return message;
  },
};

function createBaseGetUserHistoryRequest(): GetUserHistoryRequest {
  return { limit: 0 };
}

export const GetUserHistoryRequest: MessageFns<GetUserHistoryRequest> = {
  encode(message: GetUserHistoryRequest, writer: BinaryWriter = new BinaryWriter()): BinaryWriter {
    if (message.limit !== 0) {
      writer.uint32(8).int32(message.limit);
    }
    return writer;
  },

  decode(input: BinaryReader | Uint8Array, length?: number): GetUserHistoryRequest {
    const reader = input instanceof BinaryReader ? input : new BinaryReader(input);
    const end = length === undefined ? reader.len : reader.pos + length;
    const message = createBaseGetUserHistoryRequest();
    while (reader.pos < end) {
      const tag = reader.uint32();
      switch (tag >>> 3) {
        case 1: {
          if (tag !== 8) {
            break;
          }

          message.limit = reader.int32();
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

  fromJSON(object: any): GetUserHistoryRequest {
    return { limit: isSet(object.limit) ? globalThis.Number(object.limit) : 0 };
  },

  toJSON(message: GetUserHistoryRequest): unknown {
    const obj: any = {};
    if (message.limit !== 0) {
      obj.limit = Math.round(message.limit);
    }
    return obj;
  },

  create(base?: DeepPartial<GetUserHistoryRequest>): GetUserHistoryRequest {
    return GetUserHistoryRequest.fromPartial(base ?? {});
  },
  fromPartial(object: DeepPartial<GetUserHistoryRequest>): GetUserHistoryRequest {
    const message = createBaseGetUserHistoryRequest();
    message.limit = object.limit ?? 0;
    return message;
  },
};

function createBaseUserHistoryEntry(): UserHistoryEntry {
  return { query: "", kind: 0, createdAt: 0 };
}

export const UserHistoryEntry: MessageFns<UserHistoryEntry> = {
  encode(message: UserHistoryEntry, writer: BinaryWriter = new BinaryWriter()): BinaryWriter {
    if (message.query !== "") {
      writer.uint32(10).string(message.query);
    }
    if (message.kind !== 0) {
      writer.uint32(16).int32(message.kind);
    }
    if (message.createdAt !== 0) {
      writer.uint32(24).int64(message.createdAt);
    }
    return writer;
  },

  decode(input: BinaryReader | Uint8Array, length?: number): UserHistoryEntry {
    const reader = input instanceof BinaryReader ? input : new BinaryReader(input);
    const end = length === undefined ? reader.len : reader.pos + length;
    const message = createBaseUserHistoryEntry();
    while (reader.pos < end) {
      const tag = reader.uint32();
      switch (tag >>> 3) {
        case 1: {
          if (tag !== 10) {
            break;
          }

          message.query = reader.string();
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
          if (tag !== 24) {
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

  fromJSON(object: any): UserHistoryEntry {
    return {
      query: isSet(object.query) ? globalThis.String(object.query) : "",
      kind: isSet(object.kind) ? searchKindFromJSON(object.kind) : 0,
      createdAt: isSet(object.createdAt)
        ? globalThis.Number(object.createdAt)
        : isSet(object.created_at)
        ? globalThis.Number(object.created_at)
        : 0,
    };
  },

  toJSON(message: UserHistoryEntry): unknown {
    const obj: any = {};
    if (message.query !== "") {
      obj.query = message.query;
    }
    if (message.kind !== 0) {
      obj.kind = searchKindToJSON(message.kind);
    }
    if (message.createdAt !== 0) {
      obj.createdAt = Math.round(message.createdAt);
    }
    return obj;
  },

  create(base?: DeepPartial<UserHistoryEntry>): UserHistoryEntry {
    return UserHistoryEntry.fromPartial(base ?? {});
  },
  fromPartial(object: DeepPartial<UserHistoryEntry>): UserHistoryEntry {
    const message = createBaseUserHistoryEntry();
    message.query = object.query ?? "";
    message.kind = object.kind ?? 0;
    message.createdAt = object.createdAt ?? 0;
    return message;
  },
};

function createBaseUserHistoryResponse(): UserHistoryResponse {
  return { entries: [] };
}

export const UserHistoryResponse: MessageFns<UserHistoryResponse> = {
  encode(message: UserHistoryResponse, writer: BinaryWriter = new BinaryWriter()): BinaryWriter {
    for (const v of message.entries) {
      UserHistoryEntry.encode(v!, writer.uint32(10).fork()).join();
    }
    return writer;
  },

  decode(input: BinaryReader | Uint8Array, length?: number): UserHistoryResponse {
    const reader = input instanceof BinaryReader ? input : new BinaryReader(input);
    const end = length === undefined ? reader.len : reader.pos + length;
    const message = createBaseUserHistoryResponse();
    while (reader.pos < end) {
      const tag = reader.uint32();
      switch (tag >>> 3) {
        case 1: {
          if (tag !== 10) {
            break;
          }

          message.entries.push(UserHistoryEntry.decode(reader, reader.uint32()));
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

  fromJSON(object: any): UserHistoryResponse {
    return {
      entries: globalThis.Array.isArray(object?.entries)
        ? object.entries.map((e: any) => UserHistoryEntry.fromJSON(e))
        : [],
    };
  },

  toJSON(message: UserHistoryResponse): unknown {
    const obj: any = {};
    if (message.entries?.length) {
      obj.entries = message.entries.map((e) => UserHistoryEntry.toJSON(e));
    }
    return obj;
  },

  create(base?: DeepPartial<UserHistoryResponse>): UserHistoryResponse {
    return UserHistoryResponse.fromPartial(base ?? {});
  },
  fromPartial(object: DeepPartial<UserHistoryResponse>): UserHistoryResponse {
    const message = createBaseUserHistoryResponse();
    message.entries = object.entries?.map((e) => UserHistoryEntry.fromPartial(e)) || [];
    return message;
  },
};


export interface SearchService {
  Ping(request: DeepPartial<Empty>, metadata?: grpc.Metadata): Promise<PingResponse>;
  Search(request: DeepPartial<SearchRequest>, metadata?: grpc.Metadata): Promise<SearchResponse>;
  RecordSearch(request: DeepPartial<RecordSearchRequest>, metadata?: grpc.Metadata): Promise<Empty>;
  GetPopularSearches(
    request: DeepPartial<GetPopularSearchesRequest>,
    metadata?: grpc.Metadata,
  ): Promise<PopularSearchesResponse>;
  GetUserHistory(request: DeepPartial<GetUserHistoryRequest>, metadata?: grpc.Metadata): Promise<UserHistoryResponse>;
}

export class SearchServiceClientImpl implements SearchService {
  private readonly rpc: Rpc;

  constructor(rpc: Rpc) {
    this.rpc = rpc;
    this.Ping = this.Ping.bind(this);
    this.Search = this.Search.bind(this);
    this.RecordSearch = this.RecordSearch.bind(this);
    this.GetPopularSearches = this.GetPopularSearches.bind(this);
    this.GetUserHistory = this.GetUserHistory.bind(this);
  }

  Ping(request: DeepPartial<Empty>, metadata?: grpc.Metadata): Promise<PingResponse> {
    return this.rpc.unary(SearchServicePingDesc, Empty.fromPartial(request), metadata);
  }

  Search(request: DeepPartial<SearchRequest>, metadata?: grpc.Metadata): Promise<SearchResponse> {
    return this.rpc.unary(SearchServiceSearchDesc, SearchRequest.fromPartial(request), metadata);
  }

  RecordSearch(request: DeepPartial<RecordSearchRequest>, metadata?: grpc.Metadata): Promise<Empty> {
    return this.rpc.unary(SearchServiceRecordSearchDesc, RecordSearchRequest.fromPartial(request), metadata);
  }

  GetPopularSearches(
    request: DeepPartial<GetPopularSearchesRequest>,
    metadata?: grpc.Metadata,
  ): Promise<PopularSearchesResponse> {
    return this.rpc.unary(
      SearchServiceGetPopularSearchesDesc,
      GetPopularSearchesRequest.fromPartial(request),
      metadata,
    );
  }

  GetUserHistory(request: DeepPartial<GetUserHistoryRequest>, metadata?: grpc.Metadata): Promise<UserHistoryResponse> {
    return this.rpc.unary(SearchServiceGetUserHistoryDesc, GetUserHistoryRequest.fromPartial(request), metadata);
  }
}

export const SearchServiceDesc = { serviceName: "travelohi.search.SearchService" };

export const SearchServicePingDesc: UnaryMethodDefinitionish = {
  methodName: "Ping",
  service: SearchServiceDesc,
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

export const SearchServiceSearchDesc: UnaryMethodDefinitionish = {
  methodName: "Search",
  service: SearchServiceDesc,
  requestStream: false,
  responseStream: false,
  requestType: {
    serializeBinary() {
      return SearchRequest.encode(this).finish();
    },
  } as any,
  responseType: {
    deserializeBinary(data: Uint8Array) {
      const value = SearchResponse.decode(data);
      return {
        ...value,
        toObject() {
          return value;
        },
      };
    },
  } as any,
};

export const SearchServiceRecordSearchDesc: UnaryMethodDefinitionish = {
  methodName: "RecordSearch",
  service: SearchServiceDesc,
  requestStream: false,
  responseStream: false,
  requestType: {
    serializeBinary() {
      return RecordSearchRequest.encode(this).finish();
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

export const SearchServiceGetPopularSearchesDesc: UnaryMethodDefinitionish = {
  methodName: "GetPopularSearches",
  service: SearchServiceDesc,
  requestStream: false,
  responseStream: false,
  requestType: {
    serializeBinary() {
      return GetPopularSearchesRequest.encode(this).finish();
    },
  } as any,
  responseType: {
    deserializeBinary(data: Uint8Array) {
      const value = PopularSearchesResponse.decode(data);
      return {
        ...value,
        toObject() {
          return value;
        },
      };
    },
  } as any,
};

export const SearchServiceGetUserHistoryDesc: UnaryMethodDefinitionish = {
  methodName: "GetUserHistory",
  service: SearchServiceDesc,
  requestStream: false,
  responseStream: false,
  requestType: {
    serializeBinary() {
      return GetUserHistoryRequest.encode(this).finish();
    },
  } as any,
  responseType: {
    deserializeBinary(data: Uint8Array) {
      const value = UserHistoryResponse.decode(data);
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
