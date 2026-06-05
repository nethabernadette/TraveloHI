// Real gRPC-Web adapter for admin-service. RoleGate enforces role==admin
// server-side; this thin wrapper just forwards the bearer.

import { adminClient, authMeta } from "./client";
import type {
  AdminUser as PbAdminUser,
  AuditLogEntry as PbAuditLogEntry,
  PromoCode as PbPromoCode,
} from "../proto/admin";
import type { AdminUser, AuditLogEntry } from "../data/types";
import type { PromoCode } from "../data/types";

function toAdminUser(u: PbAdminUser): AdminUser {
  return {
    userId: u.userId,
    email: u.email,
    role: u.role,
    isBanned: u.isBanned,
    createdAt: u.createdAt,
  };
}

function toAuditLog(a: PbAuditLogEntry): AuditLogEntry {
  return {
    id: a.id,
    adminUserId: a.adminUserId,
    action: a.action,
    target: a.target,
    metadataJson: a.metadataJson,
    createdAt: a.createdAt,
  };
}

function toPromoCode(p: PbPromoCode): PromoCode {
  return {
    code: p.code,
    discountAmount: p.discountAmount,
    currency: p.currency,
    expiresAt: p.expiresAt,
    maxRedemptions: p.maxRedemptions,
    redeemedCount: p.redeemedCount,
  };
}

export async function listUsers(
  page = 1,
  pageSize = 50,
  emailSearch = "",
): Promise<{ users: AdminUser[]; total: number }> {
  const res = await adminClient.ListUsers(
    { page, pageSize, emailContains: emailSearch },
    authMeta(),
  );
  return { users: res.users.map(toAdminUser), total: res.total };
}

export async function banUser(userId: string, reason = "admin action"): Promise<void> {
  await adminClient.BanUser({ userId, reason }, authMeta());
}

export async function unbanUser(userId: string): Promise<void> {
  await adminClient.UnbanUser({ userId }, authMeta());
}

export async function listAdminPromoCodes(): Promise<PromoCode[]> {
  const res = await adminClient.ListPromoCodes({}, authMeta());
  return res.codes.map(toPromoCode);
}

export async function insertPromoCode(data: {
  code: string;
  discountAmount: number;
  currency: string;
  expiresAt: number;
  maxRedemptions: number;
}): Promise<PromoCode> {
  const res = await adminClient.InsertPromoCode(data, authMeta());
  return toPromoCode(res);
}

// updatePromoCode targets an existing promo by `code`. Only the mutable
// fields are sent — `currency` and `redeemed_count` aren't editable from
// the admin UI (they'd invalidate already-redeemed records). The backend
// is the source of truth for "does this code exist" and rejects unknown
// codes with NOT_FOUND.
export async function updatePromoCode(data: {
  code: string;
  discountAmount: number;
  expiresAt: number;
  maxRedemptions: number;
}): Promise<PromoCode> {
  const res = await adminClient.UpdatePromoCode(data, authMeta());
  return toPromoCode(res);
}

export async function sendNewsletter(
  subject: string,
  bodyHtml: string,
  subscribersOnly = true,
): Promise<{ sentCount: number; failedCount: number }> {
  const res = await adminClient.SendNewsletter(
    { subject, bodyHtml, subscribersOnly },
    authMeta(),
  );
  return { sentCount: res.sentCount, failedCount: res.failedCount };
}

export async function getAuditLog(page = 1, pageSize = 50): Promise<{ entries: AuditLogEntry[]; total: number }> {
  const res = await adminClient.GetAuditLog({ page, pageSize }, authMeta());
  return { entries: res.entries.map(toAuditLog), total: res.total };
}

// ---- Catalog onboarding ----

export async function insertHotel(data: {
  name: string;
  city: string;
  country: string;
  description: string;
  starRating: number;
  // Legacy URL list — left in place so seed-style URL inputs still work.
  images: string[];
  // Multi-file upload: byte payloads + their MIME types. Paired by index.
  imageData?: Uint8Array[];
  imageContentTypes?: string[];
  facilityIds: string[];
}): Promise<{ hotelId: string; name: string }> {
  const res = await adminClient.InsertHotel(
    {
      name: data.name,
      city: data.city,
      country: data.country,
      description: data.description,
      starRating: data.starRating,
      images: data.images,
      imageData: data.imageData ?? [],
      imageContentTypes: data.imageContentTypes ?? [],
      facilityIds: data.facilityIds,
    },
    authMeta(),
  );
  return { hotelId: res.hotelId, name: res.name };
}

export async function insertAirline(data: {
  code: string;
  name: string;
  logoUrl: string;
  // Optional file upload for the logo. When present the backend stores bytea
  // and serves it back as a data URL through Airline.logo_url.
  logoData?: Uint8Array;
  logoContentType?: string;
}): Promise<{ airlineId: string; code: string }> {
  const res = await adminClient.InsertAirline(
    {
      code: data.code,
      name: data.name,
      logoUrl: data.logoUrl,
      logoData: data.logoData ?? new Uint8Array(),
      logoContentType: data.logoContentType ?? "",
    },
    authMeta(),
  );
  return { airlineId: res.airlineId, code: res.code };
}
