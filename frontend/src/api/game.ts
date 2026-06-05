// Unary game RPCs only. JoinRoom is bidi-streaming, which @improbable-eng/grpc-web
// can't open from the browser; the canvas page fights an AI bot locally for now.

import { gameClient, authMeta } from "./client";

export async function getRateLimit(): Promise<{ playsInWindow: number; limit: number; windowSeconds: number }> {
  const res = await gameClient.GetRateLimit({}, authMeta());
  return {
    playsInWindow: res.playsInWindow,
    limit: res.limit,
    windowSeconds: Number(res.windowSeconds),
  };
}
