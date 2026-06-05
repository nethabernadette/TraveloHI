

export const EMAIL_RE = /^[a-zA-Z0-9._%+-]+@[a-zA-Z0-9.-]+\.com$/;

export function isValidEmail(email: string): boolean {
  return EMAIL_RE.test(email);
}

 
const NAME_RE = /^[A-Za-z ]{6,}$/;

export function isValidName(name: string): boolean {
  return NAME_RE.test(name.trim());
}

 
export function isMinAge(dob: string, minAge: number): boolean {
  const birth = new Date(dob);
  if (isNaN(birth.getTime())) return false;
  const today = new Date();
  let age = today.getFullYear() - birth.getFullYear();
  const m = today.getMonth() - birth.getMonth();
  if (m < 0 || (m === 0 && today.getDate() < birth.getDate())) age--;
  return age >= minAge;
}

 
export type PasswordStrengthLevel = "weak" | "fair" | "good" | "strong";

export interface PasswordStrength {
  level: PasswordStrengthLevel;
  score: number; 
  label: string;
}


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


export function isValidPassword(password: string): { valid: boolean; reason?: string } {
  if (password.length < 8) return { valid: false, reason: "At least 8 characters required" };
  if (password.length > 30) return { valid: false, reason: "Maximum 30 characters" };
  if (!/[A-Z]/.test(password)) return { valid: false, reason: "Include at least one uppercase letter" };
  if (!/[a-z]/.test(password)) return { valid: false, reason: "Include at least one lowercase letter" };
  if (!/\d/.test(password)) return { valid: false, reason: "Include at least one digit" };
  if (!/[^a-zA-Z0-9]/.test(password)) return { valid: false, reason: "Include at least one special character" };
  return { valid: true };
}


export function isValidPhone(phone: string): boolean {
  const trimmed = phone.trim();
  if (!trimmed) return false;
  
  if (!/^[+0-9\s\-()]+$/.test(trimmed)) return false;
  const digits = trimmed.replace(/\D/g, "");
  return digits.length >= 8 && digits.length <= 15;
}


export function isValidCardNumber(num: string): boolean {
  const digits = num.replace(/\D/g, "");
  if (digits.length < 13 || digits.length > 19) return false;
  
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


export function isValidCardExpiry(expMonth: number, expYear: number): boolean {
  if (!Number.isInteger(expMonth) || expMonth < 1 || expMonth > 12) return false;
  if (!Number.isInteger(expYear) || expYear < 2000 || expYear > 2100) return false;
  const now = new Date();
  const currentY = now.getFullYear();
  const currentM = now.getMonth() + 1; 
  if (expYear < currentY) return false;
  if (expYear === currentY && expMonth < currentM) return false;
  return true;
}


export function isValidCVV(cvv: string): boolean {
  return /^\d{3,4}$/.test(cvv);
}
