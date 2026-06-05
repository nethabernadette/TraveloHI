

const AUTH_PATHS = new Set<string>([
  "/login",
  "/register",
  "/forgot-password",
  "/activate",
  "/forbidden",
]);

export function safeNext(raw: string | null | undefined): string | null {
  if (!raw) return null;

  
  let decoded: string;
  try {
    decoded = decodeURIComponent(raw);
  } catch {
    return null;
  }


  decoded = decoded.trim();
  if (!decoded) return null;


  if (!decoded.startsWith("/")) return null;
  if (decoded.startsWith("//")) return null;
  if (decoded.startsWith("/\\")) return null; 


  if (/[\r\n\t]/.test(decoded)) return null;

  
  const pathOnly = decoded.split(/[?#]/, 1)[0];
  if (AUTH_PATHS.has(pathOnly)) return null;

  return decoded;
}
