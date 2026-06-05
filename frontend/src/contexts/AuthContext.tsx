import {
  createContext,
  useCallback,
  useContext,
  useEffect,
  useReducer,
  type ReactNode,
} from "react";
import { authClient, authMeta, session } from "../api/client";
import { OTPPurpose } from "../proto/auth";


export type AuthStatus = "loading" | "anonymous" | "authed";

export interface AuthUser {
  userId: string;
  role: string;
  email: string;
}

interface AuthState {
  status: AuthStatus;
  user: AuthUser | null;
  error: string | null;
}

type AuthAction =
  | { type: "HYDRATED"; user: AuthUser | null }
  | { type: "AUTHED"; user: AuthUser }
  | { type: "LOGGED_OUT" }
  | { type: "ERROR"; error: string };

const initial: AuthState = { status: "loading", user: null, error: null };

const reducer = (s: AuthState, a: AuthAction): AuthState => {
  switch (a.type) {
    case "HYDRATED":
      return { ...s, status: a.user ? "authed" : "anonymous", user: a.user, error: null };
    case "AUTHED":
      return { status: "authed", user: a.user, error: null };
    case "LOGGED_OUT":
      return { status: "anonymous", user: null, error: null };
    case "ERROR":
      return { ...s, error: a.error };
  }
};

interface RegisterInput {
  email: string;
  password: string;
  firstName: string;
  lastName: string;
  dob: string;
  gender: "male" | "female";
  subscribeNewsletter: boolean;
  securityQuestionId: number;
  securityQuestionAnswer: string;
  recaptchaToken: string;
  
  
  avatarDataUrl?: string;
}

interface ResetPasswordInput {
  email: string;
  resetToken: string;
  securityAnswer: string;
  newPassword: string;
}

interface AuthContextValue {
  state: AuthState;
  login: (email: string, password: string, recaptchaToken: string) => Promise<{ role: string }>;
  register: (input: RegisterInput) => Promise<void>;
  logout: () => Promise<void>;
  requestOtp: (email: string) => Promise<{ expiresAt: number; sent: boolean }>;
  
  
  requestLoginOtp: (email: string) => Promise<{ expiresAt: number; sent: boolean }>;
  loginWithOtp: (email: string, code: string, recaptchaToken: string) => Promise<{ role: string }>;
  verifyOtp: (email: string, code: string) => Promise<string>;
  lookupSecurityQuestion: (email: string) => Promise<{ found: boolean; questionText: string }>;
  resetPassword: (input: ResetPasswordInput) => Promise<void>;
  listSecurityQuestions: () => Promise<{ id: number; text: string }[]>;
}

const AuthContext = createContext<AuthContextValue | null>(null);


function errorMessage(err: unknown): string {
  if (!err || typeof err !== "object") {
    return "Something went wrong. Please try again.";
  }
  const raw = (err as { message?: string }).message;
  if (typeof raw !== "string" || !raw) {
    return "Something went wrong. Please try again.";
  }
  const lower = raw.toLowerCase();

  
  if (lower.includes("email is banned") || lower.includes("user is banned")) {
    return "This account has been banned. Please contact support if you believe this is a mistake.";
  }
  if (lower.includes("user not activated") || lower.includes("not activated")) {
    return "Your account isn't activated yet. Check your email for the activation code.";
  }
  if (lower.includes("invalid credentials")) {
    return "Wrong email or password.";
  }
  if (lower.includes("recaptcha")) {
    return "reCAPTCHA verification failed. Please solve the challenge again.";
  }
  if (lower.includes("invalid or expired") || lower.includes("invalid otp") || lower.includes("otp expired")) {
    return "That code is invalid or has expired. Request a new one.";
  }


  if (
    lower.includes("different from the current") ||
    lower.includes("must be different") ||
    lower.includes("same as old") ||
    lower.includes("same password") ||
    lower.includes("same as current")
  ) {
    return "Your new password must be different from your current password.";
  }
  if (lower.includes("security answer") || lower.includes("invalid sec answer")) {
    return "That security answer doesn't match what's on file.";
  }
  if (lower.includes("rate limit") || lower.includes("too many")) {
    return "Too many attempts. Please wait a moment and try again.";
  }
  if (lower.includes("invalid email")) {
    return "Invalid email format — must look like name@example.com.";
  }
  
  if (lower.includes("user already exists") || lower.includes("already exists")) {
    return "An account with this email already exists. Try signing in instead.";
  }
  if (lower.includes("at least 13") || lower.includes("underage")) {
    return "You must be at least 13 years old to register.";
  }
  if (lower.includes("name must be") || lower.includes("invalid name")) {
    return "Names must be at least 6 letters and contain only A–Z (no numbers or symbols).";
  }
  if (lower.includes("date of birth")) {
    return "Please enter a valid date of birth.";
  }
  if (lower.includes("complexity requirements") || lower.includes("weak password")) {
    return "Password must be 8–30 chars with upper, lower, digit, and special.";
  }
  if (lower.includes("invalid security question")) {
    return "Please choose a security question.";
  }
  
  
  return raw;
}

export function AuthProvider({ children }: { children: ReactNode }) {
  const [state, dispatch] = useReducer(reducer, initial);


  useEffect(() => {
    const stored = session.read();
    if (!stored.accessToken) {
      dispatch({ type: "HYDRATED", user: null });
      return;
    }

    let resolved = false;
    const settle = (user: AuthUser | null) => {
      if (resolved) return;
      resolved = true;
      window.clearTimeout(watchdog);
      if (!user) session.clear();
      dispatch({ type: "HYDRATED", user });
    };
    const watchdog = window.setTimeout(() => {


      settle(null);
    }, 4_000);

    authClient
      .ValidateToken({ accessToken: stored.accessToken })
      .then((res) => {
        if (res.valid) {
          settle({ userId: res.userId, role: res.role, email: stored.email });
        } else {
          settle(null);
        }
      })
      .catch(() => settle(null));

    return () => window.clearTimeout(watchdog);
  }, []);


  useEffect(() => {
    const onExpired = (e: Event) => {
      
      
      const stored = session.read();
      if (!stored.accessToken) return;
      session.clear();
      dispatch({ type: "LOGGED_OUT" });
      const reason = (e as CustomEvent<{ reason?: string }>).detail?.reason ?? "expired";
      
      
      const next = encodeURIComponent(window.location.pathname + window.location.search);
      window.location.replace(`/login?reason=${reason}&next=${next}`);
    };
    window.addEventListener("auth:expired", onExpired);
    return () => window.removeEventListener("auth:expired", onExpired);
  }, []);

  const login = useCallback(async (email: string, password: string, recaptchaToken: string) => {
    try {
      const res = await authClient.Login({ email, password, recaptchaToken });
      session.save({
        accessToken: res.accessToken,
        refreshToken: res.refreshToken,
        userId: res.userId,
        role: res.role,
        email,
      });
      dispatch({ type: "AUTHED", user: { userId: res.userId, role: res.role, email } });
      return { role: res.role };
    } catch (err) {
      throw new Error(errorMessage(err));
    }
  }, []);

  const register = useCallback(async (input: RegisterInput) => {
    try {
      await authClient.Register({
        email: input.email,
        password: input.password,
        firstName: input.firstName,
        lastName: input.lastName,
        dob: input.dob,
        gender: input.gender,
        subscribeNewsletter: input.subscribeNewsletter,
        securityQuestionId: input.securityQuestionId,
        securityQuestionAnswer: input.securityQuestionAnswer,
        recaptchaToken: input.recaptchaToken,
        avatarDataUrl: input.avatarDataUrl ?? "",
      });
    } catch (err) {
      throw new Error(errorMessage(err));
    }
  }, []);

  const logout = useCallback(async () => {
    try {
      
      await authClient.Logout({}, authMeta());
    } catch {
      
    } finally {
      session.clear();
      dispatch({ type: "LOGGED_OUT" });
    }
  }, []);

  const requestOtp = useCallback(async (email: string) => {
    try {
      const res = await authClient.RequestOTP({
        email,
        purpose: OTPPurpose.OTP_PURPOSE_PASSWORD_RESET,
      });
      return { sent: res.sent, expiresAt: Number(res.expiresAt ?? 0) };
    } catch (err) {
      throw new Error(errorMessage(err));
    }
  }, []);

  const requestLoginOtp = useCallback(async (email: string) => {
    try {
      const res = await authClient.RequestOTP({
        email,
        purpose: OTPPurpose.OTP_PURPOSE_LOGIN,
      });
      return { sent: res.sent, expiresAt: Number(res.expiresAt ?? 0) };
    } catch (err) {
      throw new Error(errorMessage(err));
    }
  }, []);

  const loginWithOtp = useCallback(async (email: string, code: string, recaptchaToken: string) => {
    try {
      const res = await authClient.LoginWithOTP({ email, code, recaptchaToken });
      session.save({
        accessToken: res.accessToken,
        refreshToken: res.refreshToken,
        userId: res.userId,
        role: res.role,
        email,
      });
      dispatch({ type: "AUTHED", user: { userId: res.userId, role: res.role, email } });
      return { role: res.role };
    } catch (err) {
      throw new Error(errorMessage(err));
    }
  }, []);

  const verifyOtp = useCallback(async (email: string, code: string) => {
    try {
      const res = await authClient.VerifyOTP({
        email,
        code,
        purpose: OTPPurpose.OTP_PURPOSE_PASSWORD_RESET,
      });
      if (!res.verified) throw new Error("Invalid or expired code");
      return res.resetToken;
    } catch (err) {
      throw new Error(errorMessage(err));
    }
  }, []);

  const lookupSecurityQuestion = useCallback(async (email: string) => {
    try {
      const res = await authClient.LookupSecurityQuestion({ email });
      return { found: res.found, questionText: res.questionText };
    } catch (err) {
      throw new Error(errorMessage(err));
    }
  }, []);

  const resetPassword = useCallback(async (input: ResetPasswordInput) => {
    try {
      await authClient.ResetPassword(input);
    } catch (err) {
      throw new Error(errorMessage(err));
    }
  }, []);

  const listSecurityQuestions = useCallback(async () => {
    try {
      const res = await authClient.ListSecurityQuestions({});
      return res.questions.map((q) => ({ id: q.id, text: q.text }));
    } catch (err) {
      throw new Error(errorMessage(err));
    }
  }, []);

  return (
    <AuthContext.Provider
      value={{
        state,
        login,
        register,
        logout,
        requestOtp,
        requestLoginOtp,
        loginWithOtp,
        verifyOtp,
        lookupSecurityQuestion,
        resetPassword,
        listSecurityQuestions,
      }}
    >
      {children}
    </AuthContext.Provider>
  );
}

export function useAuth(): AuthContextValue {
  const ctx = useContext(AuthContext);
  if (!ctx) throw new Error("useAuth must be used inside <AuthProvider>");
  return ctx;
}
