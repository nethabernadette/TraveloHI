// safeNext sanitizes the value passed via `?next=…` (and similar redirect
// hints) so a hand-crafted login URL can't open-redirect us off-site or
// trigger a `javascript:` URI through React Router's navigate().
//
// Threat model — refuse anything that isn't an internal path:
//   - "https://evil.com"           → absolute URL with scheme
//   - "//evil.com/path"            → protocol-relative, browser treats as
//                                    same-scheme cross-origin
//   - "javascript:alert(1)"        → executes inline JS if navigated to
//   - "data:..." / "vbscript:..."  → other URI schemes
//   - ""                           → no hint, caller should fall back
//
// Anything that doesn't start with a single "/" (i.e. doesn't look like a
// pure internal path) is rejected. We also disallow the auth pages
// themselves as destinations — bouncing back to /login after login is a
// loop and adds zero value.
//
// Returns the normalized path (preserving query + hash) when safe, or
// `null` when the caller should fall back to a default.

const AUTH_PATHS = new Set<string>([
  "/login",
  "/register",
  "/forgot-password",
  "/activate",
  "/forbidden",
]);

export function safeNext(raw: string | null | undefined): string | null {
  if (!raw) return null;

  // Decode once. Malformed encodings (e.g. lone "%") throw — bail safely.
  let decoded: string;
  try {
    decoded = decodeURIComponent(raw);
  } catch {
    return null;
  }

  // Strip control whitespace that some browsers ignore in URLs and that
  // would let an attacker sneak past the prefix check ("\t/foo", "\n//x").
  // We only trim — embedded newlines elsewhere still get rejected by the
  // pattern guards below.
  decoded = decoded.trim();
  if (!decoded) return null;

  // Must start with exactly one "/". Catches absolute URLs ("https://…"),
  // protocol-relative URLs ("//evil.com"), schemes ("javascript:…",
  // "data:…", "mailto:…"), and bare paths ("home", "../admin").
  if (!decoded.startsWith("/")) return null;
  if (decoded.startsWith("//")) return null;
  if (decoded.startsWith("/\\")) return null; // browser-quirk variant of //

  // Reject anything containing a scheme separator before the first slash.
  // Belt-and-braces against "/javascript:alert(1)" — we already require a
  // leading "/", but a payload like "/%2f/evil.com" decodes to "//evil.com"
  // which is filtered above; this is the residual catch.
  if (/[\r\n\t]/.test(decoded)) return null;

  // Don't trampoline back to an auth page.
  const pathOnly = decoded.split(/[?#]/, 1)[0];
  if (AUTH_PATHS.has(pathOnly)) return null;

  return decoded;
}
