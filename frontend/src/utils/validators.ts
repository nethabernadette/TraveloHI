// Shared client-side validation helpers. The server re-validates everything —
// these are just for instant UX feedback so we avoid pointless round-trips.

/** Spec: `[email name]@[domain].com` — only .com TLDs. */
export const EMAIL_RE = /^[a-zA-Z0-9._%+-]+@[a-zA-Z0-9.-]+\.com$/;

export function isValidEmail(email: string): boolean {
  return EMAIL_RE.test(email);
}

/** Spec: names must be >5 chars and alphabetic only. */
const NAME_RE = /^[A-Za-z ]{6,}$/;

export function isValidName(name: string): boolean {
  return NAME_RE.test(name.trim());
}

/** Spec: user must be at least `minAge` years old. */
export function isMinAge(dob: string, minAge: number): boolean {
  const birth = new Date(dob);
  if (isNaN(birth.getTime())) return false;
  const today = new Date();
  let age = today.getFullYear() - birth.getFullYear();
  const m = today.getMonth() - birth.getMonth();
  if (m < 0 || (m === 0 && today.getDate() < birth.getDate())) age--;
  return age >= minAge;
}

/** Password strength level for the meter UI. */
export type PasswordStrengthLevel = "weak" | "fair" | "good" | "strong";

export interface PasswordStrength {
  level: PasswordStrengthLevel;
  score: number; // 0–4
  label: string;
}

/**
 * Score a password and return a strength level for the meter.
 * Spec: 8–30 chars, upper + lower + digit + special.
 */
export function getPasswordStrength(password: string): PasswordStrength {
  let score = 0;
  if (password.length >= 8) score++;
  if (/[a-z]/.test(password) && /[A-Z]/.test(password)) score++;
  if (/\d/.test(password)) score++;
  if (/[^a-zA-Z0-9]/.test(password)) score++;

  const levels: [PasswordStrengthLevel, string][] = [
    ["weak", "Weak"],
    ["weak", "Weak"],
    ["fair", "Fair"],
    ["good", "Good"],
    ["strong", "Strong"],
  ];
  const [level, label] = levels[score];
  return { level, score, label };
}

/**
 * Full password validation per spec: 8–30 chars, at least one uppercase,
 * one lowercase, one digit, and one special character.
 */
export function isValidPassword(password: string): { valid: boolean; reason?: string } {
  if (password.length < 8) return { valid: false, reason: "At least 8 characters required" };
  if (password.length > 30) return { valid: false, reason: "Maximum 30 characters" };
  if (!/[A-Z]/.test(password)) return { valid: false, reason: "Include at least one uppercase letter" };
  if (!/[a-z]/.test(password)) return { valid: false, reason: "Include at least one lowercase letter" };
  if (!/\d/.test(password)) return { valid: false, reason: "Include at least one digit" };
  if (!/[^a-zA-Z0-9]/.test(password)) return { valid: false, reason: "Include at least one special character" };
  return { valid: true };
}

/**
 * Phone number — accepts digits, spaces, dashes, parentheses, and a single
 * leading "+". The constraint we actually enforce is the digit count: at
 * least 8, at most 15 (E.164 max). Loose enough to support international
 * formats without rejecting common Indonesian numbers like `+62 812 …`.
 */
export function isValidPhone(phone: string): boolean {
  const trimmed = phone.trim();
  if (!trimmed) return false;
  // Allowed character set
  if (!/^[+0-9\s\-()]+$/.test(trimmed)) return false;
  const digits = trimmed.replace(/\D/g, "");
  return digits.length >= 8 && digits.length <= 15;
}

/**
 * Credit card number — strip non-digits, then Luhn-check. Length sanity:
 * 13..19 (Amex 15, Visa 13/16/19, Mastercard 16, Discover 16). Rejects
 * obvious typos and brute-typed sequences without needing a brand table.
 */
export function isValidCardNumber(num: string): boolean {
  const digits = num.replace(/\D/g, "");
  if (digits.length < 13 || digits.length > 19) return false;
  // Luhn algorithm.
  let sum = 0;
  let alt = false;
  for (let i = digits.length - 1; i >= 0; i--) {
    let d = digits.charCodeAt(i) - 48;
    if (alt) {
      d *= 2;
      if (d > 9) d -= 9;
    }
    sum += d;
    alt = !alt;
  }
  return sum % 10 === 0;
}

/**
 * Card expiry — month must be 1..12 and (year, month) must be at the start
 * of the current month OR later. Cards expire at the end of their month,
 * so a card with `expMonth = currentMonth` is still valid today.
 */
export function isValidCardExpiry(expMonth: number, expYear: number): boolean {
  if (!Number.isInteger(expMonth) || expMonth < 1 || expMonth > 12) return false;
  if (!Number.isInteger(expYear) || expYear < 2000 || expYear > 2100) return false;
  const now = new Date();
  const currentY = now.getFullYear();
  const currentM = now.getMonth() + 1; // 1..12
  if (expYear < currentY) return false;
  if (expYear === currentY && expMonth < currentM) return false;
  return true;
}

/**
 * CVV — purely numeric, 3 digits (Visa/MC/Discover) or 4 (Amex). We don't
 * persist this client-side beyond the in-memory form; the server-side card
 * tokenization step (mock for now) is what actually consumes it.
 */
export function isValidCVV(cvv: string): boolean {
  return /^\d{3,4}$/.test(cvv);
}
