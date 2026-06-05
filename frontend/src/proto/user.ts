

import { BinaryReader, BinaryWriter } from "@bufbuild/protobuf/wire";
import { grpc } from "@improbable-eng/grpc-web";
import { BrowserHeaders } from "browser-headers";
import { Empty } from "./common";

export const protobufPackage = "travelohi.user";

export interface PingResponse {
  message: string;
}

export interface Profile {
  userId: string;
  email: string;
  firstName: string;
  lastName: string;
  dob: string;
  gender: string;
  phone: string;
  address: string;
  avatarData: Uint8Array;
   
  avatarContentType: string;
  subscribedToNewsletter: boolean;
}

export interface CreateProfileRequest {
  userId: string;
  email: string;
  firstName: string;
  lastName: string;
  dob: string;
  gender: string;
  subscribedToNewsletter: boolean;


  avatarDataUrl: string;
}

export interface GetProfileRequest {
   
  userId: string;
}

export interface UpdateProfileRequest {
   
  userId: string;
  firstName: string;
  lastName: string;
  phone: string;
  address: string;


  avatarDataUrl: string;
}

export interface SetNewsletterRequest {
   
  userId: string;
  subscribed: boolean;
}

export interface PaymentMethod {
   
  id: string;
  userId: string;
   
  brand: string;
  last4: string;
  holderName: string;
  expMonth: number;
  expYear: number;
   
  pspToken: string;
   
  createdAt: number;
}

export interface ListPaymentMethodsRequest {
   
  userId: string;
}

export interface ListPaymentMethodsResponse {
  methods: PaymentMethod[];
}

export interface AddPaymentMethodRequest {
   
  userId: string;
   
  cardNumber: string;
  holderName: string;
  expMonth: number;
  expYear: number;
   
  cvv: string;
}

export interface RemovePaymentMethodRequest {
   
  userId: string;
  id: string;
}

export interface BankAccount {
  id: string;
  userId: string;
  bankName: string;
  holderName: string;
   
  accountLast4: string;
  createdAt: number;
}

export interface ListBankAccountsRequest {
  userId: string;
}

export interface ListBankAccountsResponse {
  accounts: BankAccount[];
}

export interface AddBankAccountRequest {
  userId: string;
   
  bankName: string;
   
  accountNumber: string;
  holderName: string;
}

export interface RemoveBankAccountRequest {
  userId: string;
  id: string;
}

export interface UserInfo {
  userId: string;
  email: string;
  firstName: string;
  lastName: string;
   
  avatarData: Uint8Array;
  avatarContentType: string;
}

export interface LookupUsersRequest {
  userIds: string[];
}

export interface LookupUsersResponse {
  users: UserInfo[];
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

function createBaseProfile(): Profile {
  return {
    userId: "",
    email: "",
    firstName: "",
    lastName: "",
    dob: "",
    gender: "",
    phone: "",
    address: "",
    avatarData: new Uint8Array(0),
    avatarContentType: "",
    subscribedToNewsletter: false,
  };
}

export const Profile: MessageFns<Profile> = {
  encode(message: Profile, writer: BinaryWriter = new BinaryWriter()): BinaryWriter {
    if (message.userId !== "") {
      writer.uint32(10).string(message.userId);
    }
    if (message.email !== "") {
      writer.uint32(18).string(message.email);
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
    if (message.phone !== "") {
      writer.uint32(58).string(message.phone);
    }
    if (message.address !== "") {
      writer.uint32(66).string(message.address);
    }
    if (message.avatarData.length !== 0) {
      writer.uint32(90).bytes(message.avatarData);
    }
    if (message.avatarContentType !== "") {
      writer.uint32(98).string(message.avatarContentType);
    }
    if (message.subscribedToNewsletter !== false) {
      writer.uint32(80).bool(message.subscribedToNewsletter);
    }
    return writer;
  },

  decode(input: BinaryReader | Uint8Array, length?: number): Profile {
    const reader = input instanceof BinaryReader ? input : new BinaryReader(input);
    const end = length === undefined ? reader.len : reader.pos + length;
    const message = createBaseProfile();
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
          if (tag !== 58) {
            break;
          }

          message.phone = reader.string();
          continue;
        }
        case 8: {
          if (tag !== 66) {
            break;
          }

          message.address = reader.string();
          continue;
        }
        case 11: {
          if (tag !== 90) {
            break;
          }

          message.avatarData = reader.bytes();
          continue;
        }
        case 12: {
          if (tag !== 98) {
            break;
          }

          message.avatarContentType = reader.string();
          continue;
        }
        case 10: {
          if (tag !== 80) {
            break;
          }

          message.subscribedToNewsletter = reader.bool();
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

  fromJSON(object: any): Profile {
    return {
      userId: isSet(object.userId)
        ? globalThis.String(object.userId)
        : isSet(object.user_id)
        ? globalThis.String(object.user_id)
        : "",
      email: isSet(object.email) ? globalThis.String(object.email) : "",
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
      phone: isSet(object.phone) ? globalThis.String(object.phone) : "",
      address: isSet(object.address) ? globalThis.String(object.address) : "",
      avatarData: isSet(object.avatarData)
        ? bytesFromBase64(object.avatarData)
        : isSet(object.avatar_data)
        ? bytesFromBase64(object.avatar_data)
        : new Uint8Array(0),
      avatarContentType: isSet(object.avatarContentType)
        ? globalThis.String(object.avatarContentType)
        : isSet(object.avatar_content_type)
        ? globalThis.String(object.avatar_content_type)
        : "",
      subscribedToNewsletter: isSet(object.subscribedToNewsletter)
        ? globalThis.Boolean(object.subscribedToNewsletter)
        : isSet(object.subscribed_to_newsletter)
        ? globalThis.Boolean(object.subscribed_to_newsletter)
        : false,
    };
  },

  toJSON(message: Profile): unknown {
    const obj: any = {};
    if (message.userId !== "") {
      obj.userId = message.userId;
    }
    if (message.email !== "") {
      obj.email = message.email;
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
    if (message.phone !== "") {
      obj.phone = message.phone;
    }
    if (message.address !== "") {
      obj.address = message.address;
    }
    if (message.avatarData.length !== 0) {
      obj.avatarData = base64FromBytes(message.avatarData);
    }
    if (message.avatarContentType !== "") {
      obj.avatarContentType = message.avatarContentType;
    }
    if (message.subscribedToNewsletter !== false) {
      obj.subscribedToNewsletter = message.subscribedToNewsletter;
    }
    return obj;
  },

  create(base?: DeepPartial<Profile>): Profile {
    return Profile.fromPartial(base ?? {});
  },
  fromPartial(object: DeepPartial<Profile>): Profile {
    const message = createBaseProfile();
    message.userId = object.userId ?? "";
    message.email = object.email ?? "";
    message.firstName = object.firstName ?? "";
    message.lastName = object.lastName ?? "";
    message.dob = object.dob ?? "";
    message.gender = object.gender ?? "";
    message.phone = object.phone ?? "";
    message.address = object.address ?? "";
    message.avatarData = object.avatarData ?? new Uint8Array(0);
    message.avatarContentType = object.avatarContentType ?? "";
    message.subscribedToNewsletter = object.subscribedToNewsletter ?? false;
    return message;
  },
};

function createBaseCreateProfileRequest(): CreateProfileRequest {
  return {
    userId: "",
    email: "",
    firstName: "",
    lastName: "",
    dob: "",
    gender: "",
    subscribedToNewsletter: false,
    avatarDataUrl: "",
  };
}

export const CreateProfileRequest: MessageFns<CreateProfileRequest> = {
  encode(message: CreateProfileRequest, writer: BinaryWriter = new BinaryWriter()): BinaryWriter {
    if (message.userId !== "") {
      writer.uint32(10).string(message.userId);
    }
    if (message.email !== "") {
      writer.uint32(18).string(message.email);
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
    if (message.subscribedToNewsletter !== false) {
      writer.uint32(56).bool(message.subscribedToNewsletter);
    }
    if (message.avatarDataUrl !== "") {
      writer.uint32(66).string(message.avatarDataUrl);
    }
    return writer;
  },

  decode(input: BinaryReader | Uint8Array, length?: number): CreateProfileRequest {
    const reader = input instanceof BinaryReader ? input : new BinaryReader(input);
    const end = length === undefined ? reader.len : reader.pos + length;
    const message = createBaseCreateProfileRequest();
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

          message.subscribedToNewsletter = reader.bool();
          continue;
        }
        case 8: {
          if (tag !== 66) {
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

  fromJSON(object: any): CreateProfileRequest {
    return {
      userId: isSet(object.userId)
        ? globalThis.String(object.userId)
        : isSet(object.user_id)
        ? globalThis.String(object.user_id)
        : "",
      email: isSet(object.email) ? globalThis.String(object.email) : "",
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
      subscribedToNewsletter: isSet(object.subscribedToNewsletter)
        ? globalThis.Boolean(object.subscribedToNewsletter)
        : isSet(object.subscribed_to_newsletter)
        ? globalThis.Boolean(object.subscribed_to_newsletter)
        : false,
      avatarDataUrl: isSet(object.avatarDataUrl)
        ? globalThis.String(object.avatarDataUrl)
        : isSet(object.avatar_data_url)
        ? globalThis.String(object.avatar_data_url)
        : "",
    };
  },

  toJSON(message: CreateProfileRequest): unknown {
    const obj: any = {};
    if (message.userId !== "") {
      obj.userId = message.userId;
    }
    if (message.email !== "") {
      obj.email = message.email;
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
    if (message.subscribedToNewsletter !== false) {
      obj.subscribedToNewsletter = message.subscribedToNewsletter;
    }
    if (message.avatarDataUrl !== "") {
      obj.avatarDataUrl = message.avatarDataUrl;
    }
    return obj;
  },

  create(base?: DeepPartial<CreateProfileRequest>): CreateProfileRequest {
    return CreateProfileRequest.fromPartial(base ?? {});
  },
  fromPartial(object: DeepPartial<CreateProfileRequest>): CreateProfileRequest {
    const message = createBaseCreateProfileRequest();
    message.userId = object.userId ?? "";
    message.email = object.email ?? "";
    message.firstName = object.firstName ?? "";
    message.lastName = object.lastName ?? "";
    message.dob = object.dob ?? "";
    message.gender = object.gender ?? "";
    message.subscribedToNewsletter = object.subscribedToNewsletter ?? false;
    message.avatarDataUrl = object.avatarDataUrl ?? "";
    return message;
  },
};

function createBaseGetProfileRequest(): GetProfileRequest {
  return { userId: "" };
}

export const GetProfileRequest: MessageFns<GetProfileRequest> = {
  encode(message: GetProfileRequest, writer: BinaryWriter = new BinaryWriter()): BinaryWriter {
    if (message.userId !== "") {
      writer.uint32(10).string(message.userId);
    }
    return writer;
  },

  decode(input: BinaryReader | Uint8Array, length?: number): GetProfileRequest {
    const reader = input instanceof BinaryReader ? input : new BinaryReader(input);
    const end = length === undefined ? reader.len : reader.pos + length;
    const message = createBaseGetProfileRequest();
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

  fromJSON(object: any): GetProfileRequest {
    return {
      userId: isSet(object.userId)
        ? globalThis.String(object.userId)
        : isSet(object.user_id)
        ? globalThis.String(object.user_id)
        : "",
    };
  },

  toJSON(message: GetProfileRequest): unknown {
    const obj: any = {};
    if (message.userId !== "") {
      obj.userId = message.userId;
    }
    return obj;
  },

  create(base?: DeepPartial<GetProfileRequest>): GetProfileRequest {
    return GetProfileRequest.fromPartial(base ?? {});
  },
  fromPartial(object: DeepPartial<GetProfileRequest>): GetProfileRequest {
    const message = createBaseGetProfileRequest();
    message.userId = object.userId ?? "";
    return message;
  },
};

function createBaseUpdateProfileRequest(): UpdateProfileRequest {
  return { userId: "", firstName: "", lastName: "", phone: "", address: "", avatarDataUrl: "" };
}

export const UpdateProfileRequest: MessageFns<UpdateProfileRequest> = {
  encode(message: UpdateProfileRequest, writer: BinaryWriter = new BinaryWriter()): BinaryWriter {
    if (message.userId !== "") {
      writer.uint32(10).string(message.userId);
    }
    if (message.firstName !== "") {
      writer.uint32(18).string(message.firstName);
    }
    if (message.lastName !== "") {
      writer.uint32(26).string(message.lastName);
    }
    if (message.phone !== "") {
      writer.uint32(34).string(message.phone);
    }
    if (message.address !== "") {
      writer.uint32(42).string(message.address);
    }
    if (message.avatarDataUrl !== "") {
      writer.uint32(58).string(message.avatarDataUrl);
    }
    return writer;
  },

  decode(input: BinaryReader | Uint8Array, length?: number): UpdateProfileRequest {
    const reader = input instanceof BinaryReader ? input : new BinaryReader(input);
    const end = length === undefined ? reader.len : reader.pos + length;
    const message = createBaseUpdateProfileRequest();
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

          message.firstName = reader.string();
          continue;
        }
        case 3: {
          if (tag !== 26) {
            break;
          }

          message.lastName = reader.string();
          continue;
        }
        case 4: {
          if (tag !== 34) {
            break;
          }

          message.phone = reader.string();
          continue;
        }
        case 5: {
          if (tag !== 42) {
            break;
          }

          message.address = reader.string();
          continue;
        }
        case 7: {
          if (tag !== 58) {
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

  fromJSON(object: any): UpdateProfileRequest {
    return {
      userId: isSet(object.userId)
        ? globalThis.String(object.userId)
        : isSet(object.user_id)
        ? globalThis.String(object.user_id)
        : "",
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
      phone: isSet(object.phone) ? globalThis.String(object.phone) : "",
      address: isSet(object.address) ? globalThis.String(object.address) : "",
      avatarDataUrl: isSet(object.avatarDataUrl)
        ? globalThis.String(object.avatarDataUrl)
        : isSet(object.avatar_data_url)
        ? globalThis.String(object.avatar_data_url)
        : "",
    };
  },

  toJSON(message: UpdateProfileRequest): unknown {
    const obj: any = {};
    if (message.userId !== "") {
      obj.userId = message.userId;
    }
    if (message.firstName !== "") {
      obj.firstName = message.firstName;
    }
    if (message.lastName !== "") {
      obj.lastName = message.lastName;
    }
    if (message.phone !== "") {
      obj.phone = message.phone;
    }
    if (message.address !== "") {
      obj.address = message.address;
    }
    if (message.avatarDataUrl !== "") {
      obj.avatarDataUrl = message.avatarDataUrl;
    }
    return obj;
  },

  create(base?: DeepPartial<UpdateProfileRequest>): UpdateProfileRequest {
    return UpdateProfileRequest.fromPartial(base ?? {});
  },
  fromPartial(object: DeepPartial<UpdateProfileRequest>): UpdateProfileRequest {
    const message = createBaseUpdateProfileRequest();
    message.userId = object.userId ?? "";
    message.firstName = object.firstName ?? "";
    message.lastName = object.lastName ?? "";
    message.phone = object.phone ?? "";
    message.address = object.address ?? "";
    message.avatarDataUrl = object.avatarDataUrl ?? "";
    return message;
  },
};

function createBaseSetNewsletterRequest(): SetNewsletterRequest {
  return { userId: "", subscribed: false };
}

export const SetNewsletterRequest: MessageFns<SetNewsletterRequest> = {
  encode(message: SetNewsletterRequest, writer: BinaryWriter = new BinaryWriter()): BinaryWriter {
    if (message.userId !== "") {
      writer.uint32(10).string(message.userId);
    }
    if (message.subscribed !== false) {
      writer.uint32(16).bool(message.subscribed);
    }
    return writer;
  },

  decode(input: BinaryReader | Uint8Array, length?: number): SetNewsletterRequest {
    const reader = input instanceof BinaryReader ? input : new BinaryReader(input);
    const end = length === undefined ? reader.len : reader.pos + length;
    const message = createBaseSetNewsletterRequest();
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
          if (tag !== 16) {
            break;
          }

          message.subscribed = reader.bool();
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

  fromJSON(object: any): SetNewsletterRequest {
    return {
      userId: isSet(object.userId)
        ? globalThis.String(object.userId)
        : isSet(object.user_id)
        ? globalThis.String(object.user_id)
        : "",
      subscribed: isSet(object.subscribed) ? globalThis.Boolean(object.subscribed) : false,
    };
  },

  toJSON(message: SetNewsletterRequest): unknown {
    const obj: any = {};
    if (message.userId !== "") {
      obj.userId = message.userId;
    }
    if (message.subscribed !== false) {
      obj.subscribed = message.subscribed;
    }
    return obj;
  },

  create(base?: DeepPartial<SetNewsletterRequest>): SetNewsletterRequest {
    return SetNewsletterRequest.fromPartial(base ?? {});
  },
  fromPartial(object: DeepPartial<SetNewsletterRequest>): SetNewsletterRequest {
    const message = createBaseSetNewsletterRequest();
    message.userId = object.userId ?? "";
    message.subscribed = object.subscribed ?? false;
    return message;
  },
};

function createBasePaymentMethod(): PaymentMethod {
  return {
    id: "",
    userId: "",
    brand: "",
    last4: "",
    holderName: "",
    expMonth: 0,
    expYear: 0,
    pspToken: "",
    createdAt: 0,
  };
}

export const PaymentMethod: MessageFns<PaymentMethod> = {
  encode(message: PaymentMethod, writer: BinaryWriter = new BinaryWriter()): BinaryWriter {
    if (message.id !== "") {
      writer.uint32(10).string(message.id);
    }
    if (message.userId !== "") {
      writer.uint32(18).string(message.userId);
    }
    if (message.brand !== "") {
      writer.uint32(26).string(message.brand);
    }
    if (message.last4 !== "") {
      writer.uint32(34).string(message.last4);
    }
    if (message.holderName !== "") {
      writer.uint32(42).string(message.holderName);
    }
    if (message.expMonth !== 0) {
      writer.uint32(48).int32(message.expMonth);
    }
    if (message.expYear !== 0) {
      writer.uint32(56).int32(message.expYear);
    }
    if (message.pspToken !== "") {
      writer.uint32(66).string(message.pspToken);
    }
    if (message.createdAt !== 0) {
      writer.uint32(72).int64(message.createdAt);
    }
    return writer;
  },

  decode(input: BinaryReader | Uint8Array, length?: number): PaymentMethod {
    const reader = input instanceof BinaryReader ? input : new BinaryReader(input);
    const end = length === undefined ? reader.len : reader.pos + length;
    const message = createBasePaymentMethod();
    while (reader.pos < end) {
      const tag = reader.uint32();
      switch (tag >>> 3) {
        case 1: {
          if (tag !== 10) {
            break;
          }

          message.id = reader.string();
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

          message.brand = reader.string();
          continue;
        }
        case 4: {
          if (tag !== 34) {
            break;
          }

          message.last4 = reader.string();
          continue;
        }
        case 5: {
          if (tag !== 42) {
            break;
          }

          message.holderName = reader.string();
          continue;
        }
        case 6: {
          if (tag !== 48) {
            break;
          }

          message.expMonth = reader.int32();
          continue;
        }
        case 7: {
          if (tag !== 56) {
            break;
          }

          message.expYear = reader.int32();
          continue;
        }
        case 8: {
          if (tag !== 66) {
            break;
          }

          message.pspToken = reader.string();
          continue;
        }
        case 9: {
          if (tag !== 72) {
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

  fromJSON(object: any): PaymentMethod {
    return {
      id: isSet(object.id) ? globalThis.String(object.id) : "",
      userId: isSet(object.userId)
        ? globalThis.String(object.userId)
        : isSet(object.user_id)
        ? globalThis.String(object.user_id)
        : "",
      brand: isSet(object.brand) ? globalThis.String(object.brand) : "",
      last4: isSet(object.last4) ? globalThis.String(object.last4) : "",
      holderName: isSet(object.holderName)
        ? globalThis.String(object.holderName)
        : isSet(object.holder_name)
        ? globalThis.String(object.holder_name)
        : "",
      expMonth: isSet(object.expMonth)
        ? globalThis.Number(object.expMonth)
        : isSet(object.exp_month)
        ? globalThis.Number(object.exp_month)
        : 0,
      expYear: isSet(object.expYear)
        ? globalThis.Number(object.expYear)
        : isSet(object.exp_year)
        ? globalThis.Number(object.exp_year)
        : 0,
      pspToken: isSet(object.pspToken)
        ? globalThis.String(object.pspToken)
        : isSet(object.psp_token)
        ? globalThis.String(object.psp_token)
        : "",
      createdAt: isSet(object.createdAt)
        ? globalThis.Number(object.createdAt)
        : isSet(object.created_at)
        ? globalThis.Number(object.created_at)
        : 0,
    };
  },

  toJSON(message: PaymentMethod): unknown {
    const obj: any = {};
    if (message.id !== "") {
      obj.id = message.id;
    }
    if (message.userId !== "") {
      obj.userId = message.userId;
    }
    if (message.brand !== "") {
      obj.brand = message.brand;
    }
    if (message.last4 !== "") {
      obj.last4 = message.last4;
    }
    if (message.holderName !== "") {
      obj.holderName = message.holderName;
    }
    if (message.expMonth !== 0) {
      obj.expMonth = Math.round(message.expMonth);
    }
    if (message.expYear !== 0) {
      obj.expYear = Math.round(message.expYear);
    }
    if (message.pspToken !== "") {
      obj.pspToken = message.pspToken;
    }
    if (message.createdAt !== 0) {
      obj.createdAt = Math.round(message.createdAt);
    }
    return obj;
  },

  create(base?: DeepPartial<PaymentMethod>): PaymentMethod {
    return PaymentMethod.fromPartial(base ?? {});
  },
  fromPartial(object: DeepPartial<PaymentMethod>): PaymentMethod {
    const message = createBasePaymentMethod();
    message.id = object.id ?? "";
    message.userId = object.userId ?? "";
    message.brand = object.brand ?? "";
    message.last4 = object.last4 ?? "";
    message.holderName = object.holderName ?? "";
    message.expMonth = object.expMonth ?? 0;
    message.expYear = object.expYear ?? 0;
    message.pspToken = object.pspToken ?? "";
    message.createdAt = object.createdAt ?? 0;
    return message;
  },
};

function createBaseListPaymentMethodsRequest(): ListPaymentMethodsRequest {
  return { userId: "" };
}

export const ListPaymentMethodsRequest: MessageFns<ListPaymentMethodsRequest> = {
  encode(message: ListPaymentMethodsRequest, writer: BinaryWriter = new BinaryWriter()): BinaryWriter {
    if (message.userId !== "") {
      writer.uint32(10).string(message.userId);
    }
    return writer;
  },

  decode(input: BinaryReader | Uint8Array, length?: number): ListPaymentMethodsRequest {
    const reader = input instanceof BinaryReader ? input : new BinaryReader(input);
    const end = length === undefined ? reader.len : reader.pos + length;
    const message = createBaseListPaymentMethodsRequest();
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

  fromJSON(object: any): ListPaymentMethodsRequest {
    return {
      userId: isSet(object.userId)
        ? globalThis.String(object.userId)
        : isSet(object.user_id)
        ? globalThis.String(object.user_id)
        : "",
    };
  },

  toJSON(message: ListPaymentMethodsRequest): unknown {
    const obj: any = {};
    if (message.userId !== "") {
      obj.userId = message.userId;
    }
    return obj;
  },

  create(base?: DeepPartial<ListPaymentMethodsRequest>): ListPaymentMethodsRequest {
    return ListPaymentMethodsRequest.fromPartial(base ?? {});
  },
  fromPartial(object: DeepPartial<ListPaymentMethodsRequest>): ListPaymentMethodsRequest {
    const message = createBaseListPaymentMethodsRequest();
    message.userId = object.userId ?? "";
    return message;
  },
};

function createBaseListPaymentMethodsResponse(): ListPaymentMethodsResponse {
  return { methods: [] };
}

export const ListPaymentMethodsResponse: MessageFns<ListPaymentMethodsResponse> = {
  encode(message: ListPaymentMethodsResponse, writer: BinaryWriter = new BinaryWriter()): BinaryWriter {
    for (const v of message.methods) {
      PaymentMethod.encode(v!, writer.uint32(10).fork()).join();
    }
    return writer;
  },

  decode(input: BinaryReader | Uint8Array, length?: number): ListPaymentMethodsResponse {
    const reader = input instanceof BinaryReader ? input : new BinaryReader(input);
    const end = length === undefined ? reader.len : reader.pos + length;
    const message = createBaseListPaymentMethodsResponse();
    while (reader.pos < end) {
      const tag = reader.uint32();
      switch (tag >>> 3) {
        case 1: {
          if (tag !== 10) {
            break;
          }

          message.methods.push(PaymentMethod.decode(reader, reader.uint32()));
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

  fromJSON(object: any): ListPaymentMethodsResponse {
    return {
      methods: globalThis.Array.isArray(object?.methods)
        ? object.methods.map((e: any) => PaymentMethod.fromJSON(e))
        : [],
    };
  },

  toJSON(message: ListPaymentMethodsResponse): unknown {
    const obj: any = {};
    if (message.methods?.length) {
      obj.methods = message.methods.map((e) => PaymentMethod.toJSON(e));
    }
    return obj;
  },

  create(base?: DeepPartial<ListPaymentMethodsResponse>): ListPaymentMethodsResponse {
    return ListPaymentMethodsResponse.fromPartial(base ?? {});
  },
  fromPartial(object: DeepPartial<ListPaymentMethodsResponse>): ListPaymentMethodsResponse {
    const message = createBaseListPaymentMethodsResponse();
    message.methods = object.methods?.map((e) => PaymentMethod.fromPartial(e)) || [];
    return message;
  },
};

function createBaseAddPaymentMethodRequest(): AddPaymentMethodRequest {
  return { userId: "", cardNumber: "", holderName: "", expMonth: 0, expYear: 0, cvv: "" };
}

export const AddPaymentMethodRequest: MessageFns<AddPaymentMethodRequest> = {
  encode(message: AddPaymentMethodRequest, writer: BinaryWriter = new BinaryWriter()): BinaryWriter {
    if (message.userId !== "") {
      writer.uint32(10).string(message.userId);
    }
    if (message.cardNumber !== "") {
      writer.uint32(18).string(message.cardNumber);
    }
    if (message.holderName !== "") {
      writer.uint32(26).string(message.holderName);
    }
    if (message.expMonth !== 0) {
      writer.uint32(32).int32(message.expMonth);
    }
    if (message.expYear !== 0) {
      writer.uint32(40).int32(message.expYear);
    }
    if (message.cvv !== "") {
      writer.uint32(50).string(message.cvv);
    }
    return writer;
  },

  decode(input: BinaryReader | Uint8Array, length?: number): AddPaymentMethodRequest {
    const reader = input instanceof BinaryReader ? input : new BinaryReader(input);
    const end = length === undefined ? reader.len : reader.pos + length;
    const message = createBaseAddPaymentMethodRequest();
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

          message.cardNumber = reader.string();
          continue;
        }
        case 3: {
          if (tag !== 26) {
            break;
          }

          message.holderName = reader.string();
          continue;
        }
        case 4: {
          if (tag !== 32) {
            break;
          }

          message.expMonth = reader.int32();
          continue;
        }
        case 5: {
          if (tag !== 40) {
            break;
          }

          message.expYear = reader.int32();
          continue;
        }
        case 6: {
          if (tag !== 50) {
            break;
          }

          message.cvv = reader.string();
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

  fromJSON(object: any): AddPaymentMethodRequest {
    return {
      userId: isSet(object.userId)
        ? globalThis.String(object.userId)
        : isSet(object.user_id)
        ? globalThis.String(object.user_id)
        : "",
      cardNumber: isSet(object.cardNumber)
        ? globalThis.String(object.cardNumber)
        : isSet(object.card_number)
        ? globalThis.String(object.card_number)
        : "",
      holderName: isSet(object.holderName)
        ? globalThis.String(object.holderName)
        : isSet(object.holder_name)
        ? globalThis.String(object.holder_name)
        : "",
      expMonth: isSet(object.expMonth)
        ? globalThis.Number(object.expMonth)
        : isSet(object.exp_month)
        ? globalThis.Number(object.exp_month)
        : 0,
      expYear: isSet(object.expYear)
        ? globalThis.Number(object.expYear)
        : isSet(object.exp_year)
        ? globalThis.Number(object.exp_year)
        : 0,
      cvv: isSet(object.cvv) ? globalThis.String(object.cvv) : "",
    };
  },

  toJSON(message: AddPaymentMethodRequest): unknown {
    const obj: any = {};
    if (message.userId !== "") {
      obj.userId = message.userId;
    }
    if (message.cardNumber !== "") {
      obj.cardNumber = message.cardNumber;
    }
    if (message.holderName !== "") {
      obj.holderName = message.holderName;
    }
    if (message.expMonth !== 0) {
      obj.expMonth = Math.round(message.expMonth);
    }
    if (message.expYear !== 0) {
      obj.expYear = Math.round(message.expYear);
    }
    if (message.cvv !== "") {
      obj.cvv = message.cvv;
    }
    return obj;
  },

  create(base?: DeepPartial<AddPaymentMethodRequest>): AddPaymentMethodRequest {
    return AddPaymentMethodRequest.fromPartial(base ?? {});
  },
  fromPartial(object: DeepPartial<AddPaymentMethodRequest>): AddPaymentMethodRequest {
    const message = createBaseAddPaymentMethodRequest();
    message.userId = object.userId ?? "";
    message.cardNumber = object.cardNumber ?? "";
    message.holderName = object.holderName ?? "";
    message.expMonth = object.expMonth ?? 0;
    message.expYear = object.expYear ?? 0;
    message.cvv = object.cvv ?? "";
    return message;
  },
};

function createBaseRemovePaymentMethodRequest(): RemovePaymentMethodRequest {
  return { userId: "", id: "" };
}

export const RemovePaymentMethodRequest: MessageFns<RemovePaymentMethodRequest> = {
  encode(message: RemovePaymentMethodRequest, writer: BinaryWriter = new BinaryWriter()): BinaryWriter {
    if (message.userId !== "") {
      writer.uint32(10).string(message.userId);
    }
    if (message.id !== "") {
      writer.uint32(18).string(message.id);
    }
    return writer;
  },

  decode(input: BinaryReader | Uint8Array, length?: number): RemovePaymentMethodRequest {
    const reader = input instanceof BinaryReader ? input : new BinaryReader(input);
    const end = length === undefined ? reader.len : reader.pos + length;
    const message = createBaseRemovePaymentMethodRequest();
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

          message.id = reader.string();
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

  fromJSON(object: any): RemovePaymentMethodRequest {
    return {
      userId: isSet(object.userId)
        ? globalThis.String(object.userId)
        : isSet(object.user_id)
        ? globalThis.String(object.user_id)
        : "",
      id: isSet(object.id) ? globalThis.String(object.id) : "",
    };
  },

  toJSON(message: RemovePaymentMethodRequest): unknown {
    const obj: any = {};
    if (message.userId !== "") {
      obj.userId = message.userId;
    }
    if (message.id !== "") {
      obj.id = message.id;
    }
    return obj;
  },

  create(base?: DeepPartial<RemovePaymentMethodRequest>): RemovePaymentMethodRequest {
    return RemovePaymentMethodRequest.fromPartial(base ?? {});
  },
  fromPartial(object: DeepPartial<RemovePaymentMethodRequest>): RemovePaymentMethodRequest {
    const message = createBaseRemovePaymentMethodRequest();
    message.userId = object.userId ?? "";
    message.id = object.id ?? "";
    return message;
  },
};

function createBaseBankAccount(): BankAccount {
  return { id: "", userId: "", bankName: "", holderName: "", accountLast4: "", createdAt: 0 };
}

export const BankAccount: MessageFns<BankAccount> = {
  encode(message: BankAccount, writer: BinaryWriter = new BinaryWriter()): BinaryWriter {
    if (message.id !== "") {
      writer.uint32(10).string(message.id);
    }
    if (message.userId !== "") {
      writer.uint32(18).string(message.userId);
    }
    if (message.bankName !== "") {
      writer.uint32(26).string(message.bankName);
    }
    if (message.holderName !== "") {
      writer.uint32(34).string(message.holderName);
    }
    if (message.accountLast4 !== "") {
      writer.uint32(42).string(message.accountLast4);
    }
    if (message.createdAt !== 0) {
      writer.uint32(48).int64(message.createdAt);
    }
    return writer;
  },

  decode(input: BinaryReader | Uint8Array, length?: number): BankAccount {
    const reader = input instanceof BinaryReader ? input : new BinaryReader(input);
    const end = length === undefined ? reader.len : reader.pos + length;
    const message = createBaseBankAccount();
    while (reader.pos < end) {
      const tag = reader.uint32();
      switch (tag >>> 3) {
        case 1: {
          if (tag !== 10) {
            break;
          }

          message.id = reader.string();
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

          message.bankName = reader.string();
          continue;
        }
        case 4: {
          if (tag !== 34) {
            break;
          }

          message.holderName = reader.string();
          continue;
        }
        case 5: {
          if (tag !== 42) {
            break;
          }

          message.accountLast4 = reader.string();
          continue;
        }
        case 6: {
          if (tag !== 48) {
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

  fromJSON(object: any): BankAccount {
    return {
      id: isSet(object.id) ? globalThis.String(object.id) : "",
      userId: isSet(object.userId)
        ? globalThis.String(object.userId)
        : isSet(object.user_id)
        ? globalThis.String(object.user_id)
        : "",
      bankName: isSet(object.bankName)
        ? globalThis.String(object.bankName)
        : isSet(object.bank_name)
        ? globalThis.String(object.bank_name)
        : "",
      holderName: isSet(object.holderName)
        ? globalThis.String(object.holderName)
        : isSet(object.holder_name)
        ? globalThis.String(object.holder_name)
        : "",
      accountLast4: isSet(object.accountLast4)
        ? globalThis.String(object.accountLast4)
        : isSet(object.account_last4)
        ? globalThis.String(object.account_last4)
        : "",
      createdAt: isSet(object.createdAt)
        ? globalThis.Number(object.createdAt)
        : isSet(object.created_at)
        ? globalThis.Number(object.created_at)
        : 0,
    };
  },

  toJSON(message: BankAccount): unknown {
    const obj: any = {};
    if (message.id !== "") {
      obj.id = message.id;
    }
    if (message.userId !== "") {
      obj.userId = message.userId;
    }
    if (message.bankName !== "") {
      obj.bankName = message.bankName;
    }
    if (message.holderName !== "") {
      obj.holderName = message.holderName;
    }
    if (message.accountLast4 !== "") {
      obj.accountLast4 = message.accountLast4;
    }
    if (message.createdAt !== 0) {
      obj.createdAt = Math.round(message.createdAt);
    }
    return obj;
  },

  create(base?: DeepPartial<BankAccount>): BankAccount {
    return BankAccount.fromPartial(base ?? {});
  },
  fromPartial(object: DeepPartial<BankAccount>): BankAccount {
    const message = createBaseBankAccount();
    message.id = object.id ?? "";
    message.userId = object.userId ?? "";
    message.bankName = object.bankName ?? "";
    message.holderName = object.holderName ?? "";
    message.accountLast4 = object.accountLast4 ?? "";
    message.createdAt = object.createdAt ?? 0;
    return message;
  },
};

function createBaseListBankAccountsRequest(): ListBankAccountsRequest {
  return { userId: "" };
}

export const ListBankAccountsRequest: MessageFns<ListBankAccountsRequest> = {
  encode(message: ListBankAccountsRequest, writer: BinaryWriter = new BinaryWriter()): BinaryWriter {
    if (message.userId !== "") {
      writer.uint32(10).string(message.userId);
    }
    return writer;
  },

  decode(input: BinaryReader | Uint8Array, length?: number): ListBankAccountsRequest {
    const reader = input instanceof BinaryReader ? input : new BinaryReader(input);
    const end = length === undefined ? reader.len : reader.pos + length;
    const message = createBaseListBankAccountsRequest();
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

  fromJSON(object: any): ListBankAccountsRequest {
    return {
      userId: isSet(object.userId)
        ? globalThis.String(object.userId)
        : isSet(object.user_id)
        ? globalThis.String(object.user_id)
        : "",
    };
  },

  toJSON(message: ListBankAccountsRequest): unknown {
    const obj: any = {};
    if (message.userId !== "") {
      obj.userId = message.userId;
    }
    return obj;
  },

  create(base?: DeepPartial<ListBankAccountsRequest>): ListBankAccountsRequest {
    return ListBankAccountsRequest.fromPartial(base ?? {});
  },
  fromPartial(object: DeepPartial<ListBankAccountsRequest>): ListBankAccountsRequest {
    const message = createBaseListBankAccountsRequest();
    message.userId = object.userId ?? "";
    return message;
  },
};

function createBaseListBankAccountsResponse(): ListBankAccountsResponse {
  return { accounts: [] };
}

export const ListBankAccountsResponse: MessageFns<ListBankAccountsResponse> = {
  encode(message: ListBankAccountsResponse, writer: BinaryWriter = new BinaryWriter()): BinaryWriter {
    for (const v of message.accounts) {
      BankAccount.encode(v!, writer.uint32(10).fork()).join();
    }
    return writer;
  },

  decode(input: BinaryReader | Uint8Array, length?: number): ListBankAccountsResponse {
    const reader = input instanceof BinaryReader ? input : new BinaryReader(input);
    const end = length === undefined ? reader.len : reader.pos + length;
    const message = createBaseListBankAccountsResponse();
    while (reader.pos < end) {
      const tag = reader.uint32();
      switch (tag >>> 3) {
        case 1: {
          if (tag !== 10) {
            break;
          }

          message.accounts.push(BankAccount.decode(reader, reader.uint32()));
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

  fromJSON(object: any): ListBankAccountsResponse {
    return {
      accounts: globalThis.Array.isArray(object?.accounts)
        ? object.accounts.map((e: any) => BankAccount.fromJSON(e))
        : [],
    };
  },

  toJSON(message: ListBankAccountsResponse): unknown {
    const obj: any = {};
    if (message.accounts?.length) {
      obj.accounts = message.accounts.map((e) => BankAccount.toJSON(e));
    }
    return obj;
  },

  create(base?: DeepPartial<ListBankAccountsResponse>): ListBankAccountsResponse {
    return ListBankAccountsResponse.fromPartial(base ?? {});
  },
  fromPartial(object: DeepPartial<ListBankAccountsResponse>): ListBankAccountsResponse {
    const message = createBaseListBankAccountsResponse();
    message.accounts = object.accounts?.map((e) => BankAccount.fromPartial(e)) || [];
    return message;
  },
};

function createBaseAddBankAccountRequest(): AddBankAccountRequest {
  return { userId: "", bankName: "", accountNumber: "", holderName: "" };
}

export const AddBankAccountRequest: MessageFns<AddBankAccountRequest> = {
  encode(message: AddBankAccountRequest, writer: BinaryWriter = new BinaryWriter()): BinaryWriter {
    if (message.userId !== "") {
      writer.uint32(10).string(message.userId);
    }
    if (message.bankName !== "") {
      writer.uint32(18).string(message.bankName);
    }
    if (message.accountNumber !== "") {
      writer.uint32(26).string(message.accountNumber);
    }
    if (message.holderName !== "") {
      writer.uint32(34).string(message.holderName);
    }
    return writer;
  },

  decode(input: BinaryReader | Uint8Array, length?: number): AddBankAccountRequest {
    const reader = input instanceof BinaryReader ? input : new BinaryReader(input);
    const end = length === undefined ? reader.len : reader.pos + length;
    const message = createBaseAddBankAccountRequest();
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

          message.bankName = reader.string();
          continue;
        }
        case 3: {
          if (tag !== 26) {
            break;
          }

          message.accountNumber = reader.string();
          continue;
        }
        case 4: {
          if (tag !== 34) {
            break;
          }

          message.holderName = reader.string();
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

  fromJSON(object: any): AddBankAccountRequest {
    return {
      userId: isSet(object.userId)
        ? globalThis.String(object.userId)
        : isSet(object.user_id)
        ? globalThis.String(object.user_id)
        : "",
      bankName: isSet(object.bankName)
        ? globalThis.String(object.bankName)
        : isSet(object.bank_name)
        ? globalThis.String(object.bank_name)
        : "",
      accountNumber: isSet(object.accountNumber)
        ? globalThis.String(object.accountNumber)
        : isSet(object.account_number)
        ? globalThis.String(object.account_number)
        : "",
      holderName: isSet(object.holderName)
        ? globalThis.String(object.holderName)
        : isSet(object.holder_name)
        ? globalThis.String(object.holder_name)
        : "",
    };
  },

  toJSON(message: AddBankAccountRequest): unknown {
    const obj: any = {};
    if (message.userId !== "") {
      obj.userId = message.userId;
    }
    if (message.bankName !== "") {
      obj.bankName = message.bankName;
    }
    if (message.accountNumber !== "") {
      obj.accountNumber = message.accountNumber;
    }
    if (message.holderName !== "") {
      obj.holderName = message.holderName;
    }
    return obj;
  },

  create(base?: DeepPartial<AddBankAccountRequest>): AddBankAccountRequest {
    return AddBankAccountRequest.fromPartial(base ?? {});
  },
  fromPartial(object: DeepPartial<AddBankAccountRequest>): AddBankAccountRequest {
    const message = createBaseAddBankAccountRequest();
    message.userId = object.userId ?? "";
    message.bankName = object.bankName ?? "";
    message.accountNumber = object.accountNumber ?? "";
    message.holderName = object.holderName ?? "";
    return message;
  },
};

function createBaseRemoveBankAccountRequest(): RemoveBankAccountRequest {
  return { userId: "", id: "" };
}

export const RemoveBankAccountRequest: MessageFns<RemoveBankAccountRequest> = {
  encode(message: RemoveBankAccountRequest, writer: BinaryWriter = new BinaryWriter()): BinaryWriter {
    if (message.userId !== "") {
      writer.uint32(10).string(message.userId);
    }
    if (message.id !== "") {
      writer.uint32(18).string(message.id);
    }
    return writer;
  },

  decode(input: BinaryReader | Uint8Array, length?: number): RemoveBankAccountRequest {
    const reader = input instanceof BinaryReader ? input : new BinaryReader(input);
    const end = length === undefined ? reader.len : reader.pos + length;
    const message = createBaseRemoveBankAccountRequest();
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

          message.id = reader.string();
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

  fromJSON(object: any): RemoveBankAccountRequest {
    return {
      userId: isSet(object.userId)
        ? globalThis.String(object.userId)
        : isSet(object.user_id)
        ? globalThis.String(object.user_id)
        : "",
      id: isSet(object.id) ? globalThis.String(object.id) : "",
    };
  },

  toJSON(message: RemoveBankAccountRequest): unknown {
    const obj: any = {};
    if (message.userId !== "") {
      obj.userId = message.userId;
    }
    if (message.id !== "") {
      obj.id = message.id;
    }
    return obj;
  },

  create(base?: DeepPartial<RemoveBankAccountRequest>): RemoveBankAccountRequest {
    return RemoveBankAccountRequest.fromPartial(base ?? {});
  },
  fromPartial(object: DeepPartial<RemoveBankAccountRequest>): RemoveBankAccountRequest {
    const message = createBaseRemoveBankAccountRequest();
    message.userId = object.userId ?? "";
    message.id = object.id ?? "";
    return message;
  },
};

function createBaseUserInfo(): UserInfo {
  return { userId: "", email: "", firstName: "", lastName: "", avatarData: new Uint8Array(0), avatarContentType: "" };
}

export const UserInfo: MessageFns<UserInfo> = {
  encode(message: UserInfo, writer: BinaryWriter = new BinaryWriter()): BinaryWriter {
    if (message.userId !== "") {
      writer.uint32(10).string(message.userId);
    }
    if (message.email !== "") {
      writer.uint32(18).string(message.email);
    }
    if (message.firstName !== "") {
      writer.uint32(26).string(message.firstName);
    }
    if (message.lastName !== "") {
      writer.uint32(34).string(message.lastName);
    }
    if (message.avatarData.length !== 0) {
      writer.uint32(42).bytes(message.avatarData);
    }
    if (message.avatarContentType !== "") {
      writer.uint32(50).string(message.avatarContentType);
    }
    return writer;
  },

  decode(input: BinaryReader | Uint8Array, length?: number): UserInfo {
    const reader = input instanceof BinaryReader ? input : new BinaryReader(input);
    const end = length === undefined ? reader.len : reader.pos + length;
    const message = createBaseUserInfo();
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

          message.avatarData = reader.bytes();
          continue;
        }
        case 6: {
          if (tag !== 50) {
            break;
          }

          message.avatarContentType = reader.string();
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

  fromJSON(object: any): UserInfo {
    return {
      userId: isSet(object.userId)
        ? globalThis.String(object.userId)
        : isSet(object.user_id)
        ? globalThis.String(object.user_id)
        : "",
      email: isSet(object.email) ? globalThis.String(object.email) : "",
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
      avatarData: isSet(object.avatarData)
        ? bytesFromBase64(object.avatarData)
        : isSet(object.avatar_data)
        ? bytesFromBase64(object.avatar_data)
        : new Uint8Array(0),
      avatarContentType: isSet(object.avatarContentType)
        ? globalThis.String(object.avatarContentType)
        : isSet(object.avatar_content_type)
        ? globalThis.String(object.avatar_content_type)
        : "",
    };
  },

  toJSON(message: UserInfo): unknown {
    const obj: any = {};
    if (message.userId !== "") {
      obj.userId = message.userId;
    }
    if (message.email !== "") {
      obj.email = message.email;
    }
    if (message.firstName !== "") {
      obj.firstName = message.firstName;
    }
    if (message.lastName !== "") {
      obj.lastName = message.lastName;
    }
    if (message.avatarData.length !== 0) {
      obj.avatarData = base64FromBytes(message.avatarData);
    }
    if (message.avatarContentType !== "") {
      obj.avatarContentType = message.avatarContentType;
    }
    return obj;
  },

  create(base?: DeepPartial<UserInfo>): UserInfo {
    return UserInfo.fromPartial(base ?? {});
  },
  fromPartial(object: DeepPartial<UserInfo>): UserInfo {
    const message = createBaseUserInfo();
    message.userId = object.userId ?? "";
    message.email = object.email ?? "";
    message.firstName = object.firstName ?? "";
    message.lastName = object.lastName ?? "";
    message.avatarData = object.avatarData ?? new Uint8Array(0);
    message.avatarContentType = object.avatarContentType ?? "";
    return message;
  },
};

function createBaseLookupUsersRequest(): LookupUsersRequest {
  return { userIds: [] };
}

export const LookupUsersRequest: MessageFns<LookupUsersRequest> = {
  encode(message: LookupUsersRequest, writer: BinaryWriter = new BinaryWriter()): BinaryWriter {
    for (const v of message.userIds) {
      writer.uint32(10).string(v!);
    }
    return writer;
  },

  decode(input: BinaryReader | Uint8Array, length?: number): LookupUsersRequest {
    const reader = input instanceof BinaryReader ? input : new BinaryReader(input);
    const end = length === undefined ? reader.len : reader.pos + length;
    const message = createBaseLookupUsersRequest();
    while (reader.pos < end) {
      const tag = reader.uint32();
      switch (tag >>> 3) {
        case 1: {
          if (tag !== 10) {
            break;
          }

          message.userIds.push(reader.string());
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

  fromJSON(object: any): LookupUsersRequest {
    return {
      userIds: globalThis.Array.isArray(object?.userIds)
        ? object.userIds.map((e: any) => globalThis.String(e))
        : globalThis.Array.isArray(object?.user_ids)
        ? object.user_ids.map((e: any) => globalThis.String(e))
        : [],
    };
  },

  toJSON(message: LookupUsersRequest): unknown {
    const obj: any = {};
    if (message.userIds?.length) {
      obj.userIds = message.userIds;
    }
    return obj;
  },

  create(base?: DeepPartial<LookupUsersRequest>): LookupUsersRequest {
    return LookupUsersRequest.fromPartial(base ?? {});
  },
  fromPartial(object: DeepPartial<LookupUsersRequest>): LookupUsersRequest {
    const message = createBaseLookupUsersRequest();
    message.userIds = object.userIds?.map((e) => e) || [];
    return message;
  },
};

function createBaseLookupUsersResponse(): LookupUsersResponse {
  return { users: [] };
}

export const LookupUsersResponse: MessageFns<LookupUsersResponse> = {
  encode(message: LookupUsersResponse, writer: BinaryWriter = new BinaryWriter()): BinaryWriter {
    for (const v of message.users) {
      UserInfo.encode(v!, writer.uint32(10).fork()).join();
    }
    return writer;
  },

  decode(input: BinaryReader | Uint8Array, length?: number): LookupUsersResponse {
    const reader = input instanceof BinaryReader ? input : new BinaryReader(input);
    const end = length === undefined ? reader.len : reader.pos + length;
    const message = createBaseLookupUsersResponse();
    while (reader.pos < end) {
      const tag = reader.uint32();
      switch (tag >>> 3) {
        case 1: {
          if (tag !== 10) {
            break;
          }

          message.users.push(UserInfo.decode(reader, reader.uint32()));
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

  fromJSON(object: any): LookupUsersResponse {
    return { users: globalThis.Array.isArray(object?.users) ? object.users.map((e: any) => UserInfo.fromJSON(e)) : [] };
  },

  toJSON(message: LookupUsersResponse): unknown {
    const obj: any = {};
    if (message.users?.length) {
      obj.users = message.users.map((e) => UserInfo.toJSON(e));
    }
    return obj;
  },

  create(base?: DeepPartial<LookupUsersResponse>): LookupUsersResponse {
    return LookupUsersResponse.fromPartial(base ?? {});
  },
  fromPartial(object: DeepPartial<LookupUsersResponse>): LookupUsersResponse {
    const message = createBaseLookupUsersResponse();
    message.users = object.users?.map((e) => UserInfo.fromPartial(e)) || [];
    return message;
  },
};

export interface UserService {
  Ping(request: DeepPartial<Empty>, metadata?: grpc.Metadata): Promise<PingResponse>;
  CreateProfile(request: DeepPartial<CreateProfileRequest>, metadata?: grpc.Metadata): Promise<Profile>;
  GetProfile(request: DeepPartial<GetProfileRequest>, metadata?: grpc.Metadata): Promise<Profile>;
  UpdateProfile(request: DeepPartial<UpdateProfileRequest>, metadata?: grpc.Metadata): Promise<Profile>;
  SetNewsletterSubscription(request: DeepPartial<SetNewsletterRequest>, metadata?: grpc.Metadata): Promise<Profile>;
   
  ListPaymentMethods(
    request: DeepPartial<ListPaymentMethodsRequest>,
    metadata?: grpc.Metadata,
  ): Promise<ListPaymentMethodsResponse>;
  AddPaymentMethod(request: DeepPartial<AddPaymentMethodRequest>, metadata?: grpc.Metadata): Promise<PaymentMethod>;
  RemovePaymentMethod(request: DeepPartial<RemovePaymentMethodRequest>, metadata?: grpc.Metadata): Promise<Empty>;
   
  ListBankAccounts(
    request: DeepPartial<ListBankAccountsRequest>,
    metadata?: grpc.Metadata,
  ): Promise<ListBankAccountsResponse>;
  AddBankAccount(request: DeepPartial<AddBankAccountRequest>, metadata?: grpc.Metadata): Promise<BankAccount>;
  RemoveBankAccount(request: DeepPartial<RemoveBankAccountRequest>, metadata?: grpc.Metadata): Promise<Empty>;


  LookupUsers(request: DeepPartial<LookupUsersRequest>, metadata?: grpc.Metadata): Promise<LookupUsersResponse>;


  GetPublicProfiles(request: DeepPartial<LookupUsersRequest>, metadata?: grpc.Metadata): Promise<LookupUsersResponse>;
}

export class UserServiceClientImpl implements UserService {
  private readonly rpc: Rpc;

  constructor(rpc: Rpc) {
    this.rpc = rpc;
    this.Ping = this.Ping.bind(this);
    this.CreateProfile = this.CreateProfile.bind(this);
    this.GetProfile = this.GetProfile.bind(this);
    this.UpdateProfile = this.UpdateProfile.bind(this);
    this.SetNewsletterSubscription = this.SetNewsletterSubscription.bind(this);
    this.ListPaymentMethods = this.ListPaymentMethods.bind(this);
    this.AddPaymentMethod = this.AddPaymentMethod.bind(this);
    this.RemovePaymentMethod = this.RemovePaymentMethod.bind(this);
    this.ListBankAccounts = this.ListBankAccounts.bind(this);
    this.AddBankAccount = this.AddBankAccount.bind(this);
    this.RemoveBankAccount = this.RemoveBankAccount.bind(this);
    this.LookupUsers = this.LookupUsers.bind(this);
    this.GetPublicProfiles = this.GetPublicProfiles.bind(this);
  }

  Ping(request: DeepPartial<Empty>, metadata?: grpc.Metadata): Promise<PingResponse> {
    return this.rpc.unary(UserServicePingDesc, Empty.fromPartial(request), metadata);
  }

  CreateProfile(request: DeepPartial<CreateProfileRequest>, metadata?: grpc.Metadata): Promise<Profile> {
    return this.rpc.unary(UserServiceCreateProfileDesc, CreateProfileRequest.fromPartial(request), metadata);
  }

  GetProfile(request: DeepPartial<GetProfileRequest>, metadata?: grpc.Metadata): Promise<Profile> {
    return this.rpc.unary(UserServiceGetProfileDesc, GetProfileRequest.fromPartial(request), metadata);
  }

  UpdateProfile(request: DeepPartial<UpdateProfileRequest>, metadata?: grpc.Metadata): Promise<Profile> {
    return this.rpc.unary(UserServiceUpdateProfileDesc, UpdateProfileRequest.fromPartial(request), metadata);
  }

  SetNewsletterSubscription(request: DeepPartial<SetNewsletterRequest>, metadata?: grpc.Metadata): Promise<Profile> {
    return this.rpc.unary(
      UserServiceSetNewsletterSubscriptionDesc,
      SetNewsletterRequest.fromPartial(request),
      metadata,
    );
  }

  ListPaymentMethods(
    request: DeepPartial<ListPaymentMethodsRequest>,
    metadata?: grpc.Metadata,
  ): Promise<ListPaymentMethodsResponse> {
    return this.rpc.unary(UserServiceListPaymentMethodsDesc, ListPaymentMethodsRequest.fromPartial(request), metadata);
  }

  AddPaymentMethod(request: DeepPartial<AddPaymentMethodRequest>, metadata?: grpc.Metadata): Promise<PaymentMethod> {
    return this.rpc.unary(UserServiceAddPaymentMethodDesc, AddPaymentMethodRequest.fromPartial(request), metadata);
  }

  RemovePaymentMethod(request: DeepPartial<RemovePaymentMethodRequest>, metadata?: grpc.Metadata): Promise<Empty> {
    return this.rpc.unary(
      UserServiceRemovePaymentMethodDesc,
      RemovePaymentMethodRequest.fromPartial(request),
      metadata,
    );
  }

  ListBankAccounts(
    request: DeepPartial<ListBankAccountsRequest>,
    metadata?: grpc.Metadata,
  ): Promise<ListBankAccountsResponse> {
    return this.rpc.unary(UserServiceListBankAccountsDesc, ListBankAccountsRequest.fromPartial(request), metadata);
  }

  AddBankAccount(request: DeepPartial<AddBankAccountRequest>, metadata?: grpc.Metadata): Promise<BankAccount> {
    return this.rpc.unary(UserServiceAddBankAccountDesc, AddBankAccountRequest.fromPartial(request), metadata);
  }

  RemoveBankAccount(request: DeepPartial<RemoveBankAccountRequest>, metadata?: grpc.Metadata): Promise<Empty> {
    return this.rpc.unary(UserServiceRemoveBankAccountDesc, RemoveBankAccountRequest.fromPartial(request), metadata);
  }

  LookupUsers(request: DeepPartial<LookupUsersRequest>, metadata?: grpc.Metadata): Promise<LookupUsersResponse> {
    return this.rpc.unary(UserServiceLookupUsersDesc, LookupUsersRequest.fromPartial(request), metadata);
  }

  GetPublicProfiles(request: DeepPartial<LookupUsersRequest>, metadata?: grpc.Metadata): Promise<LookupUsersResponse> {
    return this.rpc.unary(UserServiceGetPublicProfilesDesc, LookupUsersRequest.fromPartial(request), metadata);
  }
}

export const UserServiceDesc = { serviceName: "travelohi.user.UserService" };

export const UserServicePingDesc: UnaryMethodDefinitionish = {
  methodName: "Ping",
  service: UserServiceDesc,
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

export const UserServiceCreateProfileDesc: UnaryMethodDefinitionish = {
  methodName: "CreateProfile",
  service: UserServiceDesc,
  requestStream: false,
  responseStream: false,
  requestType: {
    serializeBinary() {
      return CreateProfileRequest.encode(this).finish();
    },
  } as any,
  responseType: {
    deserializeBinary(data: Uint8Array) {
      const value = Profile.decode(data);
      return {
        ...value,
        toObject() {
          return value;
        },
      };
    },
  } as any,
};

export const UserServiceGetProfileDesc: UnaryMethodDefinitionish = {
  methodName: "GetProfile",
  service: UserServiceDesc,
  requestStream: false,
  responseStream: false,
  requestType: {
    serializeBinary() {
      return GetProfileRequest.encode(this).finish();
    },
  } as any,
  responseType: {
    deserializeBinary(data: Uint8Array) {
      const value = Profile.decode(data);
      return {
        ...value,
        toObject() {
          return value;
        },
      };
    },
  } as any,
};

export const UserServiceUpdateProfileDesc: UnaryMethodDefinitionish = {
  methodName: "UpdateProfile",
  service: UserServiceDesc,
  requestStream: false,
  responseStream: false,
  requestType: {
    serializeBinary() {
      return UpdateProfileRequest.encode(this).finish();
    },
  } as any,
  responseType: {
    deserializeBinary(data: Uint8Array) {
      const value = Profile.decode(data);
      return {
        ...value,
        toObject() {
          return value;
        },
      };
    },
  } as any,
};

export const UserServiceSetNewsletterSubscriptionDesc: UnaryMethodDefinitionish = {
  methodName: "SetNewsletterSubscription",
  service: UserServiceDesc,
  requestStream: false,
  responseStream: false,
  requestType: {
    serializeBinary() {
      return SetNewsletterRequest.encode(this).finish();
    },
  } as any,
  responseType: {
    deserializeBinary(data: Uint8Array) {
      const value = Profile.decode(data);
      return {
        ...value,
        toObject() {
          return value;
        },
      };
    },
  } as any,
};

export const UserServiceListPaymentMethodsDesc: UnaryMethodDefinitionish = {
  methodName: "ListPaymentMethods",
  service: UserServiceDesc,
  requestStream: false,
  responseStream: false,
  requestType: {
    serializeBinary() {
      return ListPaymentMethodsRequest.encode(this).finish();
    },
  } as any,
  responseType: {
    deserializeBinary(data: Uint8Array) {
      const value = ListPaymentMethodsResponse.decode(data);
      return {
        ...value,
        toObject() {
          return value;
        },
      };
    },
  } as any,
};

export const UserServiceAddPaymentMethodDesc: UnaryMethodDefinitionish = {
  methodName: "AddPaymentMethod",
  service: UserServiceDesc,
  requestStream: false,
  responseStream: false,
  requestType: {
    serializeBinary() {
      return AddPaymentMethodRequest.encode(this).finish();
    },
  } as any,
  responseType: {
    deserializeBinary(data: Uint8Array) {
      const value = PaymentMethod.decode(data);
      return {
        ...value,
        toObject() {
          return value;
        },
      };
    },
  } as any,
};

export const UserServiceRemovePaymentMethodDesc: UnaryMethodDefinitionish = {
  methodName: "RemovePaymentMethod",
  service: UserServiceDesc,
  requestStream: false,
  responseStream: false,
  requestType: {
    serializeBinary() {
      return RemovePaymentMethodRequest.encode(this).finish();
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

export const UserServiceListBankAccountsDesc: UnaryMethodDefinitionish = {
  methodName: "ListBankAccounts",
  service: UserServiceDesc,
  requestStream: false,
  responseStream: false,
  requestType: {
    serializeBinary() {
      return ListBankAccountsRequest.encode(this).finish();
    },
  } as any,
  responseType: {
    deserializeBinary(data: Uint8Array) {
      const value = ListBankAccountsResponse.decode(data);
      return {
        ...value,
        toObject() {
          return value;
        },
      };
    },
  } as any,
};

export const UserServiceAddBankAccountDesc: UnaryMethodDefinitionish = {
  methodName: "AddBankAccount",
  service: UserServiceDesc,
  requestStream: false,
  responseStream: false,
  requestType: {
    serializeBinary() {
      return AddBankAccountRequest.encode(this).finish();
    },
  } as any,
  responseType: {
    deserializeBinary(data: Uint8Array) {
      const value = BankAccount.decode(data);
      return {
        ...value,
        toObject() {
          return value;
        },
      };
    },
  } as any,
};

export const UserServiceRemoveBankAccountDesc: UnaryMethodDefinitionish = {
  methodName: "RemoveBankAccount",
  service: UserServiceDesc,
  requestStream: false,
  responseStream: false,
  requestType: {
    serializeBinary() {
      return RemoveBankAccountRequest.encode(this).finish();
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

export const UserServiceLookupUsersDesc: UnaryMethodDefinitionish = {
  methodName: "LookupUsers",
  service: UserServiceDesc,
  requestStream: false,
  responseStream: false,
  requestType: {
    serializeBinary() {
      return LookupUsersRequest.encode(this).finish();
    },
  } as any,
  responseType: {
    deserializeBinary(data: Uint8Array) {
      const value = LookupUsersResponse.decode(data);
      return {
        ...value,
        toObject() {
          return value;
        },
      };
    },
  } as any,
};

export const UserServiceGetPublicProfilesDesc: UnaryMethodDefinitionish = {
  methodName: "GetPublicProfiles",
  service: UserServiceDesc,
  requestStream: false,
  responseStream: false,
  requestType: {
    serializeBinary() {
      return LookupUsersRequest.encode(this).finish();
    },
  } as any,
  responseType: {
    deserializeBinary(data: Uint8Array) {
      const value = LookupUsersResponse.decode(data);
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

function bytesFromBase64(b64: string): Uint8Array {
  if ((globalThis as any).Buffer) {
    return Uint8Array.from((globalThis as any).Buffer.from(b64, "base64"));
  } else {
    const bin = globalThis.atob(b64);
    const arr = new Uint8Array(bin.length);
    for (let i = 0; i < bin.length; ++i) {
      arr[i] = bin.charCodeAt(i);
    }
    return arr;
  }
}

function base64FromBytes(arr: Uint8Array): string {
  if ((globalThis as any).Buffer) {
    return (globalThis as any).Buffer.from(arr).toString("base64");
  } else {
    const bin: string[] = [];
    arr.forEach((byte) => {
      bin.push(globalThis.String.fromCharCode(byte));
    });
    return globalThis.btoa(bin.join(""));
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
