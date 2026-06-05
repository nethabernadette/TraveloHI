

import { BinaryReader, BinaryWriter } from "@bufbuild/protobuf/wire";
import { grpc } from "@improbable-eng/grpc-web";
import { BrowserHeaders } from "browser-headers";
import { Empty } from "./common";

export const protobufPackage = "travelohi.auth";

export enum OTPPurpose {
  OTP_PURPOSE_UNSPECIFIED = 0,
  OTP_PURPOSE_PASSWORD_RESET = 1,
  OTP_PURPOSE_ACTIVATION = 2,


  OTP_PURPOSE_LOGIN = 3,
  UNRECOGNIZED = -1,
}

export function oTPPurposeFromJSON(object: any): OTPPurpose {
  switch (object) {
    case 0:
    case "OTP_PURPOSE_UNSPECIFIED":
      return OTPPurpose.OTP_PURPOSE_UNSPECIFIED;
    case 1:
    case "OTP_PURPOSE_PASSWORD_RESET":
      return OTPPurpose.OTP_PURPOSE_PASSWORD_RESET;
    case 2:
    case "OTP_PURPOSE_ACTIVATION":
      return OTPPurpose.OTP_PURPOSE_ACTIVATION;
    case 3:
    case "OTP_PURPOSE_LOGIN":
      return OTPPurpose.OTP_PURPOSE_LOGIN;
    case -1:
    case "UNRECOGNIZED":
    default:
      return OTPPurpose.UNRECOGNIZED;
  }
}

export function oTPPurposeToJSON(object: OTPPurpose): string {
  switch (object) {
    case OTPPurpose.OTP_PURPOSE_UNSPECIFIED:
      return "OTP_PURPOSE_UNSPECIFIED";
    case OTPPurpose.OTP_PURPOSE_PASSWORD_RESET:
      return "OTP_PURPOSE_PASSWORD_RESET";
    case OTPPurpose.OTP_PURPOSE_ACTIVATION:
      return "OTP_PURPOSE_ACTIVATION";
    case OTPPurpose.OTP_PURPOSE_LOGIN:
      return "OTP_PURPOSE_LOGIN";
    case OTPPurpose.UNRECOGNIZED:
    default:
      return "UNRECOGNIZED";
  }
}

export interface PingResponse {
  message: string;
}

export interface RegisterRequest {
  email: string;
  password: string;
  firstName: string;
  lastName: string;
   
  dob: string;
   
  gender: string;
  subscribeNewsletter: boolean;
  securityQuestionId: number;
  securityQuestionAnswer: string;
   
  recaptchaToken: string;
   
  avatarDataUrl: string;
}

export interface RegisterResponse {
  userId: string;
  email: string;
}

export interface LoginRequest {
  email: string;
  password: string;
   
  recaptchaToken: string;
}

export interface LoginResponse {
  accessToken: string;
  refreshToken: string;
  userId: string;
  role: string;
   
  expiresAt: number;
   
  refreshExpiresAt: number;
}

export interface ValidateTokenRequest {
  accessToken: string;
}

export interface ValidateTokenResponse {
  valid: boolean;
  userId: string;
  role: string;
  jti: string;
   
  reason: string;
}

export interface RefreshTokenRequest {
  refreshToken: string;
}

export interface RequestOTPRequest {
  email: string;
  purpose: OTPPurpose;
}

export interface RequestOTPResponse {
  sent: boolean;
   
  expiresAt: number;
}

export interface VerifyOTPRequest {
  email: string;
  code: string;
  purpose: OTPPurpose;
}

export interface VerifyOTPResponse {
  verified: boolean;
   
  resetToken: string;
}

export interface LoginWithOTPRequest {
  email: string;
   
  code: string;
   
  recaptchaToken: string;
}

export interface SecurityQuestion {
  id: number;
  text: string;
}

export interface ListSecurityQuestionsResponse {
  questions: SecurityQuestion[];
}

export interface LookupSecurityQuestionRequest {
  email: string;
}

export interface LookupSecurityQuestionResponse {
  found: boolean;
  questionId: number;
  questionText: string;
}

export interface ResetPasswordRequest {
  email: string;
   
  resetToken: string;
   
  securityAnswer: string;
  newPassword: string;
}

export interface ResetPasswordResponse {
  changed: boolean;
}

export interface AdminUserView {
  userId: string;
  email: string;
  role: string;
  isBanned: boolean;
  createdAt: number;
}

export interface ListUsersRequest {
  page: number;
  pageSize: number;
  emailContains: string;
}

export interface ListUsersResponse {
  users: AdminUserView[];
  page: number;
  pageSize: number;
  total: number;
}

export interface BanUserRequest {
  userId: string;
  reason: string;
}

export interface UnbanUserRequest {
  userId: string;
}

export interface SetRoleRequest {
  userId: string;
  role: string;
}

function createBasePingResponse(): PingResponse {
  return { message: "" };
}

export const PingResponse: MessageFns<PingResponse> = {
  encode(message: PingResponse, writer: BinaryWriter = new BinaryWriter()): BinaryWriter {
    if (message.message !== "") {
      writer.uint32(10).string(message.message);
    }
    return writer;
  },

  decode(input: BinaryReader | Uint8Array, length?: number): PingResponse {
    const reader = input instanceof BinaryReader ? input : new BinaryReader(input);
    const end = length === undefined ? reader.len : reader.pos + length;
    const message = createBasePingResponse();
    while (reader.pos < end) {
      const tag = reader.uint32();
      switch (tag >>> 3) {
        case 1: {
          if (tag !== 10) {
            break;
          }

          message.message = reader.string();
          continue;
        }
      }
      if ((tag & 7) === 4 || tag === 0) {
        break;
      }
      reader.skip(tag & 7);
    }
    return message;
  },

  fromJSON(object: any): PingResponse {
    return { message: isSet(object.message) ? globalThis.String(object.message) : "" };
  },

  toJSON(message: PingResponse): unknown {
    const obj: any = {};
    if (message.message !== "") {
      obj.message = message.message;
    }
    return obj;
  },

  create(base?: DeepPartial<PingResponse>): PingResponse {
    return PingResponse.fromPartial(base ?? {});
  },
  fromPartial(object: DeepPartial<PingResponse>): PingResponse {
    const message = createBasePingResponse();
    message.message = object.message ?? "";
    return message;
  },
};

function createBaseRegisterRequest(): RegisterRequest {
  return {
    email: "",
    password: "",
    firstName: "",
    lastName: "",
    dob: "",
    gender: "",
    subscribeNewsletter: false,
    securityQuestionId: 0,
    securityQuestionAnswer: "",
    recaptchaToken: "",
    avatarDataUrl: "",
  };
}

export const RegisterRequest: MessageFns<RegisterRequest> = {
  encode(message: RegisterRequest, writer: BinaryWriter = new BinaryWriter()): BinaryWriter {
    if (message.email !== "") {
      writer.uint32(10).string(message.email);
    }
    if (message.password !== "") {
      writer.uint32(18).string(message.password);
    }
    if (message.firstName !== "") {
      writer.uint32(26).string(message.firstName);
    }
    if (message.lastName !== "") {
      writer.uint32(34).string(message.lastName);
    }
    if (message.dob !== "") {
      writer.uint32(42).string(message.dob);
    }
    if (message.gender !== "") {
      writer.uint32(50).string(message.gender);
    }
    if (message.subscribeNewsletter !== false) {
      writer.uint32(56).bool(message.subscribeNewsletter);
    }
    if (message.securityQuestionId !== 0) {
      writer.uint32(64).int32(message.securityQuestionId);
    }
    if (message.securityQuestionAnswer !== "") {
      writer.uint32(74).string(message.securityQuestionAnswer);
    }
    if (message.recaptchaToken !== "") {
      writer.uint32(82).string(message.recaptchaToken);
    }
    if (message.avatarDataUrl !== "") {
      writer.uint32(90).string(message.avatarDataUrl);
    }
    return writer;
  },

  decode(input: BinaryReader | Uint8Array, length?: number): RegisterRequest {
    const reader = input instanceof BinaryReader ? input : new BinaryReader(input);
    const end = length === undefined ? reader.len : reader.pos + length;
    const message = createBaseRegisterRequest();
    while (reader.pos < end) {
      const tag = reader.uint32();
      switch (tag >>> 3) {
        case 1: {
          if (tag !== 10) {
            break;
          }

          message.email = reader.string();
          continue;
        }
        case 2: {
          if (tag !== 18) {
            break;
          }

          message.password = reader.string();
          continue;
        }
        case 3: {
          if (tag !== 26) {
            break;
          }

          message.firstName = reader.string();
          continue;
        }
        case 4: {
          if (tag !== 34) {
            break;
          }

          message.lastName = reader.string();
          continue;
        }
        case 5: {
          if (tag !== 42) {
            break;
          }

          message.dob = reader.string();
          continue;
        }
        case 6: {
          if (tag !== 50) {
            break;
          }

          message.gender = reader.string();
          continue;
        }
        case 7: {
          if (tag !== 56) {
            break;
          }

          message.subscribeNewsletter = reader.bool();
          continue;
        }
        case 8: {
          if (tag !== 64) {
            break;
          }

          message.securityQuestionId = reader.int32();
          continue;
        }
        case 9: {
          if (tag !== 74) {
            break;
          }

          message.securityQuestionAnswer = reader.string();
          continue;
        }
        case 10: {
          if (tag !== 82) {
            break;
          }

          message.recaptchaToken = reader.string();
          continue;
        }
        case 11: {
          if (tag !== 90) {
            break;
          }

          message.avatarDataUrl = reader.string();
          continue;
        }
      }
      if ((tag & 7) === 4 || tag === 0) {
        break;
      }
      reader.skip(tag & 7);
    }
    return message;
  },

  fromJSON(object: any): RegisterRequest {
    return {
      email: isSet(object.email) ? globalThis.String(object.email) : "",
      password: isSet(object.password) ? globalThis.String(object.password) : "",
      firstName: isSet(object.firstName)
        ? globalThis.String(object.firstName)
        : isSet(object.first_name)
        ? globalThis.String(object.first_name)
        : "",
      lastName: isSet(object.lastName)
        ? globalThis.String(object.lastName)
        : isSet(object.last_name)
        ? globalThis.String(object.last_name)
        : "",
      dob: isSet(object.dob) ? globalThis.String(object.dob) : "",
      gender: isSet(object.gender) ? globalThis.String(object.gender) : "",
      subscribeNewsletter: isSet(object.subscribeNewsletter)
        ? globalThis.Boolean(object.subscribeNewsletter)
        : isSet(object.subscribe_newsletter)
        ? globalThis.Boolean(object.subscribe_newsletter)
        : false,
      securityQuestionId: isSet(object.securityQuestionId)
        ? globalThis.Number(object.securityQuestionId)
        : isSet(object.security_question_id)
        ? globalThis.Number(object.security_question_id)
        : 0,
      securityQuestionAnswer: isSet(object.securityQuestionAnswer)
        ? globalThis.String(object.securityQuestionAnswer)
        : isSet(object.security_question_answer)
        ? globalThis.String(object.security_question_answer)
        : "",
      recaptchaToken: isSet(object.recaptchaToken)
        ? globalThis.String(object.recaptchaToken)
        : isSet(object.recaptcha_token)
        ? globalThis.String(object.recaptcha_token)
        : "",
      avatarDataUrl: isSet(object.avatarDataUrl)
        ? globalThis.String(object.avatarDataUrl)
        : isSet(object.avatar_data_url)
        ? globalThis.String(object.avatar_data_url)
        : "",
    };
  },

  toJSON(message: RegisterRequest): unknown {
    const obj: any = {};
    if (message.email !== "") {
      obj.email = message.email;
    }
    if (message.password !== "") {
      obj.password = message.password;
    }
    if (message.firstName !== "") {
      obj.firstName = message.firstName;
    }
    if (message.lastName !== "") {
      obj.lastName = message.lastName;
    }
    if (message.dob !== "") {
      obj.dob = message.dob;
    }
    if (message.gender !== "") {
      obj.gender = message.gender;
    }
    if (message.subscribeNewsletter !== false) {
      obj.subscribeNewsletter = message.subscribeNewsletter;
    }
    if (message.securityQuestionId !== 0) {
      obj.securityQuestionId = Math.round(message.securityQuestionId);
    }
    if (message.securityQuestionAnswer !== "") {
      obj.securityQuestionAnswer = message.securityQuestionAnswer;
    }
    if (message.recaptchaToken !== "") {
      obj.recaptchaToken = message.recaptchaToken;
    }
    if (message.avatarDataUrl !== "") {
      obj.avatarDataUrl = message.avatarDataUrl;
    }
    return obj;
  },

  create(base?: DeepPartial<RegisterRequest>): RegisterRequest {
    return RegisterRequest.fromPartial(base ?? {});
  },
  fromPartial(object: DeepPartial<RegisterRequest>): RegisterRequest {
    const message = createBaseRegisterRequest();
    message.email = object.email ?? "";
    message.password = object.password ?? "";
    message.firstName = object.firstName ?? "";
    message.lastName = object.lastName ?? "";
    message.dob = object.dob ?? "";
    message.gender = object.gender ?? "";
    message.subscribeNewsletter = object.subscribeNewsletter ?? false;
    message.securityQuestionId = object.securityQuestionId ?? 0;
    message.securityQuestionAnswer = object.securityQuestionAnswer ?? "";
    message.recaptchaToken = object.recaptchaToken ?? "";
    message.avatarDataUrl = object.avatarDataUrl ?? "";
    return message;
  },
};

function createBaseRegisterResponse(): RegisterResponse {
  return { userId: "", email: "" };
}

export const RegisterResponse: MessageFns<RegisterResponse> = {
  encode(message: RegisterResponse, writer: BinaryWriter = new BinaryWriter()): BinaryWriter {
    if (message.userId !== "") {
      writer.uint32(10).string(message.userId);
    }
    if (message.email !== "") {
      writer.uint32(18).string(message.email);
    }
    return writer;
  },

  decode(input: BinaryReader | Uint8Array, length?: number): RegisterResponse {
    const reader = input instanceof BinaryReader ? input : new BinaryReader(input);
    const end = length === undefined ? reader.len : reader.pos + length;
    const message = createBaseRegisterResponse();
    while (reader.pos < end) {
      const tag = reader.uint32();
      switch (tag >>> 3) {
        case 1: {
          if (tag !== 10) {
            break;
          }

          message.userId = reader.string();
          continue;
        }
        case 2: {
          if (tag !== 18) {
            break;
          }

          message.email = reader.string();
          continue;
        }
      }
      if ((tag & 7) === 4 || tag === 0) {
        break;
      }
      reader.skip(tag & 7);
    }
    return message;
  },

  fromJSON(object: any): RegisterResponse {
    return {
      userId: isSet(object.userId)
        ? globalThis.String(object.userId)
        : isSet(object.user_id)
        ? globalThis.String(object.user_id)
        : "",
      email: isSet(object.email) ? globalThis.String(object.email) : "",
    };
  },

  toJSON(message: RegisterResponse): unknown {
    const obj: any = {};
    if (message.userId !== "") {
      obj.userId = message.userId;
    }
    if (message.email !== "") {
      obj.email = message.email;
    }
    return obj;
  },

  create(base?: DeepPartial<RegisterResponse>): RegisterResponse {
    return RegisterResponse.fromPartial(base ?? {});
  },
  fromPartial(object: DeepPartial<RegisterResponse>): RegisterResponse {
    const message = createBaseRegisterResponse();
    message.userId = object.userId ?? "";
    message.email = object.email ?? "";
    return message;
  },
};

function createBaseLoginRequest(): LoginRequest {
  return { email: "", password: "", recaptchaToken: "" };
}

export const LoginRequest: MessageFns<LoginRequest> = {
  encode(message: LoginRequest, writer: BinaryWriter = new BinaryWriter()): BinaryWriter {
    if (message.email !== "") {
      writer.uint32(10).string(message.email);
    }
    if (message.password !== "") {
      writer.uint32(18).string(message.password);
    }
    if (message.recaptchaToken !== "") {
      writer.uint32(26).string(message.recaptchaToken);
    }
    return writer;
  },

  decode(input: BinaryReader | Uint8Array, length?: number): LoginRequest {
    const reader = input instanceof BinaryReader ? input : new BinaryReader(input);
    const end = length === undefined ? reader.len : reader.pos + length;
    const message = createBaseLoginRequest();
    while (reader.pos < end) {
      const tag = reader.uint32();
      switch (tag >>> 3) {
        case 1: {
          if (tag !== 10) {
            break;
          }

          message.email = reader.string();
          continue;
        }
        case 2: {
          if (tag !== 18) {
            break;
          }

          message.password = reader.string();
          continue;
        }
        case 3: {
          if (tag !== 26) {
            break;
          }

          message.recaptchaToken = reader.string();
          continue;
        }
      }
      if ((tag & 7) === 4 || tag === 0) {
        break;
      }
      reader.skip(tag & 7);
    }
    return message;
  },

  fromJSON(object: any): LoginRequest {
    return {
      email: isSet(object.email) ? globalThis.String(object.email) : "",
      password: isSet(object.password) ? globalThis.String(object.password) : "",
      recaptchaToken: isSet(object.recaptchaToken)
        ? globalThis.String(object.recaptchaToken)
        : isSet(object.recaptcha_token)
        ? globalThis.String(object.recaptcha_token)
        : "",
    };
  },

  toJSON(message: LoginRequest): unknown {
    const obj: any = {};
    if (message.email !== "") {
      obj.email = message.email;
    }
    if (message.password !== "") {
      obj.password = message.password;
    }
    if (message.recaptchaToken !== "") {
      obj.recaptchaToken = message.recaptchaToken;
    }
    return obj;
  },

  create(base?: DeepPartial<LoginRequest>): LoginRequest {
    return LoginRequest.fromPartial(base ?? {});
  },
  fromPartial(object: DeepPartial<LoginRequest>): LoginRequest {
    const message = createBaseLoginRequest();
    message.email = object.email ?? "";
    message.password = object.password ?? "";
    message.recaptchaToken = object.recaptchaToken ?? "";
    return message;
  },
};

function createBaseLoginResponse(): LoginResponse {
  return { accessToken: "", refreshToken: "", userId: "", role: "", expiresAt: 0, refreshExpiresAt: 0 };
}

export const LoginResponse: MessageFns<LoginResponse> = {
  encode(message: LoginResponse, writer: BinaryWriter = new BinaryWriter()): BinaryWriter {
    if (message.accessToken !== "") {
      writer.uint32(10).string(message.accessToken);
    }
    if (message.refreshToken !== "") {
      writer.uint32(18).string(message.refreshToken);
    }
    if (message.userId !== "") {
      writer.uint32(26).string(message.userId);
    }
    if (message.role !== "") {
      writer.uint32(34).string(message.role);
    }
    if (message.expiresAt !== 0) {
      writer.uint32(40).int64(message.expiresAt);
    }
    if (message.refreshExpiresAt !== 0) {
      writer.uint32(48).int64(message.refreshExpiresAt);
    }
    return writer;
  },

  decode(input: BinaryReader | Uint8Array, length?: number): LoginResponse {
    const reader = input instanceof BinaryReader ? input : new BinaryReader(input);
    const end = length === undefined ? reader.len : reader.pos + length;
    const message = createBaseLoginResponse();
    while (reader.pos < end) {
      const tag = reader.uint32();
      switch (tag >>> 3) {
        case 1: {
          if (tag !== 10) {
            break;
          }

          message.accessToken = reader.string();
          continue;
        }
        case 2: {
          if (tag !== 18) {
            break;
          }

          message.refreshToken = reader.string();
          continue;
        }
        case 3: {
          if (tag !== 26) {
            break;
          }

          message.userId = reader.string();
          continue;
        }
        case 4: {
          if (tag !== 34) {
            break;
          }

          message.role = reader.string();
          continue;
        }
        case 5: {
          if (tag !== 40) {
            break;
          }

          message.expiresAt = longToNumber(reader.int64());
          continue;
        }
        case 6: {
          if (tag !== 48) {
            break;
          }

          message.refreshExpiresAt = longToNumber(reader.int64());
          continue;
        }
      }
      if ((tag & 7) === 4 || tag === 0) {
        break;
      }
      reader.skip(tag & 7);
    }
    return message;
  },

  fromJSON(object: any): LoginResponse {
    return {
      accessToken: isSet(object.accessToken)
        ? globalThis.String(object.accessToken)
        : isSet(object.access_token)
        ? globalThis.String(object.access_token)
        : "",
      refreshToken: isSet(object.refreshToken)
        ? globalThis.String(object.refreshToken)
        : isSet(object.refresh_token)
        ? globalThis.String(object.refresh_token)
        : "",
      userId: isSet(object.userId)
        ? globalThis.String(object.userId)
        : isSet(object.user_id)
        ? globalThis.String(object.user_id)
        : "",
      role: isSet(object.role) ? globalThis.String(object.role) : "",
      expiresAt: isSet(object.expiresAt)
        ? globalThis.Number(object.expiresAt)
        : isSet(object.expires_at)
        ? globalThis.Number(object.expires_at)
        : 0,
      refreshExpiresAt: isSet(object.refreshExpiresAt)
        ? globalThis.Number(object.refreshExpiresAt)
        : isSet(object.refresh_expires_at)
        ? globalThis.Number(object.refresh_expires_at)
        : 0,
    };
  },

  toJSON(message: LoginResponse): unknown {
    const obj: any = {};
    if (message.accessToken !== "") {
      obj.accessToken = message.accessToken;
    }
    if (message.refreshToken !== "") {
      obj.refreshToken = message.refreshToken;
    }
    if (message.userId !== "") {
      obj.userId = message.userId;
    }
    if (message.role !== "") {
      obj.role = message.role;
    }
    if (message.expiresAt !== 0) {
      obj.expiresAt = Math.round(message.expiresAt);
    }
    if (message.refreshExpiresAt !== 0) {
      obj.refreshExpiresAt = Math.round(message.refreshExpiresAt);
    }
    return obj;
  },

  create(base?: DeepPartial<LoginResponse>): LoginResponse {
    return LoginResponse.fromPartial(base ?? {});
  },
  fromPartial(object: DeepPartial<LoginResponse>): LoginResponse {
    const message = createBaseLoginResponse();
    message.accessToken = object.accessToken ?? "";
    message.refreshToken = object.refreshToken ?? "";
    message.userId = object.userId ?? "";
    message.role = object.role ?? "";
    message.expiresAt = object.expiresAt ?? 0;
    message.refreshExpiresAt = object.refreshExpiresAt ?? 0;
    return message;
  },
};

function createBaseValidateTokenRequest(): ValidateTokenRequest {
  return { accessToken: "" };
}

export const ValidateTokenRequest: MessageFns<ValidateTokenRequest> = {
  encode(message: ValidateTokenRequest, writer: BinaryWriter = new BinaryWriter()): BinaryWriter {
    if (message.accessToken !== "") {
      writer.uint32(10).string(message.accessToken);
    }
    return writer;
  },

  decode(input: BinaryReader | Uint8Array, length?: number): ValidateTokenRequest {
    const reader = input instanceof BinaryReader ? input : new BinaryReader(input);
    const end = length === undefined ? reader.len : reader.pos + length;
    const message = createBaseValidateTokenRequest();
    while (reader.pos < end) {
      const tag = reader.uint32();
      switch (tag >>> 3) {
        case 1: {
          if (tag !== 10) {
            break;
          }

          message.accessToken = reader.string();
          continue;
        }
      }
      if ((tag & 7) === 4 || tag === 0) {
        break;
      }
      reader.skip(tag & 7);
    }
    return message;
  },

  fromJSON(object: any): ValidateTokenRequest {
    return {
      accessToken: isSet(object.accessToken)
        ? globalThis.String(object.accessToken)
        : isSet(object.access_token)
        ? globalThis.String(object.access_token)
        : "",
    };
  },

  toJSON(message: ValidateTokenRequest): unknown {
    const obj: any = {};
    if (message.accessToken !== "") {
      obj.accessToken = message.accessToken;
    }
    return obj;
  },

  create(base?: DeepPartial<ValidateTokenRequest>): ValidateTokenRequest {
    return ValidateTokenRequest.fromPartial(base ?? {});
  },
  fromPartial(object: DeepPartial<ValidateTokenRequest>): ValidateTokenRequest {
    const message = createBaseValidateTokenRequest();
    message.accessToken = object.accessToken ?? "";
    return message;
  },
};

function createBaseValidateTokenResponse(): ValidateTokenResponse {
  return { valid: false, userId: "", role: "", jti: "", reason: "" };
}

export const ValidateTokenResponse: MessageFns<ValidateTokenResponse> = {
  encode(message: ValidateTokenResponse, writer: BinaryWriter = new BinaryWriter()): BinaryWriter {
    if (message.valid !== false) {
      writer.uint32(8).bool(message.valid);
    }
    if (message.userId !== "") {
      writer.uint32(18).string(message.userId);
    }
    if (message.role !== "") {
      writer.uint32(26).string(message.role);
    }
    if (message.jti !== "") {
      writer.uint32(34).string(message.jti);
    }
    if (message.reason !== "") {
      writer.uint32(42).string(message.reason);
    }
    return writer;
  },

  decode(input: BinaryReader | Uint8Array, length?: number): ValidateTokenResponse {
    const reader = input instanceof BinaryReader ? input : new BinaryReader(input);
    const end = length === undefined ? reader.len : reader.pos + length;
    const message = createBaseValidateTokenResponse();
    while (reader.pos < end) {
      const tag = reader.uint32();
      switch (tag >>> 3) {
        case 1: {
          if (tag !== 8) {
            break;
          }

          message.valid = reader.bool();
          continue;
        }
        case 2: {
          if (tag !== 18) {
            break;
          }

          message.userId = reader.string();
          continue;
        }
        case 3: {
          if (tag !== 26) {
            break;
          }

          message.role = reader.string();
          continue;
        }
        case 4: {
          if (tag !== 34) {
            break;
          }

          message.jti = reader.string();
          continue;
        }
        case 5: {
          if (tag !== 42) {
            break;
          }

          message.reason = reader.string();
          continue;
        }
      }
      if ((tag & 7) === 4 || tag === 0) {
        break;
      }
      reader.skip(tag & 7);
    }
    return message;
  },

  fromJSON(object: any): ValidateTokenResponse {
    return {
      valid: isSet(object.valid) ? globalThis.Boolean(object.valid) : false,
      userId: isSet(object.userId)
        ? globalThis.String(object.userId)
        : isSet(object.user_id)
        ? globalThis.String(object.user_id)
        : "",
      role: isSet(object.role) ? globalThis.String(object.role) : "",
      jti: isSet(object.jti) ? globalThis.String(object.jti) : "",
      reason: isSet(object.reason) ? globalThis.String(object.reason) : "",
    };
  },

  toJSON(message: ValidateTokenResponse): unknown {
    const obj: any = {};
    if (message.valid !== false) {
      obj.valid = message.valid;
    }
    if (message.userId !== "") {
      obj.userId = message.userId;
    }
    if (message.role !== "") {
      obj.role = message.role;
    }
    if (message.jti !== "") {
      obj.jti = message.jti;
    }
    if (message.reason !== "") {
      obj.reason = message.reason;
    }
    return obj;
  },

  create(base?: DeepPartial<ValidateTokenResponse>): ValidateTokenResponse {
    return ValidateTokenResponse.fromPartial(base ?? {});
  },
  fromPartial(object: DeepPartial<ValidateTokenResponse>): ValidateTokenResponse {
    const message = createBaseValidateTokenResponse();
    message.valid = object.valid ?? false;
    message.userId = object.userId ?? "";
    message.role = object.role ?? "";
    message.jti = object.jti ?? "";
    message.reason = object.reason ?? "";
    return message;
  },
};

function createBaseRefreshTokenRequest(): RefreshTokenRequest {
  return { refreshToken: "" };
}

export const RefreshTokenRequest: MessageFns<RefreshTokenRequest> = {
  encode(message: RefreshTokenRequest, writer: BinaryWriter = new BinaryWriter()): BinaryWriter {
    if (message.refreshToken !== "") {
      writer.uint32(10).string(message.refreshToken);
    }
    return writer;
  },

  decode(input: BinaryReader | Uint8Array, length?: number): RefreshTokenRequest {
    const reader = input instanceof BinaryReader ? input : new BinaryReader(input);
    const end = length === undefined ? reader.len : reader.pos + length;
    const message = createBaseRefreshTokenRequest();
    while (reader.pos < end) {
      const tag = reader.uint32();
      switch (tag >>> 3) {
        case 1: {
          if (tag !== 10) {
            break;
          }

          message.refreshToken = reader.string();
          continue;
        }
      }
      if ((tag & 7) === 4 || tag === 0) {
        break;
      }
      reader.skip(tag & 7);
    }
    return message;
  },

  fromJSON(object: any): RefreshTokenRequest {
    return {
      refreshToken: isSet(object.refreshToken)
        ? globalThis.String(object.refreshToken)
        : isSet(object.refresh_token)
        ? globalThis.String(object.refresh_token)
        : "",
    };
  },

  toJSON(message: RefreshTokenRequest): unknown {
    const obj: any = {};
    if (message.refreshToken !== "") {
      obj.refreshToken = message.refreshToken;
    }
    return obj;
  },

  create(base?: DeepPartial<RefreshTokenRequest>): RefreshTokenRequest {
    return RefreshTokenRequest.fromPartial(base ?? {});
  },
  fromPartial(object: DeepPartial<RefreshTokenRequest>): RefreshTokenRequest {
    const message = createBaseRefreshTokenRequest();
    message.refreshToken = object.refreshToken ?? "";
    return message;
  },
};

function createBaseRequestOTPRequest(): RequestOTPRequest {
  return { email: "", purpose: 0 };
}

export const RequestOTPRequest: MessageFns<RequestOTPRequest> = {
  encode(message: RequestOTPRequest, writer: BinaryWriter = new BinaryWriter()): BinaryWriter {
    if (message.email !== "") {
      writer.uint32(10).string(message.email);
    }
    if (message.purpose !== 0) {
      writer.uint32(16).int32(message.purpose);
    }
    return writer;
  },

  decode(input: BinaryReader | Uint8Array, length?: number): RequestOTPRequest {
    const reader = input instanceof BinaryReader ? input : new BinaryReader(input);
    const end = length === undefined ? reader.len : reader.pos + length;
    const message = createBaseRequestOTPRequest();
    while (reader.pos < end) {
      const tag = reader.uint32();
      switch (tag >>> 3) {
        case 1: {
          if (tag !== 10) {
            break;
          }

          message.email = reader.string();
          continue;
        }
        case 2: {
          if (tag !== 16) {
            break;
          }

          message.purpose = reader.int32() as any;
          continue;
        }
      }
      if ((tag & 7) === 4 || tag === 0) {
        break;
      }
      reader.skip(tag & 7);
    }
    return message;
  },

  fromJSON(object: any): RequestOTPRequest {
    return {
      email: isSet(object.email) ? globalThis.String(object.email) : "",
      purpose: isSet(object.purpose) ? oTPPurposeFromJSON(object.purpose) : 0,
    };
  },

  toJSON(message: RequestOTPRequest): unknown {
    const obj: any = {};
    if (message.email !== "") {
      obj.email = message.email;
    }
    if (message.purpose !== 0) {
      obj.purpose = oTPPurposeToJSON(message.purpose);
    }
    return obj;
  },

  create(base?: DeepPartial<RequestOTPRequest>): RequestOTPRequest {
    return RequestOTPRequest.fromPartial(base ?? {});
  },
  fromPartial(object: DeepPartial<RequestOTPRequest>): RequestOTPRequest {
    const message = createBaseRequestOTPRequest();
    message.email = object.email ?? "";
    message.purpose = object.purpose ?? 0;
    return message;
  },
};

function createBaseRequestOTPResponse(): RequestOTPResponse {
  return { sent: false, expiresAt: 0 };
}

export const RequestOTPResponse: MessageFns<RequestOTPResponse> = {
  encode(message: RequestOTPResponse, writer: BinaryWriter = new BinaryWriter()): BinaryWriter {
    if (message.sent !== false) {
      writer.uint32(8).bool(message.sent);
    }
    if (message.expiresAt !== 0) {
      writer.uint32(16).int64(message.expiresAt);
    }
    return writer;
  },

  decode(input: BinaryReader | Uint8Array, length?: number): RequestOTPResponse {
    const reader = input instanceof BinaryReader ? input : new BinaryReader(input);
    const end = length === undefined ? reader.len : reader.pos + length;
    const message = createBaseRequestOTPResponse();
    while (reader.pos < end) {
      const tag = reader.uint32();
      switch (tag >>> 3) {
        case 1: {
          if (tag !== 8) {
            break;
          }

          message.sent = reader.bool();
          continue;
        }
        case 2: {
          if (tag !== 16) {
            break;
          }

          message.expiresAt = longToNumber(reader.int64());
          continue;
        }
      }
      if ((tag & 7) === 4 || tag === 0) {
        break;
      }
      reader.skip(tag & 7);
    }
    return message;
  },

  fromJSON(object: any): RequestOTPResponse {
    return {
      sent: isSet(object.sent) ? globalThis.Boolean(object.sent) : false,
      expiresAt: isSet(object.expiresAt)
        ? globalThis.Number(object.expiresAt)
        : isSet(object.expires_at)
        ? globalThis.Number(object.expires_at)
        : 0,
    };
  },

  toJSON(message: RequestOTPResponse): unknown {
    const obj: any = {};
    if (message.sent !== false) {
      obj.sent = message.sent;
    }
    if (message.expiresAt !== 0) {
      obj.expiresAt = Math.round(message.expiresAt);
    }
    return obj;
  },

  create(base?: DeepPartial<RequestOTPResponse>): RequestOTPResponse {
    return RequestOTPResponse.fromPartial(base ?? {});
  },
  fromPartial(object: DeepPartial<RequestOTPResponse>): RequestOTPResponse {
    const message = createBaseRequestOTPResponse();
    message.sent = object.sent ?? false;
    message.expiresAt = object.expiresAt ?? 0;
    return message;
  },
};

function createBaseVerifyOTPRequest(): VerifyOTPRequest {
  return { email: "", code: "", purpose: 0 };
}

export const VerifyOTPRequest: MessageFns<VerifyOTPRequest> = {
  encode(message: VerifyOTPRequest, writer: BinaryWriter = new BinaryWriter()): BinaryWriter {
    if (message.email !== "") {
      writer.uint32(10).string(message.email);
    }
    if (message.code !== "") {
      writer.uint32(18).string(message.code);
    }
    if (message.purpose !== 0) {
      writer.uint32(24).int32(message.purpose);
    }
    return writer;
  },

  decode(input: BinaryReader | Uint8Array, length?: number): VerifyOTPRequest {
    const reader = input instanceof BinaryReader ? input : new BinaryReader(input);
    const end = length === undefined ? reader.len : reader.pos + length;
    const message = createBaseVerifyOTPRequest();
    while (reader.pos < end) {
      const tag = reader.uint32();
      switch (tag >>> 3) {
        case 1: {
          if (tag !== 10) {
            break;
          }

          message.email = reader.string();
          continue;
        }
        case 2: {
          if (tag !== 18) {
            break;
          }

          message.code = reader.string();
          continue;
        }
        case 3: {
          if (tag !== 24) {
            break;
          }

          message.purpose = reader.int32() as any;
          continue;
        }
      }
      if ((tag & 7) === 4 || tag === 0) {
        break;
      }
      reader.skip(tag & 7);
    }
    return message;
  },

  fromJSON(object: any): VerifyOTPRequest {
    return {
      email: isSet(object.email) ? globalThis.String(object.email) : "",
      code: isSet(object.code) ? globalThis.String(object.code) : "",
      purpose: isSet(object.purpose) ? oTPPurposeFromJSON(object.purpose) : 0,
    };
  },

  toJSON(message: VerifyOTPRequest): unknown {
    const obj: any = {};
    if (message.email !== "") {
      obj.email = message.email;
    }
    if (message.code !== "") {
      obj.code = message.code;
    }
    if (message.purpose !== 0) {
      obj.purpose = oTPPurposeToJSON(message.purpose);
    }
    return obj;
  },

  create(base?: DeepPartial<VerifyOTPRequest>): VerifyOTPRequest {
    return VerifyOTPRequest.fromPartial(base ?? {});
  },
  fromPartial(object: DeepPartial<VerifyOTPRequest>): VerifyOTPRequest {
    const message = createBaseVerifyOTPRequest();
    message.email = object.email ?? "";
    message.code = object.code ?? "";
    message.purpose = object.purpose ?? 0;
    return message;
  },
};

function createBaseVerifyOTPResponse(): VerifyOTPResponse {
  return { verified: false, resetToken: "" };
}

export const VerifyOTPResponse: MessageFns<VerifyOTPResponse> = {
  encode(message: VerifyOTPResponse, writer: BinaryWriter = new BinaryWriter()): BinaryWriter {
    if (message.verified !== false) {
      writer.uint32(8).bool(message.verified);
    }
    if (message.resetToken !== "") {
      writer.uint32(18).string(message.resetToken);
    }
    return writer;
  },

  decode(input: BinaryReader | Uint8Array, length?: number): VerifyOTPResponse {
    const reader = input instanceof BinaryReader ? input : new BinaryReader(input);
    const end = length === undefined ? reader.len : reader.pos + length;
    const message = createBaseVerifyOTPResponse();
    while (reader.pos < end) {
      const tag = reader.uint32();
      switch (tag >>> 3) {
        case 1: {
          if (tag !== 8) {
            break;
          }

          message.verified = reader.bool();
          continue;
        }
        case 2: {
          if (tag !== 18) {
            break;
          }

          message.resetToken = reader.string();
          continue;
        }
      }
      if ((tag & 7) === 4 || tag === 0) {
        break;
      }
      reader.skip(tag & 7);
    }
    return message;
  },

  fromJSON(object: any): VerifyOTPResponse {
    return {
      verified: isSet(object.verified) ? globalThis.Boolean(object.verified) : false,
      resetToken: isSet(object.resetToken)
        ? globalThis.String(object.resetToken)
        : isSet(object.reset_token)
        ? globalThis.String(object.reset_token)
        : "",
    };
  },

  toJSON(message: VerifyOTPResponse): unknown {
    const obj: any = {};
    if (message.verified !== false) {
      obj.verified = message.verified;
    }
    if (message.resetToken !== "") {
      obj.resetToken = message.resetToken;
    }
    return obj;
  },

  create(base?: DeepPartial<VerifyOTPResponse>): VerifyOTPResponse {
    return VerifyOTPResponse.fromPartial(base ?? {});
  },
  fromPartial(object: DeepPartial<VerifyOTPResponse>): VerifyOTPResponse {
    const message = createBaseVerifyOTPResponse();
    message.verified = object.verified ?? false;
    message.resetToken = object.resetToken ?? "";
    return message;
  },
};

function createBaseLoginWithOTPRequest(): LoginWithOTPRequest {
  return { email: "", code: "", recaptchaToken: "" };
}

export const LoginWithOTPRequest: MessageFns<LoginWithOTPRequest> = {
  encode(message: LoginWithOTPRequest, writer: BinaryWriter = new BinaryWriter()): BinaryWriter {
    if (message.email !== "") {
      writer.uint32(10).string(message.email);
    }
    if (message.code !== "") {
      writer.uint32(18).string(message.code);
    }
    if (message.recaptchaToken !== "") {
      writer.uint32(26).string(message.recaptchaToken);
    }
    return writer;
  },

  decode(input: BinaryReader | Uint8Array, length?: number): LoginWithOTPRequest {
    const reader = input instanceof BinaryReader ? input : new BinaryReader(input);
    const end = length === undefined ? reader.len : reader.pos + length;
    const message = createBaseLoginWithOTPRequest();
    while (reader.pos < end) {
      const tag = reader.uint32();
      switch (tag >>> 3) {
        case 1: {
          if (tag !== 10) {
            break;
          }

          message.email = reader.string();
          continue;
        }
        case 2: {
          if (tag !== 18) {
            break;
          }

          message.code = reader.string();
          continue;
        }
        case 3: {
          if (tag !== 26) {
            break;
          }

          message.recaptchaToken = reader.string();
          continue;
        }
      }
      if ((tag & 7) === 4 || tag === 0) {
        break;
      }
      reader.skip(tag & 7);
    }
    return message;
  },

  fromJSON(object: any): LoginWithOTPRequest {
    return {
      email: isSet(object.email) ? globalThis.String(object.email) : "",
      code: isSet(object.code) ? globalThis.String(object.code) : "",
      recaptchaToken: isSet(object.recaptchaToken)
        ? globalThis.String(object.recaptchaToken)
        : isSet(object.recaptcha_token)
        ? globalThis.String(object.recaptcha_token)
        : "",
    };
  },

  toJSON(message: LoginWithOTPRequest): unknown {
    const obj: any = {};
    if (message.email !== "") {
      obj.email = message.email;
    }
    if (message.code !== "") {
      obj.code = message.code;
    }
    if (message.recaptchaToken !== "") {
      obj.recaptchaToken = message.recaptchaToken;
    }
    return obj;
  },

  create(base?: DeepPartial<LoginWithOTPRequest>): LoginWithOTPRequest {
    return LoginWithOTPRequest.fromPartial(base ?? {});
  },
  fromPartial(object: DeepPartial<LoginWithOTPRequest>): LoginWithOTPRequest {
    const message = createBaseLoginWithOTPRequest();
    message.email = object.email ?? "";
    message.code = object.code ?? "";
    message.recaptchaToken = object.recaptchaToken ?? "";
    return message;
  },
};

function createBaseSecurityQuestion(): SecurityQuestion {
  return { id: 0, text: "" };
}

export const SecurityQuestion: MessageFns<SecurityQuestion> = {
  encode(message: SecurityQuestion, writer: BinaryWriter = new BinaryWriter()): BinaryWriter {
    if (message.id !== 0) {
      writer.uint32(8).int32(message.id);
    }
    if (message.text !== "") {
      writer.uint32(18).string(message.text);
    }
    return writer;
  },

  decode(input: BinaryReader | Uint8Array, length?: number): SecurityQuestion {
    const reader = input instanceof BinaryReader ? input : new BinaryReader(input);
    const end = length === undefined ? reader.len : reader.pos + length;
    const message = createBaseSecurityQuestion();
    while (reader.pos < end) {
      const tag = reader.uint32();
      switch (tag >>> 3) {
        case 1: {
          if (tag !== 8) {
            break;
          }

          message.id = reader.int32();
          continue;
        }
        case 2: {
          if (tag !== 18) {
            break;
          }

          message.text = reader.string();
          continue;
        }
      }
      if ((tag & 7) === 4 || tag === 0) {
        break;
      }
      reader.skip(tag & 7);
    }
    return message;
  },

  fromJSON(object: any): SecurityQuestion {
    return {
      id: isSet(object.id) ? globalThis.Number(object.id) : 0,
      text: isSet(object.text) ? globalThis.String(object.text) : "",
    };
  },

  toJSON(message: SecurityQuestion): unknown {
    const obj: any = {};
    if (message.id !== 0) {
      obj.id = Math.round(message.id);
    }
    if (message.text !== "") {
      obj.text = message.text;
    }
    return obj;
  },

  create(base?: DeepPartial<SecurityQuestion>): SecurityQuestion {
    return SecurityQuestion.fromPartial(base ?? {});
  },
  fromPartial(object: DeepPartial<SecurityQuestion>): SecurityQuestion {
    const message = createBaseSecurityQuestion();
    message.id = object.id ?? 0;
    message.text = object.text ?? "";
    return message;
  },
};

function createBaseListSecurityQuestionsResponse(): ListSecurityQuestionsResponse {
  return { questions: [] };
}

export const ListSecurityQuestionsResponse: MessageFns<ListSecurityQuestionsResponse> = {
  encode(message: ListSecurityQuestionsResponse, writer: BinaryWriter = new BinaryWriter()): BinaryWriter {
    for (const v of message.questions) {
      SecurityQuestion.encode(v!, writer.uint32(10).fork()).join();
    }
    return writer;
  },

  decode(input: BinaryReader | Uint8Array, length?: number): ListSecurityQuestionsResponse {
    const reader = input instanceof BinaryReader ? input : new BinaryReader(input);
    const end = length === undefined ? reader.len : reader.pos + length;
    const message = createBaseListSecurityQuestionsResponse();
    while (reader.pos < end) {
      const tag = reader.uint32();
      switch (tag >>> 3) {
        case 1: {
          if (tag !== 10) {
            break;
          }

          message.questions.push(SecurityQuestion.decode(reader, reader.uint32()));
          continue;
        }
      }
      if ((tag & 7) === 4 || tag === 0) {
        break;
      }
      reader.skip(tag & 7);
    }
    return message;
  },

  fromJSON(object: any): ListSecurityQuestionsResponse {
    return {
      questions: globalThis.Array.isArray(object?.questions)
        ? object.questions.map((e: any) => SecurityQuestion.fromJSON(e))
        : [],
    };
  },

  toJSON(message: ListSecurityQuestionsResponse): unknown {
    const obj: any = {};
    if (message.questions?.length) {
      obj.questions = message.questions.map((e) => SecurityQuestion.toJSON(e));
    }
    return obj;
  },

  create(base?: DeepPartial<ListSecurityQuestionsResponse>): ListSecurityQuestionsResponse {
    return ListSecurityQuestionsResponse.fromPartial(base ?? {});
  },
  fromPartial(object: DeepPartial<ListSecurityQuestionsResponse>): ListSecurityQuestionsResponse {
    const message = createBaseListSecurityQuestionsResponse();
    message.questions = object.questions?.map((e) => SecurityQuestion.fromPartial(e)) || [];
    return message;
  },
};

function createBaseLookupSecurityQuestionRequest(): LookupSecurityQuestionRequest {
  return { email: "" };
}

export const LookupSecurityQuestionRequest: MessageFns<LookupSecurityQuestionRequest> = {
  encode(message: LookupSecurityQuestionRequest, writer: BinaryWriter = new BinaryWriter()): BinaryWriter {
    if (message.email !== "") {
      writer.uint32(10).string(message.email);
    }
    return writer;
  },

  decode(input: BinaryReader | Uint8Array, length?: number): LookupSecurityQuestionRequest {
    const reader = input instanceof BinaryReader ? input : new BinaryReader(input);
    const end = length === undefined ? reader.len : reader.pos + length;
    const message = createBaseLookupSecurityQuestionRequest();
    while (reader.pos < end) {
      const tag = reader.uint32();
      switch (tag >>> 3) {
        case 1: {
          if (tag !== 10) {
            break;
          }

          message.email = reader.string();
          continue;
        }
      }
      if ((tag & 7) === 4 || tag === 0) {
        break;
      }
      reader.skip(tag & 7);
    }
    return message;
  },

  fromJSON(object: any): LookupSecurityQuestionRequest {
    return { email: isSet(object.email) ? globalThis.String(object.email) : "" };
  },

  toJSON(message: LookupSecurityQuestionRequest): unknown {
    const obj: any = {};
    if (message.email !== "") {
      obj.email = message.email;
    }
    return obj;
  },

  create(base?: DeepPartial<LookupSecurityQuestionRequest>): LookupSecurityQuestionRequest {
    return LookupSecurityQuestionRequest.fromPartial(base ?? {});
  },
  fromPartial(object: DeepPartial<LookupSecurityQuestionRequest>): LookupSecurityQuestionRequest {
    const message = createBaseLookupSecurityQuestionRequest();
    message.email = object.email ?? "";
    return message;
  },
};

function createBaseLookupSecurityQuestionResponse(): LookupSecurityQuestionResponse {
  return { found: false, questionId: 0, questionText: "" };
}

export const LookupSecurityQuestionResponse: MessageFns<LookupSecurityQuestionResponse> = {
  encode(message: LookupSecurityQuestionResponse, writer: BinaryWriter = new BinaryWriter()): BinaryWriter {
    if (message.found !== false) {
      writer.uint32(8).bool(message.found);
    }
    if (message.questionId !== 0) {
      writer.uint32(16).int32(message.questionId);
    }
    if (message.questionText !== "") {
      writer.uint32(26).string(message.questionText);
    }
    return writer;
  },

  decode(input: BinaryReader | Uint8Array, length?: number): LookupSecurityQuestionResponse {
    const reader = input instanceof BinaryReader ? input : new BinaryReader(input);
    const end = length === undefined ? reader.len : reader.pos + length;
    const message = createBaseLookupSecurityQuestionResponse();
    while (reader.pos < end) {
      const tag = reader.uint32();
      switch (tag >>> 3) {
        case 1: {
          if (tag !== 8) {
            break;
          }

          message.found = reader.bool();
          continue;
        }
        case 2: {
          if (tag !== 16) {
            break;
          }

          message.questionId = reader.int32();
          continue;
        }
        case 3: {
          if (tag !== 26) {
            break;
          }

          message.questionText = reader.string();
          continue;
        }
      }
      if ((tag & 7) === 4 || tag === 0) {
        break;
      }
      reader.skip(tag & 7);
    }
    return message;
  },

  fromJSON(object: any): LookupSecurityQuestionResponse {
    return {
      found: isSet(object.found) ? globalThis.Boolean(object.found) : false,
      questionId: isSet(object.questionId)
        ? globalThis.Number(object.questionId)
        : isSet(object.question_id)
        ? globalThis.Number(object.question_id)
        : 0,
      questionText: isSet(object.questionText)
        ? globalThis.String(object.questionText)
        : isSet(object.question_text)
        ? globalThis.String(object.question_text)
        : "",
    };
  },

  toJSON(message: LookupSecurityQuestionResponse): unknown {
    const obj: any = {};
    if (message.found !== false) {
      obj.found = message.found;
    }
    if (message.questionId !== 0) {
      obj.questionId = Math.round(message.questionId);
    }
    if (message.questionText !== "") {
      obj.questionText = message.questionText;
    }
    return obj;
  },

  create(base?: DeepPartial<LookupSecurityQuestionResponse>): LookupSecurityQuestionResponse {
    return LookupSecurityQuestionResponse.fromPartial(base ?? {});
  },
  fromPartial(object: DeepPartial<LookupSecurityQuestionResponse>): LookupSecurityQuestionResponse {
    const message = createBaseLookupSecurityQuestionResponse();
    message.found = object.found ?? false;
    message.questionId = object.questionId ?? 0;
    message.questionText = object.questionText ?? "";
    return message;
  },
};

function createBaseResetPasswordRequest(): ResetPasswordRequest {
  return { email: "", resetToken: "", securityAnswer: "", newPassword: "" };
}

export const ResetPasswordRequest: MessageFns<ResetPasswordRequest> = {
  encode(message: ResetPasswordRequest, writer: BinaryWriter = new BinaryWriter()): BinaryWriter {
    if (message.email !== "") {
      writer.uint32(10).string(message.email);
    }
    if (message.resetToken !== "") {
      writer.uint32(18).string(message.resetToken);
    }
    if (message.securityAnswer !== "") {
      writer.uint32(26).string(message.securityAnswer);
    }
    if (message.newPassword !== "") {
      writer.uint32(34).string(message.newPassword);
    }
    return writer;
  },

  decode(input: BinaryReader | Uint8Array, length?: number): ResetPasswordRequest {
    const reader = input instanceof BinaryReader ? input : new BinaryReader(input);
    const end = length === undefined ? reader.len : reader.pos + length;
    const message = createBaseResetPasswordRequest();
    while (reader.pos < end) {
      const tag = reader.uint32();
      switch (tag >>> 3) {
        case 1: {
          if (tag !== 10) {
            break;
          }

          message.email = reader.string();
          continue;
        }
        case 2: {
          if (tag !== 18) {
            break;
          }

          message.resetToken = reader.string();
          continue;
        }
        case 3: {
          if (tag !== 26) {
            break;
          }

          message.securityAnswer = reader.string();
          continue;
        }
        case 4: {
          if (tag !== 34) {
            break;
          }

          message.newPassword = reader.string();
          continue;
        }
      }
      if ((tag & 7) === 4 || tag === 0) {
        break;
      }
      reader.skip(tag & 7);
    }
    return message;
  },

  fromJSON(object: any): ResetPasswordRequest {
    return {
      email: isSet(object.email) ? globalThis.String(object.email) : "",
      resetToken: isSet(object.resetToken)
        ? globalThis.String(object.resetToken)
        : isSet(object.reset_token)
        ? globalThis.String(object.reset_token)
        : "",
      securityAnswer: isSet(object.securityAnswer)
        ? globalThis.String(object.securityAnswer)
        : isSet(object.security_answer)
        ? globalThis.String(object.security_answer)
        : "",
      newPassword: isSet(object.newPassword)
        ? globalThis.String(object.newPassword)
        : isSet(object.new_password)
        ? globalThis.String(object.new_password)
        : "",
    };
  },

  toJSON(message: ResetPasswordRequest): unknown {
    const obj: any = {};
    if (message.email !== "") {
      obj.email = message.email;
    }
    if (message.resetToken !== "") {
      obj.resetToken = message.resetToken;
    }
    if (message.securityAnswer !== "") {
      obj.securityAnswer = message.securityAnswer;
    }
    if (message.newPassword !== "") {
      obj.newPassword = message.newPassword;
    }
    return obj;
  },

  create(base?: DeepPartial<ResetPasswordRequest>): ResetPasswordRequest {
    return ResetPasswordRequest.fromPartial(base ?? {});
  },
  fromPartial(object: DeepPartial<ResetPasswordRequest>): ResetPasswordRequest {
    const message = createBaseResetPasswordRequest();
    message.email = object.email ?? "";
    message.resetToken = object.resetToken ?? "";
    message.securityAnswer = object.securityAnswer ?? "";
    message.newPassword = object.newPassword ?? "";
    return message;
  },
};

function createBaseResetPasswordResponse(): ResetPasswordResponse {
  return { changed: false };
}

export const ResetPasswordResponse: MessageFns<ResetPasswordResponse> = {
  encode(message: ResetPasswordResponse, writer: BinaryWriter = new BinaryWriter()): BinaryWriter {
    if (message.changed !== false) {
      writer.uint32(8).bool(message.changed);
    }
    return writer;
  },

  decode(input: BinaryReader | Uint8Array, length?: number): ResetPasswordResponse {
    const reader = input instanceof BinaryReader ? input : new BinaryReader(input);
    const end = length === undefined ? reader.len : reader.pos + length;
    const message = createBaseResetPasswordResponse();
    while (reader.pos < end) {
      const tag = reader.uint32();
      switch (tag >>> 3) {
        case 1: {
          if (tag !== 8) {
            break;
          }

          message.changed = reader.bool();
          continue;
        }
      }
      if ((tag & 7) === 4 || tag === 0) {
        break;
      }
      reader.skip(tag & 7);
    }
    return message;
  },

  fromJSON(object: any): ResetPasswordResponse {
    return { changed: isSet(object.changed) ? globalThis.Boolean(object.changed) : false };
  },

  toJSON(message: ResetPasswordResponse): unknown {
    const obj: any = {};
    if (message.changed !== false) {
      obj.changed = message.changed;
    }
    return obj;
  },

  create(base?: DeepPartial<ResetPasswordResponse>): ResetPasswordResponse {
    return ResetPasswordResponse.fromPartial(base ?? {});
  },
  fromPartial(object: DeepPartial<ResetPasswordResponse>): ResetPasswordResponse {
    const message = createBaseResetPasswordResponse();
    message.changed = object.changed ?? false;
    return message;
  },
};

function createBaseAdminUserView(): AdminUserView {
  return { userId: "", email: "", role: "", isBanned: false, createdAt: 0 };
}

export const AdminUserView: MessageFns<AdminUserView> = {
  encode(message: AdminUserView, writer: BinaryWriter = new BinaryWriter()): BinaryWriter {
    if (message.userId !== "") {
      writer.uint32(10).string(message.userId);
    }
    if (message.email !== "") {
      writer.uint32(18).string(message.email);
    }
    if (message.role !== "") {
      writer.uint32(26).string(message.role);
    }
    if (message.isBanned !== false) {
      writer.uint32(32).bool(message.isBanned);
    }
    if (message.createdAt !== 0) {
      writer.uint32(40).int64(message.createdAt);
    }
    return writer;
  },

  decode(input: BinaryReader | Uint8Array, length?: number): AdminUserView {
    const reader = input instanceof BinaryReader ? input : new BinaryReader(input);
    const end = length === undefined ? reader.len : reader.pos + length;
    const message = createBaseAdminUserView();
    while (reader.pos < end) {
      const tag = reader.uint32();
      switch (tag >>> 3) {
        case 1: {
          if (tag !== 10) {
            break;
          }

          message.userId = reader.string();
          continue;
        }
        case 2: {
          if (tag !== 18) {
            break;
          }

          message.email = reader.string();
          continue;
        }
        case 3: {
          if (tag !== 26) {
            break;
          }

          message.role = reader.string();
          continue;
        }
        case 4: {
          if (tag !== 32) {
            break;
          }

          message.isBanned = reader.bool();
          continue;
        }
        case 5: {
          if (tag !== 40) {
            break;
          }

          message.createdAt = longToNumber(reader.int64());
          continue;
        }
      }
      if ((tag & 7) === 4 || tag === 0) {
        break;
      }
      reader.skip(tag & 7);
    }
    return message;
  },

  fromJSON(object: any): AdminUserView {
    return {
      userId: isSet(object.userId)
        ? globalThis.String(object.userId)
        : isSet(object.user_id)
        ? globalThis.String(object.user_id)
        : "",
      email: isSet(object.email) ? globalThis.String(object.email) : "",
      role: isSet(object.role) ? globalThis.String(object.role) : "",
      isBanned: isSet(object.isBanned)
        ? globalThis.Boolean(object.isBanned)
        : isSet(object.is_banned)
        ? globalThis.Boolean(object.is_banned)
        : false,
      createdAt: isSet(object.createdAt)
        ? globalThis.Number(object.createdAt)
        : isSet(object.created_at)
        ? globalThis.Number(object.created_at)
        : 0,
    };
  },

  toJSON(message: AdminUserView): unknown {
    const obj: any = {};
    if (message.userId !== "") {
      obj.userId = message.userId;
    }
    if (message.email !== "") {
      obj.email = message.email;
    }
    if (message.role !== "") {
      obj.role = message.role;
    }
    if (message.isBanned !== false) {
      obj.isBanned = message.isBanned;
    }
    if (message.createdAt !== 0) {
      obj.createdAt = Math.round(message.createdAt);
    }
    return obj;
  },

  create(base?: DeepPartial<AdminUserView>): AdminUserView {
    return AdminUserView.fromPartial(base ?? {});
  },
  fromPartial(object: DeepPartial<AdminUserView>): AdminUserView {
    const message = createBaseAdminUserView();
    message.userId = object.userId ?? "";
    message.email = object.email ?? "";
    message.role = object.role ?? "";
    message.isBanned = object.isBanned ?? false;
    message.createdAt = object.createdAt ?? 0;
    return message;
  },
};

function createBaseListUsersRequest(): ListUsersRequest {
  return { page: 0, pageSize: 0, emailContains: "" };
}

export const ListUsersRequest: MessageFns<ListUsersRequest> = {
  encode(message: ListUsersRequest, writer: BinaryWriter = new BinaryWriter()): BinaryWriter {
    if (message.page !== 0) {
      writer.uint32(8).int32(message.page);
    }
    if (message.pageSize !== 0) {
      writer.uint32(16).int32(message.pageSize);
    }
    if (message.emailContains !== "") {
      writer.uint32(26).string(message.emailContains);
    }
    return writer;
  },

  decode(input: BinaryReader | Uint8Array, length?: number): ListUsersRequest {
    const reader = input instanceof BinaryReader ? input : new BinaryReader(input);
    const end = length === undefined ? reader.len : reader.pos + length;
    const message = createBaseListUsersRequest();
    while (reader.pos < end) {
      const tag = reader.uint32();
      switch (tag >>> 3) {
        case 1: {
          if (tag !== 8) {
            break;
          }

          message.page = reader.int32();
          continue;
        }
        case 2: {
          if (tag !== 16) {
            break;
          }

          message.pageSize = reader.int32();
          continue;
        }
        case 3: {
          if (tag !== 26) {
            break;
          }

          message.emailContains = reader.string();
          continue;
        }
      }
      if ((tag & 7) === 4 || tag === 0) {
        break;
      }
      reader.skip(tag & 7);
    }
    return message;
  },

  fromJSON(object: any): ListUsersRequest {
    return {
      page: isSet(object.page) ? globalThis.Number(object.page) : 0,
      pageSize: isSet(object.pageSize)
        ? globalThis.Number(object.pageSize)
        : isSet(object.page_size)
        ? globalThis.Number(object.page_size)
        : 0,
      emailContains: isSet(object.emailContains)
        ? globalThis.String(object.emailContains)
        : isSet(object.email_contains)
        ? globalThis.String(object.email_contains)
        : "",
    };
  },

  toJSON(message: ListUsersRequest): unknown {
    const obj: any = {};
    if (message.page !== 0) {
      obj.page = Math.round(message.page);
    }
    if (message.pageSize !== 0) {
      obj.pageSize = Math.round(message.pageSize);
    }
    if (message.emailContains !== "") {
      obj.emailContains = message.emailContains;
    }
    return obj;
  },

  create(base?: DeepPartial<ListUsersRequest>): ListUsersRequest {
    return ListUsersRequest.fromPartial(base ?? {});
  },
  fromPartial(object: DeepPartial<ListUsersRequest>): ListUsersRequest {
    const message = createBaseListUsersRequest();
    message.page = object.page ?? 0;
    message.pageSize = object.pageSize ?? 0;
    message.emailContains = object.emailContains ?? "";
    return message;
  },
};

function createBaseListUsersResponse(): ListUsersResponse {
  return { users: [], page: 0, pageSize: 0, total: 0 };
}

export const ListUsersResponse: MessageFns<ListUsersResponse> = {
  encode(message: ListUsersResponse, writer: BinaryWriter = new BinaryWriter()): BinaryWriter {
    for (const v of message.users) {
      AdminUserView.encode(v!, writer.uint32(10).fork()).join();
    }
    if (message.page !== 0) {
      writer.uint32(16).int32(message.page);
    }
    if (message.pageSize !== 0) {
      writer.uint32(24).int32(message.pageSize);
    }
    if (message.total !== 0) {
      writer.uint32(32).int32(message.total);
    }
    return writer;
  },

  decode(input: BinaryReader | Uint8Array, length?: number): ListUsersResponse {
    const reader = input instanceof BinaryReader ? input : new BinaryReader(input);
    const end = length === undefined ? reader.len : reader.pos + length;
    const message = createBaseListUsersResponse();
    while (reader.pos < end) {
      const tag = reader.uint32();
      switch (tag >>> 3) {
        case 1: {
          if (tag !== 10) {
            break;
          }

          message.users.push(AdminUserView.decode(reader, reader.uint32()));
          continue;
        }
        case 2: {
          if (tag !== 16) {
            break;
          }

          message.page = reader.int32();
          continue;
        }
        case 3: {
          if (tag !== 24) {
            break;
          }

          message.pageSize = reader.int32();
          continue;
        }
        case 4: {
          if (tag !== 32) {
            break;
          }

          message.total = reader.int32();
          continue;
        }
      }
      if ((tag & 7) === 4 || tag === 0) {
        break;
      }
      reader.skip(tag & 7);
    }
    return message;
  },

  fromJSON(object: any): ListUsersResponse {
    return {
      users: globalThis.Array.isArray(object?.users) ? object.users.map((e: any) => AdminUserView.fromJSON(e)) : [],
      page: isSet(object.page) ? globalThis.Number(object.page) : 0,
      pageSize: isSet(object.pageSize)
        ? globalThis.Number(object.pageSize)
        : isSet(object.page_size)
        ? globalThis.Number(object.page_size)
        : 0,
      total: isSet(object.total) ? globalThis.Number(object.total) : 0,
    };
  },

  toJSON(message: ListUsersResponse): unknown {
    const obj: any = {};
    if (message.users?.length) {
      obj.users = message.users.map((e) => AdminUserView.toJSON(e));
    }
    if (message.page !== 0) {
      obj.page = Math.round(message.page);
    }
    if (message.pageSize !== 0) {
      obj.pageSize = Math.round(message.pageSize);
    }
    if (message.total !== 0) {
      obj.total = Math.round(message.total);
    }
    return obj;
  },

  create(base?: DeepPartial<ListUsersResponse>): ListUsersResponse {
    return ListUsersResponse.fromPartial(base ?? {});
  },
  fromPartial(object: DeepPartial<ListUsersResponse>): ListUsersResponse {
    const message = createBaseListUsersResponse();
    message.users = object.users?.map((e) => AdminUserView.fromPartial(e)) || [];
    message.page = object.page ?? 0;
    message.pageSize = object.pageSize ?? 0;
    message.total = object.total ?? 0;
    return message;
  },
};

function createBaseBanUserRequest(): BanUserRequest {
  return { userId: "", reason: "" };
}

export const BanUserRequest: MessageFns<BanUserRequest> = {
  encode(message: BanUserRequest, writer: BinaryWriter = new BinaryWriter()): BinaryWriter {
    if (message.userId !== "") {
      writer.uint32(10).string(message.userId);
    }
    if (message.reason !== "") {
      writer.uint32(18).string(message.reason);
    }
    return writer;
  },

  decode(input: BinaryReader | Uint8Array, length?: number): BanUserRequest {
    const reader = input instanceof BinaryReader ? input : new BinaryReader(input);
    const end = length === undefined ? reader.len : reader.pos + length;
    const message = createBaseBanUserRequest();
    while (reader.pos < end) {
      const tag = reader.uint32();
      switch (tag >>> 3) {
        case 1: {
          if (tag !== 10) {
            break;
          }

          message.userId = reader.string();
          continue;
        }
        case 2: {
          if (tag !== 18) {
            break;
          }

          message.reason = reader.string();
          continue;
        }
      }
      if ((tag & 7) === 4 || tag === 0) {
        break;
      }
      reader.skip(tag & 7);
    }
    return message;
  },

  fromJSON(object: any): BanUserRequest {
    return {
      userId: isSet(object.userId)
        ? globalThis.String(object.userId)
        : isSet(object.user_id)
        ? globalThis.String(object.user_id)
        : "",
      reason: isSet(object.reason) ? globalThis.String(object.reason) : "",
    };
  },

  toJSON(message: BanUserRequest): unknown {
    const obj: any = {};
    if (message.userId !== "") {
      obj.userId = message.userId;
    }
    if (message.reason !== "") {
      obj.reason = message.reason;
    }
    return obj;
  },

  create(base?: DeepPartial<BanUserRequest>): BanUserRequest {
    return BanUserRequest.fromPartial(base ?? {});
  },
  fromPartial(object: DeepPartial<BanUserRequest>): BanUserRequest {
    const message = createBaseBanUserRequest();
    message.userId = object.userId ?? "";
    message.reason = object.reason ?? "";
    return message;
  },
};

function createBaseUnbanUserRequest(): UnbanUserRequest {
  return { userId: "" };
}

export const UnbanUserRequest: MessageFns<UnbanUserRequest> = {
  encode(message: UnbanUserRequest, writer: BinaryWriter = new BinaryWriter()): BinaryWriter {
    if (message.userId !== "") {
      writer.uint32(10).string(message.userId);
    }
    return writer;
  },

  decode(input: BinaryReader | Uint8Array, length?: number): UnbanUserRequest {
    const reader = input instanceof BinaryReader ? input : new BinaryReader(input);
    const end = length === undefined ? reader.len : reader.pos + length;
    const message = createBaseUnbanUserRequest();
    while (reader.pos < end) {
      const tag = reader.uint32();
      switch (tag >>> 3) {
        case 1: {
          if (tag !== 10) {
            break;
          }

          message.userId = reader.string();
          continue;
        }
      }
      if ((tag & 7) === 4 || tag === 0) {
        break;
      }
      reader.skip(tag & 7);
    }
    return message;
  },

  fromJSON(object: any): UnbanUserRequest {
    return {
      userId: isSet(object.userId)
        ? globalThis.String(object.userId)
        : isSet(object.user_id)
        ? globalThis.String(object.user_id)
        : "",
    };
  },

  toJSON(message: UnbanUserRequest): unknown {
    const obj: any = {};
    if (message.userId !== "") {
      obj.userId = message.userId;
    }
    return obj;
  },

  create(base?: DeepPartial<UnbanUserRequest>): UnbanUserRequest {
    return UnbanUserRequest.fromPartial(base ?? {});
  },
  fromPartial(object: DeepPartial<UnbanUserRequest>): UnbanUserRequest {
    const message = createBaseUnbanUserRequest();
    message.userId = object.userId ?? "";
    return message;
  },
};

function createBaseSetRoleRequest(): SetRoleRequest {
  return { userId: "", role: "" };
}

export const SetRoleRequest: MessageFns<SetRoleRequest> = {
  encode(message: SetRoleRequest, writer: BinaryWriter = new BinaryWriter()): BinaryWriter {
    if (message.userId !== "") {
      writer.uint32(10).string(message.userId);
    }
    if (message.role !== "") {
      writer.uint32(18).string(message.role);
    }
    return writer;
  },

  decode(input: BinaryReader | Uint8Array, length?: number): SetRoleRequest {
    const reader = input instanceof BinaryReader ? input : new BinaryReader(input);
    const end = length === undefined ? reader.len : reader.pos + length;
    const message = createBaseSetRoleRequest();
    while (reader.pos < end) {
      const tag = reader.uint32();
      switch (tag >>> 3) {
        case 1: {
          if (tag !== 10) {
            break;
          }

          message.userId = reader.string();
          continue;
        }
        case 2: {
          if (tag !== 18) {
            break;
          }

          message.role = reader.string();
          continue;
        }
      }
      if ((tag & 7) === 4 || tag === 0) {
        break;
      }
      reader.skip(tag & 7);
    }
    return message;
  },

  fromJSON(object: any): SetRoleRequest {
    return {
      userId: isSet(object.userId)
        ? globalThis.String(object.userId)
        : isSet(object.user_id)
        ? globalThis.String(object.user_id)
        : "",
      role: isSet(object.role) ? globalThis.String(object.role) : "",
    };
  },

  toJSON(message: SetRoleRequest): unknown {
    const obj: any = {};
    if (message.userId !== "") {
      obj.userId = message.userId;
    }
    if (message.role !== "") {
      obj.role = message.role;
    }
    return obj;
  },

  create(base?: DeepPartial<SetRoleRequest>): SetRoleRequest {
    return SetRoleRequest.fromPartial(base ?? {});
  },
  fromPartial(object: DeepPartial<SetRoleRequest>): SetRoleRequest {
    const message = createBaseSetRoleRequest();
    message.userId = object.userId ?? "";
    message.role = object.role ?? "";
    return message;
  },
};

export interface AuthService {
  Ping(request: DeepPartial<Empty>, metadata?: grpc.Metadata): Promise<PingResponse>;
   
  Register(request: DeepPartial<RegisterRequest>, metadata?: grpc.Metadata): Promise<RegisterResponse>;
  Login(request: DeepPartial<LoginRequest>, metadata?: grpc.Metadata): Promise<LoginResponse>;
  Logout(request: DeepPartial<Empty>, metadata?: grpc.Metadata): Promise<Empty>;
  ValidateToken(request: DeepPartial<ValidateTokenRequest>, metadata?: grpc.Metadata): Promise<ValidateTokenResponse>;
  RefreshToken(request: DeepPartial<RefreshTokenRequest>, metadata?: grpc.Metadata): Promise<LoginResponse>;
   
  RequestOTP(request: DeepPartial<RequestOTPRequest>, metadata?: grpc.Metadata): Promise<RequestOTPResponse>;
  VerifyOTP(request: DeepPartial<VerifyOTPRequest>, metadata?: grpc.Metadata): Promise<VerifyOTPResponse>;


  LoginWithOTP(request: DeepPartial<LoginWithOTPRequest>, metadata?: grpc.Metadata): Promise<LoginResponse>;
   
  ListSecurityQuestions(request: DeepPartial<Empty>, metadata?: grpc.Metadata): Promise<ListSecurityQuestionsResponse>;
  LookupSecurityQuestion(
    request: DeepPartial<LookupSecurityQuestionRequest>,
    metadata?: grpc.Metadata,
  ): Promise<LookupSecurityQuestionResponse>;
   
  ResetPassword(request: DeepPartial<ResetPasswordRequest>, metadata?: grpc.Metadata): Promise<ResetPasswordResponse>;
   
  ListUsers(request: DeepPartial<ListUsersRequest>, metadata?: grpc.Metadata): Promise<ListUsersResponse>;
  BanUser(request: DeepPartial<BanUserRequest>, metadata?: grpc.Metadata): Promise<Empty>;
  UnbanUser(request: DeepPartial<UnbanUserRequest>, metadata?: grpc.Metadata): Promise<Empty>;
  SetRole(request: DeepPartial<SetRoleRequest>, metadata?: grpc.Metadata): Promise<Empty>;
}

export class AuthServiceClientImpl implements AuthService {
  private readonly rpc: Rpc;

  constructor(rpc: Rpc) {
    this.rpc = rpc;
    this.Ping = this.Ping.bind(this);
    this.Register = this.Register.bind(this);
    this.Login = this.Login.bind(this);
    this.Logout = this.Logout.bind(this);
    this.ValidateToken = this.ValidateToken.bind(this);
    this.RefreshToken = this.RefreshToken.bind(this);
    this.RequestOTP = this.RequestOTP.bind(this);
    this.VerifyOTP = this.VerifyOTP.bind(this);
    this.LoginWithOTP = this.LoginWithOTP.bind(this);
    this.ListSecurityQuestions = this.ListSecurityQuestions.bind(this);
    this.LookupSecurityQuestion = this.LookupSecurityQuestion.bind(this);
    this.ResetPassword = this.ResetPassword.bind(this);
    this.ListUsers = this.ListUsers.bind(this);
    this.BanUser = this.BanUser.bind(this);
    this.UnbanUser = this.UnbanUser.bind(this);
    this.SetRole = this.SetRole.bind(this);
  }

  Ping(request: DeepPartial<Empty>, metadata?: grpc.Metadata): Promise<PingResponse> {
    return this.rpc.unary(AuthServicePingDesc, Empty.fromPartial(request), metadata);
  }

  Register(request: DeepPartial<RegisterRequest>, metadata?: grpc.Metadata): Promise<RegisterResponse> {
    return this.rpc.unary(AuthServiceRegisterDesc, RegisterRequest.fromPartial(request), metadata);
  }

  Login(request: DeepPartial<LoginRequest>, metadata?: grpc.Metadata): Promise<LoginResponse> {
    return this.rpc.unary(AuthServiceLoginDesc, LoginRequest.fromPartial(request), metadata);
  }

  Logout(request: DeepPartial<Empty>, metadata?: grpc.Metadata): Promise<Empty> {
    return this.rpc.unary(AuthServiceLogoutDesc, Empty.fromPartial(request), metadata);
  }

  ValidateToken(request: DeepPartial<ValidateTokenRequest>, metadata?: grpc.Metadata): Promise<ValidateTokenResponse> {
    return this.rpc.unary(AuthServiceValidateTokenDesc, ValidateTokenRequest.fromPartial(request), metadata);
  }

  RefreshToken(request: DeepPartial<RefreshTokenRequest>, metadata?: grpc.Metadata): Promise<LoginResponse> {
    return this.rpc.unary(AuthServiceRefreshTokenDesc, RefreshTokenRequest.fromPartial(request), metadata);
  }

  RequestOTP(request: DeepPartial<RequestOTPRequest>, metadata?: grpc.Metadata): Promise<RequestOTPResponse> {
    return this.rpc.unary(AuthServiceRequestOTPDesc, RequestOTPRequest.fromPartial(request), metadata);
  }

  VerifyOTP(request: DeepPartial<VerifyOTPRequest>, metadata?: grpc.Metadata): Promise<VerifyOTPResponse> {
    return this.rpc.unary(AuthServiceVerifyOTPDesc, VerifyOTPRequest.fromPartial(request), metadata);
  }

  LoginWithOTP(request: DeepPartial<LoginWithOTPRequest>, metadata?: grpc.Metadata): Promise<LoginResponse> {
    return this.rpc.unary(AuthServiceLoginWithOTPDesc, LoginWithOTPRequest.fromPartial(request), metadata);
  }

  ListSecurityQuestions(request: DeepPartial<Empty>, metadata?: grpc.Metadata): Promise<ListSecurityQuestionsResponse> {
    return this.rpc.unary(AuthServiceListSecurityQuestionsDesc, Empty.fromPartial(request), metadata);
  }

  LookupSecurityQuestion(
    request: DeepPartial<LookupSecurityQuestionRequest>,
    metadata?: grpc.Metadata,
  ): Promise<LookupSecurityQuestionResponse> {
    return this.rpc.unary(
      AuthServiceLookupSecurityQuestionDesc,
      LookupSecurityQuestionRequest.fromPartial(request),
      metadata,
    );
  }

  ResetPassword(request: DeepPartial<ResetPasswordRequest>, metadata?: grpc.Metadata): Promise<ResetPasswordResponse> {
    return this.rpc.unary(AuthServiceResetPasswordDesc, ResetPasswordRequest.fromPartial(request), metadata);
  }

  ListUsers(request: DeepPartial<ListUsersRequest>, metadata?: grpc.Metadata): Promise<ListUsersResponse> {
    return this.rpc.unary(AuthServiceListUsersDesc, ListUsersRequest.fromPartial(request), metadata);
  }

  BanUser(request: DeepPartial<BanUserRequest>, metadata?: grpc.Metadata): Promise<Empty> {
    return this.rpc.unary(AuthServiceBanUserDesc, BanUserRequest.fromPartial(request), metadata);
  }

  UnbanUser(request: DeepPartial<UnbanUserRequest>, metadata?: grpc.Metadata): Promise<Empty> {
    return this.rpc.unary(AuthServiceUnbanUserDesc, UnbanUserRequest.fromPartial(request), metadata);
  }

  SetRole(request: DeepPartial<SetRoleRequest>, metadata?: grpc.Metadata): Promise<Empty> {
    return this.rpc.unary(AuthServiceSetRoleDesc, SetRoleRequest.fromPartial(request), metadata);
  }
}

export const AuthServiceDesc = { serviceName: "travelohi.auth.AuthService" };

export const AuthServicePingDesc: UnaryMethodDefinitionish = {
  methodName: "Ping",
  service: AuthServiceDesc,
  requestStream: false,
  responseStream: false,
  requestType: {
    serializeBinary() {
      return Empty.encode(this).finish();
    },
  } as any,
  responseType: {
    deserializeBinary(data: Uint8Array) {
      const value = PingResponse.decode(data);
      return {
        ...value,
        toObject() {
          return value;
        },
      };
    },
  } as any,
};

export const AuthServiceRegisterDesc: UnaryMethodDefinitionish = {
  methodName: "Register",
  service: AuthServiceDesc,
  requestStream: false,
  responseStream: false,
  requestType: {
    serializeBinary() {
      return RegisterRequest.encode(this).finish();
    },
  } as any,
  responseType: {
    deserializeBinary(data: Uint8Array) {
      const value = RegisterResponse.decode(data);
      return {
        ...value,
        toObject() {
          return value;
        },
      };
    },
  } as any,
};

export const AuthServiceLoginDesc: UnaryMethodDefinitionish = {
  methodName: "Login",
  service: AuthServiceDesc,
  requestStream: false,
  responseStream: false,
  requestType: {
    serializeBinary() {
      return LoginRequest.encode(this).finish();
    },
  } as any,
  responseType: {
    deserializeBinary(data: Uint8Array) {
      const value = LoginResponse.decode(data);
      return {
        ...value,
        toObject() {
          return value;
        },
      };
    },
  } as any,
};

export const AuthServiceLogoutDesc: UnaryMethodDefinitionish = {
  methodName: "Logout",
  service: AuthServiceDesc,
  requestStream: false,
  responseStream: false,
  requestType: {
    serializeBinary() {
      return Empty.encode(this).finish();
    },
  } as any,
  responseType: {
    deserializeBinary(data: Uint8Array) {
      const value = Empty.decode(data);
      return {
        ...value,
        toObject() {
          return value;
        },
      };
    },
  } as any,
};

export const AuthServiceValidateTokenDesc: UnaryMethodDefinitionish = {
  methodName: "ValidateToken",
  service: AuthServiceDesc,
  requestStream: false,
  responseStream: false,
  requestType: {
    serializeBinary() {
      return ValidateTokenRequest.encode(this).finish();
    },
  } as any,
  responseType: {
    deserializeBinary(data: Uint8Array) {
      const value = ValidateTokenResponse.decode(data);
      return {
        ...value,
        toObject() {
          return value;
        },
      };
    },
  } as any,
};

export const AuthServiceRefreshTokenDesc: UnaryMethodDefinitionish = {
  methodName: "RefreshToken",
  service: AuthServiceDesc,
  requestStream: false,
  responseStream: false,
  requestType: {
    serializeBinary() {
      return RefreshTokenRequest.encode(this).finish();
    },
  } as any,
  responseType: {
    deserializeBinary(data: Uint8Array) {
      const value = LoginResponse.decode(data);
      return {
        ...value,
        toObject() {
          return value;
        },
      };
    },
  } as any,
};

export const AuthServiceRequestOTPDesc: UnaryMethodDefinitionish = {
  methodName: "RequestOTP",
  service: AuthServiceDesc,
  requestStream: false,
  responseStream: false,
  requestType: {
    serializeBinary() {
      return RequestOTPRequest.encode(this).finish();
    },
  } as any,
  responseType: {
    deserializeBinary(data: Uint8Array) {
      const value = RequestOTPResponse.decode(data);
      return {
        ...value,
        toObject() {
          return value;
        },
      };
    },
  } as any,
};

export const AuthServiceVerifyOTPDesc: UnaryMethodDefinitionish = {
  methodName: "VerifyOTP",
  service: AuthServiceDesc,
  requestStream: false,
  responseStream: false,
  requestType: {
    serializeBinary() {
      return VerifyOTPRequest.encode(this).finish();
    },
  } as any,
  responseType: {
    deserializeBinary(data: Uint8Array) {
      const value = VerifyOTPResponse.decode(data);
      return {
        ...value,
        toObject() {
          return value;
        },
      };
    },
  } as any,
};

export const AuthServiceLoginWithOTPDesc: UnaryMethodDefinitionish = {
  methodName: "LoginWithOTP",
  service: AuthServiceDesc,
  requestStream: false,
  responseStream: false,
  requestType: {
    serializeBinary() {
      return LoginWithOTPRequest.encode(this).finish();
    },
  } as any,
  responseType: {
    deserializeBinary(data: Uint8Array) {
      const value = LoginResponse.decode(data);
      return {
        ...value,
        toObject() {
          return value;
        },
      };
    },
  } as any,
};

export const AuthServiceListSecurityQuestionsDesc: UnaryMethodDefinitionish = {
  methodName: "ListSecurityQuestions",
  service: AuthServiceDesc,
  requestStream: false,
  responseStream: false,
  requestType: {
    serializeBinary() {
      return Empty.encode(this).finish();
    },
  } as any,
  responseType: {
    deserializeBinary(data: Uint8Array) {
      const value = ListSecurityQuestionsResponse.decode(data);
      return {
        ...value,
        toObject() {
          return value;
        },
      };
    },
  } as any,
};

export const AuthServiceLookupSecurityQuestionDesc: UnaryMethodDefinitionish = {
  methodName: "LookupSecurityQuestion",
  service: AuthServiceDesc,
  requestStream: false,
  responseStream: false,
  requestType: {
    serializeBinary() {
      return LookupSecurityQuestionRequest.encode(this).finish();
    },
  } as any,
  responseType: {
    deserializeBinary(data: Uint8Array) {
      const value = LookupSecurityQuestionResponse.decode(data);
      return {
        ...value,
        toObject() {
          return value;
        },
      };
    },
  } as any,
};

export const AuthServiceResetPasswordDesc: UnaryMethodDefinitionish = {
  methodName: "ResetPassword",
  service: AuthServiceDesc,
  requestStream: false,
  responseStream: false,
  requestType: {
    serializeBinary() {
      return ResetPasswordRequest.encode(this).finish();
    },
  } as any,
  responseType: {
    deserializeBinary(data: Uint8Array) {
      const value = ResetPasswordResponse.decode(data);
      return {
        ...value,
        toObject() {
          return value;
        },
      };
    },
  } as any,
};

export const AuthServiceListUsersDesc: UnaryMethodDefinitionish = {
  methodName: "ListUsers",
  service: AuthServiceDesc,
  requestStream: false,
  responseStream: false,
  requestType: {
    serializeBinary() {
      return ListUsersRequest.encode(this).finish();
    },
  } as any,
  responseType: {
    deserializeBinary(data: Uint8Array) {
      const value = ListUsersResponse.decode(data);
      return {
        ...value,
        toObject() {
          return value;
        },
      };
    },
  } as any,
};

export const AuthServiceBanUserDesc: UnaryMethodDefinitionish = {
  methodName: "BanUser",
  service: AuthServiceDesc,
  requestStream: false,
  responseStream: false,
  requestType: {
    serializeBinary() {
      return BanUserRequest.encode(this).finish();
    },
  } as any,
  responseType: {
    deserializeBinary(data: Uint8Array) {
      const value = Empty.decode(data);
      return {
        ...value,
        toObject() {
          return value;
        },
      };
    },
  } as any,
};

export const AuthServiceUnbanUserDesc: UnaryMethodDefinitionish = {
  methodName: "UnbanUser",
  service: AuthServiceDesc,
  requestStream: false,
  responseStream: false,
  requestType: {
    serializeBinary() {
      return UnbanUserRequest.encode(this).finish();
    },
  } as any,
  responseType: {
    deserializeBinary(data: Uint8Array) {
      const value = Empty.decode(data);
      return {
        ...value,
        toObject() {
          return value;
        },
      };
    },
  } as any,
};

export const AuthServiceSetRoleDesc: UnaryMethodDefinitionish = {
  methodName: "SetRole",
  service: AuthServiceDesc,
  requestStream: false,
  responseStream: false,
  requestType: {
    serializeBinary() {
      return SetRoleRequest.encode(this).finish();
    },
  } as any,
  responseType: {
    deserializeBinary(data: Uint8Array) {
      const value = Empty.decode(data);
      return {
        ...value,
        toObject() {
          return value;
        },
      };
    },
  } as any,
};

interface UnaryMethodDefinitionishR extends grpc.UnaryMethodDefinition<any, any> {
  requestStream: any;
  responseStream: any;
}

type UnaryMethodDefinitionish = UnaryMethodDefinitionishR;

interface Rpc {
  unary<T extends UnaryMethodDefinitionish>(
    methodDesc: T,
    request: any,
    metadata: grpc.Metadata | undefined,
  ): Promise<any>;
}

export class GrpcWebImpl {
  private host: string;
  private options: {
    transport?: grpc.TransportFactory;

    debug?: boolean;
    metadata?: grpc.Metadata;
    upStreamRetryCodes?: number[];
  };

  constructor(
    host: string,
    options: {
      transport?: grpc.TransportFactory;

      debug?: boolean;
      metadata?: grpc.Metadata;
      upStreamRetryCodes?: number[];
    },
  ) {
    this.host = host;
    this.options = options;
  }

  unary<T extends UnaryMethodDefinitionish>(
    methodDesc: T,
    _request: any,
    metadata: grpc.Metadata | undefined,
  ): Promise<any> {
    const request = { ..._request, ...methodDesc.requestType };
    const maybeCombinedMetadata = metadata && this.options.metadata
      ? new BrowserHeaders({ ...this.options?.metadata.headersMap, ...metadata?.headersMap })
      : metadata ?? this.options.metadata;
    return new Promise((resolve, reject) => {
      grpc.unary(methodDesc, {
        request,
        host: this.host,
        metadata: maybeCombinedMetadata ?? {},
        ...(this.options.transport !== undefined ? { transport: this.options.transport } : {}),
        debug: this.options.debug ?? false,
        onEnd: function (response) {
          if (response.status === grpc.Code.OK) {
            resolve(response.message!.toObject());
          } else {
            const err = new GrpcWebError(response.statusMessage, response.status, response.trailers);
            reject(err);
          }
        },
      });
    });
  }
}

type Builtin = Date | Function | Uint8Array | string | number | boolean | undefined;

export type DeepPartial<T> = T extends Builtin ? T
  : T extends globalThis.Array<infer U> ? globalThis.Array<DeepPartial<U>>
  : T extends ReadonlyArray<infer U> ? ReadonlyArray<DeepPartial<U>>
  : T extends {} ? { [K in keyof T]?: DeepPartial<T[K]> }
  : Partial<T>;

function longToNumber(int64: { toString(): string }): number {
  const num = globalThis.Number(int64.toString());
  if (num > globalThis.Number.MAX_SAFE_INTEGER) {
    throw new globalThis.Error("Value is larger than Number.MAX_SAFE_INTEGER");
  }
  if (num < globalThis.Number.MIN_SAFE_INTEGER) {
    throw new globalThis.Error("Value is smaller than Number.MIN_SAFE_INTEGER");
  }
  return num;
}

function isSet(value: any): boolean {
  return value !== null && value !== undefined;
}

export class GrpcWebError extends globalThis.Error {
  constructor(message: string, public code: grpc.Code, public metadata: grpc.Metadata) {
    super(message);
  }
}

export interface MessageFns<T> {
  encode(message: T, writer?: BinaryWriter): BinaryWriter;
  decode(input: BinaryReader | Uint8Array, length?: number): T;
  fromJSON(object: any): T;
  toJSON(message: T): unknown;
  create(base?: DeepPartial<T>): T;
  fromPartial(object: DeepPartial<T>): T;
}
