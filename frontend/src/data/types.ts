// Domain types matching the proto contracts. Used by the mock data layer and
// will be replaced by generated proto types once ts-proto stubs are available.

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
  airline: Airline;
  flightNumber: string;
  origin: Airport;
  destination: Airport;
  departureAt: number; // unix seconds
  arrivalAt: number;
  transitCount: number;
  basePrice: number; // minor units (cents)
  currency: string;
  totalSeats: number;
  availableSeats: number;
}

export type SeatClass = "ECONOMY" | "BUSINESS" | "FIRST";

export interface Seat {
  id: string;
  flightId: string;
  row: number;
  col: string;
  seatClass: SeatClass;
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
  airport: Airport;
  rank: number;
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
  address: string;
  description: string;
  starRating: number;
  images: string[];
  facilities: Facility[];
  avgCleanliness: number;
  avgComfort: number;
  avgLocation: number;
  avgService: number;
  reviewCount: number;
  minPrice?: number; // derived for search results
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
  /** Reviewer's real name when not anonymous, or "Anonymous User" when anonymous. */
  authorLabel: string;
  /** Avatar as a ready-to-render data URL; empty when anonymous or no picture. */
  authorAvatarUrl: string;
  anonymous: boolean;
  ratingCleanliness: number;
  ratingComfort: number;
  ratingLocation: number;
  ratingService: number;
  comment: string;
  createdAt: number;
}

export interface Availability {
  roomTypeId: string;
  date: string;
  availableCount: number;
}

export interface Promo {
  id: string;
  title: string;
  description: string;
  gradient: string;
  icon: string;
  // Unix-seconds expiry. Treated as "ongoing forever" when omitted or 0 —
  // useful for evergreen marketing tiles. HomePage filters by `now < expiresAt`
  // when present, so admin-sourced promos and mock tiles share one filter.
  expiresAt?: number;
}

// ---- Cart & Orders (booking.proto) ----

export type ItemKind = "FLIGHT_ITEM" | "HOTEL_ITEM";
export type PaymentMethodType = "WALLET" | "CARD";
export type OrderStatus = "PENDING" | "CONFIRMED" | "EXPIRED" | "CANCELLED";

export interface CartItem {
  id: string;
  kind: ItemKind;
  refId: string;
  displayName: string;
  quantity: number;
  unitPrice: number;
  currency: string;
  expiresAt: number; // unix seconds — for FLIGHT_ITEM: flight.departure_at
  addedAt: number;
  // HOTEL_ITEM only — ISO YYYY-MM-DD strings. Empty for flight rows.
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

export interface PromoCode {
  code: string;
  discountAmount: number;
  currency: string;
  expiresAt: number;
  maxRedemptions: number;
  redeemedCount: number;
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
  paymentMethod: PaymentMethodType;
  promoCode: string;
  discount: number;
  subtotal: number;
  total: number;
  currency: string;
  createdAt: number;
  items: OrderItem[];
  // Latest reservation moment (flight departure / hotel check-out), unix
  // seconds. 0 when unknown. Used to split ongoing vs expired by date.
  reservationDate: number;
}

// ---- User profile (user.proto) ----

export interface UserProfile {
  userId: string;
  email: string;
  firstName: string;
  lastName: string;
  dob: string;
  gender: string;
  phone: string;
  address: string;
  // Renderable data URL ("data:image/png;base64,…") built client-side from
  // the proto's avatar_data + avatar_content_type fields. Empty when no avatar
  // is set. Pages render with `<img src={profile.avatarSrc}>` or as a CSS
  // background-image — no separate fetch required.
  avatarSrc: string;
  subscribedToNewsletter: boolean;
}

export interface PaymentMethodInfo {
  id: string;
  userId: string;
  brand: string;   // "VISA" | "MASTERCARD" | "AMEX"
  last4: string;
  holderName: string;
  expMonth: number;
  expYear: number;
  createdAt: number;
}

// ---- Admin (admin.proto) ----

export interface AdminUser {
  userId: string;
  email: string;
  role: string;
  isBanned: boolean;
  createdAt: number;
}

export interface AuditLogEntry {
  id: string;
  adminUserId: string;
  action: string;
  target: string;
  metadataJson: string;
  createdAt: number;
}

// ---- Chat (chat.proto) ----

export interface Conversation {
  id: string;
  userId: string;
  userEmail: string;
  lastMessageAt: number;
  unreadForAdmin: number;
  unreadForUser: number;
  // Identity fields populated only for admin consumers; empty otherwise.
  userFirstName: string;
  userLastName: string;
  userAvatarUrl: string;     // already a `data:` URL or ""
  lastMessagePreview: string;
}

export interface ChatMessage {
  id: string;
  conversationId: string;
  senderId: string;
  senderRole: "user" | "admin";
  body: string;
  createdAt: number;
  seenAt: number;
  // pending=true means the row is an optimistic insert awaiting the server
  // echo. The bubble renders with a "sending…" hint and no checkmark yet.
  pending?: boolean;
  // clientMsgId matches the optimistic row to its server-confirmed echo.
  clientMsgId?: string;
}

