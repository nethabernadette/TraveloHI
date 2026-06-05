

import { walletClient, authMeta, notifyIfAuthExpired } from "./client";

export async function getWalletBalance(): Promise<{ balance: number; currency: string }> {
  try {
    
    const res = await walletClient.GetBalance({ userId: "" }, authMeta());
    return { balance: res.amount, currency: res.currency || "USD" };
  } catch (err) {
    notifyIfAuthExpired(err);
    throw err;
  }
}


export async function redeemCoupon(code: string): Promise<{ amount: number; currency: string }> {
  try {
    
    const entry = await walletClient.RedeemCoupon({ userId: "", code: code.trim() }, authMeta());
    return { amount: entry.amount, currency: entry.currency || "USD" };
  } catch (err) {
    notifyIfAuthExpired(err);
    const raw = (err as { message?: string }).message?.toLowerCase() ?? "";
    if (raw.includes("already redeemed")) {
      throw new Error("You've already redeemed this coupon.");
    }
    if (raw.includes("invalid") || raw.includes("fully redeemed") || raw.includes("not found")) {
      throw new Error("That coupon code is invalid or has been fully redeemed.");
    }
    throw new Error("Couldn't redeem that coupon. Please try again.");
  }
}
