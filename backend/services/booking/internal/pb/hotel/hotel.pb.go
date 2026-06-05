

package hotel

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

type HotelSort int32

const (
	HotelSort_HOTEL_SORT_UNSPECIFIED HotelSort = 0
	HotelSort_RATING_DESC            HotelSort = 1
	HotelSort_PRICE_ASC              HotelSort = 2
	HotelSort_PRICE_DESC             HotelSort = 3
	
	
	HotelSort_ROOMS_DESC HotelSort = 4
	
	
	HotelSort_REVIEWS_DESC HotelSort = 5
)


var (
	HotelSort_name = map[int32]string{
		0: "HOTEL_SORT_UNSPECIFIED",
		1: "RATING_DESC",
		2: "PRICE_ASC",
		3: "PRICE_DESC",
		4: "ROOMS_DESC",
		5: "REVIEWS_DESC",
	}
	HotelSort_value = map[string]int32{
		"HOTEL_SORT_UNSPECIFIED": 0,
		"RATING_DESC":            1,
		"PRICE_ASC":              2,
		"PRICE_DESC":             3,
		"ROOMS_DESC":             4,
		"REVIEWS_DESC":           5,
	}
)

func (x HotelSort) Enum() *HotelSort {
	p := new(HotelSort)
	*p = x
	return p
}

func (x HotelSort) String() string {
	return protoimpl.X.EnumStringOf(x.Descriptor(), protoreflect.EnumNumber(x))
}

func (HotelSort) Descriptor() protoreflect.EnumDescriptor {
	return file_hotel_proto_enumTypes[0].Descriptor()
}

func (HotelSort) Type() protoreflect.EnumType {
	return &file_hotel_proto_enumTypes[0]
}

func (x HotelSort) Number() protoreflect.EnumNumber {
	return protoreflect.EnumNumber(x)
}


func (HotelSort) EnumDescriptor() ([]byte, []int) {
	return file_hotel_proto_rawDescGZIP(), []int{0}
}

type InsertHotelRequest struct {
	state       protoimpl.MessageState `protogen:"open.v1"`
	Name        string                 `protobuf:"bytes,1,opt,name=name,proto3" json:"name,omitempty"`
	City        string                 `protobuf:"bytes,2,opt,name=city,proto3" json:"city,omitempty"`
	Country     string                 `protobuf:"bytes,3,opt,name=country,proto3" json:"country,omitempty"`
	Description string                 `protobuf:"bytes,4,opt,name=description,proto3" json:"description,omitempty"`
	StarRating  int32                  `protobuf:"varint,5,opt,name=star_rating,json=starRating,proto3" json:"star_rating,omitempty"`
	
	
	Images      []string `protobuf:"bytes,6,rep,name=images,proto3" json:"images,omitempty"`
	FacilityIds []string `protobuf:"bytes,7,rep,name=facility_ids,json=facilityIds,proto3" json:"facility_ids,omitempty"`


	ImageData         [][]byte `protobuf:"bytes,8,rep,name=image_data,json=imageData,proto3" json:"image_data,omitempty"`
	ImageContentTypes []string `protobuf:"bytes,9,rep,name=image_content_types,json=imageContentTypes,proto3" json:"image_content_types,omitempty"`
	unknownFields     protoimpl.UnknownFields
	sizeCache         protoimpl.SizeCache
}

func (x *InsertHotelRequest) Reset() {
	*x = InsertHotelRequest{}
	mi := &file_hotel_proto_msgTypes[0]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *InsertHotelRequest) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*InsertHotelRequest) ProtoMessage() {}

func (x *InsertHotelRequest) ProtoReflect() protoreflect.Message {
	mi := &file_hotel_proto_msgTypes[0]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}


func (*InsertHotelRequest) Descriptor() ([]byte, []int) {
	return file_hotel_proto_rawDescGZIP(), []int{0}
}

func (x *InsertHotelRequest) GetName() string {
	if x != nil {
		return x.Name
	}
	return ""
}

func (x *InsertHotelRequest) GetCity() string {
	if x != nil {
		return x.City
	}
	return ""
}

func (x *InsertHotelRequest) GetCountry() string {
	if x != nil {
		return x.Country
	}
	return ""
}

func (x *InsertHotelRequest) GetDescription() string {
	if x != nil {
		return x.Description
	}
	return ""
}

func (x *InsertHotelRequest) GetStarRating() int32 {
	if x != nil {
		return x.StarRating
	}
	return 0
}

func (x *InsertHotelRequest) GetImages() []string {
	if x != nil {
		return x.Images
	}
	return nil
}

func (x *InsertHotelRequest) GetFacilityIds() []string {
	if x != nil {
		return x.FacilityIds
	}
	return nil
}

func (x *InsertHotelRequest) GetImageData() [][]byte {
	if x != nil {
		return x.ImageData
	}
	return nil
}

func (x *InsertHotelRequest) GetImageContentTypes() []string {
	if x != nil {
		return x.ImageContentTypes
	}
	return nil
}

type PingResponse struct {
	state         protoimpl.MessageState `protogen:"open.v1"`
	Message       string                 `protobuf:"bytes,1,opt,name=message,proto3" json:"message,omitempty"`
	unknownFields protoimpl.UnknownFields
	sizeCache     protoimpl.SizeCache
}

func (x *PingResponse) Reset() {
	*x = PingResponse{}
	mi := &file_hotel_proto_msgTypes[1]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *PingResponse) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*PingResponse) ProtoMessage() {}

func (x *PingResponse) ProtoReflect() protoreflect.Message {
	mi := &file_hotel_proto_msgTypes[1]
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
	return file_hotel_proto_rawDescGZIP(), []int{1}
}

func (x *PingResponse) GetMessage() string {
	if x != nil {
		return x.Message
	}
	return ""
}

type Facility struct {
	state         protoimpl.MessageState `protogen:"open.v1"`
	Id            string                 `protobuf:"bytes,1,opt,name=id,proto3" json:"id,omitempty"`
	Name          string                 `protobuf:"bytes,2,opt,name=name,proto3" json:"name,omitempty"`
	Icon          string                 `protobuf:"bytes,3,opt,name=icon,proto3" json:"icon,omitempty"`
	unknownFields protoimpl.UnknownFields
	sizeCache     protoimpl.SizeCache
}

func (x *Facility) Reset() {
	*x = Facility{}
	mi := &file_hotel_proto_msgTypes[2]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *Facility) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*Facility) ProtoMessage() {}

func (x *Facility) ProtoReflect() protoreflect.Message {
	mi := &file_hotel_proto_msgTypes[2]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}


func (*Facility) Descriptor() ([]byte, []int) {
	return file_hotel_proto_rawDescGZIP(), []int{2}
}

func (x *Facility) GetId() string {
	if x != nil {
		return x.Id
	}
	return ""
}

func (x *Facility) GetName() string {
	if x != nil {
		return x.Name
	}
	return ""
}

func (x *Facility) GetIcon() string {
	if x != nil {
		return x.Icon
	}
	return ""
}

type Hotel struct {
	state       protoimpl.MessageState `protogen:"open.v1"`
	Id          string                 `protobuf:"bytes,1,opt,name=id,proto3" json:"id,omitempty"`
	Name        string                 `protobuf:"bytes,2,opt,name=name,proto3" json:"name,omitempty"`
	City        string                 `protobuf:"bytes,3,opt,name=city,proto3" json:"city,omitempty"`
	Country     string                 `protobuf:"bytes,4,opt,name=country,proto3" json:"country,omitempty"`
	Description string                 `protobuf:"bytes,5,opt,name=description,proto3" json:"description,omitempty"`
	StarRating  int32                  `protobuf:"varint,6,opt,name=star_rating,json=starRating,proto3" json:"star_rating,omitempty"`
	Images      []string               `protobuf:"bytes,7,rep,name=images,proto3" json:"images,omitempty"`
	Facilities  []*Facility            `protobuf:"bytes,8,rep,name=facilities,proto3" json:"facilities,omitempty"`
	
	AvgCleanliness float64 `protobuf:"fixed64,9,opt,name=avg_cleanliness,json=avgCleanliness,proto3" json:"avg_cleanliness,omitempty"`
	AvgComfort     float64 `protobuf:"fixed64,10,opt,name=avg_comfort,json=avgComfort,proto3" json:"avg_comfort,omitempty"`
	AvgLocation    float64 `protobuf:"fixed64,11,opt,name=avg_location,json=avgLocation,proto3" json:"avg_location,omitempty"`
	AvgService     float64 `protobuf:"fixed64,12,opt,name=avg_service,json=avgService,proto3" json:"avg_service,omitempty"`
	ReviewCount    int32   `protobuf:"varint,13,opt,name=review_count,json=reviewCount,proto3" json:"review_count,omitempty"`
	
	
	Address       string `protobuf:"bytes,14,opt,name=address,proto3" json:"address,omitempty"`
	unknownFields protoimpl.UnknownFields
	sizeCache     protoimpl.SizeCache
}

func (x *Hotel) Reset() {
	*x = Hotel{}
	mi := &file_hotel_proto_msgTypes[3]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *Hotel) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*Hotel) ProtoMessage() {}

func (x *Hotel) ProtoReflect() protoreflect.Message {
	mi := &file_hotel_proto_msgTypes[3]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}


func (*Hotel) Descriptor() ([]byte, []int) {
	return file_hotel_proto_rawDescGZIP(), []int{3}
}

func (x *Hotel) GetId() string {
	if x != nil {
		return x.Id
	}
	return ""
}

func (x *Hotel) GetName() string {
	if x != nil {
		return x.Name
	}
	return ""
}

func (x *Hotel) GetCity() string {
	if x != nil {
		return x.City
	}
	return ""
}

func (x *Hotel) GetCountry() string {
	if x != nil {
		return x.Country
	}
	return ""
}

func (x *Hotel) GetDescription() string {
	if x != nil {
		return x.Description
	}
	return ""
}

func (x *Hotel) GetStarRating() int32 {
	if x != nil {
		return x.StarRating
	}
	return 0
}

func (x *Hotel) GetImages() []string {
	if x != nil {
		return x.Images
	}
	return nil
}

func (x *Hotel) GetFacilities() []*Facility {
	if x != nil {
		return x.Facilities
	}
	return nil
}

func (x *Hotel) GetAvgCleanliness() float64 {
	if x != nil {
		return x.AvgCleanliness
	}
	return 0
}

func (x *Hotel) GetAvgComfort() float64 {
	if x != nil {
		return x.AvgComfort
	}
	return 0
}

func (x *Hotel) GetAvgLocation() float64 {
	if x != nil {
		return x.AvgLocation
	}
	return 0
}

func (x *Hotel) GetAvgService() float64 {
	if x != nil {
		return x.AvgService
	}
	return 0
}

func (x *Hotel) GetReviewCount() int32 {
	if x != nil {
		return x.ReviewCount
	}
	return 0
}

func (x *Hotel) GetAddress() string {
	if x != nil {
		return x.Address
	}
	return ""
}

type RoomType struct {
	state      protoimpl.MessageState `protogen:"open.v1"`
	Id         string                 `protobuf:"bytes,1,opt,name=id,proto3" json:"id,omitempty"`
	HotelId    string                 `protobuf:"bytes,2,opt,name=hotel_id,json=hotelId,proto3" json:"hotel_id,omitempty"`
	Name       string                 `protobuf:"bytes,3,opt,name=name,proto3" json:"name,omitempty"`
	Capacity   int32                  `protobuf:"varint,4,opt,name=capacity,proto3" json:"capacity,omitempty"`
	BasePrice  int64                  `protobuf:"varint,5,opt,name=base_price,json=basePrice,proto3" json:"base_price,omitempty"` 
	Currency   string                 `protobuf:"bytes,6,opt,name=currency,proto3" json:"currency,omitempty"`
	TotalRooms int32                  `protobuf:"varint,7,opt,name=total_rooms,json=totalRooms,proto3" json:"total_rooms,omitempty"`
	
	
	RoomFacilities []string `protobuf:"bytes,8,rep,name=room_facilities,json=roomFacilities,proto3" json:"room_facilities,omitempty"`
	unknownFields  protoimpl.UnknownFields
	sizeCache      protoimpl.SizeCache
}

func (x *RoomType) Reset() {
	*x = RoomType{}
	mi := &file_hotel_proto_msgTypes[4]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *RoomType) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*RoomType) ProtoMessage() {}

func (x *RoomType) ProtoReflect() protoreflect.Message {
	mi := &file_hotel_proto_msgTypes[4]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}


func (*RoomType) Descriptor() ([]byte, []int) {
	return file_hotel_proto_rawDescGZIP(), []int{4}
}

func (x *RoomType) GetId() string {
	if x != nil {
		return x.Id
	}
	return ""
}

func (x *RoomType) GetHotelId() string {
	if x != nil {
		return x.HotelId
	}
	return ""
}

func (x *RoomType) GetName() string {
	if x != nil {
		return x.Name
	}
	return ""
}

func (x *RoomType) GetCapacity() int32 {
	if x != nil {
		return x.Capacity
	}
	return 0
}

func (x *RoomType) GetBasePrice() int64 {
	if x != nil {
		return x.BasePrice
	}
	return 0
}

func (x *RoomType) GetCurrency() string {
	if x != nil {
		return x.Currency
	}
	return ""
}

func (x *RoomType) GetTotalRooms() int32 {
	if x != nil {
		return x.TotalRooms
	}
	return 0
}

func (x *RoomType) GetRoomFacilities() []string {
	if x != nil {
		return x.RoomFacilities
	}
	return nil
}

type Review struct {
	state   protoimpl.MessageState `protogen:"open.v1"`
	Id      string                 `protobuf:"bytes,1,opt,name=id,proto3" json:"id,omitempty"`
	HotelId string                 `protobuf:"bytes,2,opt,name=hotel_id,json=hotelId,proto3" json:"hotel_id,omitempty"`
	UserId  string                 `protobuf:"bytes,3,opt,name=user_id,json=userId,proto3" json:"user_id,omitempty"` 
	
	
	AuthorLabel       string `protobuf:"bytes,4,opt,name=author_label,json=authorLabel,proto3" json:"author_label,omitempty"`
	Anonymous         bool   `protobuf:"varint,5,opt,name=anonymous,proto3" json:"anonymous,omitempty"`
	RatingCleanliness int32  `protobuf:"varint,6,opt,name=rating_cleanliness,json=ratingCleanliness,proto3" json:"rating_cleanliness,omitempty"`
	RatingComfort     int32  `protobuf:"varint,7,opt,name=rating_comfort,json=ratingComfort,proto3" json:"rating_comfort,omitempty"`
	RatingLocation    int32  `protobuf:"varint,8,opt,name=rating_location,json=ratingLocation,proto3" json:"rating_location,omitempty"`
	RatingService     int32  `protobuf:"varint,9,opt,name=rating_service,json=ratingService,proto3" json:"rating_service,omitempty"`
	Comment           string `protobuf:"bytes,10,opt,name=comment,proto3" json:"comment,omitempty"`
	CreatedAt         int64  `protobuf:"varint,11,opt,name=created_at,json=createdAt,proto3" json:"created_at,omitempty"` 


	AuthorAvatarUrl string `protobuf:"bytes,12,opt,name=author_avatar_url,json=authorAvatarUrl,proto3" json:"author_avatar_url,omitempty"`
	
	OrderItemId   string `protobuf:"bytes,13,opt,name=order_item_id,json=orderItemId,proto3" json:"order_item_id,omitempty"`
	unknownFields protoimpl.UnknownFields
	sizeCache     protoimpl.SizeCache
}

func (x *Review) Reset() {
	*x = Review{}
	mi := &file_hotel_proto_msgTypes[5]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *Review) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*Review) ProtoMessage() {}

func (x *Review) ProtoReflect() protoreflect.Message {
	mi := &file_hotel_proto_msgTypes[5]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}


func (*Review) Descriptor() ([]byte, []int) {
	return file_hotel_proto_rawDescGZIP(), []int{5}
}

func (x *Review) GetId() string {
	if x != nil {
		return x.Id
	}
	return ""
}

func (x *Review) GetHotelId() string {
	if x != nil {
		return x.HotelId
	}
	return ""
}

func (x *Review) GetUserId() string {
	if x != nil {
		return x.UserId
	}
	return ""
}

func (x *Review) GetAuthorLabel() string {
	if x != nil {
		return x.AuthorLabel
	}
	return ""
}

func (x *Review) GetAnonymous() bool {
	if x != nil {
		return x.Anonymous
	}
	return false
}

func (x *Review) GetRatingCleanliness() int32 {
	if x != nil {
		return x.RatingCleanliness
	}
	return 0
}

func (x *Review) GetRatingComfort() int32 {
	if x != nil {
		return x.RatingComfort
	}
	return 0
}

func (x *Review) GetRatingLocation() int32 {
	if x != nil {
		return x.RatingLocation
	}
	return 0
}

func (x *Review) GetRatingService() int32 {
	if x != nil {
		return x.RatingService
	}
	return 0
}

func (x *Review) GetComment() string {
	if x != nil {
		return x.Comment
	}
	return ""
}

func (x *Review) GetCreatedAt() int64 {
	if x != nil {
		return x.CreatedAt
	}
	return 0
}

func (x *Review) GetAuthorAvatarUrl() string {
	if x != nil {
		return x.AuthorAvatarUrl
	}
	return ""
}

func (x *Review) GetOrderItemId() string {
	if x != nil {
		return x.OrderItemId
	}
	return ""
}

type Availability struct {
	state          protoimpl.MessageState `protogen:"open.v1"`
	RoomTypeId     string                 `protobuf:"bytes,1,opt,name=room_type_id,json=roomTypeId,proto3" json:"room_type_id,omitempty"`
	Date           string                 `protobuf:"bytes,2,opt,name=date,proto3" json:"date,omitempty"` 
	AvailableCount int32                  `protobuf:"varint,3,opt,name=available_count,json=availableCount,proto3" json:"available_count,omitempty"`
	unknownFields  protoimpl.UnknownFields
	sizeCache      protoimpl.SizeCache
}

func (x *Availability) Reset() {
	*x = Availability{}
	mi := &file_hotel_proto_msgTypes[6]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *Availability) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*Availability) ProtoMessage() {}

func (x *Availability) ProtoReflect() protoreflect.Message {
	mi := &file_hotel_proto_msgTypes[6]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}


func (*Availability) Descriptor() ([]byte, []int) {
	return file_hotel_proto_rawDescGZIP(), []int{6}
}

func (x *Availability) GetRoomTypeId() string {
	if x != nil {
		return x.RoomTypeId
	}
	return ""
}

func (x *Availability) GetDate() string {
	if x != nil {
		return x.Date
	}
	return ""
}

func (x *Availability) GetAvailableCount() int32 {
	if x != nil {
		return x.AvailableCount
	}
	return 0
}

type SearchRequest struct {
	state protoimpl.MessageState `protogen:"open.v1"`


	City     string    `protobuf:"bytes,1,opt,name=city,proto3" json:"city,omitempty"`
	MinStars int32     `protobuf:"varint,2,opt,name=min_stars,json=minStars,proto3" json:"min_stars,omitempty"`
	Sort     HotelSort `protobuf:"varint,3,opt,name=sort,proto3,enum=travelohi.hotel.HotelSort" json:"sort,omitempty"`
	Page     int32     `protobuf:"varint,4,opt,name=page,proto3" json:"page,omitempty"`
	PageSize int32     `protobuf:"varint,5,opt,name=page_size,json=pageSize,proto3" json:"page_size,omitempty"`
	
	
	FacilityIds   []string `protobuf:"bytes,6,rep,name=facility_ids,json=facilityIds,proto3" json:"facility_ids,omitempty"`
	unknownFields protoimpl.UnknownFields
	sizeCache     protoimpl.SizeCache
}

func (x *SearchRequest) Reset() {
	*x = SearchRequest{}
	mi := &file_hotel_proto_msgTypes[7]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *SearchRequest) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*SearchRequest) ProtoMessage() {}

func (x *SearchRequest) ProtoReflect() protoreflect.Message {
	mi := &file_hotel_proto_msgTypes[7]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}


func (*SearchRequest) Descriptor() ([]byte, []int) {
	return file_hotel_proto_rawDescGZIP(), []int{7}
}

func (x *SearchRequest) GetCity() string {
	if x != nil {
		return x.City
	}
	return ""
}

func (x *SearchRequest) GetMinStars() int32 {
	if x != nil {
		return x.MinStars
	}
	return 0
}

func (x *SearchRequest) GetSort() HotelSort {
	if x != nil {
		return x.Sort
	}
	return HotelSort_HOTEL_SORT_UNSPECIFIED
}

func (x *SearchRequest) GetPage() int32 {
	if x != nil {
		return x.Page
	}
	return 0
}

func (x *SearchRequest) GetPageSize() int32 {
	if x != nil {
		return x.PageSize
	}
	return 0
}

func (x *SearchRequest) GetFacilityIds() []string {
	if x != nil {
		return x.FacilityIds
	}
	return nil
}

type SearchResponse struct {
	state         protoimpl.MessageState `protogen:"open.v1"`
	Hotels        []*Hotel               `protobuf:"bytes,1,rep,name=hotels,proto3" json:"hotels,omitempty"`
	Page          int32                  `protobuf:"varint,2,opt,name=page,proto3" json:"page,omitempty"`
	PageSize      int32                  `protobuf:"varint,3,opt,name=page_size,json=pageSize,proto3" json:"page_size,omitempty"`
	Total         int32                  `protobuf:"varint,4,opt,name=total,proto3" json:"total,omitempty"`
	unknownFields protoimpl.UnknownFields
	sizeCache     protoimpl.SizeCache
}

func (x *SearchResponse) Reset() {
	*x = SearchResponse{}
	mi := &file_hotel_proto_msgTypes[8]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *SearchResponse) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*SearchResponse) ProtoMessage() {}

func (x *SearchResponse) ProtoReflect() protoreflect.Message {
	mi := &file_hotel_proto_msgTypes[8]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}


func (*SearchResponse) Descriptor() ([]byte, []int) {
	return file_hotel_proto_rawDescGZIP(), []int{8}
}

func (x *SearchResponse) GetHotels() []*Hotel {
	if x != nil {
		return x.Hotels
	}
	return nil
}

func (x *SearchResponse) GetPage() int32 {
	if x != nil {
		return x.Page
	}
	return 0
}

func (x *SearchResponse) GetPageSize() int32 {
	if x != nil {
		return x.PageSize
	}
	return 0
}

func (x *SearchResponse) GetTotal() int32 {
	if x != nil {
		return x.Total
	}
	return 0
}

type GetHotelRequest struct {
	state         protoimpl.MessageState `protogen:"open.v1"`
	Id            string                 `protobuf:"bytes,1,opt,name=id,proto3" json:"id,omitempty"`
	unknownFields protoimpl.UnknownFields
	sizeCache     protoimpl.SizeCache
}

func (x *GetHotelRequest) Reset() {
	*x = GetHotelRequest{}
	mi := &file_hotel_proto_msgTypes[9]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *GetHotelRequest) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*GetHotelRequest) ProtoMessage() {}

func (x *GetHotelRequest) ProtoReflect() protoreflect.Message {
	mi := &file_hotel_proto_msgTypes[9]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}


func (*GetHotelRequest) Descriptor() ([]byte, []int) {
	return file_hotel_proto_rawDescGZIP(), []int{9}
}

func (x *GetHotelRequest) GetId() string {
	if x != nil {
		return x.Id
	}
	return ""
}

type GetRoomsRequest struct {
	state         protoimpl.MessageState `protogen:"open.v1"`
	HotelId       string                 `protobuf:"bytes,1,opt,name=hotel_id,json=hotelId,proto3" json:"hotel_id,omitempty"`
	unknownFields protoimpl.UnknownFields
	sizeCache     protoimpl.SizeCache
}

func (x *GetRoomsRequest) Reset() {
	*x = GetRoomsRequest{}
	mi := &file_hotel_proto_msgTypes[10]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *GetRoomsRequest) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*GetRoomsRequest) ProtoMessage() {}

func (x *GetRoomsRequest) ProtoReflect() protoreflect.Message {
	mi := &file_hotel_proto_msgTypes[10]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}


func (*GetRoomsRequest) Descriptor() ([]byte, []int) {
	return file_hotel_proto_rawDescGZIP(), []int{10}
}

func (x *GetRoomsRequest) GetHotelId() string {
	if x != nil {
		return x.HotelId
	}
	return ""
}

type GetReviewsRequest struct {
	state         protoimpl.MessageState `protogen:"open.v1"`
	HotelId       string                 `protobuf:"bytes,1,opt,name=hotel_id,json=hotelId,proto3" json:"hotel_id,omitempty"`
	Page          int32                  `protobuf:"varint,2,opt,name=page,proto3" json:"page,omitempty"`
	PageSize      int32                  `protobuf:"varint,3,opt,name=page_size,json=pageSize,proto3" json:"page_size,omitempty"`
	unknownFields protoimpl.UnknownFields
	sizeCache     protoimpl.SizeCache
}

func (x *GetReviewsRequest) Reset() {
	*x = GetReviewsRequest{}
	mi := &file_hotel_proto_msgTypes[11]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *GetReviewsRequest) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*GetReviewsRequest) ProtoMessage() {}

func (x *GetReviewsRequest) ProtoReflect() protoreflect.Message {
	mi := &file_hotel_proto_msgTypes[11]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}


func (*GetReviewsRequest) Descriptor() ([]byte, []int) {
	return file_hotel_proto_rawDescGZIP(), []int{11}
}

func (x *GetReviewsRequest) GetHotelId() string {
	if x != nil {
		return x.HotelId
	}
	return ""
}

func (x *GetReviewsRequest) GetPage() int32 {
	if x != nil {
		return x.Page
	}
	return 0
}

func (x *GetReviewsRequest) GetPageSize() int32 {
	if x != nil {
		return x.PageSize
	}
	return 0
}

type GetAvailabilityRequest struct {
	state         protoimpl.MessageState `protogen:"open.v1"`
	HotelId       string                 `protobuf:"bytes,1,opt,name=hotel_id,json=hotelId,proto3" json:"hotel_id,omitempty"`
	From          string                 `protobuf:"bytes,2,opt,name=from,proto3" json:"from,omitempty"` 
	To            string                 `protobuf:"bytes,3,opt,name=to,proto3" json:"to,omitempty"`     
	unknownFields protoimpl.UnknownFields
	sizeCache     protoimpl.SizeCache
}

func (x *GetAvailabilityRequest) Reset() {
	*x = GetAvailabilityRequest{}
	mi := &file_hotel_proto_msgTypes[12]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *GetAvailabilityRequest) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*GetAvailabilityRequest) ProtoMessage() {}

func (x *GetAvailabilityRequest) ProtoReflect() protoreflect.Message {
	mi := &file_hotel_proto_msgTypes[12]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}


func (*GetAvailabilityRequest) Descriptor() ([]byte, []int) {
	return file_hotel_proto_rawDescGZIP(), []int{12}
}

func (x *GetAvailabilityRequest) GetHotelId() string {
	if x != nil {
		return x.HotelId
	}
	return ""
}

func (x *GetAvailabilityRequest) GetFrom() string {
	if x != nil {
		return x.From
	}
	return ""
}

func (x *GetAvailabilityRequest) GetTo() string {
	if x != nil {
		return x.To
	}
	return ""
}

type GetPopularHotelsRequest struct {
	state         protoimpl.MessageState `protogen:"open.v1"`
	Limit         int32                  `protobuf:"varint,1,opt,name=limit,proto3" json:"limit,omitempty"`
	unknownFields protoimpl.UnknownFields
	sizeCache     protoimpl.SizeCache
}

func (x *GetPopularHotelsRequest) Reset() {
	*x = GetPopularHotelsRequest{}
	mi := &file_hotel_proto_msgTypes[13]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *GetPopularHotelsRequest) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*GetPopularHotelsRequest) ProtoMessage() {}

func (x *GetPopularHotelsRequest) ProtoReflect() protoreflect.Message {
	mi := &file_hotel_proto_msgTypes[13]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}


func (*GetPopularHotelsRequest) Descriptor() ([]byte, []int) {
	return file_hotel_proto_rawDescGZIP(), []int{13}
}

func (x *GetPopularHotelsRequest) GetLimit() int32 {
	if x != nil {
		return x.Limit
	}
	return 0
}

type ListFacilitiesResponse struct {
	state         protoimpl.MessageState `protogen:"open.v1"`
	Facilities    []*Facility            `protobuf:"bytes,1,rep,name=facilities,proto3" json:"facilities,omitempty"`
	unknownFields protoimpl.UnknownFields
	sizeCache     protoimpl.SizeCache
}

func (x *ListFacilitiesResponse) Reset() {
	*x = ListFacilitiesResponse{}
	mi := &file_hotel_proto_msgTypes[14]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *ListFacilitiesResponse) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*ListFacilitiesResponse) ProtoMessage() {}

func (x *ListFacilitiesResponse) ProtoReflect() protoreflect.Message {
	mi := &file_hotel_proto_msgTypes[14]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}


func (*ListFacilitiesResponse) Descriptor() ([]byte, []int) {
	return file_hotel_proto_rawDescGZIP(), []int{14}
}

func (x *ListFacilitiesResponse) GetFacilities() []*Facility {
	if x != nil {
		return x.Facilities
	}
	return nil
}

type RoomsResponse struct {
	state         protoimpl.MessageState `protogen:"open.v1"`
	Rooms         []*RoomType            `protobuf:"bytes,1,rep,name=rooms,proto3" json:"rooms,omitempty"`
	unknownFields protoimpl.UnknownFields
	sizeCache     protoimpl.SizeCache
}

func (x *RoomsResponse) Reset() {
	*x = RoomsResponse{}
	mi := &file_hotel_proto_msgTypes[15]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *RoomsResponse) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*RoomsResponse) ProtoMessage() {}

func (x *RoomsResponse) ProtoReflect() protoreflect.Message {
	mi := &file_hotel_proto_msgTypes[15]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}


func (*RoomsResponse) Descriptor() ([]byte, []int) {
	return file_hotel_proto_rawDescGZIP(), []int{15}
}

func (x *RoomsResponse) GetRooms() []*RoomType {
	if x != nil {
		return x.Rooms
	}
	return nil
}

type ReviewsResponse struct {
	state         protoimpl.MessageState `protogen:"open.v1"`
	Reviews       []*Review              `protobuf:"bytes,1,rep,name=reviews,proto3" json:"reviews,omitempty"`
	Page          int32                  `protobuf:"varint,2,opt,name=page,proto3" json:"page,omitempty"`
	PageSize      int32                  `protobuf:"varint,3,opt,name=page_size,json=pageSize,proto3" json:"page_size,omitempty"`
	Total         int32                  `protobuf:"varint,4,opt,name=total,proto3" json:"total,omitempty"`
	unknownFields protoimpl.UnknownFields
	sizeCache     protoimpl.SizeCache
}

func (x *ReviewsResponse) Reset() {
	*x = ReviewsResponse{}
	mi := &file_hotel_proto_msgTypes[16]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *ReviewsResponse) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*ReviewsResponse) ProtoMessage() {}

func (x *ReviewsResponse) ProtoReflect() protoreflect.Message {
	mi := &file_hotel_proto_msgTypes[16]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}


func (*ReviewsResponse) Descriptor() ([]byte, []int) {
	return file_hotel_proto_rawDescGZIP(), []int{16}
}

func (x *ReviewsResponse) GetReviews() []*Review {
	if x != nil {
		return x.Reviews
	}
	return nil
}

func (x *ReviewsResponse) GetPage() int32 {
	if x != nil {
		return x.Page
	}
	return 0
}

func (x *ReviewsResponse) GetPageSize() int32 {
	if x != nil {
		return x.PageSize
	}
	return 0
}

func (x *ReviewsResponse) GetTotal() int32 {
	if x != nil {
		return x.Total
	}
	return 0
}

type AvailabilityResponse struct {
	state          protoimpl.MessageState `protogen:"open.v1"`
	Availabilities []*Availability        `protobuf:"bytes,1,rep,name=availabilities,proto3" json:"availabilities,omitempty"`
	unknownFields  protoimpl.UnknownFields
	sizeCache      protoimpl.SizeCache
}

func (x *AvailabilityResponse) Reset() {
	*x = AvailabilityResponse{}
	mi := &file_hotel_proto_msgTypes[17]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *AvailabilityResponse) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*AvailabilityResponse) ProtoMessage() {}

func (x *AvailabilityResponse) ProtoReflect() protoreflect.Message {
	mi := &file_hotel_proto_msgTypes[17]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}


func (*AvailabilityResponse) Descriptor() ([]byte, []int) {
	return file_hotel_proto_rawDescGZIP(), []int{17}
}

func (x *AvailabilityResponse) GetAvailabilities() []*Availability {
	if x != nil {
		return x.Availabilities
	}
	return nil
}

type PopularHotelsResponse struct {
	state         protoimpl.MessageState `protogen:"open.v1"`
	Hotels        []*Hotel               `protobuf:"bytes,1,rep,name=hotels,proto3" json:"hotels,omitempty"`
	unknownFields protoimpl.UnknownFields
	sizeCache     protoimpl.SizeCache
}

func (x *PopularHotelsResponse) Reset() {
	*x = PopularHotelsResponse{}
	mi := &file_hotel_proto_msgTypes[18]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *PopularHotelsResponse) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*PopularHotelsResponse) ProtoMessage() {}

func (x *PopularHotelsResponse) ProtoReflect() protoreflect.Message {
	mi := &file_hotel_proto_msgTypes[18]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}


func (*PopularHotelsResponse) Descriptor() ([]byte, []int) {
	return file_hotel_proto_rawDescGZIP(), []int{18}
}

func (x *PopularHotelsResponse) GetHotels() []*Hotel {
	if x != nil {
		return x.Hotels
	}
	return nil
}

type SubmitReviewRequest struct {
	state protoimpl.MessageState `protogen:"open.v1"`


	HotelId           string `protobuf:"bytes,1,opt,name=hotel_id,json=hotelId,proto3" json:"hotel_id,omitempty"`
	Anonymous         bool   `protobuf:"varint,2,opt,name=anonymous,proto3" json:"anonymous,omitempty"`
	RatingCleanliness int32  `protobuf:"varint,3,opt,name=rating_cleanliness,json=ratingCleanliness,proto3" json:"rating_cleanliness,omitempty"`
	RatingComfort     int32  `protobuf:"varint,4,opt,name=rating_comfort,json=ratingComfort,proto3" json:"rating_comfort,omitempty"`
	RatingLocation    int32  `protobuf:"varint,5,opt,name=rating_location,json=ratingLocation,proto3" json:"rating_location,omitempty"`
	RatingService     int32  `protobuf:"varint,6,opt,name=rating_service,json=ratingService,proto3" json:"rating_service,omitempty"`
	Comment           string `protobuf:"bytes,7,opt,name=comment,proto3" json:"comment,omitempty"`


	OrderId       string `protobuf:"bytes,8,opt,name=order_id,json=orderId,proto3" json:"order_id,omitempty"`
	OrderItemId   string `protobuf:"bytes,9,opt,name=order_item_id,json=orderItemId,proto3" json:"order_item_id,omitempty"`
	unknownFields protoimpl.UnknownFields
	sizeCache     protoimpl.SizeCache
}

func (x *SubmitReviewRequest) Reset() {
	*x = SubmitReviewRequest{}
	mi := &file_hotel_proto_msgTypes[19]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *SubmitReviewRequest) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*SubmitReviewRequest) ProtoMessage() {}

func (x *SubmitReviewRequest) ProtoReflect() protoreflect.Message {
	mi := &file_hotel_proto_msgTypes[19]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}


func (*SubmitReviewRequest) Descriptor() ([]byte, []int) {
	return file_hotel_proto_rawDescGZIP(), []int{19}
}

func (x *SubmitReviewRequest) GetHotelId() string {
	if x != nil {
		return x.HotelId
	}
	return ""
}

func (x *SubmitReviewRequest) GetAnonymous() bool {
	if x != nil {
		return x.Anonymous
	}
	return false
}

func (x *SubmitReviewRequest) GetRatingCleanliness() int32 {
	if x != nil {
		return x.RatingCleanliness
	}
	return 0
}

func (x *SubmitReviewRequest) GetRatingComfort() int32 {
	if x != nil {
		return x.RatingComfort
	}
	return 0
}

func (x *SubmitReviewRequest) GetRatingLocation() int32 {
	if x != nil {
		return x.RatingLocation
	}
	return 0
}

func (x *SubmitReviewRequest) GetRatingService() int32 {
	if x != nil {
		return x.RatingService
	}
	return 0
}

func (x *SubmitReviewRequest) GetComment() string {
	if x != nil {
		return x.Comment
	}
	return ""
}

func (x *SubmitReviewRequest) GetOrderId() string {
	if x != nil {
		return x.OrderId
	}
	return ""
}

func (x *SubmitReviewRequest) GetOrderItemId() string {
	if x != nil {
		return x.OrderItemId
	}
	return ""
}

var File_hotel_proto protoreflect.FileDescriptor

const file_hotel_proto_rawDesc = "" +
	"\n" +
	"\vhotel.proto\x12\x0ftravelohi.hotel\x1a\fcommon.proto\"\xa3\x02\n" +
	"\x12InsertHotelRequest\x12\x12\n" +
	"\x04name\x18\x01 \x01(\tR\x04name\x12\x12\n" +
	"\x04city\x18\x02 \x01(\tR\x04city\x12\x18\n" +
	"\acountry\x18\x03 \x01(\tR\acountry\x12 \n" +
	"\vdescription\x18\x04 \x01(\tR\vdescription\x12\x1f\n" +
	"\vstar_rating\x18\x05 \x01(\x05R\n" +
	"starRating\x12\x16\n" +
	"\x06images\x18\x06 \x03(\tR\x06images\x12!\n" +
	"\ffacility_ids\x18\a \x03(\tR\vfacilityIds\x12\x1d\n" +
	"\n" +
	"image_data\x18\b \x03(\fR\timageData\x12.\n" +
	"\x13image_content_types\x18\t \x03(\tR\x11imageContentTypes\"(\n" +
	"\fPingResponse\x12\x18\n" +
	"\amessage\x18\x01 \x01(\tR\amessage\"B\n" +
	"\bFacility\x12\x0e\n" +
	"\x02id\x18\x01 \x01(\tR\x02id\x12\x12\n" +
	"\x04name\x18\x02 \x01(\tR\x04name\x12\x12\n" +
	"\x04icon\x18\x03 \x01(\tR\x04icon\"\xba\x03\n" +
	"\x05Hotel\x12\x0e\n" +
	"\x02id\x18\x01 \x01(\tR\x02id\x12\x12\n" +
	"\x04name\x18\x02 \x01(\tR\x04name\x12\x12\n" +
	"\x04city\x18\x03 \x01(\tR\x04city\x12\x18\n" +
	"\acountry\x18\x04 \x01(\tR\acountry\x12 \n" +
	"\vdescription\x18\x05 \x01(\tR\vdescription\x12\x1f\n" +
	"\vstar_rating\x18\x06 \x01(\x05R\n" +
	"starRating\x12\x16\n" +
	"\x06images\x18\a \x03(\tR\x06images\x129\n" +
	"\n" +
	"facilities\x18\b \x03(\v2\x19.travelohi.hotel.FacilityR\n" +
	"facilities\x12'\n" +
	"\x0favg_cleanliness\x18\t \x01(\x01R\x0eavgCleanliness\x12\x1f\n" +
	"\vavg_comfort\x18\n" +
	" \x01(\x01R\n" +
	"avgComfort\x12!\n" +
	"\favg_location\x18\v \x01(\x01R\vavgLocation\x12\x1f\n" +
	"\vavg_service\x18\f \x01(\x01R\n" +
	"avgService\x12!\n" +
	"\freview_count\x18\r \x01(\x05R\vreviewCount\x12\x18\n" +
	"\aaddress\x18\x0e \x01(\tR\aaddress\"\xea\x01\n" +
	"\bRoomType\x12\x0e\n" +
	"\x02id\x18\x01 \x01(\tR\x02id\x12\x19\n" +
	"\bhotel_id\x18\x02 \x01(\tR\ahotelId\x12\x12\n" +
	"\x04name\x18\x03 \x01(\tR\x04name\x12\x1a\n" +
	"\bcapacity\x18\x04 \x01(\x05R\bcapacity\x12\x1d\n" +
	"\n" +
	"base_price\x18\x05 \x01(\x03R\tbasePrice\x12\x1a\n" +
	"\bcurrency\x18\x06 \x01(\tR\bcurrency\x12\x1f\n" +
	"\vtotal_rooms\x18\a \x01(\x05R\n" +
	"totalRooms\x12'\n" +
	"\x0froom_facilities\x18\b \x03(\tR\x0eroomFacilities\"\xbc\x03\n" +
	"\x06Review\x12\x0e\n" +
	"\x02id\x18\x01 \x01(\tR\x02id\x12\x19\n" +
	"\bhotel_id\x18\x02 \x01(\tR\ahotelId\x12\x17\n" +
	"\auser_id\x18\x03 \x01(\tR\x06userId\x12!\n" +
	"\fauthor_label\x18\x04 \x01(\tR\vauthorLabel\x12\x1c\n" +
	"\tanonymous\x18\x05 \x01(\bR\tanonymous\x12-\n" +
	"\x12rating_cleanliness\x18\x06 \x01(\x05R\x11ratingCleanliness\x12%\n" +
	"\x0erating_comfort\x18\a \x01(\x05R\rratingComfort\x12'\n" +
	"\x0frating_location\x18\b \x01(\x05R\x0eratingLocation\x12%\n" +
	"\x0erating_service\x18\t \x01(\x05R\rratingService\x12\x18\n" +
	"\acomment\x18\n" +
	" \x01(\tR\acomment\x12\x1d\n" +
	"\n" +
	"created_at\x18\v \x01(\x03R\tcreatedAt\x12*\n" +
	"\x11author_avatar_url\x18\f \x01(\tR\x0fauthorAvatarUrl\x12\"\n" +
	"\rorder_item_id\x18\r \x01(\tR\vorderItemId\"m\n" +
	"\fAvailability\x12 \n" +
	"\froom_type_id\x18\x01 \x01(\tR\n" +
	"roomTypeId\x12\x12\n" +
	"\x04date\x18\x02 \x01(\tR\x04date\x12'\n" +
	"\x0favailable_count\x18\x03 \x01(\x05R\x0eavailableCount\"\xc4\x01\n" +
	"\rSearchRequest\x12\x12\n" +
	"\x04city\x18\x01 \x01(\tR\x04city\x12\x1b\n" +
	"\tmin_stars\x18\x02 \x01(\x05R\bminStars\x12.\n" +
	"\x04sort\x18\x03 \x01(\x0e2\x1a.travelohi.hotel.HotelSortR\x04sort\x12\x12\n" +
	"\x04page\x18\x04 \x01(\x05R\x04page\x12\x1b\n" +
	"\tpage_size\x18\x05 \x01(\x05R\bpageSize\x12!\n" +
	"\ffacility_ids\x18\x06 \x03(\tR\vfacilityIds\"\x87\x01\n" +
	"\x0eSearchResponse\x12.\n" +
	"\x06hotels\x18\x01 \x03(\v2\x16.travelohi.hotel.HotelR\x06hotels\x12\x12\n" +
	"\x04page\x18\x02 \x01(\x05R\x04page\x12\x1b\n" +
	"\tpage_size\x18\x03 \x01(\x05R\bpageSize\x12\x14\n" +
	"\x05total\x18\x04 \x01(\x05R\x05total\"!\n" +
	"\x0fGetHotelRequest\x12\x0e\n" +
	"\x02id\x18\x01 \x01(\tR\x02id\",\n" +
	"\x0fGetRoomsRequest\x12\x19\n" +
	"\bhotel_id\x18\x01 \x01(\tR\ahotelId\"_\n" +
	"\x11GetReviewsRequest\x12\x19\n" +
	"\bhotel_id\x18\x01 \x01(\tR\ahotelId\x12\x12\n" +
	"\x04page\x18\x02 \x01(\x05R\x04page\x12\x1b\n" +
	"\tpage_size\x18\x03 \x01(\x05R\bpageSize\"W\n" +
	"\x16GetAvailabilityRequest\x12\x19\n" +
	"\bhotel_id\x18\x01 \x01(\tR\ahotelId\x12\x12\n" +
	"\x04from\x18\x02 \x01(\tR\x04from\x12\x0e\n" +
	"\x02to\x18\x03 \x01(\tR\x02to\"/\n" +
	"\x17GetPopularHotelsRequest\x12\x14\n" +
	"\x05limit\x18\x01 \x01(\x05R\x05limit\"S\n" +
	"\x16ListFacilitiesResponse\x129\n" +
	"\n" +
	"facilities\x18\x01 \x03(\v2\x19.travelohi.hotel.FacilityR\n" +
	"facilities\"@\n" +
	"\rRoomsResponse\x12/\n" +
	"\x05rooms\x18\x01 \x03(\v2\x19.travelohi.hotel.RoomTypeR\x05rooms\"\x8b\x01\n" +
	"\x0fReviewsResponse\x121\n" +
	"\areviews\x18\x01 \x03(\v2\x17.travelohi.hotel.ReviewR\areviews\x12\x12\n" +
	"\x04page\x18\x02 \x01(\x05R\x04page\x12\x1b\n" +
	"\tpage_size\x18\x03 \x01(\x05R\bpageSize\x12\x14\n" +
	"\x05total\x18\x04 \x01(\x05R\x05total\"]\n" +
	"\x14AvailabilityResponse\x12E\n" +
	"\x0eavailabilities\x18\x01 \x03(\v2\x1d.travelohi.hotel.AvailabilityR\x0eavailabilities\"G\n" +
	"\x15PopularHotelsResponse\x12.\n" +
	"\x06hotels\x18\x01 \x03(\v2\x16.travelohi.hotel.HotelR\x06hotels\"\xcd\x02\n" +
	"\x13SubmitReviewRequest\x12\x19\n" +
	"\bhotel_id\x18\x01 \x01(\tR\ahotelId\x12\x1c\n" +
	"\tanonymous\x18\x02 \x01(\bR\tanonymous\x12-\n" +
	"\x12rating_cleanliness\x18\x03 \x01(\x05R\x11ratingCleanliness\x12%\n" +
	"\x0erating_comfort\x18\x04 \x01(\x05R\rratingComfort\x12'\n" +
	"\x0frating_location\x18\x05 \x01(\x05R\x0eratingLocation\x12%\n" +
	"\x0erating_service\x18\x06 \x01(\x05R\rratingService\x12\x18\n" +
	"\acomment\x18\a \x01(\tR\acomment\x12\x19\n" +
	"\border_id\x18\b \x01(\tR\aorderId\x12\"\n" +
	"\rorder_item_id\x18\t \x01(\tR\vorderItemId*y\n" +
	"\tHotelSort\x12\x1a\n" +
	"\x16HOTEL_SORT_UNSPECIFIED\x10\x00\x12\x0f\n" +
	"\vRATING_DESC\x10\x01\x12\r\n" +
	"\tPRICE_ASC\x10\x02\x12\x0e\n" +
	"\n" +
	"PRICE_DESC\x10\x03\x12\x0e\n" +
	"\n" +
	"ROOMS_DESC\x10\x04\x12\x10\n" +
	"\fREVIEWS_DESC\x10\x052\xb9\x06\n" +
	"\fHotelService\x12>\n" +
	"\x04Ping\x12\x17.travelohi.common.Empty\x1a\x1d.travelohi.hotel.PingResponse\x12I\n" +
	"\x06Search\x12\x1e.travelohi.hotel.SearchRequest\x1a\x1f.travelohi.hotel.SearchResponse\x12D\n" +
	"\bGetHotel\x12 .travelohi.hotel.GetHotelRequest\x1a\x16.travelohi.hotel.Hotel\x12L\n" +
	"\bGetRooms\x12 .travelohi.hotel.GetRoomsRequest\x1a\x1e.travelohi.hotel.RoomsResponse\x12R\n" +
	"\n" +
	"GetReviews\x12\".travelohi.hotel.GetReviewsRequest\x1a .travelohi.hotel.ReviewsResponse\x12a\n" +
	"\x0fGetAvailability\x12'.travelohi.hotel.GetAvailabilityRequest\x1a%.travelohi.hotel.AvailabilityResponse\x12d\n" +
	"\x10GetPopularHotels\x12(.travelohi.hotel.GetPopularHotelsRequest\x1a&.travelohi.hotel.PopularHotelsResponse\x12R\n" +
	"\x0eListFacilities\x12\x17.travelohi.common.Empty\x1a'.travelohi.hotel.ListFacilitiesResponse\x12M\n" +
	"\fSubmitReview\x12$.travelohi.hotel.SubmitReviewRequest\x1a\x17.travelohi.hotel.Review\x12J\n" +
	"\vInsertHotel\x12#.travelohi.hotel.InsertHotelRequest\x1a\x16.travelohi.hotel.HotelB\"Z github.com/travelohi/proto/hotelb\x06proto3"

var (
	file_hotel_proto_rawDescOnce sync.Once
	file_hotel_proto_rawDescData []byte
)

func file_hotel_proto_rawDescGZIP() []byte {
	file_hotel_proto_rawDescOnce.Do(func() {
		file_hotel_proto_rawDescData = protoimpl.X.CompressGZIP(unsafe.Slice(unsafe.StringData(file_hotel_proto_rawDesc), len(file_hotel_proto_rawDesc)))
	})
	return file_hotel_proto_rawDescData
}

var file_hotel_proto_enumTypes = make([]protoimpl.EnumInfo, 1)
var file_hotel_proto_msgTypes = make([]protoimpl.MessageInfo, 20)
var file_hotel_proto_goTypes = []any{
	(HotelSort)(0),                  
	(*InsertHotelRequest)(nil),      
	(*PingResponse)(nil),            
	(*Facility)(nil),                
	(*Hotel)(nil),                   
	(*RoomType)(nil),                
	(*Review)(nil),                  
	(*Availability)(nil),            
	(*SearchRequest)(nil),           
	(*SearchResponse)(nil),          
	(*GetHotelRequest)(nil),         
	(*GetRoomsRequest)(nil),         
	(*GetReviewsRequest)(nil),       
	(*GetAvailabilityRequest)(nil),  
	(*GetPopularHotelsRequest)(nil), 
	(*ListFacilitiesResponse)(nil),  
	(*RoomsResponse)(nil),           
	(*ReviewsResponse)(nil),         
	(*AvailabilityResponse)(nil),    
	(*PopularHotelsResponse)(nil),   
	(*SubmitReviewRequest)(nil),     
	(*common.Empty)(nil),            
}
var file_hotel_proto_depIdxs = []int32{
	3,  
	0,  
	4,  
	3,  
	5,  
	6,  
	7,  
	4,  
	21, 
	8,  
	10, 
	11, 
	12, 
	13, 
	14, 
	21, 
	20, 
	1,  
	2,  
	9,  
	4,  
	16, 
	17, 
	18, 
	19, 
	15, 
	6,  
	4,  
	18, 
	8,  
	8,  
	8,  
	0,  
}

func init() { file_hotel_proto_init() }
func file_hotel_proto_init() {
	if File_hotel_proto != nil {
		return
	}
	type x struct{}
	out := protoimpl.TypeBuilder{
		File: protoimpl.DescBuilder{
			GoPackagePath: reflect.TypeOf(x{}).PkgPath(),
			RawDescriptor: unsafe.Slice(unsafe.StringData(file_hotel_proto_rawDesc), len(file_hotel_proto_rawDesc)),
			NumEnums:      1,
			NumMessages:   20,
			NumExtensions: 0,
			NumServices:   1,
		},
		GoTypes:           file_hotel_proto_goTypes,
		DependencyIndexes: file_hotel_proto_depIdxs,
		EnumInfos:         file_hotel_proto_enumTypes,
		MessageInfos:      file_hotel_proto_msgTypes,
	}.Build()
	File_hotel_proto = out.File
	file_hotel_proto_goTypes = nil
	file_hotel_proto_depIdxs = nil
}
