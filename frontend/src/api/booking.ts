// Real gRPC-Web adapter for booking-service. All RPCs are auth-gated.

import { bookingClient, authMeta } from "./client";
import {
  ItemKind,
  PaymentMethod as PbPaymentMethod,
  type Cart as PbCart,
  type Order as PbOrder,
} from "../proto/booking";
import type { Cart, Order, CartItem, OrderItem, ItemKind as UiItemKind, OrderStatus, PaymentMethodType } from "../data/types";

function toItemKind(k: ItemKind): UiItemKind {
  return k === ItemKind.FLIGHT_ITEM ? "FLIGHT_ITEM" : "HOTEL_ITEM";
}

function fromItemKind(k: UiItemKind): ItemKind {
  return k === "FLIGHT_ITEM" ? ItemKind.FLIGHT_ITEM : ItemKind.HOTEL_ITEM;
}

function toCart(c: PbCart): Cart {
  return {
    userId: c.userId,
    items: c.items.map<CartItem>((i) => ({
      id: i.id,
      kind: toItemKind(i.kind),
      refId: i.refId,
      displayName: i.displayName,
      quantity: i.quantity,
      unitPrice: i.unitPrice,
      currency: i.currency,
      expiresAt: i.expiresAt,
      addedAt: i.addedAt,
      checkInDate: i.checkInDate ?? "",
      checkOutDate: i.checkOutDate ?? "",
    })),
    promoCode: c.promoCode,
    discount: c.discount,
    subtotal: c.subtotal,
    total: c.total,
    currency: c.currency,
    hasExpiredItems: c.hasExpiredItems,
  };
}

function toOrder(o: PbOrder): Order {
  const statusMap: Record<number, OrderStatus> = { 1: "PENDING", 2: "CONFIRMED", 3: "EXPIRED", 4: "CANCELLED" };
  const payMap: Record<number, PaymentMethodType> = { 1: "WALLET", 2: "CARD" };
  return {
    id: o.id,
    userId: o.userId,
    status: statusMap[o.status] ?? "CANCELLED",
    paymentMethod: payMap[o.paymentMethod] ?? "WALLET",
    promoCode: o.promoCode,
    discount: o.discount,
    subtotal: o.subtotal,
    total: o.total,
    currency: o.currency,
    createdAt: o.createdAt,
    reservationDate: o.reservationDate ?? 0,
    items: o.items.map<OrderItem>((i) => ({
      id: i.id,
      kind: toItemKind(i.kind),
      refId: i.refId,
      displayName: i.displayName,
      quantity: i.quantity,
      unitPrice: i.unitPrice,
    })),
  };
}

export async function getCart(): Promise<Cart> {
  const res = await bookingClient.GetCart({}, authMeta());
  return toCart(res);
}

// FlightAddOns carries the optional seat + luggage choices made on the
// FlightDetailPage. Both fields are flight-only and ignored for hotel adds.
// The backend (booking-service.lookupCatalog) refuses on a taken seat or an
// unknown id, so a forged frontend can't bypass the seat-availability rule.
export interface FlightAddOns {
  seatId?: string;
  luggageAddonId?: string;
}

// HotelDates carries the chosen stay window. Both fields are hotel-only and
// ignored for flight adds. When supplied together, the backend computes the
// number of nights and prices the row as room.basePrice × nights.
export interface HotelDates {
  checkInDate?: string;  // ISO YYYY-MM-DD
  checkOutDate?: string; // ISO YYYY-MM-DD
}

export async function addToCart(
  kind: UiItemKind,
  refId: string,
  quantity: number,
  addOns: FlightAddOns & HotelDates = {},
): Promise<Cart> {
  const res = await bookingClient.AddToCart(
    {
      kind: fromItemKind(kind),
      refId,
      quantity,
      seatId: addOns.seatId ?? "",
      luggageAddonId: addOns.luggageAddonId ?? "",
      checkInDate: addOns.checkInDate ?? "",
      checkOutDate: addOns.checkOutDate ?? "",
    },
    authMeta(),
  );
  return toCart(res);
}

// updateCartItemDates patches a hotel cart row's stay window. The backend
// recomputes unit_price from the live room rate × nights so the cart total
// stays correct. Throws on validation errors (e.g. check_out not after
// check_in) — callers should surface the message verbatim.
export async function updateCartItemDates(
  itemId: string,
  checkInDate: string,
  checkOutDate: string,
): Promise<Cart> {
  const res = await bookingClient.UpdateCartItem(
    { itemId, quantity: 0, checkInDate, checkOutDate },
    authMeta(),
  );
  return toCart(res);
}

export async function removeCartItem(itemId: string): Promise<Cart> {
  const res = await bookingClient.RemoveCartItem({ itemId }, authMeta());
  return toCart(res);
}

export async function applyPromo(code: string): Promise<{ cart: Cart; error?: string }> {
  try {
    const res = await bookingClient.ApplyPromo({ code }, authMeta());
    return { cart: toCart(res) };
  } catch (err) {
    const msg = (err as Error)?.message ?? "Invalid promo code";
    const fallback = await getCart().catch(() => null);
    return { cart: fallback ?? ({} as Cart), error: msg };
  }
}

export async function checkout(
  paymentMethod: PaymentMethodType,
  paymentMethodId = "",
): Promise<{ order: Order; error?: string }> {
  try {
    const idempotencyKey = `co-${Date.now()}-${Math.random().toString(36).slice(2, 8)}`;
    const res = await bookingClient.Checkout(
      {
        paymentMethod: paymentMethod === "WALLET" ? PbPaymentMethod.WALLET : PbPaymentMethod.CARD,
        idempotencyKey,
        paymentMethodId,
      },
      authMeta(),
    );
    return { order: toOrder(res) };
  } catch (err) {
    const raw = (err as Error)?.message ?? "";
    // Map common server rejections to friendly copy. The wallet debit failure
    // arrives wrapped as "wallet debit: ... insufficient funds".
    let friendly = raw || "Checkout failed";
    const lower = raw.toLowerCase();
    if (lower.includes("insufficient")) {
      friendly = "Insufficient HI-Wallet balance. Top up with a coupon or choose another payment method.";
    } else if (lower.includes("expired")) {
      friendly = "One or more items in your cart have expired and can't be checked out.";
    } else if (lower.includes("payment method") || lower.includes("card")) {
      friendly = "Please select a registered payment method.";
    }
    return { order: null as any, error: friendly };
  }
}

export async function getOrders(): Promise<Order[]> {
  const res = await bookingClient.GetOrders({ page: 1, pageSize: 50 }, authMeta());
  return res.orders.map(toOrder);
}

function filterOrders(orders: Order[], filter?: "all" | "flights" | "hotels", search?: string): Order[] {
  let out = orders;
  if (filter === "flights") out = out.filter((o) => o.items.some((i) => i.kind === "FLIGHT_ITEM"));
  else if (filter === "hotels") out = out.filter((o) => o.items.some((i) => i.kind === "HOTEL_ITEM"));
  if (search && search.trim()) {
    const q = search.toLowerCase();
    out = out.filter((o) => o.items.some((i) => i.displayName.toLowerCase().includes(q)));
  }
  return out;
}

// An order is "ongoing" when it's a paid (CONFIRMED) order whose reservation
// date (flight departure / hotel check-out) has NOT passed yet. This is the
// PDF's definition ("ongoing means the reservation date has not passed") and
// avoids needing a CONFIRMED→EXPIRED status cron. Orders with reservationDate
// 0 (unknown) are treated as ongoing so nothing silently disappears.
function isOngoing(o: Order, nowSec: number): boolean {
  if (o.status !== "CONFIRMED") return false;
  return o.reservationDate === 0 || o.reservationDate >= nowSec;
}

export async function getOngoingTickets(filter?: "all" | "flights" | "hotels", search?: string): Promise<Order[]> {
  const all = await getOrders();
  const now = Math.floor(Date.now() / 1000);
  return filterOrders(all.filter((o) => isOngoing(o, now)), filter, search);
}

// getHistoryOrders surfaces only past / inactive orders so it doesn't show
// the same rows My Tickets does. The spec scopes History to "paid and
// expired" plus cancelled — i.e. everything that is no longer ongoing.
// Until a backend job flips CONFIRMED rows to EXPIRED at the booking
// deadline, History will be limited to whatever orders are EXPIRED or
// CANCELLED in the DB. CONFIRMED rows continue to appear on My Tickets,
// which is the correct destination for "paid and ongoing".
export async function getHistoryOrders(filter?: "all" | "flights" | "hotels", search?: string): Promise<Order[]> {
  const all = await getOrders();
  const now = Math.floor(Date.now() / 1000);
  // History = anything no longer ongoing: explicitly EXPIRED/CANCELLED, OR a
  // paid order whose reservation date has now passed (the date-derived
  // "expired" the PDF describes, without a backend status cron).
  const past = all.filter((o) => {
    if (o.status === "EXPIRED" || o.status === "CANCELLED") return true;
    if (o.status === "CONFIRMED" && o.reservationDate > 0 && o.reservationDate < now) return true;
    return false;
  });
  return filterOrders(past, filter, search);
}
