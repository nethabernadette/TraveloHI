

import { BinaryReader, BinaryWriter } from "@bufbuild/protobuf/wire";
import { grpc } from "@improbable-eng/grpc-web";
import { BrowserHeaders } from "browser-headers";
import { Empty } from "./common";

export const protobufPackage = "travelohi.flight";

export enum SeatClass {
  SEAT_CLASS_UNSPECIFIED = 0,
  ECONOMY = 1,
  BUSINESS = 2,
  FIRST = 3,
  UNRECOGNIZED = -1,
}

export function seatClassFromJSON(object: any): SeatClass {
  switch (object) {
    case 0:
    case "SEAT_CLASS_UNSPECIFIED":
      return SeatClass.SEAT_CLASS_UNSPECIFIED;
    case 1:
    case "ECONOMY":
      return SeatClass.ECONOMY;
    case 2:
    case "BUSINESS":
      return SeatClass.BUSINESS;
    case 3:
    case "FIRST":
      return SeatClass.FIRST;
    case -1:
    case "UNRECOGNIZED":
    default:
      return SeatClass.UNRECOGNIZED;
  }
}

export function seatClassToJSON(object: SeatClass): string {
  switch (object) {
    case SeatClass.SEAT_CLASS_UNSPECIFIED:
      return "SEAT_CLASS_UNSPECIFIED";
    case SeatClass.ECONOMY:
      return "ECONOMY";
    case SeatClass.BUSINESS:
      return "BUSINESS";
    case SeatClass.FIRST:
      return "FIRST";
    case SeatClass.UNRECOGNIZED:
    default:
      return "UNRECOGNIZED";
  }
}

export enum FlightSort {
  FLIGHT_SORT_UNSPECIFIED = 0,
  PRICE_ASC = 1,
  PRICE_DESC = 2,
  DURATION_ASC = 3,
  DURATION_DESC = 4,
  TRANSITS_ASC = 5,
  DEPART_ASC = 6,
  UNRECOGNIZED = -1,
}

export function flightSortFromJSON(object: any): FlightSort {
  switch (object) {
    case 0:
    case "FLIGHT_SORT_UNSPECIFIED":
      return FlightSort.FLIGHT_SORT_UNSPECIFIED;
    case 1:
    case "PRICE_ASC":
      return FlightSort.PRICE_ASC;
    case 2:
    case "PRICE_DESC":
      return FlightSort.PRICE_DESC;
    case 3:
    case "DURATION_ASC":
      return FlightSort.DURATION_ASC;
    case 4:
    case "DURATION_DESC":
      return FlightSort.DURATION_DESC;
    case 5:
    case "TRANSITS_ASC":
      return FlightSort.TRANSITS_ASC;
    case 6:
    case "DEPART_ASC":
      return FlightSort.DEPART_ASC;
    case -1:
    case "UNRECOGNIZED":
    default:
      return FlightSort.UNRECOGNIZED;
  }
}

export function flightSortToJSON(object: FlightSort): string {
  switch (object) {
    case FlightSort.FLIGHT_SORT_UNSPECIFIED:
      return "FLIGHT_SORT_UNSPECIFIED";
    case FlightSort.PRICE_ASC:
      return "PRICE_ASC";
    case FlightSort.PRICE_DESC:
      return "PRICE_DESC";
    case FlightSort.DURATION_ASC:
      return "DURATION_ASC";
    case FlightSort.DURATION_DESC:
      return "DURATION_DESC";
    case FlightSort.TRANSITS_ASC:
      return "TRANSITS_ASC";
    case FlightSort.DEPART_ASC:
      return "DEPART_ASC";
    case FlightSort.UNRECOGNIZED:
    default:
      return "UNRECOGNIZED";
  }
}

export interface InsertAirlineRequest {
   
  code: string;
  name: string;
   
  logoUrl: string;


  logoData: Uint8Array;
  logoContentType: string;
}

export interface PingResponse {
  message: string;
}

export interface Airline {
  id: string;
   
  code: string;
  name: string;
  logoUrl: string;
}

export interface Airport {
  id: string;
   
  code: string;
  name: string;
  city: string;
  country: string;
}

export interface Flight {
  id: string;
  airline?: Airline | undefined;
  flightNumber: string;
  origin?: Airport | undefined;
  destination?:
    | Airport
    | undefined;
   
  departureAt: number;
   
  arrivalAt: number;
  transitCount: number;
   
  basePrice: number;
  currency: string;
  totalSeats: number;
  availableSeats: number;
}

export interface Seat {
  id: string;
  flightId: string;
  row: number;
   
  col: string;
  class: SeatClass;
   
  priceAddon: number;
  isTaken: boolean;
}

export interface SeatMap {
  flightId: string;
  rows: number;
  cols: string[];
  seats: Seat[];
}

export interface LuggageOption {
  id: string;
  flightId: string;
  weightKg: number;
  price: number;
  currency: string;
}

export interface PopularDestination {
  airport?: Airport | undefined;
  rank: number;
}

export interface SearchRequest {
  originCode: string;
  destinationCode: string;
   
  departureDate: string;
   
  maxTransits: number;
   
  minPrice: number;
   
  maxPrice: number;
  sort: FlightSort;
  page: number;
  pageSize: number;
}

export interface SearchResponse {
  flights: Flight[];
  page: number;
  pageSize: number;
  total: number;
}

export interface GetFlightRequest {
  id: string;
}

export interface GetSeatMapRequest {
  flightId: string;
}

export interface GetLuggageOptionsRequest {
  flightId: string;
}

export interface GetPopularDestinationsRequest {
  limit: number;
}

export interface ListAirlinesResponse {
  airlines: Airline[];
}

export interface ListAirportsResponse {
  airports: Airport[];
}

export interface LuggageOptionsResponse {
  options: LuggageOption[];
}

export interface PopularDestinationsResponse {
  destinations: PopularDestination[];
}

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

function createBaseAirline(): Airline {
  return { id: "", code: "", name: "", logoUrl: "" };
}

export const Airline: MessageFns<Airline> = {
  encode(message: Airline, writer: BinaryWriter = new BinaryWriter()): BinaryWriter {
    if (message.id !== "") {
      writer.uint32(10).string(message.id);
    }
    if (message.code !== "") {
      writer.uint32(18).string(message.code);
    }
    if (message.name !== "") {
      writer.uint32(26).string(message.name);
    }
    if (message.logoUrl !== "") {
      writer.uint32(34).string(message.logoUrl);
    }
    return writer;
  },

  decode(input: BinaryReader | Uint8Array, length?: number): Airline {
    const reader = input instanceof BinaryReader ? input : new BinaryReader(input);
    const end = length === undefined ? reader.len : reader.pos + length;
    const message = createBaseAirline();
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

          message.code = reader.string();
          continue;
        }
        case 3: {
          if (tag !== 26) {
            break;
          }

          message.name = reader.string();
          continue;
        }
        case 4: {
          if (tag !== 34) {
            break;
          }

          message.logoUrl = reader.string();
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

  fromJSON(object: any): Airline {
    return {
      id: isSet(object.id) ? globalThis.String(object.id) : "",
      code: isSet(object.code) ? globalThis.String(object.code) : "",
      name: isSet(object.name) ? globalThis.String(object.name) : "",
      logoUrl: isSet(object.logoUrl)
        ? globalThis.String(object.logoUrl)
        : isSet(object.logo_url)
        ? globalThis.String(object.logo_url)
        : "",
    };
  },

  toJSON(message: Airline): unknown {
    const obj: any = {};
    if (message.id !== "") {
      obj.id = message.id;
    }
    if (message.code !== "") {
      obj.code = message.code;
    }
    if (message.name !== "") {
      obj.name = message.name;
    }
    if (message.logoUrl !== "") {
      obj.logoUrl = message.logoUrl;
    }
    return obj;
  },

  create(base?: DeepPartial<Airline>): Airline {
    return Airline.fromPartial(base ?? {});
  },
  fromPartial(object: DeepPartial<Airline>): Airline {
    const message = createBaseAirline();
    message.id = object.id ?? "";
    message.code = object.code ?? "";
    message.name = object.name ?? "";
    message.logoUrl = object.logoUrl ?? "";
    return message;
  },
};

function createBaseAirport(): Airport {
  return { id: "", code: "", name: "", city: "", country: "" };
}

export const Airport: MessageFns<Airport> = {
  encode(message: Airport, writer: BinaryWriter = new BinaryWriter()): BinaryWriter {
    if (message.id !== "") {
      writer.uint32(10).string(message.id);
    }
    if (message.code !== "") {
      writer.uint32(18).string(message.code);
    }
    if (message.name !== "") {
      writer.uint32(26).string(message.name);
    }
    if (message.city !== "") {
      writer.uint32(34).string(message.city);
    }
    if (message.country !== "") {
      writer.uint32(42).string(message.country);
    }
    return writer;
  },

  decode(input: BinaryReader | Uint8Array, length?: number): Airport {
    const reader = input instanceof BinaryReader ? input : new BinaryReader(input);
    const end = length === undefined ? reader.len : reader.pos + length;
    const message = createBaseAirport();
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

          message.code = reader.string();
          continue;
        }
        case 3: {
          if (tag !== 26) {
            break;
          }

          message.name = reader.string();
          continue;
        }
        case 4: {
          if (tag !== 34) {
            break;
          }

          message.city = reader.string();
          continue;
        }
        case 5: {
          if (tag !== 42) {
            break;
          }

          message.country = reader.string();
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

  fromJSON(object: any): Airport {
    return {
      id: isSet(object.id) ? globalThis.String(object.id) : "",
      code: isSet(object.code) ? globalThis.String(object.code) : "",
      name: isSet(object.name) ? globalThis.String(object.name) : "",
      city: isSet(object.city) ? globalThis.String(object.city) : "",
      country: isSet(object.country) ? globalThis.String(object.country) : "",
    };
  },

  toJSON(message: Airport): unknown {
    const obj: any = {};
    if (message.id !== "") {
      obj.id = message.id;
    }
    if (message.code !== "") {
      obj.code = message.code;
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
    return obj;
  },

  create(base?: DeepPartial<Airport>): Airport {
    return Airport.fromPartial(base ?? {});
  },
  fromPartial(object: DeepPartial<Airport>): Airport {
    const message = createBaseAirport();
    message.id = object.id ?? "";
    message.code = object.code ?? "";
    message.name = object.name ?? "";
    message.city = object.city ?? "";
    message.country = object.country ?? "";
    return message;
  },
};

function createBaseFlight(): Flight {
  return {
    id: "",
    airline: undefined,
    flightNumber: "",
    origin: undefined,
    destination: undefined,
    departureAt: 0,
    arrivalAt: 0,
    transitCount: 0,
    basePrice: 0,
    currency: "",
    totalSeats: 0,
    availableSeats: 0,
  };
}

export const Flight: MessageFns<Flight> = {
  encode(message: Flight, writer: BinaryWriter = new BinaryWriter()): BinaryWriter {
    if (message.id !== "") {
      writer.uint32(10).string(message.id);
    }
    if (message.airline !== undefined) {
      Airline.encode(message.airline, writer.uint32(18).fork()).join();
    }
    if (message.flightNumber !== "") {
      writer.uint32(26).string(message.flightNumber);
    }
    if (message.origin !== undefined) {
      Airport.encode(message.origin, writer.uint32(34).fork()).join();
    }
    if (message.destination !== undefined) {
      Airport.encode(message.destination, writer.uint32(42).fork()).join();
    }
    if (message.departureAt !== 0) {
      writer.uint32(48).int64(message.departureAt);
    }
    if (message.arrivalAt !== 0) {
      writer.uint32(56).int64(message.arrivalAt);
    }
    if (message.transitCount !== 0) {
      writer.uint32(64).int32(message.transitCount);
    }
    if (message.basePrice !== 0) {
      writer.uint32(72).int64(message.basePrice);
    }
    if (message.currency !== "") {
      writer.uint32(82).string(message.currency);
    }
    if (message.totalSeats !== 0) {
      writer.uint32(88).int32(message.totalSeats);
    }
    if (message.availableSeats !== 0) {
      writer.uint32(96).int32(message.availableSeats);
    }
    return writer;
  },

  decode(input: BinaryReader | Uint8Array, length?: number): Flight {
    const reader = input instanceof BinaryReader ? input : new BinaryReader(input);
    const end = length === undefined ? reader.len : reader.pos + length;
    const message = createBaseFlight();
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

          message.airline = Airline.decode(reader, reader.uint32());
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

          message.origin = Airport.decode(reader, reader.uint32());
          continue;
        }
        case 5: {
          if (tag !== 42) {
            break;
          }

          message.destination = Airport.decode(reader, reader.uint32());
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

          message.arrivalAt = longToNumber(reader.int64());
          continue;
        }
        case 8: {
          if (tag !== 64) {
            break;
          }

          message.transitCount = reader.int32();
          continue;
        }
        case 9: {
          if (tag !== 72) {
            break;
          }

          message.basePrice = longToNumber(reader.int64());
          continue;
        }
        case 10: {
          if (tag !== 82) {
            break;
          }

          message.currency = reader.string();
          continue;
        }
        case 11: {
          if (tag !== 88) {
            break;
          }

          message.totalSeats = reader.int32();
          continue;
        }
        case 12: {
          if (tag !== 96) {
            break;
          }

          message.availableSeats = reader.int32();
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

  fromJSON(object: any): Flight {
    return {
      id: isSet(object.id) ? globalThis.String(object.id) : "",
      airline: isSet(object.airline) ? Airline.fromJSON(object.airline) : undefined,
      flightNumber: isSet(object.flightNumber)
        ? globalThis.String(object.flightNumber)
        : isSet(object.flight_number)
        ? globalThis.String(object.flight_number)
        : "",
      origin: isSet(object.origin) ? Airport.fromJSON(object.origin) : undefined,
      destination: isSet(object.destination) ? Airport.fromJSON(object.destination) : undefined,
      departureAt: isSet(object.departureAt)
        ? globalThis.Number(object.departureAt)
        : isSet(object.departure_at)
        ? globalThis.Number(object.departure_at)
        : 0,
      arrivalAt: isSet(object.arrivalAt)
        ? globalThis.Number(object.arrivalAt)
        : isSet(object.arrival_at)
        ? globalThis.Number(object.arrival_at)
        : 0,
      transitCount: isSet(object.transitCount)
        ? globalThis.Number(object.transitCount)
        : isSet(object.transit_count)
        ? globalThis.Number(object.transit_count)
        : 0,
      basePrice: isSet(object.basePrice)
        ? globalThis.Number(object.basePrice)
        : isSet(object.base_price)
        ? globalThis.Number(object.base_price)
        : 0,
      currency: isSet(object.currency) ? globalThis.String(object.currency) : "",
      totalSeats: isSet(object.totalSeats)
        ? globalThis.Number(object.totalSeats)
        : isSet(object.total_seats)
        ? globalThis.Number(object.total_seats)
        : 0,
      availableSeats: isSet(object.availableSeats)
        ? globalThis.Number(object.availableSeats)
        : isSet(object.available_seats)
        ? globalThis.Number(object.available_seats)
        : 0,
    };
  },

  toJSON(message: Flight): unknown {
    const obj: any = {};
    if (message.id !== "") {
      obj.id = message.id;
    }
    if (message.airline !== undefined) {
      obj.airline = Airline.toJSON(message.airline);
    }
    if (message.flightNumber !== "") {
      obj.flightNumber = message.flightNumber;
    }
    if (message.origin !== undefined) {
      obj.origin = Airport.toJSON(message.origin);
    }
    if (message.destination !== undefined) {
      obj.destination = Airport.toJSON(message.destination);
    }
    if (message.departureAt !== 0) {
      obj.departureAt = Math.round(message.departureAt);
    }
    if (message.arrivalAt !== 0) {
      obj.arrivalAt = Math.round(message.arrivalAt);
    }
    if (message.transitCount !== 0) {
      obj.transitCount = Math.round(message.transitCount);
    }
    if (message.basePrice !== 0) {
      obj.basePrice = Math.round(message.basePrice);
    }
    if (message.currency !== "") {
      obj.currency = message.currency;
    }
    if (message.totalSeats !== 0) {
      obj.totalSeats = Math.round(message.totalSeats);
    }
    if (message.availableSeats !== 0) {
      obj.availableSeats = Math.round(message.availableSeats);
    }
    return obj;
  },

  create(base?: DeepPartial<Flight>): Flight {
    return Flight.fromPartial(base ?? {});
  },
  fromPartial(object: DeepPartial<Flight>): Flight {
    const message = createBaseFlight();
    message.id = object.id ?? "";
    message.airline = (object.airline !== undefined && object.airline !== null)
      ? Airline.fromPartial(object.airline)
      : undefined;
    message.flightNumber = object.flightNumber ?? "";
    message.origin = (object.origin !== undefined && object.origin !== null)
      ? Airport.fromPartial(object.origin)
      : undefined;
    message.destination = (object.destination !== undefined && object.destination !== null)
      ? Airport.fromPartial(object.destination)
      : undefined;
    message.departureAt = object.departureAt ?? 0;
    message.arrivalAt = object.arrivalAt ?? 0;
    message.transitCount = object.transitCount ?? 0;
    message.basePrice = object.basePrice ?? 0;
    message.currency = object.currency ?? "";
    message.totalSeats = object.totalSeats ?? 0;
    message.availableSeats = object.availableSeats ?? 0;
    return message;
  },
};

function createBaseSeat(): Seat {
  return { id: "", flightId: "", row: 0, col: "", class: 0, priceAddon: 0, isTaken: false };
}

export const Seat: MessageFns<Seat> = {
  encode(message: Seat, writer: BinaryWriter = new BinaryWriter()): BinaryWriter {
    if (message.id !== "") {
      writer.uint32(10).string(message.id);
    }
    if (message.flightId !== "") {
      writer.uint32(18).string(message.flightId);
    }
    if (message.row !== 0) {
      writer.uint32(24).int32(message.row);
    }
    if (message.col !== "") {
      writer.uint32(34).string(message.col);
    }
    if (message.class !== 0) {
      writer.uint32(40).int32(message.class);
    }
    if (message.priceAddon !== 0) {
      writer.uint32(48).int64(message.priceAddon);
    }
    if (message.isTaken !== false) {
      writer.uint32(56).bool(message.isTaken);
    }
    return writer;
  },

  decode(input: BinaryReader | Uint8Array, length?: number): Seat {
    const reader = input instanceof BinaryReader ? input : new BinaryReader(input);
    const end = length === undefined ? reader.len : reader.pos + length;
    const message = createBaseSeat();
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

          message.flightId = reader.string();
          continue;
        }
        case 3: {
          if (tag !== 24) {
            break;
          }

          message.row = reader.int32();
          continue;
        }
        case 4: {
          if (tag !== 34) {
            break;
          }

          message.col = reader.string();
          continue;
        }
        case 5: {
          if (tag !== 40) {
            break;
          }

          message.class = reader.int32() as any;
          continue;
        }
        case 6: {
          if (tag !== 48) {
            break;
          }

          message.priceAddon = longToNumber(reader.int64());
          continue;
        }
        case 7: {
          if (tag !== 56) {
            break;
          }

          message.isTaken = reader.bool();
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

  fromJSON(object: any): Seat {
    return {
      id: isSet(object.id) ? globalThis.String(object.id) : "",
      flightId: isSet(object.flightId)
        ? globalThis.String(object.flightId)
        : isSet(object.flight_id)
        ? globalThis.String(object.flight_id)
        : "",
      row: isSet(object.row) ? globalThis.Number(object.row) : 0,
      col: isSet(object.col) ? globalThis.String(object.col) : "",
      class: isSet(object.class) ? seatClassFromJSON(object.class) : 0,
      priceAddon: isSet(object.priceAddon)
        ? globalThis.Number(object.priceAddon)
        : isSet(object.price_addon)
        ? globalThis.Number(object.price_addon)
        : 0,
      isTaken: isSet(object.isTaken)
        ? globalThis.Boolean(object.isTaken)
        : isSet(object.is_taken)
        ? globalThis.Boolean(object.is_taken)
        : false,
    };
  },

  toJSON(message: Seat): unknown {
    const obj: any = {};
    if (message.id !== "") {
      obj.id = message.id;
    }
    if (message.flightId !== "") {
      obj.flightId = message.flightId;
    }
    if (message.row !== 0) {
      obj.row = Math.round(message.row);
    }
    if (message.col !== "") {
      obj.col = message.col;
    }
    if (message.class !== 0) {
      obj.class = seatClassToJSON(message.class);
    }
    if (message.priceAddon !== 0) {
      obj.priceAddon = Math.round(message.priceAddon);
    }
    if (message.isTaken !== false) {
      obj.isTaken = message.isTaken;
    }
    return obj;
  },

  create(base?: DeepPartial<Seat>): Seat {
    return Seat.fromPartial(base ?? {});
  },
  fromPartial(object: DeepPartial<Seat>): Seat {
    const message = createBaseSeat();
    message.id = object.id ?? "";
    message.flightId = object.flightId ?? "";
    message.row = object.row ?? 0;
    message.col = object.col ?? "";
    message.class = object.class ?? 0;
    message.priceAddon = object.priceAddon ?? 0;
    message.isTaken = object.isTaken ?? false;
    return message;
  },
};

function createBaseSeatMap(): SeatMap {
  return { flightId: "", rows: 0, cols: [], seats: [] };
}

export const SeatMap: MessageFns<SeatMap> = {
  encode(message: SeatMap, writer: BinaryWriter = new BinaryWriter()): BinaryWriter {
    if (message.flightId !== "") {
      writer.uint32(10).string(message.flightId);
    }
    if (message.rows !== 0) {
      writer.uint32(16).int32(message.rows);
    }
    for (const v of message.cols) {
      writer.uint32(26).string(v!);
    }
    for (const v of message.seats) {
      Seat.encode(v!, writer.uint32(34).fork()).join();
    }
    return writer;
  },

  decode(input: BinaryReader | Uint8Array, length?: number): SeatMap {
    const reader = input instanceof BinaryReader ? input : new BinaryReader(input);
    const end = length === undefined ? reader.len : reader.pos + length;
    const message = createBaseSeatMap();
    while (reader.pos < end) {
      const tag = reader.uint32();
      switch (tag >>> 3) {
        case 1: {
          if (tag !== 10) {
            break;
          }

          message.flightId = reader.string();
          continue;
        }
        case 2: {
          if (tag !== 16) {
            break;
          }

          message.rows = reader.int32();
          continue;
        }
        case 3: {
          if (tag !== 26) {
            break;
          }

          message.cols.push(reader.string());
          continue;
        }
        case 4: {
          if (tag !== 34) {
            break;
          }

          message.seats.push(Seat.decode(reader, reader.uint32()));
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

  fromJSON(object: any): SeatMap {
    return {
      flightId: isSet(object.flightId)
        ? globalThis.String(object.flightId)
        : isSet(object.flight_id)
        ? globalThis.String(object.flight_id)
        : "",
      rows: isSet(object.rows) ? globalThis.Number(object.rows) : 0,
      cols: globalThis.Array.isArray(object?.cols) ? object.cols.map((e: any) => globalThis.String(e)) : [],
      seats: globalThis.Array.isArray(object?.seats) ? object.seats.map((e: any) => Seat.fromJSON(e)) : [],
    };
  },

  toJSON(message: SeatMap): unknown {
    const obj: any = {};
    if (message.flightId !== "") {
      obj.flightId = message.flightId;
    }
    if (message.rows !== 0) {
      obj.rows = Math.round(message.rows);
    }
    if (message.cols?.length) {
      obj.cols = message.cols;
    }
    if (message.seats?.length) {
      obj.seats = message.seats.map((e) => Seat.toJSON(e));
    }
    return obj;
  },

  create(base?: DeepPartial<SeatMap>): SeatMap {
    return SeatMap.fromPartial(base ?? {});
  },
  fromPartial(object: DeepPartial<SeatMap>): SeatMap {
    const message = createBaseSeatMap();
    message.flightId = object.flightId ?? "";
    message.rows = object.rows ?? 0;
    message.cols = object.cols?.map((e) => e) || [];
    message.seats = object.seats?.map((e) => Seat.fromPartial(e)) || [];
    return message;
  },
};

function createBaseLuggageOption(): LuggageOption {
  return { id: "", flightId: "", weightKg: 0, price: 0, currency: "" };
}

export const LuggageOption: MessageFns<LuggageOption> = {
  encode(message: LuggageOption, writer: BinaryWriter = new BinaryWriter()): BinaryWriter {
    if (message.id !== "") {
      writer.uint32(10).string(message.id);
    }
    if (message.flightId !== "") {
      writer.uint32(18).string(message.flightId);
    }
    if (message.weightKg !== 0) {
      writer.uint32(24).int32(message.weightKg);
    }
    if (message.price !== 0) {
      writer.uint32(32).int64(message.price);
    }
    if (message.currency !== "") {
      writer.uint32(42).string(message.currency);
    }
    return writer;
  },

  decode(input: BinaryReader | Uint8Array, length?: number): LuggageOption {
    const reader = input instanceof BinaryReader ? input : new BinaryReader(input);
    const end = length === undefined ? reader.len : reader.pos + length;
    const message = createBaseLuggageOption();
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

          message.flightId = reader.string();
          continue;
        }
        case 3: {
          if (tag !== 24) {
            break;
          }

          message.weightKg = reader.int32();
          continue;
        }
        case 4: {
          if (tag !== 32) {
            break;
          }

          message.price = longToNumber(reader.int64());
          continue;
        }
        case 5: {
          if (tag !== 42) {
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

  fromJSON(object: any): LuggageOption {
    return {
      id: isSet(object.id) ? globalThis.String(object.id) : "",
      flightId: isSet(object.flightId)
        ? globalThis.String(object.flightId)
        : isSet(object.flight_id)
        ? globalThis.String(object.flight_id)
        : "",
      weightKg: isSet(object.weightKg)
        ? globalThis.Number(object.weightKg)
        : isSet(object.weight_kg)
        ? globalThis.Number(object.weight_kg)
        : 0,
      price: isSet(object.price) ? globalThis.Number(object.price) : 0,
      currency: isSet(object.currency) ? globalThis.String(object.currency) : "",
    };
  },

  toJSON(message: LuggageOption): unknown {
    const obj: any = {};
    if (message.id !== "") {
      obj.id = message.id;
    }
    if (message.flightId !== "") {
      obj.flightId = message.flightId;
    }
    if (message.weightKg !== 0) {
      obj.weightKg = Math.round(message.weightKg);
    }
    if (message.price !== 0) {
      obj.price = Math.round(message.price);
    }
    if (message.currency !== "") {
      obj.currency = message.currency;
    }
    return obj;
  },

  create(base?: DeepPartial<LuggageOption>): LuggageOption {
    return LuggageOption.fromPartial(base ?? {});
  },
  fromPartial(object: DeepPartial<LuggageOption>): LuggageOption {
    const message = createBaseLuggageOption();
    message.id = object.id ?? "";
    message.flightId = object.flightId ?? "";
    message.weightKg = object.weightKg ?? 0;
    message.price = object.price ?? 0;
    message.currency = object.currency ?? "";
    return message;
  },
};

function createBasePopularDestination(): PopularDestination {
  return { airport: undefined, rank: 0 };
}

export const PopularDestination: MessageFns<PopularDestination> = {
  encode(message: PopularDestination, writer: BinaryWriter = new BinaryWriter()): BinaryWriter {
    if (message.airport !== undefined) {
      Airport.encode(message.airport, writer.uint32(10).fork()).join();
    }
    if (message.rank !== 0) {
      writer.uint32(16).int32(message.rank);
    }
    return writer;
  },

  decode(input: BinaryReader | Uint8Array, length?: number): PopularDestination {
    const reader = input instanceof BinaryReader ? input : new BinaryReader(input);
    const end = length === undefined ? reader.len : reader.pos + length;
    const message = createBasePopularDestination();
    while (reader.pos < end) {
      const tag = reader.uint32();
      switch (tag >>> 3) {
        case 1: {
          if (tag !== 10) {
            break;
          }

          message.airport = Airport.decode(reader, reader.uint32());
          continue;
        }
        case 2: {
          if (tag !== 16) {
            break;
          }

          message.rank = reader.int32();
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

  fromJSON(object: any): PopularDestination {
    return {
      airport: isSet(object.airport) ? Airport.fromJSON(object.airport) : undefined,
      rank: isSet(object.rank) ? globalThis.Number(object.rank) : 0,
    };
  },

  toJSON(message: PopularDestination): unknown {
    const obj: any = {};
    if (message.airport !== undefined) {
      obj.airport = Airport.toJSON(message.airport);
    }
    if (message.rank !== 0) {
      obj.rank = Math.round(message.rank);
    }
    return obj;
  },

  create(base?: DeepPartial<PopularDestination>): PopularDestination {
    return PopularDestination.fromPartial(base ?? {});
  },
  fromPartial(object: DeepPartial<PopularDestination>): PopularDestination {
    const message = createBasePopularDestination();
    message.airport = (object.airport !== undefined && object.airport !== null)
      ? Airport.fromPartial(object.airport)
      : undefined;
    message.rank = object.rank ?? 0;
    return message;
  },
};

function createBaseSearchRequest(): SearchRequest {
  return {
    originCode: "",
    destinationCode: "",
    departureDate: "",
    maxTransits: 0,
    minPrice: 0,
    maxPrice: 0,
    sort: 0,
    page: 0,
    pageSize: 0,
  };
}

export const SearchRequest: MessageFns<SearchRequest> = {
  encode(message: SearchRequest, writer: BinaryWriter = new BinaryWriter()): BinaryWriter {
    if (message.originCode !== "") {
      writer.uint32(10).string(message.originCode);
    }
    if (message.destinationCode !== "") {
      writer.uint32(18).string(message.destinationCode);
    }
    if (message.departureDate !== "") {
      writer.uint32(26).string(message.departureDate);
    }
    if (message.maxTransits !== 0) {
      writer.uint32(32).int32(message.maxTransits);
    }
    if (message.minPrice !== 0) {
      writer.uint32(40).int64(message.minPrice);
    }
    if (message.maxPrice !== 0) {
      writer.uint32(48).int64(message.maxPrice);
    }
    if (message.sort !== 0) {
      writer.uint32(56).int32(message.sort);
    }
    if (message.page !== 0) {
      writer.uint32(64).int32(message.page);
    }
    if (message.pageSize !== 0) {
      writer.uint32(72).int32(message.pageSize);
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

          message.originCode = reader.string();
          continue;
        }
        case 2: {
          if (tag !== 18) {
            break;
          }

          message.destinationCode = reader.string();
          continue;
        }
        case 3: {
          if (tag !== 26) {
            break;
          }

          message.departureDate = reader.string();
          continue;
        }
        case 4: {
          if (tag !== 32) {
            break;
          }

          message.maxTransits = reader.int32();
          continue;
        }
        case 5: {
          if (tag !== 40) {
            break;
          }

          message.minPrice = longToNumber(reader.int64());
          continue;
        }
        case 6: {
          if (tag !== 48) {
            break;
          }

          message.maxPrice = longToNumber(reader.int64());
          continue;
        }
        case 7: {
          if (tag !== 56) {
            break;
          }

          message.sort = reader.int32() as any;
          continue;
        }
        case 8: {
          if (tag !== 64) {
            break;
          }

          message.page = reader.int32();
          continue;
        }
        case 9: {
          if (tag !== 72) {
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
      departureDate: isSet(object.departureDate)
        ? globalThis.String(object.departureDate)
        : isSet(object.departure_date)
        ? globalThis.String(object.departure_date)
        : "",
      maxTransits: isSet(object.maxTransits)
        ? globalThis.Number(object.maxTransits)
        : isSet(object.max_transits)
        ? globalThis.Number(object.max_transits)
        : 0,
      minPrice: isSet(object.minPrice)
        ? globalThis.Number(object.minPrice)
        : isSet(object.min_price)
        ? globalThis.Number(object.min_price)
        : 0,
      maxPrice: isSet(object.maxPrice)
        ? globalThis.Number(object.maxPrice)
        : isSet(object.max_price)
        ? globalThis.Number(object.max_price)
        : 0,
      sort: isSet(object.sort) ? flightSortFromJSON(object.sort) : 0,
      page: isSet(object.page) ? globalThis.Number(object.page) : 0,
      pageSize: isSet(object.pageSize)
        ? globalThis.Number(object.pageSize)
        : isSet(object.page_size)
        ? globalThis.Number(object.page_size)
        : 0,
    };
  },

  toJSON(message: SearchRequest): unknown {
    const obj: any = {};
    if (message.originCode !== "") {
      obj.originCode = message.originCode;
    }
    if (message.destinationCode !== "") {
      obj.destinationCode = message.destinationCode;
    }
    if (message.departureDate !== "") {
      obj.departureDate = message.departureDate;
    }
    if (message.maxTransits !== 0) {
      obj.maxTransits = Math.round(message.maxTransits);
    }
    if (message.minPrice !== 0) {
      obj.minPrice = Math.round(message.minPrice);
    }
    if (message.maxPrice !== 0) {
      obj.maxPrice = Math.round(message.maxPrice);
    }
    if (message.sort !== 0) {
      obj.sort = flightSortToJSON(message.sort);
    }
    if (message.page !== 0) {
      obj.page = Math.round(message.page);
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
    message.originCode = object.originCode ?? "";
    message.destinationCode = object.destinationCode ?? "";
    message.departureDate = object.departureDate ?? "";
    message.maxTransits = object.maxTransits ?? 0;
    message.minPrice = object.minPrice ?? 0;
    message.maxPrice = object.maxPrice ?? 0;
    message.sort = object.sort ?? 0;
    message.page = object.page ?? 0;
    message.pageSize = object.pageSize ?? 0;
    return message;
  },
};

function createBaseSearchResponse(): SearchResponse {
  return { flights: [], page: 0, pageSize: 0, total: 0 };
}

export const SearchResponse: MessageFns<SearchResponse> = {
  encode(message: SearchResponse, writer: BinaryWriter = new BinaryWriter()): BinaryWriter {
    for (const v of message.flights) {
      Flight.encode(v!, writer.uint32(10).fork()).join();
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

          message.flights.push(Flight.decode(reader, reader.uint32()));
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

  fromJSON(object: any): SearchResponse {
    return {
      flights: globalThis.Array.isArray(object?.flights) ? object.flights.map((e: any) => Flight.fromJSON(e)) : [],
      page: isSet(object.page) ? globalThis.Number(object.page) : 0,
      pageSize: isSet(object.pageSize)
        ? globalThis.Number(object.pageSize)
        : isSet(object.page_size)
        ? globalThis.Number(object.page_size)
        : 0,
      total: isSet(object.total) ? globalThis.Number(object.total) : 0,
    };
  },

  toJSON(message: SearchResponse): unknown {
    const obj: any = {};
    if (message.flights?.length) {
      obj.flights = message.flights.map((e) => Flight.toJSON(e));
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

  create(base?: DeepPartial<SearchResponse>): SearchResponse {
    return SearchResponse.fromPartial(base ?? {});
  },
  fromPartial(object: DeepPartial<SearchResponse>): SearchResponse {
    const message = createBaseSearchResponse();
    message.flights = object.flights?.map((e) => Flight.fromPartial(e)) || [];
    message.page = object.page ?? 0;
    message.pageSize = object.pageSize ?? 0;
    message.total = object.total ?? 0;
    return message;
  },
};

function createBaseGetFlightRequest(): GetFlightRequest {
  return { id: "" };
}

export const GetFlightRequest: MessageFns<GetFlightRequest> = {
  encode(message: GetFlightRequest, writer: BinaryWriter = new BinaryWriter()): BinaryWriter {
    if (message.id !== "") {
      writer.uint32(10).string(message.id);
    }
    return writer;
  },

  decode(input: BinaryReader | Uint8Array, length?: number): GetFlightRequest {
    const reader = input instanceof BinaryReader ? input : new BinaryReader(input);
    const end = length === undefined ? reader.len : reader.pos + length;
    const message = createBaseGetFlightRequest();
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

  fromJSON(object: any): GetFlightRequest {
    return { id: isSet(object.id) ? globalThis.String(object.id) : "" };
  },

  toJSON(message: GetFlightRequest): unknown {
    const obj: any = {};
    if (message.id !== "") {
      obj.id = message.id;
    }
    return obj;
  },

  create(base?: DeepPartial<GetFlightRequest>): GetFlightRequest {
    return GetFlightRequest.fromPartial(base ?? {});
  },
  fromPartial(object: DeepPartial<GetFlightRequest>): GetFlightRequest {
    const message = createBaseGetFlightRequest();
    message.id = object.id ?? "";
    return message;
  },
};

function createBaseGetSeatMapRequest(): GetSeatMapRequest {
  return { flightId: "" };
}

export const GetSeatMapRequest: MessageFns<GetSeatMapRequest> = {
  encode(message: GetSeatMapRequest, writer: BinaryWriter = new BinaryWriter()): BinaryWriter {
    if (message.flightId !== "") {
      writer.uint32(10).string(message.flightId);
    }
    return writer;
  },

  decode(input: BinaryReader | Uint8Array, length?: number): GetSeatMapRequest {
    const reader = input instanceof BinaryReader ? input : new BinaryReader(input);
    const end = length === undefined ? reader.len : reader.pos + length;
    const message = createBaseGetSeatMapRequest();
    while (reader.pos < end) {
      const tag = reader.uint32();
      switch (tag >>> 3) {
        case 1: {
          if (tag !== 10) {
            break;
          }

          message.flightId = reader.string();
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

  fromJSON(object: any): GetSeatMapRequest {
    return {
      flightId: isSet(object.flightId)
        ? globalThis.String(object.flightId)
        : isSet(object.flight_id)
        ? globalThis.String(object.flight_id)
        : "",
    };
  },

  toJSON(message: GetSeatMapRequest): unknown {
    const obj: any = {};
    if (message.flightId !== "") {
      obj.flightId = message.flightId;
    }
    return obj;
  },

  create(base?: DeepPartial<GetSeatMapRequest>): GetSeatMapRequest {
    return GetSeatMapRequest.fromPartial(base ?? {});
  },
  fromPartial(object: DeepPartial<GetSeatMapRequest>): GetSeatMapRequest {
    const message = createBaseGetSeatMapRequest();
    message.flightId = object.flightId ?? "";
    return message;
  },
};

function createBaseGetLuggageOptionsRequest(): GetLuggageOptionsRequest {
  return { flightId: "" };
}

export const GetLuggageOptionsRequest: MessageFns<GetLuggageOptionsRequest> = {
  encode(message: GetLuggageOptionsRequest, writer: BinaryWriter = new BinaryWriter()): BinaryWriter {
    if (message.flightId !== "") {
      writer.uint32(10).string(message.flightId);
    }
    return writer;
  },

  decode(input: BinaryReader | Uint8Array, length?: number): GetLuggageOptionsRequest {
    const reader = input instanceof BinaryReader ? input : new BinaryReader(input);
    const end = length === undefined ? reader.len : reader.pos + length;
    const message = createBaseGetLuggageOptionsRequest();
    while (reader.pos < end) {
      const tag = reader.uint32();
      switch (tag >>> 3) {
        case 1: {
          if (tag !== 10) {
            break;
          }

          message.flightId = reader.string();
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

  fromJSON(object: any): GetLuggageOptionsRequest {
    return {
      flightId: isSet(object.flightId)
        ? globalThis.String(object.flightId)
        : isSet(object.flight_id)
        ? globalThis.String(object.flight_id)
        : "",
    };
  },

  toJSON(message: GetLuggageOptionsRequest): unknown {
    const obj: any = {};
    if (message.flightId !== "") {
      obj.flightId = message.flightId;
    }
    return obj;
  },

  create(base?: DeepPartial<GetLuggageOptionsRequest>): GetLuggageOptionsRequest {
    return GetLuggageOptionsRequest.fromPartial(base ?? {});
  },
  fromPartial(object: DeepPartial<GetLuggageOptionsRequest>): GetLuggageOptionsRequest {
    const message = createBaseGetLuggageOptionsRequest();
    message.flightId = object.flightId ?? "";
    return message;
  },
};

function createBaseGetPopularDestinationsRequest(): GetPopularDestinationsRequest {
  return { limit: 0 };
}

export const GetPopularDestinationsRequest: MessageFns<GetPopularDestinationsRequest> = {
  encode(message: GetPopularDestinationsRequest, writer: BinaryWriter = new BinaryWriter()): BinaryWriter {
    if (message.limit !== 0) {
      writer.uint32(8).int32(message.limit);
    }
    return writer;
  },

  decode(input: BinaryReader | Uint8Array, length?: number): GetPopularDestinationsRequest {
    const reader = input instanceof BinaryReader ? input : new BinaryReader(input);
    const end = length === undefined ? reader.len : reader.pos + length;
    const message = createBaseGetPopularDestinationsRequest();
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

  fromJSON(object: any): GetPopularDestinationsRequest {
    return { limit: isSet(object.limit) ? globalThis.Number(object.limit) : 0 };
  },

  toJSON(message: GetPopularDestinationsRequest): unknown {
    const obj: any = {};
    if (message.limit !== 0) {
      obj.limit = Math.round(message.limit);
    }
    return obj;
  },

  create(base?: DeepPartial<GetPopularDestinationsRequest>): GetPopularDestinationsRequest {
    return GetPopularDestinationsRequest.fromPartial(base ?? {});
  },
  fromPartial(object: DeepPartial<GetPopularDestinationsRequest>): GetPopularDestinationsRequest {
    const message = createBaseGetPopularDestinationsRequest();
    message.limit = object.limit ?? 0;
    return message;
  },
};

function createBaseListAirlinesResponse(): ListAirlinesResponse {
  return { airlines: [] };
}

export const ListAirlinesResponse: MessageFns<ListAirlinesResponse> = {
  encode(message: ListAirlinesResponse, writer: BinaryWriter = new BinaryWriter()): BinaryWriter {
    for (const v of message.airlines) {
      Airline.encode(v!, writer.uint32(10).fork()).join();
    }
    return writer;
  },

  decode(input: BinaryReader | Uint8Array, length?: number): ListAirlinesResponse {
    const reader = input instanceof BinaryReader ? input : new BinaryReader(input);
    const end = length === undefined ? reader.len : reader.pos + length;
    const message = createBaseListAirlinesResponse();
    while (reader.pos < end) {
      const tag = reader.uint32();
      switch (tag >>> 3) {
        case 1: {
          if (tag !== 10) {
            break;
          }

          message.airlines.push(Airline.decode(reader, reader.uint32()));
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

  fromJSON(object: any): ListAirlinesResponse {
    return {
      airlines: globalThis.Array.isArray(object?.airlines) ? object.airlines.map((e: any) => Airline.fromJSON(e)) : [],
    };
  },

  toJSON(message: ListAirlinesResponse): unknown {
    const obj: any = {};
    if (message.airlines?.length) {
      obj.airlines = message.airlines.map((e) => Airline.toJSON(e));
    }
    return obj;
  },

  create(base?: DeepPartial<ListAirlinesResponse>): ListAirlinesResponse {
    return ListAirlinesResponse.fromPartial(base ?? {});
  },
  fromPartial(object: DeepPartial<ListAirlinesResponse>): ListAirlinesResponse {
    const message = createBaseListAirlinesResponse();
    message.airlines = object.airlines?.map((e) => Airline.fromPartial(e)) || [];
    return message;
  },
};

function createBaseListAirportsResponse(): ListAirportsResponse {
  return { airports: [] };
}

export const ListAirportsResponse: MessageFns<ListAirportsResponse> = {
  encode(message: ListAirportsResponse, writer: BinaryWriter = new BinaryWriter()): BinaryWriter {
    for (const v of message.airports) {
      Airport.encode(v!, writer.uint32(10).fork()).join();
    }
    return writer;
  },

  decode(input: BinaryReader | Uint8Array, length?: number): ListAirportsResponse {
    const reader = input instanceof BinaryReader ? input : new BinaryReader(input);
    const end = length === undefined ? reader.len : reader.pos + length;
    const message = createBaseListAirportsResponse();
    while (reader.pos < end) {
      const tag = reader.uint32();
      switch (tag >>> 3) {
        case 1: {
          if (tag !== 10) {
            break;
          }

          message.airports.push(Airport.decode(reader, reader.uint32()));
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

  fromJSON(object: any): ListAirportsResponse {
    return {
      airports: globalThis.Array.isArray(object?.airports) ? object.airports.map((e: any) => Airport.fromJSON(e)) : [],
    };
  },

  toJSON(message: ListAirportsResponse): unknown {
    const obj: any = {};
    if (message.airports?.length) {
      obj.airports = message.airports.map((e) => Airport.toJSON(e));
    }
    return obj;
  },

  create(base?: DeepPartial<ListAirportsResponse>): ListAirportsResponse {
    return ListAirportsResponse.fromPartial(base ?? {});
  },
  fromPartial(object: DeepPartial<ListAirportsResponse>): ListAirportsResponse {
    const message = createBaseListAirportsResponse();
    message.airports = object.airports?.map((e) => Airport.fromPartial(e)) || [];
    return message;
  },
};

function createBaseLuggageOptionsResponse(): LuggageOptionsResponse {
  return { options: [] };
}

export const LuggageOptionsResponse: MessageFns<LuggageOptionsResponse> = {
  encode(message: LuggageOptionsResponse, writer: BinaryWriter = new BinaryWriter()): BinaryWriter {
    for (const v of message.options) {
      LuggageOption.encode(v!, writer.uint32(10).fork()).join();
    }
    return writer;
  },

  decode(input: BinaryReader | Uint8Array, length?: number): LuggageOptionsResponse {
    const reader = input instanceof BinaryReader ? input : new BinaryReader(input);
    const end = length === undefined ? reader.len : reader.pos + length;
    const message = createBaseLuggageOptionsResponse();
    while (reader.pos < end) {
      const tag = reader.uint32();
      switch (tag >>> 3) {
        case 1: {
          if (tag !== 10) {
            break;
          }

          message.options.push(LuggageOption.decode(reader, reader.uint32()));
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

  fromJSON(object: any): LuggageOptionsResponse {
    return {
      options: globalThis.Array.isArray(object?.options)
        ? object.options.map((e: any) => LuggageOption.fromJSON(e))
        : [],
    };
  },

  toJSON(message: LuggageOptionsResponse): unknown {
    const obj: any = {};
    if (message.options?.length) {
      obj.options = message.options.map((e) => LuggageOption.toJSON(e));
    }
    return obj;
  },

  create(base?: DeepPartial<LuggageOptionsResponse>): LuggageOptionsResponse {
    return LuggageOptionsResponse.fromPartial(base ?? {});
  },
  fromPartial(object: DeepPartial<LuggageOptionsResponse>): LuggageOptionsResponse {
    const message = createBaseLuggageOptionsResponse();
    message.options = object.options?.map((e) => LuggageOption.fromPartial(e)) || [];
    return message;
  },
};

function createBasePopularDestinationsResponse(): PopularDestinationsResponse {
  return { destinations: [] };
}

export const PopularDestinationsResponse: MessageFns<PopularDestinationsResponse> = {
  encode(message: PopularDestinationsResponse, writer: BinaryWriter = new BinaryWriter()): BinaryWriter {
    for (const v of message.destinations) {
      PopularDestination.encode(v!, writer.uint32(10).fork()).join();
    }
    return writer;
  },

  decode(input: BinaryReader | Uint8Array, length?: number): PopularDestinationsResponse {
    const reader = input instanceof BinaryReader ? input : new BinaryReader(input);
    const end = length === undefined ? reader.len : reader.pos + length;
    const message = createBasePopularDestinationsResponse();
    while (reader.pos < end) {
      const tag = reader.uint32();
      switch (tag >>> 3) {
        case 1: {
          if (tag !== 10) {
            break;
          }

          message.destinations.push(PopularDestination.decode(reader, reader.uint32()));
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

  fromJSON(object: any): PopularDestinationsResponse {
    return {
      destinations: globalThis.Array.isArray(object?.destinations)
        ? object.destinations.map((e: any) => PopularDestination.fromJSON(e))
        : [],
    };
  },

  toJSON(message: PopularDestinationsResponse): unknown {
    const obj: any = {};
    if (message.destinations?.length) {
      obj.destinations = message.destinations.map((e) => PopularDestination.toJSON(e));
    }
    return obj;
  },

  create(base?: DeepPartial<PopularDestinationsResponse>): PopularDestinationsResponse {
    return PopularDestinationsResponse.fromPartial(base ?? {});
  },
  fromPartial(object: DeepPartial<PopularDestinationsResponse>): PopularDestinationsResponse {
    const message = createBasePopularDestinationsResponse();
    message.destinations = object.destinations?.map((e) => PopularDestination.fromPartial(e)) || [];
    return message;
  },
};

export interface FlightService {
  Ping(request: DeepPartial<Empty>, metadata?: grpc.Metadata): Promise<PingResponse>;
  Search(request: DeepPartial<SearchRequest>, metadata?: grpc.Metadata): Promise<SearchResponse>;
  GetFlight(request: DeepPartial<GetFlightRequest>, metadata?: grpc.Metadata): Promise<Flight>;
  GetSeatMap(request: DeepPartial<GetSeatMapRequest>, metadata?: grpc.Metadata): Promise<SeatMap>;
  ListAirlines(request: DeepPartial<Empty>, metadata?: grpc.Metadata): Promise<ListAirlinesResponse>;
  ListAirports(request: DeepPartial<Empty>, metadata?: grpc.Metadata): Promise<ListAirportsResponse>;
  GetLuggageOptions(
    request: DeepPartial<GetLuggageOptionsRequest>,
    metadata?: grpc.Metadata,
  ): Promise<LuggageOptionsResponse>;
  GetPopularDestinations(
    request: DeepPartial<GetPopularDestinationsRequest>,
    metadata?: grpc.Metadata,
  ): Promise<PopularDestinationsResponse>;
   
  InsertAirline(request: DeepPartial<InsertAirlineRequest>, metadata?: grpc.Metadata): Promise<Airline>;
}

export class FlightServiceClientImpl implements FlightService {
  private readonly rpc: Rpc;

  constructor(rpc: Rpc) {
    this.rpc = rpc;
    this.Ping = this.Ping.bind(this);
    this.Search = this.Search.bind(this);
    this.GetFlight = this.GetFlight.bind(this);
    this.GetSeatMap = this.GetSeatMap.bind(this);
    this.ListAirlines = this.ListAirlines.bind(this);
    this.ListAirports = this.ListAirports.bind(this);
    this.GetLuggageOptions = this.GetLuggageOptions.bind(this);
    this.GetPopularDestinations = this.GetPopularDestinations.bind(this);
    this.InsertAirline = this.InsertAirline.bind(this);
  }

  Ping(request: DeepPartial<Empty>, metadata?: grpc.Metadata): Promise<PingResponse> {
    return this.rpc.unary(FlightServicePingDesc, Empty.fromPartial(request), metadata);
  }

  Search(request: DeepPartial<SearchRequest>, metadata?: grpc.Metadata): Promise<SearchResponse> {
    return this.rpc.unary(FlightServiceSearchDesc, SearchRequest.fromPartial(request), metadata);
  }

  GetFlight(request: DeepPartial<GetFlightRequest>, metadata?: grpc.Metadata): Promise<Flight> {
    return this.rpc.unary(FlightServiceGetFlightDesc, GetFlightRequest.fromPartial(request), metadata);
  }

  GetSeatMap(request: DeepPartial<GetSeatMapRequest>, metadata?: grpc.Metadata): Promise<SeatMap> {
    return this.rpc.unary(FlightServiceGetSeatMapDesc, GetSeatMapRequest.fromPartial(request), metadata);
  }

  ListAirlines(request: DeepPartial<Empty>, metadata?: grpc.Metadata): Promise<ListAirlinesResponse> {
    return this.rpc.unary(FlightServiceListAirlinesDesc, Empty.fromPartial(request), metadata);
  }

  ListAirports(request: DeepPartial<Empty>, metadata?: grpc.Metadata): Promise<ListAirportsResponse> {
    return this.rpc.unary(FlightServiceListAirportsDesc, Empty.fromPartial(request), metadata);
  }

  GetLuggageOptions(
    request: DeepPartial<GetLuggageOptionsRequest>,
    metadata?: grpc.Metadata,
  ): Promise<LuggageOptionsResponse> {
    return this.rpc.unary(FlightServiceGetLuggageOptionsDesc, GetLuggageOptionsRequest.fromPartial(request), metadata);
  }

  GetPopularDestinations(
    request: DeepPartial<GetPopularDestinationsRequest>,
    metadata?: grpc.Metadata,
  ): Promise<PopularDestinationsResponse> {
    return this.rpc.unary(
      FlightServiceGetPopularDestinationsDesc,
      GetPopularDestinationsRequest.fromPartial(request),
      metadata,
    );
  }

  InsertAirline(request: DeepPartial<InsertAirlineRequest>, metadata?: grpc.Metadata): Promise<Airline> {
    return this.rpc.unary(FlightServiceInsertAirlineDesc, InsertAirlineRequest.fromPartial(request), metadata);
  }
}

export const FlightServiceDesc = { serviceName: "travelohi.flight.FlightService" };

export const FlightServicePingDesc: UnaryMethodDefinitionish = {
  methodName: "Ping",
  service: FlightServiceDesc,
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

export const FlightServiceSearchDesc: UnaryMethodDefinitionish = {
  methodName: "Search",
  service: FlightServiceDesc,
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

export const FlightServiceGetFlightDesc: UnaryMethodDefinitionish = {
  methodName: "GetFlight",
  service: FlightServiceDesc,
  requestStream: false,
  responseStream: false,
  requestType: {
    serializeBinary() {
      return GetFlightRequest.encode(this).finish();
    },
  } as any,
  responseType: {
    deserializeBinary(data: Uint8Array) {
      const value = Flight.decode(data);
      return {
        ...value,
        toObject() {
          return value;
        },
      };
    },
  } as any,
};

export const FlightServiceGetSeatMapDesc: UnaryMethodDefinitionish = {
  methodName: "GetSeatMap",
  service: FlightServiceDesc,
  requestStream: false,
  responseStream: false,
  requestType: {
    serializeBinary() {
      return GetSeatMapRequest.encode(this).finish();
    },
  } as any,
  responseType: {
    deserializeBinary(data: Uint8Array) {
      const value = SeatMap.decode(data);
      return {
        ...value,
        toObject() {
          return value;
        },
      };
    },
  } as any,
};

export const FlightServiceListAirlinesDesc: UnaryMethodDefinitionish = {
  methodName: "ListAirlines",
  service: FlightServiceDesc,
  requestStream: false,
  responseStream: false,
  requestType: {
    serializeBinary() {
      return Empty.encode(this).finish();
    },
  } as any,
  responseType: {
    deserializeBinary(data: Uint8Array) {
      const value = ListAirlinesResponse.decode(data);
      return {
        ...value,
        toObject() {
          return value;
        },
      };
    },
  } as any,
};

export const FlightServiceListAirportsDesc: UnaryMethodDefinitionish = {
  methodName: "ListAirports",
  service: FlightServiceDesc,
  requestStream: false,
  responseStream: false,
  requestType: {
    serializeBinary() {
      return Empty.encode(this).finish();
    },
  } as any,
  responseType: {
    deserializeBinary(data: Uint8Array) {
      const value = ListAirportsResponse.decode(data);
      return {
        ...value,
        toObject() {
          return value;
        },
      };
    },
  } as any,
};

export const FlightServiceGetLuggageOptionsDesc: UnaryMethodDefinitionish = {
  methodName: "GetLuggageOptions",
  service: FlightServiceDesc,
  requestStream: false,
  responseStream: false,
  requestType: {
    serializeBinary() {
      return GetLuggageOptionsRequest.encode(this).finish();
    },
  } as any,
  responseType: {
    deserializeBinary(data: Uint8Array) {
      const value = LuggageOptionsResponse.decode(data);
      return {
        ...value,
        toObject() {
          return value;
        },
      };
    },
  } as any,
};

export const FlightServiceGetPopularDestinationsDesc: UnaryMethodDefinitionish = {
  methodName: "GetPopularDestinations",
  service: FlightServiceDesc,
  requestStream: false,
  responseStream: false,
  requestType: {
    serializeBinary() {
      return GetPopularDestinationsRequest.encode(this).finish();
    },
  } as any,
  responseType: {
    deserializeBinary(data: Uint8Array) {
      const value = PopularDestinationsResponse.decode(data);
      return {
        ...value,
        toObject() {
          return value;
        },
      };
    },
  } as any,
};

export const FlightServiceInsertAirlineDesc: UnaryMethodDefinitionish = {
  methodName: "InsertAirline",
  service: FlightServiceDesc,
  requestStream: false,
  responseStream: false,
  requestType: {
    serializeBinary() {
      return InsertAirlineRequest.encode(this).finish();
    },
  } as any,
  responseType: {
    deserializeBinary(data: Uint8Array) {
      const value = Airline.decode(data);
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
