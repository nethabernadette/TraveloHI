// Real gRPC-Web adapter for wallet-service. Auth-gated — pages must call this
// while a JWT is in localStorage so authMeta() can forward it as a Bearer.

import { walletClient, authMeta, notifyIfAuthExpired } from "./client";

export async function getWalletBalance(): Promise<{ balance: number; currency: string }> {
  try {
    // user_id is ignored when the AuthInterceptor injects it from ctx; we send "".
    const res = await walletClient.GetBalance({ userId: "" }, authMeta());
    return { balance: res.amount, currency: res.currency || "USD" };
  } catch (err) {
    notifyIfAuthExpired(err);
    throw err;
  }
}

/**
 * Redeem a wallet top-up coupon. The backend credits the user's HI-Wallet
 * (one redemption per code+user, enforced atomically) and returns the ledger
 * entry for the credit. Distinct from the cart promo code, which is a checkout
 * discount rather than a balance top-up.
 *
 * Throws an Error with a friendly message on failure:
 *   - already redeemed by this user
 *   - invalid / fully-redeemed code
 *   - generic failure
 */
export async function redeemCoupon(code: string): Promise<{ amount: number; currency: string }> {
  try {
    // user_id is injected by the AuthInterceptor; send "".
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
