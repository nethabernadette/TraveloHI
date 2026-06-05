

package search

import (
	common "github.com/travelohi/services/search/internal/pb/common"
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


type SearchKind int32

const (
	SearchKind_SEARCH_KIND_UNSPECIFIED SearchKind = 0
	SearchKind_ALL                     SearchKind = 1
	SearchKind_FLIGHT                  SearchKind = 2
	SearchKind_HOTEL                   SearchKind = 3
)


var (
	SearchKind_name = map[int32]string{
		0: "SEARCH_KIND_UNSPECIFIED",
		1: "ALL",
		2: "FLIGHT",
		3: "HOTEL",
	}
	SearchKind_value = map[string]int32{
		"SEARCH_KIND_UNSPECIFIED": 0,
		"ALL":                     1,
		"FLIGHT":                  2,
		"HOTEL":                   3,
	}
)

func (x SearchKind) Enum() *SearchKind {
	p := new(SearchKind)
	*p = x
	return p
}

func (x SearchKind) String() string {
	return protoimpl.X.EnumStringOf(x.Descriptor(), protoreflect.EnumNumber(x))
}

func (SearchKind) Descriptor() protoreflect.EnumDescriptor {
	return file_search_proto_enumTypes[0].Descriptor()
}

func (SearchKind) Type() protoreflect.EnumType {
	return &file_search_proto_enumTypes[0]
}

func (x SearchKind) Number() protoreflect.EnumNumber {
	return protoreflect.EnumNumber(x)
}


func (SearchKind) EnumDescriptor() ([]byte, []int) {
	return file_search_proto_rawDescGZIP(), []int{0}
}

type PingResponse struct {
	state         protoimpl.MessageState `protogen:"open.v1"`
	Message       string                 `protobuf:"bytes,1,opt,name=message,proto3" json:"message,omitempty"`
	unknownFields protoimpl.UnknownFields
	sizeCache     protoimpl.SizeCache
}

func (x *PingResponse) Reset() {
	*x = PingResponse{}
	mi := &file_search_proto_msgTypes[0]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *PingResponse) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*PingResponse) ProtoMessage() {}

func (x *PingResponse) ProtoReflect() protoreflect.Message {
	mi := &file_search_proto_msgTypes[0]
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
	return file_search_proto_rawDescGZIP(), []int{0}
}

func (x *PingResponse) GetMessage() string {
	if x != nil {
		return x.Message
	}
	return ""
}

type FlightHit struct {
	state           protoimpl.MessageState `protogen:"open.v1"`
	Id              string                 `protobuf:"bytes,1,opt,name=id,proto3" json:"id,omitempty"`
	AirlineCode     string                 `protobuf:"bytes,2,opt,name=airline_code,json=airlineCode,proto3" json:"airline_code,omitempty"`
	FlightNumber    string                 `protobuf:"bytes,3,opt,name=flight_number,json=flightNumber,proto3" json:"flight_number,omitempty"`
	OriginCode      string                 `protobuf:"bytes,4,opt,name=origin_code,json=originCode,proto3" json:"origin_code,omitempty"`
	DestinationCode string                 `protobuf:"bytes,5,opt,name=destination_code,json=destinationCode,proto3" json:"destination_code,omitempty"`
	DepartureAt     int64                  `protobuf:"varint,6,opt,name=departure_at,json=departureAt,proto3" json:"departure_at,omitempty"` 
	BasePrice       int64                  `protobuf:"varint,7,opt,name=base_price,json=basePrice,proto3" json:"base_price,omitempty"`
	Currency        string                 `protobuf:"bytes,8,opt,name=currency,proto3" json:"currency,omitempty"`
	TransitCount    int32                  `protobuf:"varint,9,opt,name=transit_count,json=transitCount,proto3" json:"transit_count,omitempty"`
	unknownFields   protoimpl.UnknownFields
	sizeCache       protoimpl.SizeCache
}

func (x *FlightHit) Reset() {
	*x = FlightHit{}
	mi := &file_search_proto_msgTypes[1]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *FlightHit) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*FlightHit) ProtoMessage() {}

func (x *FlightHit) ProtoReflect() protoreflect.Message {
	mi := &file_search_proto_msgTypes[1]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}


func (*FlightHit) Descriptor() ([]byte, []int) {
	return file_search_proto_rawDescGZIP(), []int{1}
}

func (x *FlightHit) GetId() string {
	if x != nil {
		return x.Id
	}
	return ""
}

func (x *FlightHit) GetAirlineCode() string {
	if x != nil {
		return x.AirlineCode
	}
	return ""
}

func (x *FlightHit) GetFlightNumber() string {
	if x != nil {
		return x.FlightNumber
	}
	return ""
}

func (x *FlightHit) GetOriginCode() string {
	if x != nil {
		return x.OriginCode
	}
	return ""
}

func (x *FlightHit) GetDestinationCode() string {
	if x != nil {
		return x.DestinationCode
	}
	return ""
}

func (x *FlightHit) GetDepartureAt() int64 {
	if x != nil {
		return x.DepartureAt
	}
	return 0
}

func (x *FlightHit) GetBasePrice() int64 {
	if x != nil {
		return x.BasePrice
	}
	return 0
}

func (x *FlightHit) GetCurrency() string {
	if x != nil {
		return x.Currency
	}
	return ""
}

func (x *FlightHit) GetTransitCount() int32 {
	if x != nil {
		return x.TransitCount
	}
	return 0
}

type HotelHit struct {
	state         protoimpl.MessageState `protogen:"open.v1"`
	Id            string                 `protobuf:"bytes,1,opt,name=id,proto3" json:"id,omitempty"`
	Name          string                 `protobuf:"bytes,2,opt,name=name,proto3" json:"name,omitempty"`
	City          string                 `protobuf:"bytes,3,opt,name=city,proto3" json:"city,omitempty"`
	Country       string                 `protobuf:"bytes,4,opt,name=country,proto3" json:"country,omitempty"`
	StarRating    int32                  `protobuf:"varint,5,opt,name=star_rating,json=starRating,proto3" json:"star_rating,omitempty"`
	MinRoomPrice  int64                  `protobuf:"varint,6,opt,name=min_room_price,json=minRoomPrice,proto3" json:"min_room_price,omitempty"`
	Currency      string                 `protobuf:"bytes,7,opt,name=currency,proto3" json:"currency,omitempty"`
	unknownFields protoimpl.UnknownFields
	sizeCache     protoimpl.SizeCache
}

func (x *HotelHit) Reset() {
	*x = HotelHit{}
	mi := &file_search_proto_msgTypes[2]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *HotelHit) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*HotelHit) ProtoMessage() {}

func (x *HotelHit) ProtoReflect() protoreflect.Message {
	mi := &file_search_proto_msgTypes[2]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}


func (*HotelHit) Descriptor() ([]byte, []int) {
	return file_search_proto_rawDescGZIP(), []int{2}
}

func (x *HotelHit) GetId() string {
	if x != nil {
		return x.Id
	}
	return ""
}

func (x *HotelHit) GetName() string {
	if x != nil {
		return x.Name
	}
	return ""
}

func (x *HotelHit) GetCity() string {
	if x != nil {
		return x.City
	}
	return ""
}

func (x *HotelHit) GetCountry() string {
	if x != nil {
		return x.Country
	}
	return ""
}

func (x *HotelHit) GetStarRating() int32 {
	if x != nil {
		return x.StarRating
	}
	return 0
}

func (x *HotelHit) GetMinRoomPrice() int64 {
	if x != nil {
		return x.MinRoomPrice
	}
	return 0
}

func (x *HotelHit) GetCurrency() string {
	if x != nil {
		return x.Currency
	}
	return ""
}

type SearchRequest struct {
	state         protoimpl.MessageState `protogen:"open.v1"`
	Query         string                 `protobuf:"bytes,1,opt,name=query,proto3" json:"query,omitempty"` 
	Kind          SearchKind             `protobuf:"varint,2,opt,name=kind,proto3,enum=travelohi.search.SearchKind" json:"kind,omitempty"`
	PageSize      int32                  `protobuf:"varint,3,opt,name=page_size,json=pageSize,proto3" json:"page_size,omitempty"` 
	unknownFields protoimpl.UnknownFields
	sizeCache     protoimpl.SizeCache
}

func (x *SearchRequest) Reset() {
	*x = SearchRequest{}
	mi := &file_search_proto_msgTypes[3]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *SearchRequest) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*SearchRequest) ProtoMessage() {}

func (x *SearchRequest) ProtoReflect() protoreflect.Message {
	mi := &file_search_proto_msgTypes[3]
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
	return file_search_proto_rawDescGZIP(), []int{3}
}

func (x *SearchRequest) GetQuery() string {
	if x != nil {
		return x.Query
	}
	return ""
}

func (x *SearchRequest) GetKind() SearchKind {
	if x != nil {
		return x.Kind
	}
	return SearchKind_SEARCH_KIND_UNSPECIFIED
}

func (x *SearchRequest) GetPageSize() int32 {
	if x != nil {
		return x.PageSize
	}
	return 0
}

type SearchResponse struct {
	state         protoimpl.MessageState `protogen:"open.v1"`
	Flights       []*FlightHit           `protobuf:"bytes,1,rep,name=flights,proto3" json:"flights,omitempty"`
	Hotels        []*HotelHit            `protobuf:"bytes,2,rep,name=hotels,proto3" json:"hotels,omitempty"`
	FlightTotal   int32                  `protobuf:"varint,3,opt,name=flight_total,json=flightTotal,proto3" json:"flight_total,omitempty"`
	HotelTotal    int32                  `protobuf:"varint,4,opt,name=hotel_total,json=hotelTotal,proto3" json:"hotel_total,omitempty"`
	unknownFields protoimpl.UnknownFields
	sizeCache     protoimpl.SizeCache
}

func (x *SearchResponse) Reset() {
	*x = SearchResponse{}
	mi := &file_search_proto_msgTypes[4]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *SearchResponse) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*SearchResponse) ProtoMessage() {}

func (x *SearchResponse) ProtoReflect() protoreflect.Message {
	mi := &file_search_proto_msgTypes[4]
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
	return file_search_proto_rawDescGZIP(), []int{4}
}

func (x *SearchResponse) GetFlights() []*FlightHit {
	if x != nil {
		return x.Flights
	}
	return nil
}

func (x *SearchResponse) GetHotels() []*HotelHit {
	if x != nil {
		return x.Hotels
	}
	return nil
}

func (x *SearchResponse) GetFlightTotal() int32 {
	if x != nil {
		return x.FlightTotal
	}
	return 0
}

func (x *SearchResponse) GetHotelTotal() int32 {
	if x != nil {
		return x.HotelTotal
	}
	return 0
}

type RecordSearchRequest struct {
	state         protoimpl.MessageState `protogen:"open.v1"`
	Query         string                 `protobuf:"bytes,1,opt,name=query,proto3" json:"query,omitempty"`
	Kind          SearchKind             `protobuf:"varint,2,opt,name=kind,proto3,enum=travelohi.search.SearchKind" json:"kind,omitempty"`
	unknownFields protoimpl.UnknownFields
	sizeCache     protoimpl.SizeCache
}

func (x *RecordSearchRequest) Reset() {
	*x = RecordSearchRequest{}
	mi := &file_search_proto_msgTypes[5]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *RecordSearchRequest) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*RecordSearchRequest) ProtoMessage() {}

func (x *RecordSearchRequest) ProtoReflect() protoreflect.Message {
	mi := &file_search_proto_msgTypes[5]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}


func (*RecordSearchRequest) Descriptor() ([]byte, []int) {
	return file_search_proto_rawDescGZIP(), []int{5}
}

func (x *RecordSearchRequest) GetQuery() string {
	if x != nil {
		return x.Query
	}
	return ""
}

func (x *RecordSearchRequest) GetKind() SearchKind {
	if x != nil {
		return x.Kind
	}
	return SearchKind_SEARCH_KIND_UNSPECIFIED
}

type GetPopularSearchesRequest struct {
	state         protoimpl.MessageState `protogen:"open.v1"`
	Limit         int32                  `protobuf:"varint,1,opt,name=limit,proto3" json:"limit,omitempty"`
	unknownFields protoimpl.UnknownFields
	sizeCache     protoimpl.SizeCache
}

func (x *GetPopularSearchesRequest) Reset() {
	*x = GetPopularSearchesRequest{}
	mi := &file_search_proto_msgTypes[6]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *GetPopularSearchesRequest) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*GetPopularSearchesRequest) ProtoMessage() {}

func (x *GetPopularSearchesRequest) ProtoReflect() protoreflect.Message {
	mi := &file_search_proto_msgTypes[6]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}


func (*GetPopularSearchesRequest) Descriptor() ([]byte, []int) {
	return file_search_proto_rawDescGZIP(), []int{6}
}

func (x *GetPopularSearchesRequest) GetLimit() int32 {
	if x != nil {
		return x.Limit
	}
	return 0
}

type PopularTerm struct {
	state         protoimpl.MessageState `protogen:"open.v1"`
	Query         string                 `protobuf:"bytes,1,opt,name=query,proto3" json:"query,omitempty"`
	Count         int32                  `protobuf:"varint,2,opt,name=count,proto3" json:"count,omitempty"`
	unknownFields protoimpl.UnknownFields
	sizeCache     protoimpl.SizeCache
}

func (x *PopularTerm) Reset() {
	*x = PopularTerm{}
	mi := &file_search_proto_msgTypes[7]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *PopularTerm) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*PopularTerm) ProtoMessage() {}

func (x *PopularTerm) ProtoReflect() protoreflect.Message {
	mi := &file_search_proto_msgTypes[7]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}


func (*PopularTerm) Descriptor() ([]byte, []int) {
	return file_search_proto_rawDescGZIP(), []int{7}
}

func (x *PopularTerm) GetQuery() string {
	if x != nil {
		return x.Query
	}
	return ""
}

func (x *PopularTerm) GetCount() int32 {
	if x != nil {
		return x.Count
	}
	return 0
}

type PopularSearchesResponse struct {
	state         protoimpl.MessageState `protogen:"open.v1"`
	Terms         []*PopularTerm         `protobuf:"bytes,1,rep,name=terms,proto3" json:"terms,omitempty"`
	unknownFields protoimpl.UnknownFields
	sizeCache     protoimpl.SizeCache
}

func (x *PopularSearchesResponse) Reset() {
	*x = PopularSearchesResponse{}
	mi := &file_search_proto_msgTypes[8]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *PopularSearchesResponse) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*PopularSearchesResponse) ProtoMessage() {}

func (x *PopularSearchesResponse) ProtoReflect() protoreflect.Message {
	mi := &file_search_proto_msgTypes[8]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}


func (*PopularSearchesResponse) Descriptor() ([]byte, []int) {
	return file_search_proto_rawDescGZIP(), []int{8}
}

func (x *PopularSearchesResponse) GetTerms() []*PopularTerm {
	if x != nil {
		return x.Terms
	}
	return nil
}

type GetUserHistoryRequest struct {
	state         protoimpl.MessageState `protogen:"open.v1"`
	Limit         int32                  `protobuf:"varint,1,opt,name=limit,proto3" json:"limit,omitempty"`
	unknownFields protoimpl.UnknownFields
	sizeCache     protoimpl.SizeCache
}

func (x *GetUserHistoryRequest) Reset() {
	*x = GetUserHistoryRequest{}
	mi := &file_search_proto_msgTypes[9]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *GetUserHistoryRequest) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*GetUserHistoryRequest) ProtoMessage() {}

func (x *GetUserHistoryRequest) ProtoReflect() protoreflect.Message {
	mi := &file_search_proto_msgTypes[9]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}


func (*GetUserHistoryRequest) Descriptor() ([]byte, []int) {
	return file_search_proto_rawDescGZIP(), []int{9}
}

func (x *GetUserHistoryRequest) GetLimit() int32 {
	if x != nil {
		return x.Limit
	}
	return 0
}

type UserHistoryEntry struct {
	state         protoimpl.MessageState `protogen:"open.v1"`
	Query         string                 `protobuf:"bytes,1,opt,name=query,proto3" json:"query,omitempty"`
	Kind          SearchKind             `protobuf:"varint,2,opt,name=kind,proto3,enum=travelohi.search.SearchKind" json:"kind,omitempty"`
	CreatedAt     int64                  `protobuf:"varint,3,opt,name=created_at,json=createdAt,proto3" json:"created_at,omitempty"`
	unknownFields protoimpl.UnknownFields
	sizeCache     protoimpl.SizeCache
}

func (x *UserHistoryEntry) Reset() {
	*x = UserHistoryEntry{}
	mi := &file_search_proto_msgTypes[10]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *UserHistoryEntry) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*UserHistoryEntry) ProtoMessage() {}

func (x *UserHistoryEntry) ProtoReflect() protoreflect.Message {
	mi := &file_search_proto_msgTypes[10]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}


func (*UserHistoryEntry) Descriptor() ([]byte, []int) {
	return file_search_proto_rawDescGZIP(), []int{10}
}

func (x *UserHistoryEntry) GetQuery() string {
	if x != nil {
		return x.Query
	}
	return ""
}

func (x *UserHistoryEntry) GetKind() SearchKind {
	if x != nil {
		return x.Kind
	}
	return SearchKind_SEARCH_KIND_UNSPECIFIED
}

func (x *UserHistoryEntry) GetCreatedAt() int64 {
	if x != nil {
		return x.CreatedAt
	}
	return 0
}

type UserHistoryResponse struct {
	state         protoimpl.MessageState `protogen:"open.v1"`
	Entries       []*UserHistoryEntry    `protobuf:"bytes,1,rep,name=entries,proto3" json:"entries,omitempty"`
	unknownFields protoimpl.UnknownFields
	sizeCache     protoimpl.SizeCache
}

func (x *UserHistoryResponse) Reset() {
	*x = UserHistoryResponse{}
	mi := &file_search_proto_msgTypes[11]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *UserHistoryResponse) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*UserHistoryResponse) ProtoMessage() {}

func (x *UserHistoryResponse) ProtoReflect() protoreflect.Message {
	mi := &file_search_proto_msgTypes[11]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}


func (*UserHistoryResponse) Descriptor() ([]byte, []int) {
	return file_search_proto_rawDescGZIP(), []int{11}
}

func (x *UserHistoryResponse) GetEntries() []*UserHistoryEntry {
	if x != nil {
		return x.Entries
	}
	return nil
}

var File_search_proto protoreflect.FileDescriptor

const file_search_proto_rawDesc = "" +
	"\n" +
	"\fsearch.proto\x12\x10travelohi.search\x1a\fcommon.proto\"(\n" +
	"\fPingResponse\x12\x18\n" +
	"\amessage\x18\x01 \x01(\tR\amessage\"\xb2\x02\n" +
	"\tFlightHit\x12\x0e\n" +
	"\x02id\x18\x01 \x01(\tR\x02id\x12!\n" +
	"\fairline_code\x18\x02 \x01(\tR\vairlineCode\x12#\n" +
	"\rflight_number\x18\x03 \x01(\tR\fflightNumber\x12\x1f\n" +
	"\vorigin_code\x18\x04 \x01(\tR\n" +
	"originCode\x12)\n" +
	"\x10destination_code\x18\x05 \x01(\tR\x0fdestinationCode\x12!\n" +
	"\fdeparture_at\x18\x06 \x01(\x03R\vdepartureAt\x12\x1d\n" +
	"\n" +
	"base_price\x18\a \x01(\x03R\tbasePrice\x12\x1a\n" +
	"\bcurrency\x18\b \x01(\tR\bcurrency\x12#\n" +
	"\rtransit_count\x18\t \x01(\x05R\ftransitCount\"\xbf\x01\n" +
	"\bHotelHit\x12\x0e\n" +
	"\x02id\x18\x01 \x01(\tR\x02id\x12\x12\n" +
	"\x04name\x18\x02 \x01(\tR\x04name\x12\x12\n" +
	"\x04city\x18\x03 \x01(\tR\x04city\x12\x18\n" +
	"\acountry\x18\x04 \x01(\tR\acountry\x12\x1f\n" +
	"\vstar_rating\x18\x05 \x01(\x05R\n" +
	"starRating\x12$\n" +
	"\x0emin_room_price\x18\x06 \x01(\x03R\fminRoomPrice\x12\x1a\n" +
	"\bcurrency\x18\a \x01(\tR\bcurrency\"t\n" +
	"\rSearchRequest\x12\x14\n" +
	"\x05query\x18\x01 \x01(\tR\x05query\x120\n" +
	"\x04kind\x18\x02 \x01(\x0e2\x1c.travelohi.search.SearchKindR\x04kind\x12\x1b\n" +
	"\tpage_size\x18\x03 \x01(\x05R\bpageSize\"\xbf\x01\n" +
	"\x0eSearchResponse\x125\n" +
	"\aflights\x18\x01 \x03(\v2\x1b.travelohi.search.FlightHitR\aflights\x122\n" +
	"\x06hotels\x18\x02 \x03(\v2\x1a.travelohi.search.HotelHitR\x06hotels\x12!\n" +
	"\fflight_total\x18\x03 \x01(\x05R\vflightTotal\x12\x1f\n" +
	"\vhotel_total\x18\x04 \x01(\x05R\n" +
	"hotelTotal\"]\n" +
	"\x13RecordSearchRequest\x12\x14\n" +
	"\x05query\x18\x01 \x01(\tR\x05query\x120\n" +
	"\x04kind\x18\x02 \x01(\x0e2\x1c.travelohi.search.SearchKindR\x04kind\"1\n" +
	"\x19GetPopularSearchesRequest\x12\x14\n" +
	"\x05limit\x18\x01 \x01(\x05R\x05limit\"9\n" +
	"\vPopularTerm\x12\x14\n" +
	"\x05query\x18\x01 \x01(\tR\x05query\x12\x14\n" +
	"\x05count\x18\x02 \x01(\x05R\x05count\"N\n" +
	"\x17PopularSearchesResponse\x123\n" +
	"\x05terms\x18\x01 \x03(\v2\x1d.travelohi.search.PopularTermR\x05terms\"-\n" +
	"\x15GetUserHistoryRequest\x12\x14\n" +
	"\x05limit\x18\x01 \x01(\x05R\x05limit\"y\n" +
	"\x10UserHistoryEntry\x12\x14\n" +
	"\x05query\x18\x01 \x01(\tR\x05query\x120\n" +
	"\x04kind\x18\x02 \x01(\x0e2\x1c.travelohi.search.SearchKindR\x04kind\x12\x1d\n" +
	"\n" +
	"created_at\x18\x03 \x01(\x03R\tcreatedAt\"S\n" +
	"\x13UserHistoryResponse\x12<\n" +
	"\aentries\x18\x01 \x03(\v2\".travelohi.search.UserHistoryEntryR\aentries*I\n" +
	"\n" +
	"SearchKind\x12\x1b\n" +
	"\x17SEARCH_KIND_UNSPECIFIED\x10\x00\x12\a\n" +
	"\x03ALL\x10\x01\x12\n" +
	"\n" +
	"\x06FLIGHT\x10\x02\x12\t\n" +
	"\x05HOTEL\x10\x032\xbd\x03\n" +
	"\rSearchService\x12?\n" +
	"\x04Ping\x12\x17.travelohi.common.Empty\x1a\x1e.travelohi.search.PingResponse\x12K\n" +
	"\x06Search\x12\x1f.travelohi.search.SearchRequest\x1a .travelohi.search.SearchResponse\x12N\n" +
	"\fRecordSearch\x12%.travelohi.search.RecordSearchRequest\x1a\x17.travelohi.common.Empty\x12l\n" +
	"\x12GetPopularSearches\x12+.travelohi.search.GetPopularSearchesRequest\x1a).travelohi.search.PopularSearchesResponse\x12`\n" +
	"\x0eGetUserHistory\x12'.travelohi.search.GetUserHistoryRequest\x1a%.travelohi.search.UserHistoryResponseB#Z!github.com/travelohi/proto/searchb\x06proto3"

var (
	file_search_proto_rawDescOnce sync.Once
	file_search_proto_rawDescData []byte
)

func file_search_proto_rawDescGZIP() []byte {
	file_search_proto_rawDescOnce.Do(func() {
		file_search_proto_rawDescData = protoimpl.X.CompressGZIP(unsafe.Slice(unsafe.StringData(file_search_proto_rawDesc), len(file_search_proto_rawDesc)))
	})
	return file_search_proto_rawDescData
}

var file_search_proto_enumTypes = make([]protoimpl.EnumInfo, 1)
var file_search_proto_msgTypes = make([]protoimpl.MessageInfo, 12)
var file_search_proto_goTypes = []any{
	(SearchKind)(0),                   
	(*PingResponse)(nil),              
	(*FlightHit)(nil),                 
	(*HotelHit)(nil),                  
	(*SearchRequest)(nil),             
	(*SearchResponse)(nil),            
	(*RecordSearchRequest)(nil),       
	(*GetPopularSearchesRequest)(nil), 
	(*PopularTerm)(nil),               
	(*PopularSearchesResponse)(nil),   
	(*GetUserHistoryRequest)(nil),     
	(*UserHistoryEntry)(nil),          
	(*UserHistoryResponse)(nil),       
	(*common.Empty)(nil),              
}
var file_search_proto_depIdxs = []int32{
	0,  
	2,  
	3,  
	0,  
	8,  
	0,  
	11, 
	13, 
	4,  
	6,  
	7,  
	10, 
	1,  
	5,  
	13, 
	9,  
	12, 
	12, 
	7,  
	7,  
	7,  
	0,  
}

func init() { file_search_proto_init() }
func file_search_proto_init() {
	if File_search_proto != nil {
		return
	}
	type x struct{}
	out := protoimpl.TypeBuilder{
		File: protoimpl.DescBuilder{
			GoPackagePath: reflect.TypeOf(x{}).PkgPath(),
			RawDescriptor: unsafe.Slice(unsafe.StringData(file_search_proto_rawDesc), len(file_search_proto_rawDesc)),
			NumEnums:      1,
			NumMessages:   12,
			NumExtensions: 0,
			NumServices:   1,
		},
		GoTypes:           file_search_proto_goTypes,
		DependencyIndexes: file_search_proto_depIdxs,
		EnumInfos:         file_search_proto_enumTypes,
		MessageInfos:      file_search_proto_msgTypes,
	}.Build()
	File_search_proto = out.File
	file_search_proto_goTypes = nil
	file_search_proto_depIdxs = nil
}
