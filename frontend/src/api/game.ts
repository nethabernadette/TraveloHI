

import { gameClient, authMeta } from "./client";

export async function getRateLimit(): Promise<{ playsInWindow: number; limit: number; windowSeconds: number }> {
  const res = await gameClient.GetRateLimit({}, authMeta());
  return {
    playsInWindow: res.playsInWindow,
    limit: res.limit,
    windowSeconds: Number(res.windowSeconds),
  };
}
