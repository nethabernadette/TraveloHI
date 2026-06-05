// Real gRPC-Web adapter for user-service. All RPCs are auth-gated except
// CreateProfile (which is server-to-server from auth-service.Register).

import { userClient, authMeta, notifyIfAuthExpired } from "./client";
import type { PaymentMethod as PbPaymentMethod, Profile as PbProfile } from "../proto/user";
import type { UserProfile, PaymentMethodInfo } from "../data/types";

// avatarSrcFrom builds a renderable `data:<mime>;base64,<payload>` URL from
// the proto's raw bytes + content type, or returns "" when the profile has no
// avatar set. The server stores both columns; either being empty means there's
// no image to display.
function avatarSrcFrom(p: PbProfile): string {
  if (!p.avatarContentType || !p.avatarData || p.avatarData.length === 0) {
    return "";
  }
  // p.avatarData is a Uint8Array from ts-proto. We base64-encode it via the
  // browser's btoa(); converting through a binary string keeps multi-byte
  // payloads intact without pulling in a dependency.
  let binary = "";
  for (let i = 0; i < p.avatarData.length; i++) {
    binary += String.fromCharCode(p.avatarData[i]);
  }
  const b64 = btoa(binary);
  return `data:${p.avatarContentType};base64,${b64}`;
}

function toProfile(p: PbProfile): UserProfile {
  return {
    userId: p.userId,
    email: p.email,
    firstName: p.firstName,
    lastName: p.lastName,
    dob: p.dob,
    gender: p.gender,
    phone: p.phone,
    address: p.address,
    avatarSrc: avatarSrcFrom(p),
    subscribedToNewsletter: p.subscribedToNewsletter,
  };
}

function toPaymentMethod(pm: PbPaymentMethod): PaymentMethodInfo {
  return {
    id: pm.id,
    userId: pm.userId,
    brand: pm.brand,
    last4: pm.last4,
    holderName: pm.holderName,
    expMonth: pm.expMonth,
    expYear: pm.expYear,
    createdAt: pm.createdAt,
  };
}

export async function getProfile(): Promise<UserProfile> {
  try {
    const res = await userClient.GetProfile({ userId: "" }, authMeta());
    return toProfile(res);
  } catch (err) {
    notifyIfAuthExpired(err);
    throw err;
  }
}

export async function updateProfile(data: Partial<UserProfile>): Promise<UserProfile> {
  const res = await userClient.UpdateProfile(
    {
      userId: "",
      firstName: data.firstName ?? "",
      lastName: data.lastName ?? "",
      phone: data.phone ?? "",
      address: data.address ?? "",
      avatarDataUrl: "",
    },
    authMeta(),
  );
  return toProfile(res);
}

// updateAvatar uploads a new profile picture inline as a base64 data URL.
// The server decodes the bytes and stores them in the profile's bytea column;
// the response carries the same bytes back so the caller can re-render the
// updated avatar without a separate fetch.
export async function updateAvatar(dataUrl: string): Promise<UserProfile> {
  const res = await userClient.UpdateProfile(
    {
      userId: "",
      firstName: "",
      lastName: "",
      phone: "",
      address: "",
      avatarDataUrl: dataUrl,
    },
    authMeta(),
  );
  return toProfile(res);
}

export async function setNewsletterSubscription(subscribed: boolean): Promise<void> {
  await userClient.SetNewsletterSubscription({ userId: "", subscribed }, authMeta());
}

export async function listPaymentMethods(): Promise<PaymentMethodInfo[]> {
  const res = await userClient.ListPaymentMethods({ userId: "" }, authMeta());
  return res.methods.map(toPaymentMethod);
}

export async function addPaymentMethod(data: {
  cardNumber: string;
  holderName: string;
  expMonth: number;
  expYear: number;
  cvv: string;
}): Promise<PaymentMethodInfo> {
  const res = await userClient.AddPaymentMethod(
    {
      userId: "",
      cardNumber: data.cardNumber,
      holderName: data.holderName,
      expMonth: data.expMonth,
      expYear: data.expYear,
      cvv: data.cvv,
    },
    authMeta(),
  );
  return toPaymentMethod(res);
}

export async function removePaymentMethod(id: string): Promise<void> {
  await userClient.RemovePaymentMethod({ userId: "", id }, authMeta());
}

// ---- Bank accounts ----

export interface BankAccountInfo {
  id: string;
  userId: string;
  bankName: string;
  holderName: string;
  accountLast4: string;
  createdAt: number;
}

export async function listBankAccounts(): Promise<BankAccountInfo[]> {
  try {
    const res = await userClient.ListBankAccounts({ userId: "" }, authMeta());
    return res.accounts.map((a) => ({
      id: a.id,
      userId: a.userId,
      bankName: a.bankName,
      holderName: a.holderName,
      accountLast4: a.accountLast4,
      createdAt: a.createdAt,
    }));
  } catch (err) {
    notifyIfAuthExpired(err);
    throw err;
  }
}

export async function addBankAccount(data: {
  bankName: string;
  holderName: string;
  accountNumber: string;
}): Promise<BankAccountInfo> {
  const a = await userClient.AddBankAccount(
    { userId: "", bankName: data.bankName, holderName: data.holderName, accountNumber: data.accountNumber },
    authMeta(),
  );
  return {
    id: a.id,
    userId: a.userId,
    bankName: a.bankName,
    holderName: a.holderName,
    accountLast4: a.accountLast4,
    createdAt: a.createdAt,
  };
}

export async function removeBankAccount(id: string): Promise<void> {
  await userClient.RemoveBankAccount({ userId: "", id }, authMeta());
}
