

import { BrowserHeaders } from "browser-headers";
import { AuthServiceClientImpl, GrpcWebImpl } from "../proto/auth";
import { FlightServiceClientImpl, GrpcWebImpl as FlightGrpc } from "../proto/flight";
import { HotelServiceClientImpl, GrpcWebImpl as HotelGrpc } from "../proto/hotel";
import { SearchServiceClientImpl, GrpcWebImpl as SearchGrpc } from "../proto/search";
import { WalletServiceClientImpl, GrpcWebImpl as WalletGrpc } from "../proto/wallet";
import { UserServiceClientImpl, GrpcWebImpl as UserGrpc } from "../proto/user";
import { BookingServiceClientImpl, GrpcWebImpl as BookingGrpc } from "../proto/booking";
import { AdminServiceClientImpl, GrpcWebImpl as AdminGrpc } from "../proto/admin";
import { ChatServiceClientImpl, GrpcWebImpl as ChatGrpc } from "../proto/chat";
import { GameServiceClientImpl, GrpcWebImpl as GameGrpc } from "../proto/game";

const GRPC_URL = (import.meta as any).env.VITE_GRPC_WEB_URL ?? "http://localhost:8080";

const rpc = new GrpcWebImpl(GRPC_URL, { debug: false });

export const authClient = new AuthServiceClientImpl(rpc);
export const flightClient = new FlightServiceClientImpl(new FlightGrpc(GRPC_URL, { debug: false }));
export const hotelClient = new HotelServiceClientImpl(new HotelGrpc(GRPC_URL, { debug: false }));
export const searchClient = new SearchServiceClientImpl(new SearchGrpc(GRPC_URL, { debug: false }));
export const walletClient = new WalletServiceClientImpl(new WalletGrpc(GRPC_URL, { debug: false }));
export const userClient = new UserServiceClientImpl(new UserGrpc(GRPC_URL, { debug: false }));
export const bookingClient = new BookingServiceClientImpl(new BookingGrpc(GRPC_URL, { debug: false }));
export const adminClient = new AdminServiceClientImpl(new AdminGrpc(GRPC_URL, { debug: false }));
export const chatClient = new ChatServiceClientImpl(new ChatGrpc(GRPC_URL, { debug: false }));
export const gameClient = new GameServiceClientImpl(new GameGrpc(GRPC_URL, { debug: false }));

 
export function authMeta(): BrowserHeaders {
  const headers = new BrowserHeaders();
  const token = window.localStorage.getItem("travelohi.access_token");
  if (token) headers.set("authorization", `Bearer ${token}`);
  return headers;
}


const ACCESS = "travelohi.access_token";
const REFRESH = "travelohi.refresh_token";
const USER_ID = "travelohi.user_id";
const ROLE = "travelohi.role";
const EMAIL = "travelohi.email";

export const session = {
  save(t: { accessToken: string; refreshToken: string; userId: string; role: string; email: string }) {
    window.localStorage.setItem(ACCESS, t.accessToken);
    window.localStorage.setItem(REFRESH, t.refreshToken);
    window.localStorage.setItem(USER_ID, t.userId);
    window.localStorage.setItem(ROLE, t.role);
    window.localStorage.setItem(EMAIL, t.email);
  },
  clear() {
    [ACCESS, REFRESH, USER_ID, ROLE, EMAIL].forEach((k) => window.localStorage.removeItem(k));
  },
  read() {
    return {
      accessToken: window.localStorage.getItem(ACCESS) ?? "",
      refreshToken: window.localStorage.getItem(REFRESH) ?? "",
      userId: window.localStorage.getItem(USER_ID) ?? "",
      role: window.localStorage.getItem(ROLE) ?? "",
      email: window.localStorage.getItem(EMAIL) ?? "",
    };
  },
};


const AUTH_EXPIRY_PATTERNS = [
  "session_superseded",
  "invalid token",
  "no_active_session",
  "missing bearer token",
];

export function notifyIfAuthExpired(err: unknown): void {
  const msg = (err as { message?: string })?.message?.toLowerCase() ?? "";
  if (!msg) return;


  for (const needle of AUTH_EXPIRY_PATTERNS) {
    if (msg.includes(needle)) {
      window.dispatchEvent(new CustomEvent("auth:expired", { detail: { reason: needle } }));
      return;
    }
  }
}
