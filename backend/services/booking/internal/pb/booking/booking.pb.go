

package booking

import (
	common "github.com/travelohi/services/booking/internal/pb/common"
	protoreflect "google.golang.org/protobuf/reflect/protoreflect"
	protoimpl "google.golang.org/protobuf/runtime/protoimpl"
	reflect "reflect"
	sync "sync"
	unsafe "unsafe"
)

const (
	
	_ = protoimpl.EnforceVersion(20 - protoimpl.MinVersion)
	
	_ = protoimpl.EnforceVersion(protoimpl.MaxVersion - 20)
)

type ItemKind int32

const (
	ItemKind_ITEM_KIND_UNSPECIFIED ItemKind = 0
	ItemKind_FLIGHT_ITEM           ItemKind = 1
	ItemKind_HOTEL_ITEM            ItemKind = 2
)


var (
	ItemKind_name = map[int32]string{
		0: "ITEM_KIND_UNSPECIFIED",
		1: "FLIGHT_ITEM",
		2: "HOTEL_ITEM",
	}
	ItemKind_value = map[string]int32{
		"ITEM_KIND_UNSPECIFIED": 0,
		"FLIGHT_ITEM":           1,
		"HOTEL_ITEM":            2,
	}
)

func (x ItemKind) Enum() *ItemKind {
	p := new(ItemKind)
	*p = x
	return p
}

func (x ItemKind) String() string {
	return protoimpl.X.EnumStringOf(x.Descriptor(), protoreflect.EnumNumber(x))
}

func (ItemKind) Descriptor() protoreflect.EnumDescriptor {
	return file_booking_proto_enumTypes[0].Descriptor()
}

func (ItemKind) Type() protoreflect.EnumType {
	return &file_booking_proto_enumTypes[0]
}

func (x ItemKind) Number() protoreflect.EnumNumber {
	return protoreflect.EnumNumber(x)
}


func (ItemKind) EnumDescriptor() ([]byte, []int) {
	return file_booking_proto_rawDescGZIP(), []int{0}
}

type PaymentMethod int32

const (
	PaymentMethod_PAYMENT_METHOD_UNSPECIFIED PaymentMethod = 0
	PaymentMethod_WALLET                     PaymentMethod = 1
	PaymentMethod_CARD                       PaymentMethod = 2
)


var (
	PaymentMethod_name = map[int32]string{
		0: "PAYMENT_METHOD_UNSPECIFIED",
		1: "WALLET",
		2: "CARD",
	}
	PaymentMethod_value = map[string]int32{
		"PAYMENT_METHOD_UNSPECIFIED": 0,
		"WALLET":                     1,
		"CARD":                       2,
	}
)

func (x PaymentMethod) Enum() *PaymentMethod {
	p := new(PaymentMethod)
	*p = x
	return p
}

func (x PaymentMethod) String() string {
	return protoimpl.X.EnumStringOf(x.Descriptor(), protoreflect.EnumNumber(x))
}

func (PaymentMethod) Descriptor() protoreflect.EnumDescriptor {
	return file_booking_proto_enumTypes[1].Descriptor()
}

func (PaymentMethod) Type() protoreflect.EnumType {
	return &file_booking_proto_enumTypes[1]
}

func (x PaymentMethod) Number() protoreflect.EnumNumber {
	return protoreflect.EnumNumber(x)
}


func (PaymentMethod) EnumDescriptor() ([]byte, []int) {
	return file_booking_proto_rawDescGZIP(), []int{1}
}

type OrderStatus int32

const (
	OrderStatus_ORDER_STATUS_UNSPECIFIED OrderStatus = 0
	OrderStatus_PENDING                  OrderStatus = 1
	OrderStatus_CONFIRMED                OrderStatus = 2
	OrderStatus_EXPIRED                  OrderStatus = 3
	OrderStatus_CANCELLED                OrderStatus = 4
)


var (
	OrderStatus_name = map[int32]string{
		0: "ORDER_STATUS_UNSPECIFIED",
		1: "PENDING",
		2: "CONFIRMED",
		3: "EXPIRED",
		4: "CANCELLED",
	}
	OrderStatus_value = map[string]int32{
		"ORDER_STATUS_UNSPECIFIED": 0,
		"PENDING":                  1,
		"CONFIRMED":                2,
		"EXPIRED":                  3,
		"CANCELLED":                4,
	}
)

func (x OrderStatus) Enum() *OrderStatus {
	p := new(OrderStatus)
	*p = x
	return p
}

func (x OrderStatus) String() string {
	return protoimpl.X.EnumStringOf(x.Descriptor(), protoreflect.EnumNumber(x))
}

func (OrderStatus) Descriptor() protoreflect.EnumDescriptor {
	return file_booking_proto_enumTypes[2].Descriptor()
}

func (OrderStatus) Type() protoreflect.EnumType {
	return &file_booking_proto_enumTypes[2]
}

func (x OrderStatus) Number() protoreflect.EnumNumber {
	return protoreflect.EnumNumber(x)
}


func (OrderStatus) EnumDescriptor() ([]byte, []int) {
	return file_booking_proto_rawDescGZIP(), []int{2}
}

type PingResponse struct {
	state         protoimpl.MessageState `protogen:"open.v1"`
	Message       string                 `protobuf:"bytes,1,opt,name=message,proto3" json:"message,omitempty"`
	unknownFields protoimpl.UnknownFields
	sizeCache     protoimpl.SizeCache
}

func (x *PingResponse) Reset() {
	*x = PingResponse{}
	mi := &file_booking_proto_msgTypes[0]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *PingResponse) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*PingResponse) ProtoMessage() {}

func (x *PingResponse) ProtoReflect() protoreflect.Message {
	mi := &file_booking_proto_msgTypes[0]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}


func (*PingResponse) Descriptor() ([]byte, []int) {
	return file_booking_proto_rawDescGZIP(), []int{0}
}

func (x *PingResponse) GetMessage() string {
	if x != nil {
		return x.Message
	}
	return ""
}


type CartItem struct {
	state       protoimpl.MessageState `protogen:"open.v1"`
	Id          string                 `protobuf:"bytes,1,opt,name=id,proto3" json:"id,omitempty"` 
	Kind        ItemKind               `protobuf:"varint,2,opt,name=kind,proto3,enum=travelohi.booking.ItemKind" json:"kind,omitempty"`
	RefId       string                 `protobuf:"bytes,3,opt,name=ref_id,json=refId,proto3" json:"ref_id,omitempty"`                   
	DisplayName string                 `protobuf:"bytes,4,opt,name=display_name,json=displayName,proto3" json:"display_name,omitempty"` 
	Quantity    int32                  `protobuf:"varint,5,opt,name=quantity,proto3" json:"quantity,omitempty"`
	UnitPrice   int64                  `protobuf:"varint,6,opt,name=unit_price,json=unitPrice,proto3" json:"unit_price,omitempty"` 
	Currency    string                 `protobuf:"bytes,7,opt,name=currency,proto3" json:"currency,omitempty"`
	ExpiresAt   int64                  `protobuf:"varint,8,opt,name=expires_at,json=expiresAt,proto3" json:"expires_at,omitempty"` 
	AddedAt     int64                  `protobuf:"varint,9,opt,name=added_at,json=addedAt,proto3" json:"added_at,omitempty"`


	CheckInDate   string `protobuf:"bytes,10,opt,name=check_in_date,json=checkInDate,proto3" json:"check_in_date,omitempty"`
	CheckOutDate  string `protobuf:"bytes,11,opt,name=check_out_date,json=checkOutDate,proto3" json:"check_out_date,omitempty"`
	unknownFields protoimpl.UnknownFields
	sizeCache     protoimpl.SizeCache
}

func (x *CartItem) Reset() {
	*x = CartItem{}
	mi := &file_booking_proto_msgTypes[1]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *CartItem) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*CartItem) ProtoMessage() {}

func (x *CartItem) ProtoReflect() protoreflect.Message {
	mi := &file_booking_proto_msgTypes[1]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}


func (*CartItem) Descriptor() ([]byte, []int) {
	return file_booking_proto_rawDescGZIP(), []int{1}
}

func (x *CartItem) GetId() string {
	if x != nil {
		return x.Id
	}
	return ""
}

func (x *CartItem) GetKind() ItemKind {
	if x != nil {
		return x.Kind
	}
	return ItemKind_ITEM_KIND_UNSPECIFIED
}

func (x *CartItem) GetRefId() string {
	if x != nil {
		return x.RefId
	}
	return ""
}

func (x *CartItem) GetDisplayName() string {
	if x != nil {
		return x.DisplayName
	}
	return ""
}

func (x *CartItem) GetQuantity() int32 {
	if x != nil {
		return x.Quantity
	}
	return 0
}

func (x *CartItem) GetUnitPrice() int64 {
	if x != nil {
		return x.UnitPrice
	}
	return 0
}

func (x *CartItem) GetCurrency() string {
	if x != nil {
		return x.Currency
	}
	return ""
}

func (x *CartItem) GetExpiresAt() int64 {
	if x != nil {
		return x.ExpiresAt
	}
	return 0
}

func (x *CartItem) GetAddedAt() int64 {
	if x != nil {
		return x.AddedAt
	}
	return 0
}

func (x *CartItem) GetCheckInDate() string {
	if x != nil {
		return x.CheckInDate
	}
	return ""
}

func (x *CartItem) GetCheckOutDate() string {
	if x != nil {
		return x.CheckOutDate
	}
	return ""
}

type Cart struct {
	state           protoimpl.MessageState `protogen:"open.v1"`
	UserId          string                 `protobuf:"bytes,1,opt,name=user_id,json=userId,proto3" json:"user_id,omitempty"`
	Items           []*CartItem            `protobuf:"bytes,2,rep,name=items,proto3" json:"items,omitempty"`
	PromoCode       string                 `protobuf:"bytes,3,opt,name=promo_code,json=promoCode,proto3" json:"promo_code,omitempty"`
	Discount        int64                  `protobuf:"varint,4,opt,name=discount,proto3" json:"discount,omitempty"` 
	Subtotal        int64                  `protobuf:"varint,5,opt,name=subtotal,proto3" json:"subtotal,omitempty"` 
	Total           int64                  `protobuf:"varint,6,opt,name=total,proto3" json:"total,omitempty"`       
	Currency        string                 `protobuf:"bytes,7,opt,name=currency,proto3" json:"currency,omitempty"`
	HasExpiredItems bool                   `protobuf:"varint,8,opt,name=has_expired_items,json=hasExpiredItems,proto3" json:"has_expired_items,omitempty"` 
	unknownFields   protoimpl.UnknownFields
	sizeCache       protoimpl.SizeCache
}

func (x *Cart) Reset() {
	*x = Cart{}
	mi := &file_booking_proto_msgTypes[2]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *Cart) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*Cart) ProtoMessage() {}

func (x *Cart) ProtoReflect() protoreflect.Message {
	mi := &file_booking_proto_msgTypes[2]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}


func (*Cart) Descriptor() ([]byte, []int) {
	return file_booking_proto_rawDescGZIP(), []int{2}
}

func (x *Cart) GetUserId() string {
	if x != nil {
		return x.UserId
	}
	return ""
}

func (x *Cart) GetItems() []*CartItem {
	if x != nil {
		return x.Items
	}
	return nil
}

func (x *Cart) GetPromoCode() string {
	if x != nil {
		return x.PromoCode
	}
	return ""
}

func (x *Cart) GetDiscount() int64 {
	if x != nil {
		return x.Discount
	}
	return 0
}

func (x *Cart) GetSubtotal() int64 {
	if x != nil {
		return x.Subtotal
	}
	return 0
}

func (x *Cart) GetTotal() int64 {
	if x != nil {
		return x.Total
	}
	return 0
}

func (x *Cart) GetCurrency() string {
	if x != nil {
		return x.Currency
	}
	return ""
}

func (x *Cart) GetHasExpiredItems() bool {
	if x != nil {
		return x.HasExpiredItems
	}
	return false
}

type AddToCartRequest struct {
	state    protoimpl.MessageState `protogen:"open.v1"`
	Kind     ItemKind               `protobuf:"varint,1,opt,name=kind,proto3,enum=travelohi.booking.ItemKind" json:"kind,omitempty"`
	RefId    string                 `protobuf:"bytes,2,opt,name=ref_id,json=refId,proto3" json:"ref_id,omitempty"`
	Quantity int32                  `protobuf:"varint,3,opt,name=quantity,proto3" json:"quantity,omitempty"`


	SeatId string `protobuf:"bytes,4,opt,name=seat_id,json=seatId,proto3" json:"seat_id,omitempty"`


	LuggageAddonId string `protobuf:"bytes,5,opt,name=luggage_addon_id,json=luggageAddonId,proto3" json:"luggage_addon_id,omitempty"`


	CheckInDate   string `protobuf:"bytes,6,opt,name=check_in_date,json=checkInDate,proto3" json:"check_in_date,omitempty"`
	CheckOutDate  string `protobuf:"bytes,7,opt,name=check_out_date,json=checkOutDate,proto3" json:"check_out_date,omitempty"`
	unknownFields protoimpl.UnknownFields
	sizeCache     protoimpl.SizeCache
}

func (x *AddToCartRequest) Reset() {
	*x = AddToCartRequest{}
	mi := &file_booking_proto_msgTypes[3]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *AddToCartRequest) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*AddToCartRequest) ProtoMessage() {}

func (x *AddToCartRequest) ProtoReflect() protoreflect.Message {
	mi := &file_booking_proto_msgTypes[3]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}


func (*AddToCartRequest) Descriptor() ([]byte, []int) {
	return file_booking_proto_rawDescGZIP(), []int{3}
}

func (x *AddToCartRequest) GetKind() ItemKind {
	if x != nil {
		return x.Kind
	}
	return ItemKind_ITEM_KIND_UNSPECIFIED
}

func (x *AddToCartRequest) GetRefId() string {
	if x != nil {
		return x.RefId
	}
	return ""
}

func (x *AddToCartRequest) GetQuantity() int32 {
	if x != nil {
		return x.Quantity
	}
	return 0
}

func (x *AddToCartRequest) GetSeatId() string {
	if x != nil {
		return x.SeatId
	}
	return ""
}

func (x *AddToCartRequest) GetLuggageAddonId() string {
	if x != nil {
		return x.LuggageAddonId
	}
	return ""
}

func (x *AddToCartRequest) GetCheckInDate() string {
	if x != nil {
		return x.CheckInDate
	}
	return ""
}

func (x *AddToCartRequest) GetCheckOutDate() string {
	if x != nil {
		return x.CheckOutDate
	}
	return ""
}

type UpdateCartItemRequest struct {
	state    protoimpl.MessageState `protogen:"open.v1"`
	ItemId   string                 `protobuf:"bytes,1,opt,name=item_id,json=itemId,proto3" json:"item_id,omitempty"`
	Quantity int32                  `protobuf:"varint,2,opt,name=quantity,proto3" json:"quantity,omitempty"` 


	CheckInDate   string `protobuf:"bytes,3,opt,name=check_in_date,json=checkInDate,proto3" json:"check_in_date,omitempty"`
	CheckOutDate  string `protobuf:"bytes,4,opt,name=check_out_date,json=checkOutDate,proto3" json:"check_out_date,omitempty"`
	unknownFields protoimpl.UnknownFields
	sizeCache     protoimpl.SizeCache
}

func (x *UpdateCartItemRequest) Reset() {
	*x = UpdateCartItemRequest{}
	mi := &file_booking_proto_msgTypes[4]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *UpdateCartItemRequest) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*UpdateCartItemRequest) ProtoMessage() {}

func (x *UpdateCartItemRequest) ProtoReflect() protoreflect.Message {
	mi := &file_booking_proto_msgTypes[4]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}


func (*UpdateCartItemRequest) Descriptor() ([]byte, []int) {
	return file_booking_proto_rawDescGZIP(), []int{4}
}

func (x *UpdateCartItemRequest) GetItemId() string {
	if x != nil {
		return x.ItemId
	}
	return ""
}

func (x *UpdateCartItemRequest) GetQuantity() int32 {
	if x != nil {
		return x.Quantity
	}
	return 0
}

func (x *UpdateCartItemRequest) GetCheckInDate() string {
	if x != nil {
		return x.CheckInDate
	}
	return ""
}

func (x *UpdateCartItemRequest) GetCheckOutDate() string {
	if x != nil {
		return x.CheckOutDate
	}
	return ""
}

type RemoveCartItemRequest struct {
	state         protoimpl.MessageState `protogen:"open.v1"`
	ItemId        string                 `protobuf:"bytes,1,opt,name=item_id,json=itemId,proto3" json:"item_id,omitempty"`
	unknownFields protoimpl.UnknownFields
	sizeCache     protoimpl.SizeCache
}

func (x *RemoveCartItemRequest) Reset() {
	*x = RemoveCartItemRequest{}
	mi := &file_booking_proto_msgTypes[5]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *RemoveCartItemRequest) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*RemoveCartItemRequest) ProtoMessage() {}

func (x *RemoveCartItemRequest) ProtoReflect() protoreflect.Message {
	mi := &file_booking_proto_msgTypes[5]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}


func (*RemoveCartItemRequest) Descriptor() ([]byte, []int) {
	return file_booking_proto_rawDescGZIP(), []int{5}
}

func (x *RemoveCartItemRequest) GetItemId() string {
	if x != nil {
		return x.ItemId
	}
	return ""
}

type PromoCode struct {
	state          protoimpl.MessageState `protogen:"open.v1"`
	Code           string                 `protobuf:"bytes,1,opt,name=code,proto3" json:"code,omitempty"`
	DiscountAmount int64                  `protobuf:"varint,2,opt,name=discount_amount,json=discountAmount,proto3" json:"discount_amount,omitempty"` 
	Currency       string                 `protobuf:"bytes,3,opt,name=currency,proto3" json:"currency,omitempty"`
	ExpiresAt      int64                  `protobuf:"varint,4,opt,name=expires_at,json=expiresAt,proto3" json:"expires_at,omitempty"` 
	MaxRedemptions int32                  `protobuf:"varint,5,opt,name=max_redemptions,json=maxRedemptions,proto3" json:"max_redemptions,omitempty"`
	RedeemedCount  int32                  `protobuf:"varint,6,opt,name=redeemed_count,json=redeemedCount,proto3" json:"redeemed_count,omitempty"`
	unknownFields  protoimpl.UnknownFields
	sizeCache      protoimpl.SizeCache
}

func (x *PromoCode) Reset() {
	*x = PromoCode{}
	mi := &file_booking_proto_msgTypes[6]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *PromoCode) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*PromoCode) ProtoMessage() {}

func (x *PromoCode) ProtoReflect() protoreflect.Message {
	mi := &file_booking_proto_msgTypes[6]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}


func (*PromoCode) Descriptor() ([]byte, []int) {
	return file_booking_proto_rawDescGZIP(), []int{6}
}

func (x *PromoCode) GetCode() string {
	if x != nil {
		return x.Code
	}
	return ""
}

func (x *PromoCode) GetDiscountAmount() int64 {
	if x != nil {
		return x.DiscountAmount
	}
	return 0
}

func (x *PromoCode) GetCurrency() string {
	if x != nil {
		return x.Currency
	}
	return ""
}

func (x *PromoCode) GetExpiresAt() int64 {
	if x != nil {
		return x.ExpiresAt
	}
	return 0
}

func (x *PromoCode) GetMaxRedemptions() int32 {
	if x != nil {
		return x.MaxRedemptions
	}
	return 0
}

func (x *PromoCode) GetRedeemedCount() int32 {
	if x != nil {
		return x.RedeemedCount
	}
	return 0
}

type ListPromoCodesResponse struct {
	state         protoimpl.MessageState `protogen:"open.v1"`
	Codes         []*PromoCode           `protobuf:"bytes,1,rep,name=codes,proto3" json:"codes,omitempty"`
	unknownFields protoimpl.UnknownFields
	sizeCache     protoimpl.SizeCache
}

func (x *ListPromoCodesResponse) Reset() {
	*x = ListPromoCodesResponse{}
	mi := &file_booking_proto_msgTypes[7]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *ListPromoCodesResponse) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*ListPromoCodesResponse) ProtoMessage() {}

func (x *ListPromoCodesResponse) ProtoReflect() protoreflect.Message {
	mi := &file_booking_proto_msgTypes[7]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}


func (*ListPromoCodesResponse) Descriptor() ([]byte, []int) {
	return file_booking_proto_rawDescGZIP(), []int{7}
}

func (x *ListPromoCodesResponse) GetCodes() []*PromoCode {
	if x != nil {
		return x.Codes
	}
	return nil
}

type CreatePromoCodeRequest struct {
	state          protoimpl.MessageState `protogen:"open.v1"`
	Code           string                 `protobuf:"bytes,1,opt,name=code,proto3" json:"code,omitempty"`
	DiscountAmount int64                  `protobuf:"varint,2,opt,name=discount_amount,json=discountAmount,proto3" json:"discount_amount,omitempty"`
	Currency       string                 `protobuf:"bytes,3,opt,name=currency,proto3" json:"currency,omitempty"`
	ExpiresAt      int64                  `protobuf:"varint,4,opt,name=expires_at,json=expiresAt,proto3" json:"expires_at,omitempty"`
	MaxRedemptions int32                  `protobuf:"varint,5,opt,name=max_redemptions,json=maxRedemptions,proto3" json:"max_redemptions,omitempty"`
	unknownFields  protoimpl.UnknownFields
	sizeCache      protoimpl.SizeCache
}

func (x *CreatePromoCodeRequest) Reset() {
	*x = CreatePromoCodeRequest{}
	mi := &file_booking_proto_msgTypes[8]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *CreatePromoCodeRequest) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*CreatePromoCodeRequest) ProtoMessage() {}

func (x *CreatePromoCodeRequest) ProtoReflect() protoreflect.Message {
	mi := &file_booking_proto_msgTypes[8]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}


func (*CreatePromoCodeRequest) Descriptor() ([]byte, []int) {
	return file_booking_proto_rawDescGZIP(), []int{8}
}

func (x *CreatePromoCodeRequest) GetCode() string {
	if x != nil {
		return x.Code
	}
	return ""
}

func (x *CreatePromoCodeRequest) GetDiscountAmount() int64 {
	if x != nil {
		return x.DiscountAmount
	}
	return 0
}

func (x *CreatePromoCodeRequest) GetCurrency() string {
	if x != nil {
		return x.Currency
	}
	return ""
}

func (x *CreatePromoCodeRequest) GetExpiresAt() int64 {
	if x != nil {
		return x.ExpiresAt
	}
	return 0
}

func (x *CreatePromoCodeRequest) GetMaxRedemptions() int32 {
	if x != nil {
		return x.MaxRedemptions
	}
	return 0
}

type UpdatePromoCodeRequest struct {
	state          protoimpl.MessageState `protogen:"open.v1"`
	Code           string                 `protobuf:"bytes,1,opt,name=code,proto3" json:"code,omitempty"` 
	DiscountAmount int64                  `protobuf:"varint,2,opt,name=discount_amount,json=discountAmount,proto3" json:"discount_amount,omitempty"`
	ExpiresAt      int64                  `protobuf:"varint,3,opt,name=expires_at,json=expiresAt,proto3" json:"expires_at,omitempty"`
	MaxRedemptions int32                  `protobuf:"varint,4,opt,name=max_redemptions,json=maxRedemptions,proto3" json:"max_redemptions,omitempty"`
	unknownFields  protoimpl.UnknownFields
	sizeCache      protoimpl.SizeCache
}

func (x *UpdatePromoCodeRequest) Reset() {
	*x = UpdatePromoCodeRequest{}
	mi := &file_booking_proto_msgTypes[9]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *UpdatePromoCodeRequest) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*UpdatePromoCodeRequest) ProtoMessage() {}

func (x *UpdatePromoCodeRequest) ProtoReflect() protoreflect.Message {
	mi := &file_booking_proto_msgTypes[9]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}


func (*UpdatePromoCodeRequest) Descriptor() ([]byte, []int) {
	return file_booking_proto_rawDescGZIP(), []int{9}
}

func (x *UpdatePromoCodeRequest) GetCode() string {
	if x != nil {
		return x.Code
	}
	return ""
}

func (x *UpdatePromoCodeRequest) GetDiscountAmount() int64 {
	if x != nil {
		return x.DiscountAmount
	}
	return 0
}

func (x *UpdatePromoCodeRequest) GetExpiresAt() int64 {
	if x != nil {
		return x.ExpiresAt
	}
	return 0
}

func (x *UpdatePromoCodeRequest) GetMaxRedemptions() int32 {
	if x != nil {
		return x.MaxRedemptions
	}
	return 0
}

type ApplyPromoRequest struct {
	state         protoimpl.MessageState `protogen:"open.v1"`
	Code          string                 `protobuf:"bytes,1,opt,name=code,proto3" json:"code,omitempty"`
	unknownFields protoimpl.UnknownFields
	sizeCache     protoimpl.SizeCache
}

func (x *ApplyPromoRequest) Reset() {
	*x = ApplyPromoRequest{}
	mi := &file_booking_proto_msgTypes[10]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *ApplyPromoRequest) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*ApplyPromoRequest) ProtoMessage() {}

func (x *ApplyPromoRequest) ProtoReflect() protoreflect.Message {
	mi := &file_booking_proto_msgTypes[10]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}


func (*ApplyPromoRequest) Descriptor() ([]byte, []int) {
	return file_booking_proto_rawDescGZIP(), []int{10}
}

func (x *ApplyPromoRequest) GetCode() string {
	if x != nil {
		return x.Code
	}
	return ""
}

type CheckoutRequest struct {
	state          protoimpl.MessageState `protogen:"open.v1"`
	PaymentMethod  PaymentMethod          `protobuf:"varint,1,opt,name=payment_method,json=paymentMethod,proto3,enum=travelohi.booking.PaymentMethod" json:"payment_method,omitempty"`
	IdempotencyKey string                 `protobuf:"bytes,2,opt,name=idempotency_key,json=idempotencyKey,proto3" json:"idempotency_key,omitempty"` 


	PaymentMethodId string `protobuf:"bytes,3,opt,name=payment_method_id,json=paymentMethodId,proto3" json:"payment_method_id,omitempty"`
	unknownFields   protoimpl.UnknownFields
	sizeCache       protoimpl.SizeCache
}

func (x *CheckoutRequest) Reset() {
	*x = CheckoutRequest{}
	mi := &file_booking_proto_msgTypes[11]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *CheckoutRequest) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*CheckoutRequest) ProtoMessage() {}

func (x *CheckoutRequest) ProtoReflect() protoreflect.Message {
	mi := &file_booking_proto_msgTypes[11]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}


func (*CheckoutRequest) Descriptor() ([]byte, []int) {
	return file_booking_proto_rawDescGZIP(), []int{11}
}

func (x *CheckoutRequest) GetPaymentMethod() PaymentMethod {
	if x != nil {
		return x.PaymentMethod
	}
	return PaymentMethod_PAYMENT_METHOD_UNSPECIFIED
}

func (x *CheckoutRequest) GetIdempotencyKey() string {
	if x != nil {
		return x.IdempotencyKey
	}
	return ""
}

func (x *CheckoutRequest) GetPaymentMethodId() string {
	if x != nil {
		return x.PaymentMethodId
	}
	return ""
}

type OrderItem struct {
	state         protoimpl.MessageState `protogen:"open.v1"`
	Id            string                 `protobuf:"bytes,1,opt,name=id,proto3" json:"id,omitempty"`
	Kind          ItemKind               `protobuf:"varint,2,opt,name=kind,proto3,enum=travelohi.booking.ItemKind" json:"kind,omitempty"`
	RefId         string                 `protobuf:"bytes,3,opt,name=ref_id,json=refId,proto3" json:"ref_id,omitempty"`
	DisplayName   string                 `protobuf:"bytes,4,opt,name=display_name,json=displayName,proto3" json:"display_name,omitempty"`
	Quantity      int32                  `protobuf:"varint,5,opt,name=quantity,proto3" json:"quantity,omitempty"`
	UnitPrice     int64                  `protobuf:"varint,6,opt,name=unit_price,json=unitPrice,proto3" json:"unit_price,omitempty"`
	unknownFields protoimpl.UnknownFields
	sizeCache     protoimpl.SizeCache
}

func (x *OrderItem) Reset() {
	*x = OrderItem{}
	mi := &file_booking_proto_msgTypes[12]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *OrderItem) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*OrderItem) ProtoMessage() {}

func (x *OrderItem) ProtoReflect() protoreflect.Message {
	mi := &file_booking_proto_msgTypes[12]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}


func (*OrderItem) Descriptor() ([]byte, []int) {
	return file_booking_proto_rawDescGZIP(), []int{12}
}

func (x *OrderItem) GetId() string {
	if x != nil {
		return x.Id
	}
	return ""
}

func (x *OrderItem) GetKind() ItemKind {
	if x != nil {
		return x.Kind
	}
	return ItemKind_ITEM_KIND_UNSPECIFIED
}

func (x *OrderItem) GetRefId() string {
	if x != nil {
		return x.RefId
	}
	return ""
}

func (x *OrderItem) GetDisplayName() string {
	if x != nil {
		return x.DisplayName
	}
	return ""
}

func (x *OrderItem) GetQuantity() int32 {
	if x != nil {
		return x.Quantity
	}
	return 0
}

func (x *OrderItem) GetUnitPrice() int64 {
	if x != nil {
		return x.UnitPrice
	}
	return 0
}

type Order struct {
	state         protoimpl.MessageState `protogen:"open.v1"`
	Id            string                 `protobuf:"bytes,1,opt,name=id,proto3" json:"id,omitempty"`
	UserId        string                 `protobuf:"bytes,2,opt,name=user_id,json=userId,proto3" json:"user_id,omitempty"`
	Status        OrderStatus            `protobuf:"varint,3,opt,name=status,proto3,enum=travelohi.booking.OrderStatus" json:"status,omitempty"`
	PaymentMethod PaymentMethod          `protobuf:"varint,4,opt,name=payment_method,json=paymentMethod,proto3,enum=travelohi.booking.PaymentMethod" json:"payment_method,omitempty"`
	PromoCode     string                 `protobuf:"bytes,5,opt,name=promo_code,json=promoCode,proto3" json:"promo_code,omitempty"`
	Discount      int64                  `protobuf:"varint,6,opt,name=discount,proto3" json:"discount,omitempty"`
	Subtotal      int64                  `protobuf:"varint,7,opt,name=subtotal,proto3" json:"subtotal,omitempty"`
	Total         int64                  `protobuf:"varint,8,opt,name=total,proto3" json:"total,omitempty"`
	Currency      string                 `protobuf:"bytes,9,opt,name=currency,proto3" json:"currency,omitempty"`
	CreatedAt     int64                  `protobuf:"varint,10,opt,name=created_at,json=createdAt,proto3" json:"created_at,omitempty"`
	Items         []*OrderItem           `protobuf:"bytes,11,rep,name=items,proto3" json:"items,omitempty"`


	ReservationDate int64 `protobuf:"varint,12,opt,name=reservation_date,json=reservationDate,proto3" json:"reservation_date,omitempty"`
	unknownFields   protoimpl.UnknownFields
	sizeCache       protoimpl.SizeCache
}

func (x *Order) Reset() {
	*x = Order{}
	mi := &file_booking_proto_msgTypes[13]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *Order) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*Order) ProtoMessage() {}

func (x *Order) ProtoReflect() protoreflect.Message {
	mi := &file_booking_proto_msgTypes[13]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}


func (*Order) Descriptor() ([]byte, []int) {
	return file_booking_proto_rawDescGZIP(), []int{13}
}

func (x *Order) GetId() string {
	if x != nil {
		return x.Id
	}
	return ""
}

func (x *Order) GetUserId() string {
	if x != nil {
		return x.UserId
	}
	return ""
}

func (x *Order) GetStatus() OrderStatus {
	if x != nil {
		return x.Status
	}
	return OrderStatus_ORDER_STATUS_UNSPECIFIED
}

func (x *Order) GetPaymentMethod() PaymentMethod {
	if x != nil {
		return x.PaymentMethod
	}
	return PaymentMethod_PAYMENT_METHOD_UNSPECIFIED
}

func (x *Order) GetPromoCode() string {
	if x != nil {
		return x.PromoCode
	}
	return ""
}

func (x *Order) GetDiscount() int64 {
	if x != nil {
		return x.Discount
	}
	return 0
}

func (x *Order) GetSubtotal() int64 {
	if x != nil {
		return x.Subtotal
	}
	return 0
}

func (x *Order) GetTotal() int64 {
	if x != nil {
		return x.Total
	}
	return 0
}

func (x *Order) GetCurrency() string {
	if x != nil {
		return x.Currency
	}
	return ""
}

func (x *Order) GetCreatedAt() int64 {
	if x != nil {
		return x.CreatedAt
	}
	return 0
}

func (x *Order) GetItems() []*OrderItem {
	if x != nil {
		return x.Items
	}
	return nil
}

func (x *Order) GetReservationDate() int64 {
	if x != nil {
		return x.ReservationDate
	}
	return 0
}

type GetOrdersRequest struct {
	state         protoimpl.MessageState `protogen:"open.v1"`
	Page          int32                  `protobuf:"varint,1,opt,name=page,proto3" json:"page,omitempty"`
	PageSize      int32                  `protobuf:"varint,2,opt,name=page_size,json=pageSize,proto3" json:"page_size,omitempty"`
	unknownFields protoimpl.UnknownFields
	sizeCache     protoimpl.SizeCache
}

func (x *GetOrdersRequest) Reset() {
	*x = GetOrdersRequest{}
	mi := &file_booking_proto_msgTypes[14]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *GetOrdersRequest) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*GetOrdersRequest) ProtoMessage() {}

func (x *GetOrdersRequest) ProtoReflect() protoreflect.Message {
	mi := &file_booking_proto_msgTypes[14]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}


func (*GetOrdersRequest) Descriptor() ([]byte, []int) {
	return file_booking_proto_rawDescGZIP(), []int{14}
}

func (x *GetOrdersRequest) GetPage() int32 {
	if x != nil {
		return x.Page
	}
	return 0
}

func (x *GetOrdersRequest) GetPageSize() int32 {
	if x != nil {
		return x.PageSize
	}
	return 0
}

type GetOrderRequest struct {
	state         protoimpl.MessageState `protogen:"open.v1"`
	Id            string                 `protobuf:"bytes,1,opt,name=id,proto3" json:"id,omitempty"`
	unknownFields protoimpl.UnknownFields
	sizeCache     protoimpl.SizeCache
}

func (x *GetOrderRequest) Reset() {
	*x = GetOrderRequest{}
	mi := &file_booking_proto_msgTypes[15]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *GetOrderRequest) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*GetOrderRequest) ProtoMessage() {}

func (x *GetOrderRequest) ProtoReflect() protoreflect.Message {
	mi := &file_booking_proto_msgTypes[15]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}


func (*GetOrderRequest) Descriptor() ([]byte, []int) {
	return file_booking_proto_rawDescGZIP(), []int{15}
}

func (x *GetOrderRequest) GetId() string {
	if x != nil {
		return x.Id
	}
	return ""
}

type OrdersPage struct {
	state         protoimpl.MessageState `protogen:"open.v1"`
	Orders        []*Order               `protobuf:"bytes,1,rep,name=orders,proto3" json:"orders,omitempty"`
	Page          int32                  `protobuf:"varint,2,opt,name=page,proto3" json:"page,omitempty"`
	PageSize      int32                  `protobuf:"varint,3,opt,name=page_size,json=pageSize,proto3" json:"page_size,omitempty"`
	Total         int32                  `protobuf:"varint,4,opt,name=total,proto3" json:"total,omitempty"`
	unknownFields protoimpl.UnknownFields
	sizeCache     protoimpl.SizeCache
}

func (x *OrdersPage) Reset() {
	*x = OrdersPage{}
	mi := &file_booking_proto_msgTypes[16]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *OrdersPage) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*OrdersPage) ProtoMessage() {}

func (x *OrdersPage) ProtoReflect() protoreflect.Message {
	mi := &file_booking_proto_msgTypes[16]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}


func (*OrdersPage) Descriptor() ([]byte, []int) {
	return file_booking_proto_rawDescGZIP(), []int{16}
}

func (x *OrdersPage) GetOrders() []*Order {
	if x != nil {
		return x.Orders
	}
	return nil
}

func (x *OrdersPage) GetPage() int32 {
	if x != nil {
		return x.Page
	}
	return 0
}

func (x *OrdersPage) GetPageSize() int32 {
	if x != nil {
		return x.PageSize
	}
	return 0
}

func (x *OrdersPage) GetTotal() int32 {
	if x != nil {
		return x.Total
	}
	return 0
}

var File_booking_proto protoreflect.FileDescriptor

const file_booking_proto_rawDesc = "" +
	"\n" +
	"\rbooking.proto\x12\x11travelohi.booking\x1a\fcommon.proto\"(\n" +
	"\fPingResponse\x12\x18\n" +
	"\amessage\x18\x01 \x01(\tR\amessage\"\xe0\x02\n" +
	"\bCartItem\x12\x0e\n" +
	"\x02id\x18\x01 \x01(\tR\x02id\x12/\n" +
	"\x04kind\x18\x02 \x01(\x0e2\x1b.travelohi.booking.ItemKindR\x04kind\x12\x15\n" +
	"\x06ref_id\x18\x03 \x01(\tR\x05refId\x12!\n" +
	"\fdisplay_name\x18\x04 \x01(\tR\vdisplayName\x12\x1a\n" +
	"\bquantity\x18\x05 \x01(\x05R\bquantity\x12\x1d\n" +
	"\n" +
	"unit_price\x18\x06 \x01(\x03R\tunitPrice\x12\x1a\n" +
	"\bcurrency\x18\a \x01(\tR\bcurrency\x12\x1d\n" +
	"\n" +
	"expires_at\x18\b \x01(\x03R\texpiresAt\x12\x19\n" +
	"\badded_at\x18\t \x01(\x03R\aaddedAt\x12\"\n" +
	"\rcheck_in_date\x18\n" +
	" \x01(\tR\vcheckInDate\x12$\n" +
	"\x0echeck_out_date\x18\v \x01(\tR\fcheckOutDate\"\x87\x02\n" +
	"\x04Cart\x12\x17\n" +
	"\auser_id\x18\x01 \x01(\tR\x06userId\x121\n" +
	"\x05items\x18\x02 \x03(\v2\x1b.travelohi.booking.CartItemR\x05items\x12\x1d\n" +
	"\n" +
	"promo_code\x18\x03 \x01(\tR\tpromoCode\x12\x1a\n" +
	"\bdiscount\x18\x04 \x01(\x03R\bdiscount\x12\x1a\n" +
	"\bsubtotal\x18\x05 \x01(\x03R\bsubtotal\x12\x14\n" +
	"\x05total\x18\x06 \x01(\x03R\x05total\x12\x1a\n" +
	"\bcurrency\x18\a \x01(\tR\bcurrency\x12*\n" +
	"\x11has_expired_items\x18\b \x01(\bR\x0fhasExpiredItems\"\x83\x02\n" +
	"\x10AddToCartRequest\x12/\n" +
	"\x04kind\x18\x01 \x01(\x0e2\x1b.travelohi.booking.ItemKindR\x04kind\x12\x15\n" +
	"\x06ref_id\x18\x02 \x01(\tR\x05refId\x12\x1a\n" +
	"\bquantity\x18\x03 \x01(\x05R\bquantity\x12\x17\n" +
	"\aseat_id\x18\x04 \x01(\tR\x06seatId\x12(\n" +
	"\x10luggage_addon_id\x18\x05 \x01(\tR\x0eluggageAddonId\x12\"\n" +
	"\rcheck_in_date\x18\x06 \x01(\tR\vcheckInDate\x12$\n" +
	"\x0echeck_out_date\x18\a \x01(\tR\fcheckOutDate\"\x96\x01\n" +
	"\x15UpdateCartItemRequest\x12\x17\n" +
	"\aitem_id\x18\x01 \x01(\tR\x06itemId\x12\x1a\n" +
	"\bquantity\x18\x02 \x01(\x05R\bquantity\x12\"\n" +
	"\rcheck_in_date\x18\x03 \x01(\tR\vcheckInDate\x12$\n" +
	"\x0echeck_out_date\x18\x04 \x01(\tR\fcheckOutDate\"0\n" +
	"\x15RemoveCartItemRequest\x12\x17\n" +
	"\aitem_id\x18\x01 \x01(\tR\x06itemId\"\xd3\x01\n" +
	"\tPromoCode\x12\x12\n" +
	"\x04code\x18\x01 \x01(\tR\x04code\x12'\n" +
	"\x0fdiscount_amount\x18\x02 \x01(\x03R\x0ediscountAmount\x12\x1a\n" +
	"\bcurrency\x18\x03 \x01(\tR\bcurrency\x12\x1d\n" +
	"\n" +
	"expires_at\x18\x04 \x01(\x03R\texpiresAt\x12'\n" +
	"\x0fmax_redemptions\x18\x05 \x01(\x05R\x0emaxRedemptions\x12%\n" +
	"\x0eredeemed_count\x18\x06 \x01(\x05R\rredeemedCount\"L\n" +
	"\x16ListPromoCodesResponse\x122\n" +
	"\x05codes\x18\x01 \x03(\v2\x1c.travelohi.booking.PromoCodeR\x05codes\"\xb9\x01\n" +
	"\x16CreatePromoCodeRequest\x12\x12\n" +
	"\x04code\x18\x01 \x01(\tR\x04code\x12'\n" +
	"\x0fdiscount_amount\x18\x02 \x01(\x03R\x0ediscountAmount\x12\x1a\n" +
	"\bcurrency\x18\x03 \x01(\tR\bcurrency\x12\x1d\n" +
	"\n" +
	"expires_at\x18\x04 \x01(\x03R\texpiresAt\x12'\n" +
	"\x0fmax_redemptions\x18\x05 \x01(\x05R\x0emaxRedemptions\"\x9d\x01\n" +
	"\x16UpdatePromoCodeRequest\x12\x12\n" +
	"\x04code\x18\x01 \x01(\tR\x04code\x12'\n" +
	"\x0fdiscount_amount\x18\x02 \x01(\x03R\x0ediscountAmount\x12\x1d\n" +
	"\n" +
	"expires_at\x18\x03 \x01(\x03R\texpiresAt\x12'\n" +
	"\x0fmax_redemptions\x18\x04 \x01(\x05R\x0emaxRedemptions\"'\n" +
	"\x11ApplyPromoRequest\x12\x12\n" +
	"\x04code\x18\x01 \x01(\tR\x04code\"\xaf\x01\n" +
	"\x0fCheckoutRequest\x12G\n" +
	"\x0epayment_method\x18\x01 \x01(\x0e2 .travelohi.booking.PaymentMethodR\rpaymentMethod\x12'\n" +
	"\x0fidempotency_key\x18\x02 \x01(\tR\x0eidempotencyKey\x12*\n" +
	"\x11payment_method_id\x18\x03 \x01(\tR\x0fpaymentMethodId\"\xc1\x01\n" +
	"\tOrderItem\x12\x0e\n" +
	"\x02id\x18\x01 \x01(\tR\x02id\x12/\n" +
	"\x04kind\x18\x02 \x01(\x0e2\x1b.travelohi.booking.ItemKindR\x04kind\x12\x15\n" +
	"\x06ref_id\x18\x03 \x01(\tR\x05refId\x12!\n" +
	"\fdisplay_name\x18\x04 \x01(\tR\vdisplayName\x12\x1a\n" +
	"\bquantity\x18\x05 \x01(\x05R\bquantity\x12\x1d\n" +
	"\n" +
	"unit_price\x18\x06 \x01(\x03R\tunitPrice\"\xb8\x03\n" +
	"\x05Order\x12\x0e\n" +
	"\x02id\x18\x01 \x01(\tR\x02id\x12\x17\n" +
	"\auser_id\x18\x02 \x01(\tR\x06userId\x126\n" +
	"\x06status\x18\x03 \x01(\x0e2\x1e.travelohi.booking.OrderStatusR\x06status\x12G\n" +
	"\x0epayment_method\x18\x04 \x01(\x0e2 .travelohi.booking.PaymentMethodR\rpaymentMethod\x12\x1d\n" +
	"\n" +
	"promo_code\x18\x05 \x01(\tR\tpromoCode\x12\x1a\n" +
	"\bdiscount\x18\x06 \x01(\x03R\bdiscount\x12\x1a\n" +
	"\bsubtotal\x18\a \x01(\x03R\bsubtotal\x12\x14\n" +
	"\x05total\x18\b \x01(\x03R\x05total\x12\x1a\n" +
	"\bcurrency\x18\t \x01(\tR\bcurrency\x12\x1d\n" +
	"\n" +
	"created_at\x18\n" +
	" \x01(\x03R\tcreatedAt\x122\n" +
	"\x05items\x18\v \x03(\v2\x1c.travelohi.booking.OrderItemR\x05items\x12)\n" +
	"\x10reservation_date\x18\f \x01(\x03R\x0freservationDate\"C\n" +
	"\x10GetOrdersRequest\x12\x12\n" +
	"\x04page\x18\x01 \x01(\x05R\x04page\x12\x1b\n" +
	"\tpage_size\x18\x02 \x01(\x05R\bpageSize\"!\n" +
	"\x0fGetOrderRequest\x12\x0e\n" +
	"\x02id\x18\x01 \x01(\tR\x02id\"\x85\x01\n" +
	"\n" +
	"OrdersPage\x120\n" +
	"\x06orders\x18\x01 \x03(\v2\x18.travelohi.booking.OrderR\x06orders\x12\x12\n" +
	"\x04page\x18\x02 \x01(\x05R\x04page\x12\x1b\n" +
	"\tpage_size\x18\x03 \x01(\x05R\bpageSize\x12\x14\n" +
	"\x05total\x18\x04 \x01(\x05R\x05total*F\n" +
	"\bItemKind\x12\x19\n" +
	"\x15ITEM_KIND_UNSPECIFIED\x10\x00\x12\x0f\n" +
	"\vFLIGHT_ITEM\x10\x01\x12\x0e\n" +
	"\n" +
	"HOTEL_ITEM\x10\x02*E\n" +
	"\rPaymentMethod\x12\x1e\n" +
	"\x1aPAYMENT_METHOD_UNSPECIFIED\x10\x00\x12\n" +
	"\n" +
	"\x06WALLET\x10\x01\x12\b\n" +
	"\x04CARD\x10\x02*c\n" +
	"\vOrderStatus\x12\x1c\n" +
	"\x18ORDER_STATUS_UNSPECIFIED\x10\x00\x12\v\n" +
	"\aPENDING\x10\x01\x12\r\n" +
	"\tCONFIRMED\x10\x02\x12\v\n" +
	"\aEXPIRED\x10\x03\x12\r\n" +
	"\tCANCELLED\x10\x042\xc4\a\n" +
	"\x0eBookingService\x12@\n" +
	"\x04Ping\x12\x17.travelohi.common.Empty\x1a\x1f.travelohi.booking.PingResponse\x12I\n" +
	"\tAddToCart\x12#.travelohi.booking.AddToCartRequest\x1a\x17.travelohi.booking.Cart\x12;\n" +
	"\aGetCart\x12\x17.travelohi.common.Empty\x1a\x17.travelohi.booking.Cart\x12S\n" +
	"\x0eUpdateCartItem\x12(.travelohi.booking.UpdateCartItemRequest\x1a\x17.travelohi.booking.Cart\x12S\n" +
	"\x0eRemoveCartItem\x12(.travelohi.booking.RemoveCartItemRequest\x1a\x17.travelohi.booking.Cart\x12T\n" +
	"\x0eListPromoCodes\x12\x17.travelohi.common.Empty\x1a).travelohi.booking.ListPromoCodesResponse\x12Z\n" +
	"\x0fCreatePromoCode\x12).travelohi.booking.CreatePromoCodeRequest\x1a\x1c.travelohi.booking.PromoCode\x12Z\n" +
	"\x0fUpdatePromoCode\x12).travelohi.booking.UpdatePromoCodeRequest\x1a\x1c.travelohi.booking.PromoCode\x12K\n" +
	"\n" +
	"ApplyPromo\x12$.travelohi.booking.ApplyPromoRequest\x1a\x17.travelohi.booking.Cart\x12H\n" +
	"\bCheckout\x12\".travelohi.booking.CheckoutRequest\x1a\x18.travelohi.booking.Order\x12O\n" +
	"\tGetOrders\x12#.travelohi.booking.GetOrdersRequest\x1a\x1d.travelohi.booking.OrdersPage\x12H\n" +
	"\bGetOrder\x12\".travelohi.booking.GetOrderRequest\x1a\x18.travelohi.booking.OrderB$Z\"github.com/travelohi/proto/bookingb\x06proto3"

var (
	file_booking_proto_rawDescOnce sync.Once
	file_booking_proto_rawDescData []byte
)

func file_booking_proto_rawDescGZIP() []byte {
	file_booking_proto_rawDescOnce.Do(func() {
		file_booking_proto_rawDescData = protoimpl.X.CompressGZIP(unsafe.Slice(unsafe.StringData(file_booking_proto_rawDesc), len(file_booking_proto_rawDesc)))
	})
	return file_booking_proto_rawDescData
}

var file_booking_proto_enumTypes = make([]protoimpl.EnumInfo, 3)
var file_booking_proto_msgTypes = make([]protoimpl.MessageInfo, 17)
var file_booking_proto_goTypes = []any{
	(ItemKind)(0),                  
	(PaymentMethod)(0),             
	(OrderStatus)(0),               
	(*PingResponse)(nil),           
	(*CartItem)(nil),               
	(*Cart)(nil),                   
	(*AddToCartRequest)(nil),       
	(*UpdateCartItemRequest)(nil),  
	(*RemoveCartItemRequest)(nil),  
	(*PromoCode)(nil),              
	(*ListPromoCodesResponse)(nil), 
	(*CreatePromoCodeRequest)(nil), 
	(*UpdatePromoCodeRequest)(nil), 
	(*ApplyPromoRequest)(nil),      
	(*CheckoutRequest)(nil),        
	(*OrderItem)(nil),              
	(*Order)(nil),                  
	(*GetOrdersRequest)(nil),       
	(*GetOrderRequest)(nil),        
	(*OrdersPage)(nil),             
	(*common.Empty)(nil),           
}
var file_booking_proto_depIdxs = []int32{
	0,  
	4,  
	0,  
	9,  
	1,  
	0,  
	2,  
	1,  
	15, 
	16, 
	20, 
	6,  
	20, 
	7,  
	8,  
	20, 
	11, 
	12, 
	13, 
	14, 
	17, 
	18, 
	3,  
	5,  
	5,  
	5,  
	5,  
	10, 
	9,  
	9,  
	5,  
	16, 
	19, 
	16, 
	22, 
	10, 
	10, 
	10, 
	0,  
}

func init() { file_booking_proto_init() }
func file_booking_proto_init() {
	if File_booking_proto != nil {
		return
	}
	type x struct{}
	out := protoimpl.TypeBuilder{
		File: protoimpl.DescBuilder{
			GoPackagePath: reflect.TypeOf(x{}).PkgPath(),
			RawDescriptor: unsafe.Slice(unsafe.StringData(file_booking_proto_rawDesc), len(file_booking_proto_rawDesc)),
			NumEnums:      3,
			NumMessages:   17,
			NumExtensions: 0,
			NumServices:   1,
		},
		GoTypes:           file_booking_proto_goTypes,
		DependencyIndexes: file_booking_proto_depIdxs,
		EnumInfos:         file_booking_proto_enumTypes,
		MessageInfos:      file_booking_proto_msgTypes,
	}.Build()
	File_booking_proto = out.File
	file_booking_proto_goTypes = nil
	file_booking_proto_depIdxs = nil
}
