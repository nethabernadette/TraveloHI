

import { BinaryReader, BinaryWriter } from "@bufbuild/protobuf/wire";
import { grpc } from "@improbable-eng/grpc-web";
import { BrowserHeaders } from "browser-headers";
import { Empty } from "./common";

export const protobufPackage = "travelohi.hotel";

export enum HotelSort {
  HOTEL_SORT_UNSPECIFIED = 0,
  RATING_DESC = 1,
  PRICE_ASC = 2,
  PRICE_DESC = 3,


  ROOMS_DESC = 4,


  REVIEWS_DESC = 5,
  UNRECOGNIZED = -1,
}

export function hotelSortFromJSON(object: any): HotelSort {
  switch (object) {
    case 0:
    case "HOTEL_SORT_UNSPECIFIED":
      return HotelSort.HOTEL_SORT_UNSPECIFIED;
    case 1:
    case "RATING_DESC":
      return HotelSort.RATING_DESC;
    case 2:
    case "PRICE_ASC":
      return HotelSort.PRICE_ASC;
    case 3:
    case "PRICE_DESC":
      return HotelSort.PRICE_DESC;
    case 4:
    case "ROOMS_DESC":
      return HotelSort.ROOMS_DESC;
    case 5:
    case "REVIEWS_DESC":
      return HotelSort.REVIEWS_DESC;
    case -1:
    case "UNRECOGNIZED":
    default:
      return HotelSort.UNRECOGNIZED;
  }
}

export function hotelSortToJSON(object: HotelSort): string {
  switch (object) {
    case HotelSort.HOTEL_SORT_UNSPECIFIED:
      return "HOTEL_SORT_UNSPECIFIED";
    case HotelSort.RATING_DESC:
      return "RATING_DESC";
    case HotelSort.PRICE_ASC:
      return "PRICE_ASC";
    case HotelSort.PRICE_DESC:
      return "PRICE_DESC";
    case HotelSort.ROOMS_DESC:
      return "ROOMS_DESC";
    case HotelSort.REVIEWS_DESC:
      return "REVIEWS_DESC";
    case HotelSort.UNRECOGNIZED:
    default:
      return "UNRECOGNIZED";
  }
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

export interface PingResponse {
  message: string;
}

export interface Facility {
  id: string;
  name: string;
  icon: string;
}

export interface Hotel {
  id: string;
  name: string;
  city: string;
  country: string;
  description: string;
  starRating: number;
  images: string[];
  facilities: Facility[];
   
  avgCleanliness: number;
  avgComfort: number;
  avgLocation: number;
  avgService: number;
  reviewCount: number;


  address: string;
}

export interface RoomType {
  id: string;
  hotelId: string;
  name: string;
  capacity: number;
   
  basePrice: number;
  currency: string;
  totalRooms: number;


  roomFacilities: string[];
}

export interface Review {
  id: string;
  hotelId: string;
   
  userId: string;


  authorLabel: string;
  anonymous: boolean;
  ratingCleanliness: number;
  ratingComfort: number;
  ratingLocation: number;
  ratingService: number;
  comment: string;
   
  createdAt: number;


  authorAvatarUrl: string;
   
  orderItemId: string;
}

export interface Availability {
  roomTypeId: string;
   
  date: string;
  availableCount: number;
}

export interface SearchRequest {


  city: string;
  minStars: number;
  sort: HotelSort;
  page: number;
  pageSize: number;


  facilityIds: string[];
}

export interface SearchResponse {
  hotels: Hotel[];
  page: number;
  pageSize: number;
  total: number;
}

export interface GetHotelRequest {
  id: string;
}

export interface GetRoomsRequest {
  hotelId: string;
}

export interface GetReviewsRequest {
  hotelId: string;
  page: number;
  pageSize: number;
}

export interface GetAvailabilityRequest {
  hotelId: string;
   
  from: string;
   
  to: string;
}

export interface GetPopularHotelsRequest {
  limit: number;
}

export interface ListFacilitiesResponse {
  facilities: Facility[];
}

export interface RoomsResponse {
  rooms: RoomType[];
}

export interface ReviewsResponse {
  reviews: Review[];
  page: number;
  pageSize: number;
  total: number;
}

export interface AvailabilityResponse {
  availabilities: Availability[];
}

export interface PopularHotelsResponse {
  hotels: Hotel[];
}

export interface SubmitReviewRequest {


  hotelId: string;
  anonymous: boolean;
  ratingCleanliness: number;
  ratingComfort: number;
  ratingLocation: number;
  ratingService: number;
  comment: string;


  orderId: string;
  orderItemId: string;
}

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

function createBaseFacility(): Facility {
  return { id: "", name: "", icon: "" };
}

export const Facility: MessageFns<Facility> = {
  encode(message: Facility, writer: BinaryWriter = new BinaryWriter()): BinaryWriter {
    if (message.id !== "") {
      writer.uint32(10).string(message.id);
    }
    if (message.name !== "") {
      writer.uint32(18).string(message.name);
    }
    if (message.icon !== "") {
      writer.uint32(26).string(message.icon);
    }
    return writer;
  },

  decode(input: BinaryReader | Uint8Array, length?: number): Facility {
    const reader = input instanceof BinaryReader ? input : new BinaryReader(input);
    const end = length === undefined ? reader.len : reader.pos + length;
    const message = createBaseFacility();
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

          message.icon = reader.string();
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

  fromJSON(object: any): Facility {
    return {
      id: isSet(object.id) ? globalThis.String(object.id) : "",
      name: isSet(object.name) ? globalThis.String(object.name) : "",
      icon: isSet(object.icon) ? globalThis.String(object.icon) : "",
    };
  },

  toJSON(message: Facility): unknown {
    const obj: any = {};
    if (message.id !== "") {
      obj.id = message.id;
    }
    if (message.name !== "") {
      obj.name = message.name;
    }
    if (message.icon !== "") {
      obj.icon = message.icon;
    }
    return obj;
  },

  create(base?: DeepPartial<Facility>): Facility {
    return Facility.fromPartial(base ?? {});
  },
  fromPartial(object: DeepPartial<Facility>): Facility {
    const message = createBaseFacility();
    message.id = object.id ?? "";
    message.name = object.name ?? "";
    message.icon = object.icon ?? "";
    return message;
  },
};

function createBaseHotel(): Hotel {
  return {
    id: "",
    name: "",
    city: "",
    country: "",
    description: "",
    starRating: 0,
    images: [],
    facilities: [],
    avgCleanliness: 0,
    avgComfort: 0,
    avgLocation: 0,
    avgService: 0,
    reviewCount: 0,
    address: "",
  };
}

export const Hotel: MessageFns<Hotel> = {
  encode(message: Hotel, writer: BinaryWriter = new BinaryWriter()): BinaryWriter {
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
    if (message.description !== "") {
      writer.uint32(42).string(message.description);
    }
    if (message.starRating !== 0) {
      writer.uint32(48).int32(message.starRating);
    }
    for (const v of message.images) {
      writer.uint32(58).string(v!);
    }
    for (const v of message.facilities) {
      Facility.encode(v!, writer.uint32(66).fork()).join();
    }
    if (message.avgCleanliness !== 0) {
      writer.uint32(73).double(message.avgCleanliness);
    }
    if (message.avgComfort !== 0) {
      writer.uint32(81).double(message.avgComfort);
    }
    if (message.avgLocation !== 0) {
      writer.uint32(89).double(message.avgLocation);
    }
    if (message.avgService !== 0) {
      writer.uint32(97).double(message.avgService);
    }
    if (message.reviewCount !== 0) {
      writer.uint32(104).int32(message.reviewCount);
    }
    if (message.address !== "") {
      writer.uint32(114).string(message.address);
    }
    return writer;
  },

  decode(input: BinaryReader | Uint8Array, length?: number): Hotel {
    const reader = input instanceof BinaryReader ? input : new BinaryReader(input);
    const end = length === undefined ? reader.len : reader.pos + length;
    const message = createBaseHotel();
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
          if (tag !== 42) {
            break;
          }

          message.description = reader.string();
          continue;
        }
        case 6: {
          if (tag !== 48) {
            break;
          }

          message.starRating = reader.int32();
          continue;
        }
        case 7: {
          if (tag !== 58) {
            break;
          }

          message.images.push(reader.string());
          continue;
        }
        case 8: {
          if (tag !== 66) {
            break;
          }

          message.facilities.push(Facility.decode(reader, reader.uint32()));
          continue;
        }
        case 9: {
          if (tag !== 73) {
            break;
          }

          message.avgCleanliness = reader.double();
          continue;
        }
        case 10: {
          if (tag !== 81) {
            break;
          }

          message.avgComfort = reader.double();
          continue;
        }
        case 11: {
          if (tag !== 89) {
            break;
          }

          message.avgLocation = reader.double();
          continue;
        }
        case 12: {
          if (tag !== 97) {
            break;
          }

          message.avgService = reader.double();
          continue;
        }
        case 13: {
          if (tag !== 104) {
            break;
          }

          message.reviewCount = reader.int32();
          continue;
        }
        case 14: {
          if (tag !== 114) {
            break;
          }

          message.address = reader.string();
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

  fromJSON(object: any): Hotel {
    return {
      id: isSet(object.id) ? globalThis.String(object.id) : "",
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
      facilities: globalThis.Array.isArray(object?.facilities)
        ? object.facilities.map((e: any) => Facility.fromJSON(e))
        : [],
      avgCleanliness: isSet(object.avgCleanliness)
        ? globalThis.Number(object.avgCleanliness)
        : isSet(object.avg_cleanliness)
        ? globalThis.Number(object.avg_cleanliness)
        : 0,
      avgComfort: isSet(object.avgComfort)
        ? globalThis.Number(object.avgComfort)
        : isSet(object.avg_comfort)
        ? globalThis.Number(object.avg_comfort)
        : 0,
      avgLocation: isSet(object.avgLocation)
        ? globalThis.Number(object.avgLocation)
        : isSet(object.avg_location)
        ? globalThis.Number(object.avg_location)
        : 0,
      avgService: isSet(object.avgService)
        ? globalThis.Number(object.avgService)
        : isSet(object.avg_service)
        ? globalThis.Number(object.avg_service)
        : 0,
      reviewCount: isSet(object.reviewCount)
        ? globalThis.Number(object.reviewCount)
        : isSet(object.review_count)
        ? globalThis.Number(object.review_count)
        : 0,
      address: isSet(object.address) ? globalThis.String(object.address) : "",
    };
  },

  toJSON(message: Hotel): unknown {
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
    if (message.description !== "") {
      obj.description = message.description;
    }
    if (message.starRating !== 0) {
      obj.starRating = Math.round(message.starRating);
    }
    if (message.images?.length) {
      obj.images = message.images;
    }
    if (message.facilities?.length) {
      obj.facilities = message.facilities.map((e) => Facility.toJSON(e));
    }
    if (message.avgCleanliness !== 0) {
      obj.avgCleanliness = message.avgCleanliness;
    }
    if (message.avgComfort !== 0) {
      obj.avgComfort = message.avgComfort;
    }
    if (message.avgLocation !== 0) {
      obj.avgLocation = message.avgLocation;
    }
    if (message.avgService !== 0) {
      obj.avgService = message.avgService;
    }
    if (message.reviewCount !== 0) {
      obj.reviewCount = Math.round(message.reviewCount);
    }
    if (message.address !== "") {
      obj.address = message.address;
    }
    return obj;
  },

  create(base?: DeepPartial<Hotel>): Hotel {
    return Hotel.fromPartial(base ?? {});
  },
  fromPartial(object: DeepPartial<Hotel>): Hotel {
    const message = createBaseHotel();
    message.id = object.id ?? "";
    message.name = object.name ?? "";
    message.city = object.city ?? "";
    message.country = object.country ?? "";
    message.description = object.description ?? "";
    message.starRating = object.starRating ?? 0;
    message.images = object.images?.map((e) => e) || [];
    message.facilities = object.facilities?.map((e) => Facility.fromPartial(e)) || [];
    message.avgCleanliness = object.avgCleanliness ?? 0;
    message.avgComfort = object.avgComfort ?? 0;
    message.avgLocation = object.avgLocation ?? 0;
    message.avgService = object.avgService ?? 0;
    message.reviewCount = object.reviewCount ?? 0;
    message.address = object.address ?? "";
    return message;
  },
};

function createBaseRoomType(): RoomType {
  return { id: "", hotelId: "", name: "", capacity: 0, basePrice: 0, currency: "", totalRooms: 0, roomFacilities: [] };
}

export const RoomType: MessageFns<RoomType> = {
  encode(message: RoomType, writer: BinaryWriter = new BinaryWriter()): BinaryWriter {
    if (message.id !== "") {
      writer.uint32(10).string(message.id);
    }
    if (message.hotelId !== "") {
      writer.uint32(18).string(message.hotelId);
    }
    if (message.name !== "") {
      writer.uint32(26).string(message.name);
    }
    if (message.capacity !== 0) {
      writer.uint32(32).int32(message.capacity);
    }
    if (message.basePrice !== 0) {
      writer.uint32(40).int64(message.basePrice);
    }
    if (message.currency !== "") {
      writer.uint32(50).string(message.currency);
    }
    if (message.totalRooms !== 0) {
      writer.uint32(56).int32(message.totalRooms);
    }
    for (const v of message.roomFacilities) {
      writer.uint32(66).string(v!);
    }
    return writer;
  },

  decode(input: BinaryReader | Uint8Array, length?: number): RoomType {
    const reader = input instanceof BinaryReader ? input : new BinaryReader(input);
    const end = length === undefined ? reader.len : reader.pos + length;
    const message = createBaseRoomType();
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

          message.hotelId = reader.string();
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
          if (tag !== 32) {
            break;
          }

          message.capacity = reader.int32();
          continue;
        }
        case 5: {
          if (tag !== 40) {
            break;
          }

          message.basePrice = longToNumber(reader.int64());
          continue;
        }
        case 6: {
          if (tag !== 50) {
            break;
          }

          message.currency = reader.string();
          continue;
        }
        case 7: {
          if (tag !== 56) {
            break;
          }

          message.totalRooms = reader.int32();
          continue;
        }
        case 8: {
          if (tag !== 66) {
            break;
          }

          message.roomFacilities.push(reader.string());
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

  fromJSON(object: any): RoomType {
    return {
      id: isSet(object.id) ? globalThis.String(object.id) : "",
      hotelId: isSet(object.hotelId)
        ? globalThis.String(object.hotelId)
        : isSet(object.hotel_id)
        ? globalThis.String(object.hotel_id)
        : "",
      name: isSet(object.name) ? globalThis.String(object.name) : "",
      capacity: isSet(object.capacity) ? globalThis.Number(object.capacity) : 0,
      basePrice: isSet(object.basePrice)
        ? globalThis.Number(object.basePrice)
        : isSet(object.base_price)
        ? globalThis.Number(object.base_price)
        : 0,
      currency: isSet(object.currency) ? globalThis.String(object.currency) : "",
      totalRooms: isSet(object.totalRooms)
        ? globalThis.Number(object.totalRooms)
        : isSet(object.total_rooms)
        ? globalThis.Number(object.total_rooms)
        : 0,
      roomFacilities: globalThis.Array.isArray(object?.roomFacilities)
        ? object.roomFacilities.map((e: any) => globalThis.String(e))
        : globalThis.Array.isArray(object?.room_facilities)
        ? object.room_facilities.map((e: any) => globalThis.String(e))
        : [],
    };
  },

  toJSON(message: RoomType): unknown {
    const obj: any = {};
    if (message.id !== "") {
      obj.id = message.id;
    }
    if (message.hotelId !== "") {
      obj.hotelId = message.hotelId;
    }
    if (message.name !== "") {
      obj.name = message.name;
    }
    if (message.capacity !== 0) {
      obj.capacity = Math.round(message.capacity);
    }
    if (message.basePrice !== 0) {
      obj.basePrice = Math.round(message.basePrice);
    }
    if (message.currency !== "") {
      obj.currency = message.currency;
    }
    if (message.totalRooms !== 0) {
      obj.totalRooms = Math.round(message.totalRooms);
    }
    if (message.roomFacilities?.length) {
      obj.roomFacilities = message.roomFacilities;
    }
    return obj;
  },

  create(base?: DeepPartial<RoomType>): RoomType {
    return RoomType.fromPartial(base ?? {});
  },
  fromPartial(object: DeepPartial<RoomType>): RoomType {
    const message = createBaseRoomType();
    message.id = object.id ?? "";
    message.hotelId = object.hotelId ?? "";
    message.name = object.name ?? "";
    message.capacity = object.capacity ?? 0;
    message.basePrice = object.basePrice ?? 0;
    message.currency = object.currency ?? "";
    message.totalRooms = object.totalRooms ?? 0;
    message.roomFacilities = object.roomFacilities?.map((e) => e) || [];
    return message;
  },
};

function createBaseReview(): Review {
  return {
    id: "",
    hotelId: "",
    userId: "",
    authorLabel: "",
    anonymous: false,
    ratingCleanliness: 0,
    ratingComfort: 0,
    ratingLocation: 0,
    ratingService: 0,
    comment: "",
    createdAt: 0,
    authorAvatarUrl: "",
    orderItemId: "",
  };
}

export const Review: MessageFns<Review> = {
  encode(message: Review, writer: BinaryWriter = new BinaryWriter()): BinaryWriter {
    if (message.id !== "") {
      writer.uint32(10).string(message.id);
    }
    if (message.hotelId !== "") {
      writer.uint32(18).string(message.hotelId);
    }
    if (message.userId !== "") {
      writer.uint32(26).string(message.userId);
    }
    if (message.authorLabel !== "") {
      writer.uint32(34).string(message.authorLabel);
    }
    if (message.anonymous !== false) {
      writer.uint32(40).bool(message.anonymous);
    }
    if (message.ratingCleanliness !== 0) {
      writer.uint32(48).int32(message.ratingCleanliness);
    }
    if (message.ratingComfort !== 0) {
      writer.uint32(56).int32(message.ratingComfort);
    }
    if (message.ratingLocation !== 0) {
      writer.uint32(64).int32(message.ratingLocation);
    }
    if (message.ratingService !== 0) {
      writer.uint32(72).int32(message.ratingService);
    }
    if (message.comment !== "") {
      writer.uint32(82).string(message.comment);
    }
    if (message.createdAt !== 0) {
      writer.uint32(88).int64(message.createdAt);
    }
    if (message.authorAvatarUrl !== "") {
      writer.uint32(98).string(message.authorAvatarUrl);
    }
    if (message.orderItemId !== "") {
      writer.uint32(106).string(message.orderItemId);
    }
    return writer;
  },

  decode(input: BinaryReader | Uint8Array, length?: number): Review {
    const reader = input instanceof BinaryReader ? input : new BinaryReader(input);
    const end = length === undefined ? reader.len : reader.pos + length;
    const message = createBaseReview();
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

          message.hotelId = reader.string();
          continue;
        }
        case 3: {
          if (tag !== 26) {
            break;
          }

          message.userId = reader.string();
          continue;
        }
        case 4: {
          if (tag !== 34) {
            break;
          }

          message.authorLabel = reader.string();
          continue;
        }
        case 5: {
          if (tag !== 40) {
            break;
          }

          message.anonymous = reader.bool();
          continue;
        }
        case 6: {
          if (tag !== 48) {
            break;
          }

          message.ratingCleanliness = reader.int32();
          continue;
        }
        case 7: {
          if (tag !== 56) {
            break;
          }

          message.ratingComfort = reader.int32();
          continue;
        }
        case 8: {
          if (tag !== 64) {
            break;
          }

          message.ratingLocation = reader.int32();
          continue;
        }
        case 9: {
          if (tag !== 72) {
            break;
          }

          message.ratingService = reader.int32();
          continue;
        }
        case 10: {
          if (tag !== 82) {
            break;
          }

          message.comment = reader.string();
          continue;
        }
        case 11: {
          if (tag !== 88) {
            break;
          }

          message.createdAt = longToNumber(reader.int64());
          continue;
        }
        case 12: {
          if (tag !== 98) {
            break;
          }

          message.authorAvatarUrl = reader.string();
          continue;
        }
        case 13: {
          if (tag !== 106) {
            break;
          }

          message.orderItemId = reader.string();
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

  fromJSON(object: any): Review {
    return {
      id: isSet(object.id) ? globalThis.String(object.id) : "",
      hotelId: isSet(object.hotelId)
        ? globalThis.String(object.hotelId)
        : isSet(object.hotel_id)
        ? globalThis.String(object.hotel_id)
        : "",
      userId: isSet(object.userId)
        ? globalThis.String(object.userId)
        : isSet(object.user_id)
        ? globalThis.String(object.user_id)
        : "",
      authorLabel: isSet(object.authorLabel)
        ? globalThis.String(object.authorLabel)
        : isSet(object.author_label)
        ? globalThis.String(object.author_label)
        : "",
      anonymous: isSet(object.anonymous) ? globalThis.Boolean(object.anonymous) : false,
      ratingCleanliness: isSet(object.ratingCleanliness)
        ? globalThis.Number(object.ratingCleanliness)
        : isSet(object.rating_cleanliness)
        ? globalThis.Number(object.rating_cleanliness)
        : 0,
      ratingComfort: isSet(object.ratingComfort)
        ? globalThis.Number(object.ratingComfort)
        : isSet(object.rating_comfort)
        ? globalThis.Number(object.rating_comfort)
        : 0,
      ratingLocation: isSet(object.ratingLocation)
        ? globalThis.Number(object.ratingLocation)
        : isSet(object.rating_location)
        ? globalThis.Number(object.rating_location)
        : 0,
      ratingService: isSet(object.ratingService)
        ? globalThis.Number(object.ratingService)
        : isSet(object.rating_service)
        ? globalThis.Number(object.rating_service)
        : 0,
      comment: isSet(object.comment) ? globalThis.String(object.comment) : "",
      createdAt: isSet(object.createdAt)
        ? globalThis.Number(object.createdAt)
        : isSet(object.created_at)
        ? globalThis.Number(object.created_at)
        : 0,
      authorAvatarUrl: isSet(object.authorAvatarUrl)
        ? globalThis.String(object.authorAvatarUrl)
        : isSet(object.author_avatar_url)
        ? globalThis.String(object.author_avatar_url)
        : "",
      orderItemId: isSet(object.orderItemId)
        ? globalThis.String(object.orderItemId)
        : isSet(object.order_item_id)
        ? globalThis.String(object.order_item_id)
        : "",
    };
  },

  toJSON(message: Review): unknown {
    const obj: any = {};
    if (message.id !== "") {
      obj.id = message.id;
    }
    if (message.hotelId !== "") {
      obj.hotelId = message.hotelId;
    }
    if (message.userId !== "") {
      obj.userId = message.userId;
    }
    if (message.authorLabel !== "") {
      obj.authorLabel = message.authorLabel;
    }
    if (message.anonymous !== false) {
      obj.anonymous = message.anonymous;
    }
    if (message.ratingCleanliness !== 0) {
      obj.ratingCleanliness = Math.round(message.ratingCleanliness);
    }
    if (message.ratingComfort !== 0) {
      obj.ratingComfort = Math.round(message.ratingComfort);
    }
    if (message.ratingLocation !== 0) {
      obj.ratingLocation = Math.round(message.ratingLocation);
    }
    if (message.ratingService !== 0) {
      obj.ratingService = Math.round(message.ratingService);
    }
    if (message.comment !== "") {
      obj.comment = message.comment;
    }
    if (message.createdAt !== 0) {
      obj.createdAt = Math.round(message.createdAt);
    }
    if (message.authorAvatarUrl !== "") {
      obj.authorAvatarUrl = message.authorAvatarUrl;
    }
    if (message.orderItemId !== "") {
      obj.orderItemId = message.orderItemId;
    }
    return obj;
  },

  create(base?: DeepPartial<Review>): Review {
    return Review.fromPartial(base ?? {});
  },
  fromPartial(object: DeepPartial<Review>): Review {
    const message = createBaseReview();
    message.id = object.id ?? "";
    message.hotelId = object.hotelId ?? "";
    message.userId = object.userId ?? "";
    message.authorLabel = object.authorLabel ?? "";
    message.anonymous = object.anonymous ?? false;
    message.ratingCleanliness = object.ratingCleanliness ?? 0;
    message.ratingComfort = object.ratingComfort ?? 0;
    message.ratingLocation = object.ratingLocation ?? 0;
    message.ratingService = object.ratingService ?? 0;
    message.comment = object.comment ?? "";
    message.createdAt = object.createdAt ?? 0;
    message.authorAvatarUrl = object.authorAvatarUrl ?? "";
    message.orderItemId = object.orderItemId ?? "";
    return message;
  },
};

function createBaseAvailability(): Availability {
  return { roomTypeId: "", date: "", availableCount: 0 };
}

export const Availability: MessageFns<Availability> = {
  encode(message: Availability, writer: BinaryWriter = new BinaryWriter()): BinaryWriter {
    if (message.roomTypeId !== "") {
      writer.uint32(10).string(message.roomTypeId);
    }
    if (message.date !== "") {
      writer.uint32(18).string(message.date);
    }
    if (message.availableCount !== 0) {
      writer.uint32(24).int32(message.availableCount);
    }
    return writer;
  },

  decode(input: BinaryReader | Uint8Array, length?: number): Availability {
    const reader = input instanceof BinaryReader ? input : new BinaryReader(input);
    const end = length === undefined ? reader.len : reader.pos + length;
    const message = createBaseAvailability();
    while (reader.pos < end) {
      const tag = reader.uint32();
      switch (tag >>> 3) {
        case 1: {
          if (tag !== 10) {
            break;
          }

          message.roomTypeId = reader.string();
          continue;
        }
        case 2: {
          if (tag !== 18) {
            break;
          }

          message.date = reader.string();
          continue;
        }
        case 3: {
          if (tag !== 24) {
            break;
          }

          message.availableCount = reader.int32();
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

  fromJSON(object: any): Availability {
    return {
      roomTypeId: isSet(object.roomTypeId)
        ? globalThis.String(object.roomTypeId)
        : isSet(object.room_type_id)
        ? globalThis.String(object.room_type_id)
        : "",
      date: isSet(object.date) ? globalThis.String(object.date) : "",
      availableCount: isSet(object.availableCount)
        ? globalThis.Number(object.availableCount)
        : isSet(object.available_count)
        ? globalThis.Number(object.available_count)
        : 0,
    };
  },

  toJSON(message: Availability): unknown {
    const obj: any = {};
    if (message.roomTypeId !== "") {
      obj.roomTypeId = message.roomTypeId;
    }
    if (message.date !== "") {
      obj.date = message.date;
    }
    if (message.availableCount !== 0) {
      obj.availableCount = Math.round(message.availableCount);
    }
    return obj;
  },

  create(base?: DeepPartial<Availability>): Availability {
    return Availability.fromPartial(base ?? {});
  },
  fromPartial(object: DeepPartial<Availability>): Availability {
    const message = createBaseAvailability();
    message.roomTypeId = object.roomTypeId ?? "";
    message.date = object.date ?? "";
    message.availableCount = object.availableCount ?? 0;
    return message;
  },
};

function createBaseSearchRequest(): SearchRequest {
  return { city: "", minStars: 0, sort: 0, page: 0, pageSize: 0, facilityIds: [] };
}

export const SearchRequest: MessageFns<SearchRequest> = {
  encode(message: SearchRequest, writer: BinaryWriter = new BinaryWriter()): BinaryWriter {
    if (message.city !== "") {
      writer.uint32(10).string(message.city);
    }
    if (message.minStars !== 0) {
      writer.uint32(16).int32(message.minStars);
    }
    if (message.sort !== 0) {
      writer.uint32(24).int32(message.sort);
    }
    if (message.page !== 0) {
      writer.uint32(32).int32(message.page);
    }
    if (message.pageSize !== 0) {
      writer.uint32(40).int32(message.pageSize);
    }
    for (const v of message.facilityIds) {
      writer.uint32(50).string(v!);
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

          message.city = reader.string();
          continue;
        }
        case 2: {
          if (tag !== 16) {
            break;
          }

          message.minStars = reader.int32();
          continue;
        }
        case 3: {
          if (tag !== 24) {
            break;
          }

          message.sort = reader.int32() as any;
          continue;
        }
        case 4: {
          if (tag !== 32) {
            break;
          }

          message.page = reader.int32();
          continue;
        }
        case 5: {
          if (tag !== 40) {
            break;
          }

          message.pageSize = reader.int32();
          continue;
        }
        case 6: {
          if (tag !== 50) {
            break;
          }

          message.facilityIds.push(reader.string());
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
      city: isSet(object.city) ? globalThis.String(object.city) : "",
      minStars: isSet(object.minStars)
        ? globalThis.Number(object.minStars)
        : isSet(object.min_stars)
        ? globalThis.Number(object.min_stars)
        : 0,
      sort: isSet(object.sort) ? hotelSortFromJSON(object.sort) : 0,
      page: isSet(object.page) ? globalThis.Number(object.page) : 0,
      pageSize: isSet(object.pageSize)
        ? globalThis.Number(object.pageSize)
        : isSet(object.page_size)
        ? globalThis.Number(object.page_size)
        : 0,
      facilityIds: globalThis.Array.isArray(object?.facilityIds)
        ? object.facilityIds.map((e: any) => globalThis.String(e))
        : globalThis.Array.isArray(object?.facility_ids)
        ? object.facility_ids.map((e: any) => globalThis.String(e))
        : [],
    };
  },

  toJSON(message: SearchRequest): unknown {
    const obj: any = {};
    if (message.city !== "") {
      obj.city = message.city;
    }
    if (message.minStars !== 0) {
      obj.minStars = Math.round(message.minStars);
    }
    if (message.sort !== 0) {
      obj.sort = hotelSortToJSON(message.sort);
    }
    if (message.page !== 0) {
      obj.page = Math.round(message.page);
    }
    if (message.pageSize !== 0) {
      obj.pageSize = Math.round(message.pageSize);
    }
    if (message.facilityIds?.length) {
      obj.facilityIds = message.facilityIds;
    }
    return obj;
  },

  create(base?: DeepPartial<SearchRequest>): SearchRequest {
    return SearchRequest.fromPartial(base ?? {});
  },
  fromPartial(object: DeepPartial<SearchRequest>): SearchRequest {
    const message = createBaseSearchRequest();
    message.city = object.city ?? "";
    message.minStars = object.minStars ?? 0;
    message.sort = object.sort ?? 0;
    message.page = object.page ?? 0;
    message.pageSize = object.pageSize ?? 0;
    message.facilityIds = object.facilityIds?.map((e) => e) || [];
    return message;
  },
};

function createBaseSearchResponse(): SearchResponse {
  return { hotels: [], page: 0, pageSize: 0, total: 0 };
}

export const SearchResponse: MessageFns<SearchResponse> = {
  encode(message: SearchResponse, writer: BinaryWriter = new BinaryWriter()): BinaryWriter {
    for (const v of message.hotels) {
      Hotel.encode(v!, writer.uint32(10).fork()).join();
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

          message.hotels.push(Hotel.decode(reader, reader.uint32()));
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
      hotels: globalThis.Array.isArray(object?.hotels) ? object.hotels.map((e: any) => Hotel.fromJSON(e)) : [],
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
    if (message.hotels?.length) {
      obj.hotels = message.hotels.map((e) => Hotel.toJSON(e));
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
    message.hotels = object.hotels?.map((e) => Hotel.fromPartial(e)) || [];
    message.page = object.page ?? 0;
    message.pageSize = object.pageSize ?? 0;
    message.total = object.total ?? 0;
    return message;
  },
};

function createBaseGetHotelRequest(): GetHotelRequest {
  return { id: "" };
}

export const GetHotelRequest: MessageFns<GetHotelRequest> = {
  encode(message: GetHotelRequest, writer: BinaryWriter = new BinaryWriter()): BinaryWriter {
    if (message.id !== "") {
      writer.uint32(10).string(message.id);
    }
    return writer;
  },

  decode(input: BinaryReader | Uint8Array, length?: number): GetHotelRequest {
    const reader = input instanceof BinaryReader ? input : new BinaryReader(input);
    const end = length === undefined ? reader.len : reader.pos + length;
    const message = createBaseGetHotelRequest();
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

  fromJSON(object: any): GetHotelRequest {
    return { id: isSet(object.id) ? globalThis.String(object.id) : "" };
  },

  toJSON(message: GetHotelRequest): unknown {
    const obj: any = {};
    if (message.id !== "") {
      obj.id = message.id;
    }
    return obj;
  },

  create(base?: DeepPartial<GetHotelRequest>): GetHotelRequest {
    return GetHotelRequest.fromPartial(base ?? {});
  },
  fromPartial(object: DeepPartial<GetHotelRequest>): GetHotelRequest {
    const message = createBaseGetHotelRequest();
    message.id = object.id ?? "";
    return message;
  },
};

function createBaseGetRoomsRequest(): GetRoomsRequest {
  return { hotelId: "" };
}

export const GetRoomsRequest: MessageFns<GetRoomsRequest> = {
  encode(message: GetRoomsRequest, writer: BinaryWriter = new BinaryWriter()): BinaryWriter {
    if (message.hotelId !== "") {
      writer.uint32(10).string(message.hotelId);
    }
    return writer;
  },

  decode(input: BinaryReader | Uint8Array, length?: number): GetRoomsRequest {
    const reader = input instanceof BinaryReader ? input : new BinaryReader(input);
    const end = length === undefined ? reader.len : reader.pos + length;
    const message = createBaseGetRoomsRequest();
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
      }
      if ((tag & 7) === 4 || tag === 0) {
        break;
      }
      reader.skip(tag & 7);
    }
    return message;
  },

  fromJSON(object: any): GetRoomsRequest {
    return {
      hotelId: isSet(object.hotelId)
        ? globalThis.String(object.hotelId)
        : isSet(object.hotel_id)
        ? globalThis.String(object.hotel_id)
        : "",
    };
  },

  toJSON(message: GetRoomsRequest): unknown {
    const obj: any = {};
    if (message.hotelId !== "") {
      obj.hotelId = message.hotelId;
    }
    return obj;
  },

  create(base?: DeepPartial<GetRoomsRequest>): GetRoomsRequest {
    return GetRoomsRequest.fromPartial(base ?? {});
  },
  fromPartial(object: DeepPartial<GetRoomsRequest>): GetRoomsRequest {
    const message = createBaseGetRoomsRequest();
    message.hotelId = object.hotelId ?? "";
    return message;
  },
};

function createBaseGetReviewsRequest(): GetReviewsRequest {
  return { hotelId: "", page: 0, pageSize: 0 };
}

export const GetReviewsRequest: MessageFns<GetReviewsRequest> = {
  encode(message: GetReviewsRequest, writer: BinaryWriter = new BinaryWriter()): BinaryWriter {
    if (message.hotelId !== "") {
      writer.uint32(10).string(message.hotelId);
    }
    if (message.page !== 0) {
      writer.uint32(16).int32(message.page);
    }
    if (message.pageSize !== 0) {
      writer.uint32(24).int32(message.pageSize);
    }
    return writer;
  },

  decode(input: BinaryReader | Uint8Array, length?: number): GetReviewsRequest {
    const reader = input instanceof BinaryReader ? input : new BinaryReader(input);
    const end = length === undefined ? reader.len : reader.pos + length;
    const message = createBaseGetReviewsRequest();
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

  fromJSON(object: any): GetReviewsRequest {
    return {
      hotelId: isSet(object.hotelId)
        ? globalThis.String(object.hotelId)
        : isSet(object.hotel_id)
        ? globalThis.String(object.hotel_id)
        : "",
      page: isSet(object.page) ? globalThis.Number(object.page) : 0,
      pageSize: isSet(object.pageSize)
        ? globalThis.Number(object.pageSize)
        : isSet(object.page_size)
        ? globalThis.Number(object.page_size)
        : 0,
    };
  },

  toJSON(message: GetReviewsRequest): unknown {
    const obj: any = {};
    if (message.hotelId !== "") {
      obj.hotelId = message.hotelId;
    }
    if (message.page !== 0) {
      obj.page = Math.round(message.page);
    }
    if (message.pageSize !== 0) {
      obj.pageSize = Math.round(message.pageSize);
    }
    return obj;
  },

  create(base?: DeepPartial<GetReviewsRequest>): GetReviewsRequest {
    return GetReviewsRequest.fromPartial(base ?? {});
  },
  fromPartial(object: DeepPartial<GetReviewsRequest>): GetReviewsRequest {
    const message = createBaseGetReviewsRequest();
    message.hotelId = object.hotelId ?? "";
    message.page = object.page ?? 0;
    message.pageSize = object.pageSize ?? 0;
    return message;
  },
};

function createBaseGetAvailabilityRequest(): GetAvailabilityRequest {
  return { hotelId: "", from: "", to: "" };
}

export const GetAvailabilityRequest: MessageFns<GetAvailabilityRequest> = {
  encode(message: GetAvailabilityRequest, writer: BinaryWriter = new BinaryWriter()): BinaryWriter {
    if (message.hotelId !== "") {
      writer.uint32(10).string(message.hotelId);
    }
    if (message.from !== "") {
      writer.uint32(18).string(message.from);
    }
    if (message.to !== "") {
      writer.uint32(26).string(message.to);
    }
    return writer;
  },

  decode(input: BinaryReader | Uint8Array, length?: number): GetAvailabilityRequest {
    const reader = input instanceof BinaryReader ? input : new BinaryReader(input);
    const end = length === undefined ? reader.len : reader.pos + length;
    const message = createBaseGetAvailabilityRequest();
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

          message.from = reader.string();
          continue;
        }
        case 3: {
          if (tag !== 26) {
            break;
          }

          message.to = reader.string();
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

  fromJSON(object: any): GetAvailabilityRequest {
    return {
      hotelId: isSet(object.hotelId)
        ? globalThis.String(object.hotelId)
        : isSet(object.hotel_id)
        ? globalThis.String(object.hotel_id)
        : "",
      from: isSet(object.from) ? globalThis.String(object.from) : "",
      to: isSet(object.to) ? globalThis.String(object.to) : "",
    };
  },

  toJSON(message: GetAvailabilityRequest): unknown {
    const obj: any = {};
    if (message.hotelId !== "") {
      obj.hotelId = message.hotelId;
    }
    if (message.from !== "") {
      obj.from = message.from;
    }
    if (message.to !== "") {
      obj.to = message.to;
    }
    return obj;
  },

  create(base?: DeepPartial<GetAvailabilityRequest>): GetAvailabilityRequest {
    return GetAvailabilityRequest.fromPartial(base ?? {});
  },
  fromPartial(object: DeepPartial<GetAvailabilityRequest>): GetAvailabilityRequest {
    const message = createBaseGetAvailabilityRequest();
    message.hotelId = object.hotelId ?? "";
    message.from = object.from ?? "";
    message.to = object.to ?? "";
    return message;
  },
};

function createBaseGetPopularHotelsRequest(): GetPopularHotelsRequest {
  return { limit: 0 };
}

export const GetPopularHotelsRequest: MessageFns<GetPopularHotelsRequest> = {
  encode(message: GetPopularHotelsRequest, writer: BinaryWriter = new BinaryWriter()): BinaryWriter {
    if (message.limit !== 0) {
      writer.uint32(8).int32(message.limit);
    }
    return writer;
  },

  decode(input: BinaryReader | Uint8Array, length?: number): GetPopularHotelsRequest {
    const reader = input instanceof BinaryReader ? input : new BinaryReader(input);
    const end = length === undefined ? reader.len : reader.pos + length;
    const message = createBaseGetPopularHotelsRequest();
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

  fromJSON(object: any): GetPopularHotelsRequest {
    return { limit: isSet(object.limit) ? globalThis.Number(object.limit) : 0 };
  },

  toJSON(message: GetPopularHotelsRequest): unknown {
    const obj: any = {};
    if (message.limit !== 0) {
      obj.limit = Math.round(message.limit);
    }
    return obj;
  },

  create(base?: DeepPartial<GetPopularHotelsRequest>): GetPopularHotelsRequest {
    return GetPopularHotelsRequest.fromPartial(base ?? {});
  },
  fromPartial(object: DeepPartial<GetPopularHotelsRequest>): GetPopularHotelsRequest {
    const message = createBaseGetPopularHotelsRequest();
    message.limit = object.limit ?? 0;
    return message;
  },
};

function createBaseListFacilitiesResponse(): ListFacilitiesResponse {
  return { facilities: [] };
}

export const ListFacilitiesResponse: MessageFns<ListFacilitiesResponse> = {
  encode(message: ListFacilitiesResponse, writer: BinaryWriter = new BinaryWriter()): BinaryWriter {
    for (const v of message.facilities) {
      Facility.encode(v!, writer.uint32(10).fork()).join();
    }
    return writer;
  },

  decode(input: BinaryReader | Uint8Array, length?: number): ListFacilitiesResponse {
    const reader = input instanceof BinaryReader ? input : new BinaryReader(input);
    const end = length === undefined ? reader.len : reader.pos + length;
    const message = createBaseListFacilitiesResponse();
    while (reader.pos < end) {
      const tag = reader.uint32();
      switch (tag >>> 3) {
        case 1: {
          if (tag !== 10) {
            break;
          }

          message.facilities.push(Facility.decode(reader, reader.uint32()));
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

  fromJSON(object: any): ListFacilitiesResponse {
    return {
      facilities: globalThis.Array.isArray(object?.facilities)
        ? object.facilities.map((e: any) => Facility.fromJSON(e))
        : [],
    };
  },

  toJSON(message: ListFacilitiesResponse): unknown {
    const obj: any = {};
    if (message.facilities?.length) {
      obj.facilities = message.facilities.map((e) => Facility.toJSON(e));
    }
    return obj;
  },

  create(base?: DeepPartial<ListFacilitiesResponse>): ListFacilitiesResponse {
    return ListFacilitiesResponse.fromPartial(base ?? {});
  },
  fromPartial(object: DeepPartial<ListFacilitiesResponse>): ListFacilitiesResponse {
    const message = createBaseListFacilitiesResponse();
    message.facilities = object.facilities?.map((e) => Facility.fromPartial(e)) || [];
    return message;
  },
};

function createBaseRoomsResponse(): RoomsResponse {
  return { rooms: [] };
}

export const RoomsResponse: MessageFns<RoomsResponse> = {
  encode(message: RoomsResponse, writer: BinaryWriter = new BinaryWriter()): BinaryWriter {
    for (const v of message.rooms) {
      RoomType.encode(v!, writer.uint32(10).fork()).join();
    }
    return writer;
  },

  decode(input: BinaryReader | Uint8Array, length?: number): RoomsResponse {
    const reader = input instanceof BinaryReader ? input : new BinaryReader(input);
    const end = length === undefined ? reader.len : reader.pos + length;
    const message = createBaseRoomsResponse();
    while (reader.pos < end) {
      const tag = reader.uint32();
      switch (tag >>> 3) {
        case 1: {
          if (tag !== 10) {
            break;
          }

          message.rooms.push(RoomType.decode(reader, reader.uint32()));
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

  fromJSON(object: any): RoomsResponse {
    return { rooms: globalThis.Array.isArray(object?.rooms) ? object.rooms.map((e: any) => RoomType.fromJSON(e)) : [] };
  },

  toJSON(message: RoomsResponse): unknown {
    const obj: any = {};
    if (message.rooms?.length) {
      obj.rooms = message.rooms.map((e) => RoomType.toJSON(e));
    }
    return obj;
  },

  create(base?: DeepPartial<RoomsResponse>): RoomsResponse {
    return RoomsResponse.fromPartial(base ?? {});
  },
  fromPartial(object: DeepPartial<RoomsResponse>): RoomsResponse {
    const message = createBaseRoomsResponse();
    message.rooms = object.rooms?.map((e) => RoomType.fromPartial(e)) || [];
    return message;
  },
};

function createBaseReviewsResponse(): ReviewsResponse {
  return { reviews: [], page: 0, pageSize: 0, total: 0 };
}

export const ReviewsResponse: MessageFns<ReviewsResponse> = {
  encode(message: ReviewsResponse, writer: BinaryWriter = new BinaryWriter()): BinaryWriter {
    for (const v of message.reviews) {
      Review.encode(v!, writer.uint32(10).fork()).join();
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

  decode(input: BinaryReader | Uint8Array, length?: number): ReviewsResponse {
    const reader = input instanceof BinaryReader ? input : new BinaryReader(input);
    const end = length === undefined ? reader.len : reader.pos + length;
    const message = createBaseReviewsResponse();
    while (reader.pos < end) {
      const tag = reader.uint32();
      switch (tag >>> 3) {
        case 1: {
          if (tag !== 10) {
            break;
          }

          message.reviews.push(Review.decode(reader, reader.uint32()));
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

  fromJSON(object: any): ReviewsResponse {
    return {
      reviews: globalThis.Array.isArray(object?.reviews) ? object.reviews.map((e: any) => Review.fromJSON(e)) : [],
      page: isSet(object.page) ? globalThis.Number(object.page) : 0,
      pageSize: isSet(object.pageSize)
        ? globalThis.Number(object.pageSize)
        : isSet(object.page_size)
        ? globalThis.Number(object.page_size)
        : 0,
      total: isSet(object.total) ? globalThis.Number(object.total) : 0,
    };
  },

  toJSON(message: ReviewsResponse): unknown {
    const obj: any = {};
    if (message.reviews?.length) {
      obj.reviews = message.reviews.map((e) => Review.toJSON(e));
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

  create(base?: DeepPartial<ReviewsResponse>): ReviewsResponse {
    return ReviewsResponse.fromPartial(base ?? {});
  },
  fromPartial(object: DeepPartial<ReviewsResponse>): ReviewsResponse {
    const message = createBaseReviewsResponse();
    message.reviews = object.reviews?.map((e) => Review.fromPartial(e)) || [];
    message.page = object.page ?? 0;
    message.pageSize = object.pageSize ?? 0;
    message.total = object.total ?? 0;
    return message;
  },
};

function createBaseAvailabilityResponse(): AvailabilityResponse {
  return { availabilities: [] };
}

export const AvailabilityResponse: MessageFns<AvailabilityResponse> = {
  encode(message: AvailabilityResponse, writer: BinaryWriter = new BinaryWriter()): BinaryWriter {
    for (const v of message.availabilities) {
      Availability.encode(v!, writer.uint32(10).fork()).join();
    }
    return writer;
  },

  decode(input: BinaryReader | Uint8Array, length?: number): AvailabilityResponse {
    const reader = input instanceof BinaryReader ? input : new BinaryReader(input);
    const end = length === undefined ? reader.len : reader.pos + length;
    const message = createBaseAvailabilityResponse();
    while (reader.pos < end) {
      const tag = reader.uint32();
      switch (tag >>> 3) {
        case 1: {
          if (tag !== 10) {
            break;
          }

          message.availabilities.push(Availability.decode(reader, reader.uint32()));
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

  fromJSON(object: any): AvailabilityResponse {
    return {
      availabilities: globalThis.Array.isArray(object?.availabilities)
        ? object.availabilities.map((e: any) => Availability.fromJSON(e))
        : [],
    };
  },

  toJSON(message: AvailabilityResponse): unknown {
    const obj: any = {};
    if (message.availabilities?.length) {
      obj.availabilities = message.availabilities.map((e) => Availability.toJSON(e));
    }
    return obj;
  },

  create(base?: DeepPartial<AvailabilityResponse>): AvailabilityResponse {
    return AvailabilityResponse.fromPartial(base ?? {});
  },
  fromPartial(object: DeepPartial<AvailabilityResponse>): AvailabilityResponse {
    const message = createBaseAvailabilityResponse();
    message.availabilities = object.availabilities?.map((e) => Availability.fromPartial(e)) || [];
    return message;
  },
};

function createBasePopularHotelsResponse(): PopularHotelsResponse {
  return { hotels: [] };
}

export const PopularHotelsResponse: MessageFns<PopularHotelsResponse> = {
  encode(message: PopularHotelsResponse, writer: BinaryWriter = new BinaryWriter()): BinaryWriter {
    for (const v of message.hotels) {
      Hotel.encode(v!, writer.uint32(10).fork()).join();
    }
    return writer;
  },

  decode(input: BinaryReader | Uint8Array, length?: number): PopularHotelsResponse {
    const reader = input instanceof BinaryReader ? input : new BinaryReader(input);
    const end = length === undefined ? reader.len : reader.pos + length;
    const message = createBasePopularHotelsResponse();
    while (reader.pos < end) {
      const tag = reader.uint32();
      switch (tag >>> 3) {
        case 1: {
          if (tag !== 10) {
            break;
          }

          message.hotels.push(Hotel.decode(reader, reader.uint32()));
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

  fromJSON(object: any): PopularHotelsResponse {
    return { hotels: globalThis.Array.isArray(object?.hotels) ? object.hotels.map((e: any) => Hotel.fromJSON(e)) : [] };
  },

  toJSON(message: PopularHotelsResponse): unknown {
    const obj: any = {};
    if (message.hotels?.length) {
      obj.hotels = message.hotels.map((e) => Hotel.toJSON(e));
    }
    return obj;
  },

  create(base?: DeepPartial<PopularHotelsResponse>): PopularHotelsResponse {
    return PopularHotelsResponse.fromPartial(base ?? {});
  },
  fromPartial(object: DeepPartial<PopularHotelsResponse>): PopularHotelsResponse {
    const message = createBasePopularHotelsResponse();
    message.hotels = object.hotels?.map((e) => Hotel.fromPartial(e)) || [];
    return message;
  },
};

function createBaseSubmitReviewRequest(): SubmitReviewRequest {
  return {
    hotelId: "",
    anonymous: false,
    ratingCleanliness: 0,
    ratingComfort: 0,
    ratingLocation: 0,
    ratingService: 0,
    comment: "",
    orderId: "",
    orderItemId: "",
  };
}

export const SubmitReviewRequest: MessageFns<SubmitReviewRequest> = {
  encode(message: SubmitReviewRequest, writer: BinaryWriter = new BinaryWriter()): BinaryWriter {
    if (message.hotelId !== "") {
      writer.uint32(10).string(message.hotelId);
    }
    if (message.anonymous !== false) {
      writer.uint32(16).bool(message.anonymous);
    }
    if (message.ratingCleanliness !== 0) {
      writer.uint32(24).int32(message.ratingCleanliness);
    }
    if (message.ratingComfort !== 0) {
      writer.uint32(32).int32(message.ratingComfort);
    }
    if (message.ratingLocation !== 0) {
      writer.uint32(40).int32(message.ratingLocation);
    }
    if (message.ratingService !== 0) {
      writer.uint32(48).int32(message.ratingService);
    }
    if (message.comment !== "") {
      writer.uint32(58).string(message.comment);
    }
    if (message.orderId !== "") {
      writer.uint32(66).string(message.orderId);
    }
    if (message.orderItemId !== "") {
      writer.uint32(74).string(message.orderItemId);
    }
    return writer;
  },

  decode(input: BinaryReader | Uint8Array, length?: number): SubmitReviewRequest {
    const reader = input instanceof BinaryReader ? input : new BinaryReader(input);
    const end = length === undefined ? reader.len : reader.pos + length;
    const message = createBaseSubmitReviewRequest();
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
          if (tag !== 16) {
            break;
          }

          message.anonymous = reader.bool();
          continue;
        }
        case 3: {
          if (tag !== 24) {
            break;
          }

          message.ratingCleanliness = reader.int32();
          continue;
        }
        case 4: {
          if (tag !== 32) {
            break;
          }

          message.ratingComfort = reader.int32();
          continue;
        }
        case 5: {
          if (tag !== 40) {
            break;
          }

          message.ratingLocation = reader.int32();
          continue;
        }
        case 6: {
          if (tag !== 48) {
            break;
          }

          message.ratingService = reader.int32();
          continue;
        }
        case 7: {
          if (tag !== 58) {
            break;
          }

          message.comment = reader.string();
          continue;
        }
        case 8: {
          if (tag !== 66) {
            break;
          }

          message.orderId = reader.string();
          continue;
        }
        case 9: {
          if (tag !== 74) {
            break;
          }

          message.orderItemId = reader.string();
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

  fromJSON(object: any): SubmitReviewRequest {
    return {
      hotelId: isSet(object.hotelId)
        ? globalThis.String(object.hotelId)
        : isSet(object.hotel_id)
        ? globalThis.String(object.hotel_id)
        : "",
      anonymous: isSet(object.anonymous) ? globalThis.Boolean(object.anonymous) : false,
      ratingCleanliness: isSet(object.ratingCleanliness)
        ? globalThis.Number(object.ratingCleanliness)
        : isSet(object.rating_cleanliness)
        ? globalThis.Number(object.rating_cleanliness)
        : 0,
      ratingComfort: isSet(object.ratingComfort)
        ? globalThis.Number(object.ratingComfort)
        : isSet(object.rating_comfort)
        ? globalThis.Number(object.rating_comfort)
        : 0,
      ratingLocation: isSet(object.ratingLocation)
        ? globalThis.Number(object.ratingLocation)
        : isSet(object.rating_location)
        ? globalThis.Number(object.rating_location)
        : 0,
      ratingService: isSet(object.ratingService)
        ? globalThis.Number(object.ratingService)
        : isSet(object.rating_service)
        ? globalThis.Number(object.rating_service)
        : 0,
      comment: isSet(object.comment) ? globalThis.String(object.comment) : "",
      orderId: isSet(object.orderId)
        ? globalThis.String(object.orderId)
        : isSet(object.order_id)
        ? globalThis.String(object.order_id)
        : "",
      orderItemId: isSet(object.orderItemId)
        ? globalThis.String(object.orderItemId)
        : isSet(object.order_item_id)
        ? globalThis.String(object.order_item_id)
        : "",
    };
  },

  toJSON(message: SubmitReviewRequest): unknown {
    const obj: any = {};
    if (message.hotelId !== "") {
      obj.hotelId = message.hotelId;
    }
    if (message.anonymous !== false) {
      obj.anonymous = message.anonymous;
    }
    if (message.ratingCleanliness !== 0) {
      obj.ratingCleanliness = Math.round(message.ratingCleanliness);
    }
    if (message.ratingComfort !== 0) {
      obj.ratingComfort = Math.round(message.ratingComfort);
    }
    if (message.ratingLocation !== 0) {
      obj.ratingLocation = Math.round(message.ratingLocation);
    }
    if (message.ratingService !== 0) {
      obj.ratingService = Math.round(message.ratingService);
    }
    if (message.comment !== "") {
      obj.comment = message.comment;
    }
    if (message.orderId !== "") {
      obj.orderId = message.orderId;
    }
    if (message.orderItemId !== "") {
      obj.orderItemId = message.orderItemId;
    }
    return obj;
  },

  create(base?: DeepPartial<SubmitReviewRequest>): SubmitReviewRequest {
    return SubmitReviewRequest.fromPartial(base ?? {});
  },
  fromPartial(object: DeepPartial<SubmitReviewRequest>): SubmitReviewRequest {
    const message = createBaseSubmitReviewRequest();
    message.hotelId = object.hotelId ?? "";
    message.anonymous = object.anonymous ?? false;
    message.ratingCleanliness = object.ratingCleanliness ?? 0;
    message.ratingComfort = object.ratingComfort ?? 0;
    message.ratingLocation = object.ratingLocation ?? 0;
    message.ratingService = object.ratingService ?? 0;
    message.comment = object.comment ?? "";
    message.orderId = object.orderId ?? "";
    message.orderItemId = object.orderItemId ?? "";
    return message;
  },
};

export interface HotelService {
  Ping(request: DeepPartial<Empty>, metadata?: grpc.Metadata): Promise<PingResponse>;
   
  Search(request: DeepPartial<SearchRequest>, metadata?: grpc.Metadata): Promise<SearchResponse>;
  GetHotel(request: DeepPartial<GetHotelRequest>, metadata?: grpc.Metadata): Promise<Hotel>;
  GetRooms(request: DeepPartial<GetRoomsRequest>, metadata?: grpc.Metadata): Promise<RoomsResponse>;
  GetReviews(request: DeepPartial<GetReviewsRequest>, metadata?: grpc.Metadata): Promise<ReviewsResponse>;
  GetAvailability(
    request: DeepPartial<GetAvailabilityRequest>,
    metadata?: grpc.Metadata,
  ): Promise<AvailabilityResponse>;
  GetPopularHotels(
    request: DeepPartial<GetPopularHotelsRequest>,
    metadata?: grpc.Metadata,
  ): Promise<PopularHotelsResponse>;
  ListFacilities(request: DeepPartial<Empty>, metadata?: grpc.Metadata): Promise<ListFacilitiesResponse>;
   
  SubmitReview(request: DeepPartial<SubmitReviewRequest>, metadata?: grpc.Metadata): Promise<Review>;
   
  InsertHotel(request: DeepPartial<InsertHotelRequest>, metadata?: grpc.Metadata): Promise<Hotel>;
}

export class HotelServiceClientImpl implements HotelService {
  private readonly rpc: Rpc;

  constructor(rpc: Rpc) {
    this.rpc = rpc;
    this.Ping = this.Ping.bind(this);
    this.Search = this.Search.bind(this);
    this.GetHotel = this.GetHotel.bind(this);
    this.GetRooms = this.GetRooms.bind(this);
    this.GetReviews = this.GetReviews.bind(this);
    this.GetAvailability = this.GetAvailability.bind(this);
    this.GetPopularHotels = this.GetPopularHotels.bind(this);
    this.ListFacilities = this.ListFacilities.bind(this);
    this.SubmitReview = this.SubmitReview.bind(this);
    this.InsertHotel = this.InsertHotel.bind(this);
  }

  Ping(request: DeepPartial<Empty>, metadata?: grpc.Metadata): Promise<PingResponse> {
    return this.rpc.unary(HotelServicePingDesc, Empty.fromPartial(request), metadata);
  }

  Search(request: DeepPartial<SearchRequest>, metadata?: grpc.Metadata): Promise<SearchResponse> {
    return this.rpc.unary(HotelServiceSearchDesc, SearchRequest.fromPartial(request), metadata);
  }

  GetHotel(request: DeepPartial<GetHotelRequest>, metadata?: grpc.Metadata): Promise<Hotel> {
    return this.rpc.unary(HotelServiceGetHotelDesc, GetHotelRequest.fromPartial(request), metadata);
  }

  GetRooms(request: DeepPartial<GetRoomsRequest>, metadata?: grpc.Metadata): Promise<RoomsResponse> {
    return this.rpc.unary(HotelServiceGetRoomsDesc, GetRoomsRequest.fromPartial(request), metadata);
  }

  GetReviews(request: DeepPartial<GetReviewsRequest>, metadata?: grpc.Metadata): Promise<ReviewsResponse> {
    return this.rpc.unary(HotelServiceGetReviewsDesc, GetReviewsRequest.fromPartial(request), metadata);
  }

  GetAvailability(
    request: DeepPartial<GetAvailabilityRequest>,
    metadata?: grpc.Metadata,
  ): Promise<AvailabilityResponse> {
    return this.rpc.unary(HotelServiceGetAvailabilityDesc, GetAvailabilityRequest.fromPartial(request), metadata);
  }

  GetPopularHotels(
    request: DeepPartial<GetPopularHotelsRequest>,
    metadata?: grpc.Metadata,
  ): Promise<PopularHotelsResponse> {
    return this.rpc.unary(HotelServiceGetPopularHotelsDesc, GetPopularHotelsRequest.fromPartial(request), metadata);
  }

  ListFacilities(request: DeepPartial<Empty>, metadata?: grpc.Metadata): Promise<ListFacilitiesResponse> {
    return this.rpc.unary(HotelServiceListFacilitiesDesc, Empty.fromPartial(request), metadata);
  }

  SubmitReview(request: DeepPartial<SubmitReviewRequest>, metadata?: grpc.Metadata): Promise<Review> {
    return this.rpc.unary(HotelServiceSubmitReviewDesc, SubmitReviewRequest.fromPartial(request), metadata);
  }

  InsertHotel(request: DeepPartial<InsertHotelRequest>, metadata?: grpc.Metadata): Promise<Hotel> {
    return this.rpc.unary(HotelServiceInsertHotelDesc, InsertHotelRequest.fromPartial(request), metadata);
  }
}

export const HotelServiceDesc = { serviceName: "travelohi.hotel.HotelService" };

export const HotelServicePingDesc: UnaryMethodDefinitionish = {
  methodName: "Ping",
  service: HotelServiceDesc,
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

export const HotelServiceSearchDesc: UnaryMethodDefinitionish = {
  methodName: "Search",
  service: HotelServiceDesc,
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

export const HotelServiceGetHotelDesc: UnaryMethodDefinitionish = {
  methodName: "GetHotel",
  service: HotelServiceDesc,
  requestStream: false,
  responseStream: false,
  requestType: {
    serializeBinary() {
      return GetHotelRequest.encode(this).finish();
    },
  } as any,
  responseType: {
    deserializeBinary(data: Uint8Array) {
      const value = Hotel.decode(data);
      return {
        ...value,
        toObject() {
          return value;
        },
      };
    },
  } as any,
};

export const HotelServiceGetRoomsDesc: UnaryMethodDefinitionish = {
  methodName: "GetRooms",
  service: HotelServiceDesc,
  requestStream: false,
  responseStream: false,
  requestType: {
    serializeBinary() {
      return GetRoomsRequest.encode(this).finish();
    },
  } as any,
  responseType: {
    deserializeBinary(data: Uint8Array) {
      const value = RoomsResponse.decode(data);
      return {
        ...value,
        toObject() {
          return value;
        },
      };
    },
  } as any,
};

export const HotelServiceGetReviewsDesc: UnaryMethodDefinitionish = {
  methodName: "GetReviews",
  service: HotelServiceDesc,
  requestStream: false,
  responseStream: false,
  requestType: {
    serializeBinary() {
      return GetReviewsRequest.encode(this).finish();
    },
  } as any,
  responseType: {
    deserializeBinary(data: Uint8Array) {
      const value = ReviewsResponse.decode(data);
      return {
        ...value,
        toObject() {
          return value;
        },
      };
    },
  } as any,
};

export const HotelServiceGetAvailabilityDesc: UnaryMethodDefinitionish = {
  methodName: "GetAvailability",
  service: HotelServiceDesc,
  requestStream: false,
  responseStream: false,
  requestType: {
    serializeBinary() {
      return GetAvailabilityRequest.encode(this).finish();
    },
  } as any,
  responseType: {
    deserializeBinary(data: Uint8Array) {
      const value = AvailabilityResponse.decode(data);
      return {
        ...value,
        toObject() {
          return value;
        },
      };
    },
  } as any,
};

export const HotelServiceGetPopularHotelsDesc: UnaryMethodDefinitionish = {
  methodName: "GetPopularHotels",
  service: HotelServiceDesc,
  requestStream: false,
  responseStream: false,
  requestType: {
    serializeBinary() {
      return GetPopularHotelsRequest.encode(this).finish();
    },
  } as any,
  responseType: {
    deserializeBinary(data: Uint8Array) {
      const value = PopularHotelsResponse.decode(data);
      return {
        ...value,
        toObject() {
          return value;
        },
      };
    },
  } as any,
};

export const HotelServiceListFacilitiesDesc: UnaryMethodDefinitionish = {
  methodName: "ListFacilities",
  service: HotelServiceDesc,
  requestStream: false,
  responseStream: false,
  requestType: {
    serializeBinary() {
      return Empty.encode(this).finish();
    },
  } as any,
  responseType: {
    deserializeBinary(data: Uint8Array) {
      const value = ListFacilitiesResponse.decode(data);
      return {
        ...value,
        toObject() {
          return value;
        },
      };
    },
  } as any,
};

export const HotelServiceSubmitReviewDesc: UnaryMethodDefinitionish = {
  methodName: "SubmitReview",
  service: HotelServiceDesc,
  requestStream: false,
  responseStream: false,
  requestType: {
    serializeBinary() {
      return SubmitReviewRequest.encode(this).finish();
    },
  } as any,
  responseType: {
    deserializeBinary(data: Uint8Array) {
      const value = Review.decode(data);
      return {
        ...value,
        toObject() {
          return value;
        },
      };
    },
  } as any,
};

export const HotelServiceInsertHotelDesc: UnaryMethodDefinitionish = {
  methodName: "InsertHotel",
  service: HotelServiceDesc,
  requestStream: false,
  responseStream: false,
  requestType: {
    serializeBinary() {
      return InsertHotelRequest.encode(this).finish();
    },
  } as any,
  responseType: {
    deserializeBinary(data: Uint8Array) {
      const value = Hotel.decode(data);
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
