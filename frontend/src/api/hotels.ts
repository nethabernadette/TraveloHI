// Real gRPC-Web adapter for hotel-service. Mirrors data/api.ts signatures so
// pages can swap their imports with a single line.

import { hotelClient, authMeta } from "./client";
import {
  HotelSort,
  type Hotel as PbHotel,
  type Facility as PbFacility,
  type RoomType as PbRoomType,
  type Review as PbReview,
  type Availability as PbAvailability,
} from "../proto/hotel";
import type { Hotel, Facility, RoomType, Review, Availability, OrderItem } from "../data/types";
import type { HotelSearchParams } from "../data/api";

function mapSort(s: HotelSearchParams["sort"]): HotelSort {
  switch (s) {
    case "rating_desc": return HotelSort.RATING_DESC;
    case "price_asc": return HotelSort.PRICE_ASC;
    case "price_desc": return HotelSort.PRICE_DESC;
    case "rooms_desc": return HotelSort.ROOMS_DESC;
    case "reviews_desc": return HotelSort.REVIEWS_DESC;
    default: return HotelSort.RATING_DESC;
  }
}

function toFacility(f: PbFacility): Facility {
  return { id: f.id, name: f.name, icon: f.icon };
}

function toHotel(h: PbHotel): Hotel {
  return {
    id: h.id,
    name: h.name,
    city: h.city,
    country: h.country,
    address: h.address ?? "",
    description: h.description,
    starRating: h.starRating,
    images: h.images ?? [],
    facilities: (h.facilities ?? []).map(toFacility),
    avgCleanliness: h.avgCleanliness,
    avgComfort: h.avgComfort,
    avgLocation: h.avgLocation,
    avgService: h.avgService,
    reviewCount: h.reviewCount,
  };
}

function toRoom(r: PbRoomType): RoomType {
  return {
    id: r.id,
    hotelId: r.hotelId,
    name: r.name,
    capacity: r.capacity,
    basePrice: r.basePrice,
    currency: r.currency,
    totalRooms: r.totalRooms,
    roomFacilities: r.roomFacilities ?? [],
  };
}

function toReview(r: PbReview): Review {
  return {
    id: r.id,
    hotelId: r.hotelId,
    userId: r.userId,
    authorLabel: r.authorLabel,
    authorAvatarUrl: r.authorAvatarUrl,
    anonymous: r.anonymous,
    ratingCleanliness: r.ratingCleanliness,
    ratingComfort: r.ratingComfort,
    ratingLocation: r.ratingLocation,
    ratingService: r.ratingService,
    comment: r.comment,
    createdAt: r.createdAt,
  };
}

function toAvailability(a: PbAvailability): Availability {
  return { roomTypeId: a.roomTypeId, date: a.date, availableCount: a.availableCount };
}

export async function searchHotels(
  params: HotelSearchParams,
): Promise<{ hotels: Hotel[]; total: number; page: number; pageSize: number }> {
  const res = await hotelClient.Search({
    city: params.city ?? "",
    minStars: params.minStars ?? 0,
    sort: mapSort(params.sort),
    page: params.page ?? 1,
    pageSize: params.pageSize ?? 20,
    facilityIds: params.facilityIds ?? [],
    // hotel.proto's SearchRequest does NOT have min/max price fields.
    // SearchResultPage applies the price-range filter on the returned
    // hotels using the post-hydrated `minPrice` field below. See the
    // "Data limitation" note in the Search Result Page docs.
  });
  // Hydrate min-price per hotel via GetRooms in parallel so the UI's "From $X"
  // chip works. Cheap enough at 20/page on seeded data.
  const hotels = await Promise.all(
    res.hotels.map(async (h) => {
      const base = toHotel(h);
      try {
        const rooms = await hotelClient.GetRooms({ hotelId: h.id });
        const min = rooms.rooms.reduce<number | undefined>((acc, r) => {
          if (acc === undefined || r.basePrice < acc) return r.basePrice;
          return acc;
        }, undefined);
        return { ...base, minPrice: min };
      } catch {
        return base;
      }
    }),
  );
  return { hotels, total: res.total, page: res.page, pageSize: res.pageSize };
}

export async function getHotel(id: string): Promise<Hotel | undefined> {
  try {
    const h = await hotelClient.GetHotel({ id });
    return toHotel(h);
  } catch {
    return undefined;
  }
}

export async function getRooms(hotelId: string): Promise<RoomType[]> {
  const res = await hotelClient.GetRooms({ hotelId });
  return res.rooms.map(toRoom);
}

export async function getReviews(
  hotelId: string,
  page = 1,
  pageSize = 10,
): Promise<{ reviews: Review[]; total: number }> {
  const res = await hotelClient.GetReviews({ hotelId, page, pageSize });
  return { reviews: res.reviews.map(toReview), total: res.total };
}

export async function getAvailability(
  hotelId: string,
  from: string,
  to: string,
): Promise<Availability[]> {
  const res = await hotelClient.GetAvailability({ hotelId, from, to });
  return res.availabilities.map(toAvailability);
}

export async function getPopularHotels(limit = 5): Promise<Hotel[]> {
  const res = await hotelClient.GetPopularHotels({ limit });
  // Hydrate min-price per hotel via GetRooms (same as searchHotels) so the
  // Home "From $X/night" chip renders. The Hotel proto carries no price, so
  // the cheapest room's base price is the displayed "from" price.
  return Promise.all(
    res.hotels.map(async (h) => {
      const base = toHotel(h);
      try {
        const rooms = await hotelClient.GetRooms({ hotelId: h.id });
        const min = rooms.rooms.reduce<number | undefined>((acc, r) => {
          if (acc === undefined || r.basePrice < acc) return r.basePrice;
          return acc;
        }, undefined);
        return { ...base, minPrice: min };
      } catch {
        return base;
      }
    }),
  );
}

export async function listFacilitiesAsync(): Promise<Facility[]> {
  const res = await hotelClient.ListFacilities({});
  return res.facilities.map(toFacility);
}

// Backwards-compatible alias so pages that imported `listFacilities` from the
// old data/api.ts shim can switch with a one-line import change.
export const listFacilities = listFacilitiesAsync;

// submitHotelReview is the canonical entry point — hits hotel.SubmitReview
// with a known hotelId. The UI exposes a single 1–5 slider so we mirror the
// same value into all four rating axes (cleanliness / comfort / location /
// service) to satisfy the server-side range validation. Callers must already
// be authenticated; the auth-bearer is forwarded via authMeta().
export async function submitHotelReview(
  hotelId: string,
  orderId: string,
  orderItemId: string,
  data: { rating: number; comment: string; anonymous: boolean },
): Promise<Review> {
  // hotelId is advisory — the server derives the authoritative hotel from the
  // booked order item and gates eligibility (paid + completed + owner + not
  // already reviewed). orderId/orderItemId are required.
  const r = await hotelClient.SubmitReview(
    {
      hotelId,
      orderId,
      orderItemId,
      anonymous: data.anonymous,
      ratingCleanliness: data.rating,
      ratingComfort: data.rating,
      ratingLocation: data.rating,
      ratingService: data.rating,
      comment: data.comment,
    },
    authMeta(),
  );
  return toReview(r);
}

// submitReview is the OrderItem-flavoured variant used by HistoryPage. Hotel
// cart items embed the hotel id in their refId as "<hotel_id>:<room_type_id>";
// we cut the hotel id out and pass the order + item ids so the backend can
// verify the booking. Flight items have no corresponding RPC.
export async function submitReview(
  orderId: string,
  item: Pick<OrderItem, "id" | "kind" | "refId" | "displayName">,
  data: { rating: number; comment: string; anonymous: boolean },
): Promise<Review> {
  if (item.kind !== "HOTEL_ITEM") {
    throw new Error("Reviews are only supported for hotel bookings right now");
  }
  const hotelId = item.refId.includes(":") ? item.refId.split(":")[0] : item.refId;
  return submitHotelReview(hotelId, orderId, item.id, data);
}
