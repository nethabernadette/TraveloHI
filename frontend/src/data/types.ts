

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
  departureAt: number; 
  arrivalAt: number;
  transitCount: number;
  basePrice: number; 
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
  minPrice?: number; 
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


  expiresAt?: number;
}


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
  
  
  reservationDate: number;
}


export interface UserProfile {
  userId: string;
  email: string;
  firstName: string;
  lastName: string;
  dob: string;
  gender: string;
  phone: string;
  address: string;


  avatarSrc: string;
  subscribedToNewsletter: boolean;
}

export interface PaymentMethodInfo {
  id: string;
  userId: string;
  brand: string;   
  last4: string;
  holderName: string;
  expMonth: number;
  expYear: number;
  createdAt: number;
}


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


export interface Conversation {
  id: string;
  userId: string;
  userEmail: string;
  lastMessageAt: number;
  unreadForAdmin: number;
  unreadForUser: number;
  
  userFirstName: string;
  userLastName: string;
  userAvatarUrl: string;     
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
  
  
  pending?: boolean;
  
  clientMsgId?: string;
}

