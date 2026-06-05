

package flight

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

type SeatClass int32

const (
	SeatClass_SEAT_CLASS_UNSPECIFIED SeatClass = 0
	SeatClass_ECONOMY                SeatClass = 1
	SeatClass_BUSINESS               SeatClass = 2
	SeatClass_FIRST                  SeatClass = 3
)


var (
	SeatClass_name = map[int32]string{
		0: "SEAT_CLASS_UNSPECIFIED",
		1: "ECONOMY",
		2: "BUSINESS",
		3: "FIRST",
	}
	SeatClass_value = map[string]int32{
		"SEAT_CLASS_UNSPECIFIED": 0,
		"ECONOMY":                1,
		"BUSINESS":               2,
		"FIRST":                  3,
	}
)

func (x SeatClass) Enum() *SeatClass {
	p := new(SeatClass)
	*p = x
	return p
}

func (x SeatClass) String() string {
	return protoimpl.X.EnumStringOf(x.Descriptor(), protoreflect.EnumNumber(x))
}

func (SeatClass) Descriptor() protoreflect.EnumDescriptor {
	return file_flight_proto_enumTypes[0].Descriptor()
}

func (SeatClass) Type() protoreflect.EnumType {
	return &file_flight_proto_enumTypes[0]
}

func (x SeatClass) Number() protoreflect.EnumNumber {
	return protoreflect.EnumNumber(x)
}


func (SeatClass) EnumDescriptor() ([]byte, []int) {
	return file_flight_proto_rawDescGZIP(), []int{0}
}

type FlightSort int32

const (
	FlightSort_FLIGHT_SORT_UNSPECIFIED FlightSort = 0
	FlightSort_PRICE_ASC               FlightSort = 1
	FlightSort_PRICE_DESC              FlightSort = 2
	FlightSort_DURATION_ASC            FlightSort = 3
	FlightSort_DURATION_DESC           FlightSort = 4
	FlightSort_TRANSITS_ASC            FlightSort = 5
	FlightSort_DEPART_ASC              FlightSort = 6
)


var (
	FlightSort_name = map[int32]string{
		0: "FLIGHT_SORT_UNSPECIFIED",
		1: "PRICE_ASC",
		2: "PRICE_DESC",
		3: "DURATION_ASC",
		4: "DURATION_DESC",
		5: "TRANSITS_ASC",
		6: "DEPART_ASC",
	}
	FlightSort_value = map[string]int32{
		"FLIGHT_SORT_UNSPECIFIED": 0,
		"PRICE_ASC":               1,
		"PRICE_DESC":              2,
		"DURATION_ASC":            3,
		"DURATION_DESC":           4,
		"TRANSITS_ASC":            5,
		"DEPART_ASC":              6,
	}
)

func (x FlightSort) Enum() *FlightSort {
	p := new(FlightSort)
	*p = x
	return p
}

func (x FlightSort) String() string {
	return protoimpl.X.EnumStringOf(x.Descriptor(), protoreflect.EnumNumber(x))
}

func (FlightSort) Descriptor() protoreflect.EnumDescriptor {
	return file_flight_proto_enumTypes[1].Descriptor()
}

func (FlightSort) Type() protoreflect.EnumType {
	return &file_flight_proto_enumTypes[1]
}

func (x FlightSort) Number() protoreflect.EnumNumber {
	return protoreflect.EnumNumber(x)
}


func (FlightSort) EnumDescriptor() ([]byte, []int) {
	return file_flight_proto_rawDescGZIP(), []int{1}
}

type InsertAirlineRequest struct {
	state protoimpl.MessageState `protogen:"open.v1"`
	Code  string                 `protobuf:"bytes,1,opt,name=code,proto3" json:"code,omitempty"` 
	Name  string                 `protobuf:"bytes,2,opt,name=name,proto3" json:"name,omitempty"`
	
	LogoUrl string `protobuf:"bytes,3,opt,name=logo_url,json=logoUrl,proto3" json:"logo_url,omitempty"`
	
	
	LogoData        []byte `protobuf:"bytes,4,opt,name=logo_data,json=logoData,proto3" json:"logo_data,omitempty"`
	LogoContentType string `protobuf:"bytes,5,opt,name=logo_content_type,json=logoContentType,proto3" json:"logo_content_type,omitempty"`
	unknownFields   protoimpl.UnknownFields
	sizeCache       protoimpl.SizeCache
}

func (x *InsertAirlineRequest) Reset() {
	*x = InsertAirlineRequest{}
	mi := &file_flight_proto_msgTypes[0]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *InsertAirlineRequest) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*InsertAirlineRequest) ProtoMessage() {}

func (x *InsertAirlineRequest) ProtoReflect() protoreflect.Message {
	mi := &file_flight_proto_msgTypes[0]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}


func (*InsertAirlineRequest) Descriptor() ([]byte, []int) {
	return file_flight_proto_rawDescGZIP(), []int{0}
}

func (x *InsertAirlineRequest) GetCode() string {
	if x != nil {
		return x.Code
	}
	return ""
}

func (x *InsertAirlineRequest) GetName() string {
	if x != nil {
		return x.Name
	}
	return ""
}

func (x *InsertAirlineRequest) GetLogoUrl() string {
	if x != nil {
		return x.LogoUrl
	}
	return ""
}

func (x *InsertAirlineRequest) GetLogoData() []byte {
	if x != nil {
		return x.LogoData
	}
	return nil
}

func (x *InsertAirlineRequest) GetLogoContentType() string {
	if x != nil {
		return x.LogoContentType
	}
	return ""
}

type PingResponse struct {
	state         protoimpl.MessageState `protogen:"open.v1"`
	Message       string                 `protobuf:"bytes,1,opt,name=message,proto3" json:"message,omitempty"`
	unknownFields protoimpl.UnknownFields
	sizeCache     protoimpl.SizeCache
}

func (x *PingResponse) Reset() {
	*x = PingResponse{}
	mi := &file_flight_proto_msgTypes[1]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *PingResponse) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*PingResponse) ProtoMessage() {}

func (x *PingResponse) ProtoReflect() protoreflect.Message {
	mi := &file_flight_proto_msgTypes[1]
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
	return file_flight_proto_rawDescGZIP(), []int{1}
}

func (x *PingResponse) GetMessage() string {
	if x != nil {
		return x.Message
	}
	return ""
}

type Airline struct {
	state         protoimpl.MessageState `protogen:"open.v1"`
	Id            string                 `protobuf:"bytes,1,opt,name=id,proto3" json:"id,omitempty"`
	Code          string                 `protobuf:"bytes,2,opt,name=code,proto3" json:"code,omitempty"` 
	Name          string                 `protobuf:"bytes,3,opt,name=name,proto3" json:"name,omitempty"`
	LogoUrl       string                 `protobuf:"bytes,4,opt,name=logo_url,json=logoUrl,proto3" json:"logo_url,omitempty"`
	unknownFields protoimpl.UnknownFields
	sizeCache     protoimpl.SizeCache
}

func (x *Airline) Reset() {
	*x = Airline{}
	mi := &file_flight_proto_msgTypes[2]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *Airline) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*Airline) ProtoMessage() {}

func (x *Airline) ProtoReflect() protoreflect.Message {
	mi := &file_flight_proto_msgTypes[2]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}


func (*Airline) Descriptor() ([]byte, []int) {
	return file_flight_proto_rawDescGZIP(), []int{2}
}

func (x *Airline) GetId() string {
	if x != nil {
		return x.Id
	}
	return ""
}

func (x *Airline) GetCode() string {
	if x != nil {
		return x.Code
	}
	return ""
}

func (x *Airline) GetName() string {
	if x != nil {
		return x.Name
	}
	return ""
}

func (x *Airline) GetLogoUrl() string {
	if x != nil {
		return x.LogoUrl
	}
	return ""
}

type Airport struct {
	state         protoimpl.MessageState `protogen:"open.v1"`
	Id            string                 `protobuf:"bytes,1,opt,name=id,proto3" json:"id,omitempty"`
	Code          string                 `protobuf:"bytes,2,opt,name=code,proto3" json:"code,omitempty"` 
	Name          string                 `protobuf:"bytes,3,opt,name=name,proto3" json:"name,omitempty"`
	City          string                 `protobuf:"bytes,4,opt,name=city,proto3" json:"city,omitempty"`
	Country       string                 `protobuf:"bytes,5,opt,name=country,proto3" json:"country,omitempty"`
	unknownFields protoimpl.UnknownFields
	sizeCache     protoimpl.SizeCache
}

func (x *Airport) Reset() {
	*x = Airport{}
	mi := &file_flight_proto_msgTypes[3]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *Airport) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*Airport) ProtoMessage() {}

func (x *Airport) ProtoReflect() protoreflect.Message {
	mi := &file_flight_proto_msgTypes[3]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}


func (*Airport) Descriptor() ([]byte, []int) {
	return file_flight_proto_rawDescGZIP(), []int{3}
}

func (x *Airport) GetId() string {
	if x != nil {
		return x.Id
	}
	return ""
}

func (x *Airport) GetCode() string {
	if x != nil {
		return x.Code
	}
	return ""
}

func (x *Airport) GetName() string {
	if x != nil {
		return x.Name
	}
	return ""
}

func (x *Airport) GetCity() string {
	if x != nil {
		return x.City
	}
	return ""
}

func (x *Airport) GetCountry() string {
	if x != nil {
		return x.Country
	}
	return ""
}

type Flight struct {
	state          protoimpl.MessageState `protogen:"open.v1"`
	Id             string                 `protobuf:"bytes,1,opt,name=id,proto3" json:"id,omitempty"`
	Airline        *Airline               `protobuf:"bytes,2,opt,name=airline,proto3" json:"airline,omitempty"`
	FlightNumber   string                 `protobuf:"bytes,3,opt,name=flight_number,json=flightNumber,proto3" json:"flight_number,omitempty"`
	Origin         *Airport               `protobuf:"bytes,4,opt,name=origin,proto3" json:"origin,omitempty"`
	Destination    *Airport               `protobuf:"bytes,5,opt,name=destination,proto3" json:"destination,omitempty"`
	DepartureAt    int64                  `protobuf:"varint,6,opt,name=departure_at,json=departureAt,proto3" json:"departure_at,omitempty"` 
	ArrivalAt      int64                  `protobuf:"varint,7,opt,name=arrival_at,json=arrivalAt,proto3" json:"arrival_at,omitempty"`       
	TransitCount   int32                  `protobuf:"varint,8,opt,name=transit_count,json=transitCount,proto3" json:"transit_count,omitempty"`
	BasePrice      int64                  `protobuf:"varint,9,opt,name=base_price,json=basePrice,proto3" json:"base_price,omitempty"` 
	Currency       string                 `protobuf:"bytes,10,opt,name=currency,proto3" json:"currency,omitempty"`
	TotalSeats     int32                  `protobuf:"varint,11,opt,name=total_seats,json=totalSeats,proto3" json:"total_seats,omitempty"`
	AvailableSeats int32                  `protobuf:"varint,12,opt,name=available_seats,json=availableSeats,proto3" json:"available_seats,omitempty"`
	unknownFields  protoimpl.UnknownFields
	sizeCache      protoimpl.SizeCache
}

func (x *Flight) Reset() {
	*x = Flight{}
	mi := &file_flight_proto_msgTypes[4]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *Flight) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*Flight) ProtoMessage() {}

func (x *Flight) ProtoReflect() protoreflect.Message {
	mi := &file_flight_proto_msgTypes[4]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}


func (*Flight) Descriptor() ([]byte, []int) {
	return file_flight_proto_rawDescGZIP(), []int{4}
}

func (x *Flight) GetId() string {
	if x != nil {
		return x.Id
	}
	return ""
}

func (x *Flight) GetAirline() *Airline {
	if x != nil {
		return x.Airline
	}
	return nil
}

func (x *Flight) GetFlightNumber() string {
	if x != nil {
		return x.FlightNumber
	}
	return ""
}

func (x *Flight) GetOrigin() *Airport {
	if x != nil {
		return x.Origin
	}
	return nil
}

func (x *Flight) GetDestination() *Airport {
	if x != nil {
		return x.Destination
	}
	return nil
}

func (x *Flight) GetDepartureAt() int64 {
	if x != nil {
		return x.DepartureAt
	}
	return 0
}

func (x *Flight) GetArrivalAt() int64 {
	if x != nil {
		return x.ArrivalAt
	}
	return 0
}

func (x *Flight) GetTransitCount() int32 {
	if x != nil {
		return x.TransitCount
	}
	return 0
}

func (x *Flight) GetBasePrice() int64 {
	if x != nil {
		return x.BasePrice
	}
	return 0
}

func (x *Flight) GetCurrency() string {
	if x != nil {
		return x.Currency
	}
	return ""
}

func (x *Flight) GetTotalSeats() int32 {
	if x != nil {
		return x.TotalSeats
	}
	return 0
}

func (x *Flight) GetAvailableSeats() int32 {
	if x != nil {
		return x.AvailableSeats
	}
	return 0
}

type Seat struct {
	state         protoimpl.MessageState `protogen:"open.v1"`
	Id            string                 `protobuf:"bytes,1,opt,name=id,proto3" json:"id,omitempty"`
	FlightId      string                 `protobuf:"bytes,2,opt,name=flight_id,json=flightId,proto3" json:"flight_id,omitempty"`
	Row           int32                  `protobuf:"varint,3,opt,name=row,proto3" json:"row,omitempty"`
	Col           string                 `protobuf:"bytes,4,opt,name=col,proto3" json:"col,omitempty"` 
	Class         SeatClass              `protobuf:"varint,5,opt,name=class,proto3,enum=travelohi.flight.SeatClass" json:"class,omitempty"`
	PriceAddon    int64                  `protobuf:"varint,6,opt,name=price_addon,json=priceAddon,proto3" json:"price_addon,omitempty"` 
	IsTaken       bool                   `protobuf:"varint,7,opt,name=is_taken,json=isTaken,proto3" json:"is_taken,omitempty"`
	unknownFields protoimpl.UnknownFields
	sizeCache     protoimpl.SizeCache
}

func (x *Seat) Reset() {
	*x = Seat{}
	mi := &file_flight_proto_msgTypes[5]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *Seat) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*Seat) ProtoMessage() {}

func (x *Seat) ProtoReflect() protoreflect.Message {
	mi := &file_flight_proto_msgTypes[5]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}


func (*Seat) Descriptor() ([]byte, []int) {
	return file_flight_proto_rawDescGZIP(), []int{5}
}

func (x *Seat) GetId() string {
	if x != nil {
		return x.Id
	}
	return ""
}

func (x *Seat) GetFlightId() string {
	if x != nil {
		return x.FlightId
	}
	return ""
}

func (x *Seat) GetRow() int32 {
	if x != nil {
		return x.Row
	}
	return 0
}

func (x *Seat) GetCol() string {
	if x != nil {
		return x.Col
	}
	return ""
}

func (x *Seat) GetClass() SeatClass {
	if x != nil {
		return x.Class
	}
	return SeatClass_SEAT_CLASS_UNSPECIFIED
}

func (x *Seat) GetPriceAddon() int64 {
	if x != nil {
		return x.PriceAddon
	}
	return 0
}

func (x *Seat) GetIsTaken() bool {
	if x != nil {
		return x.IsTaken
	}
	return false
}

type SeatMap struct {
	state         protoimpl.MessageState `protogen:"open.v1"`
	FlightId      string                 `protobuf:"bytes,1,opt,name=flight_id,json=flightId,proto3" json:"flight_id,omitempty"`
	Rows          int32                  `protobuf:"varint,2,opt,name=rows,proto3" json:"rows,omitempty"`
	Cols          []string               `protobuf:"bytes,3,rep,name=cols,proto3" json:"cols,omitempty"`
	Seats         []*Seat                `protobuf:"bytes,4,rep,name=seats,proto3" json:"seats,omitempty"`
	unknownFields protoimpl.UnknownFields
	sizeCache     protoimpl.SizeCache
}

func (x *SeatMap) Reset() {
	*x = SeatMap{}
	mi := &file_flight_proto_msgTypes[6]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *SeatMap) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*SeatMap) ProtoMessage() {}

func (x *SeatMap) ProtoReflect() protoreflect.Message {
	mi := &file_flight_proto_msgTypes[6]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}


func (*SeatMap) Descriptor() ([]byte, []int) {
	return file_flight_proto_rawDescGZIP(), []int{6}
}

func (x *SeatMap) GetFlightId() string {
	if x != nil {
		return x.FlightId
	}
	return ""
}

func (x *SeatMap) GetRows() int32 {
	if x != nil {
		return x.Rows
	}
	return 0
}

func (x *SeatMap) GetCols() []string {
	if x != nil {
		return x.Cols
	}
	return nil
}

func (x *SeatMap) GetSeats() []*Seat {
	if x != nil {
		return x.Seats
	}
	return nil
}

type LuggageOption struct {
	state         protoimpl.MessageState `protogen:"open.v1"`
	Id            string                 `protobuf:"bytes,1,opt,name=id,proto3" json:"id,omitempty"`
	FlightId      string                 `protobuf:"bytes,2,opt,name=flight_id,json=flightId,proto3" json:"flight_id,omitempty"`
	WeightKg      int32                  `protobuf:"varint,3,opt,name=weight_kg,json=weightKg,proto3" json:"weight_kg,omitempty"`
	Price         int64                  `protobuf:"varint,4,opt,name=price,proto3" json:"price,omitempty"`
	Currency      string                 `protobuf:"bytes,5,opt,name=currency,proto3" json:"currency,omitempty"`
	unknownFields protoimpl.UnknownFields
	sizeCache     protoimpl.SizeCache
}

func (x *LuggageOption) Reset() {
	*x = LuggageOption{}
	mi := &file_flight_proto_msgTypes[7]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *LuggageOption) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*LuggageOption) ProtoMessage() {}

func (x *LuggageOption) ProtoReflect() protoreflect.Message {
	mi := &file_flight_proto_msgTypes[7]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}


func (*LuggageOption) Descriptor() ([]byte, []int) {
	return file_flight_proto_rawDescGZIP(), []int{7}
}

func (x *LuggageOption) GetId() string {
	if x != nil {
		return x.Id
	}
	return ""
}

func (x *LuggageOption) GetFlightId() string {
	if x != nil {
		return x.FlightId
	}
	return ""
}

func (x *LuggageOption) GetWeightKg() int32 {
	if x != nil {
		return x.WeightKg
	}
	return 0
}

func (x *LuggageOption) GetPrice() int64 {
	if x != nil {
		return x.Price
	}
	return 0
}

func (x *LuggageOption) GetCurrency() string {
	if x != nil {
		return x.Currency
	}
	return ""
}

type PopularDestination struct {
	state         protoimpl.MessageState `protogen:"open.v1"`
	Airport       *Airport               `protobuf:"bytes,1,opt,name=airport,proto3" json:"airport,omitempty"`
	Rank          int32                  `protobuf:"varint,2,opt,name=rank,proto3" json:"rank,omitempty"`
	unknownFields protoimpl.UnknownFields
	sizeCache     protoimpl.SizeCache
}

func (x *PopularDestination) Reset() {
	*x = PopularDestination{}
	mi := &file_flight_proto_msgTypes[8]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *PopularDestination) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*PopularDestination) ProtoMessage() {}

func (x *PopularDestination) ProtoReflect() protoreflect.Message {
	mi := &file_flight_proto_msgTypes[8]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}


func (*PopularDestination) Descriptor() ([]byte, []int) {
	return file_flight_proto_rawDescGZIP(), []int{8}
}

func (x *PopularDestination) GetAirport() *Airport {
	if x != nil {
		return x.Airport
	}
	return nil
}

func (x *PopularDestination) GetRank() int32 {
	if x != nil {
		return x.Rank
	}
	return 0
}

type SearchRequest struct {
	state           protoimpl.MessageState `protogen:"open.v1"`
	OriginCode      string                 `protobuf:"bytes,1,opt,name=origin_code,json=originCode,proto3" json:"origin_code,omitempty"`
	DestinationCode string                 `protobuf:"bytes,2,opt,name=destination_code,json=destinationCode,proto3" json:"destination_code,omitempty"`
	DepartureDate   string                 `protobuf:"bytes,3,opt,name=departure_date,json=departureDate,proto3" json:"departure_date,omitempty"` 
	MaxTransits     int32                  `protobuf:"varint,4,opt,name=max_transits,json=maxTransits,proto3" json:"max_transits,omitempty"`      
	MinPrice        int64                  `protobuf:"varint,5,opt,name=min_price,json=minPrice,proto3" json:"min_price,omitempty"`               
	MaxPrice        int64                  `protobuf:"varint,6,opt,name=max_price,json=maxPrice,proto3" json:"max_price,omitempty"`               
	Sort            FlightSort             `protobuf:"varint,7,opt,name=sort,proto3,enum=travelohi.flight.FlightSort" json:"sort,omitempty"`
	Page            int32                  `protobuf:"varint,8,opt,name=page,proto3" json:"page,omitempty"`
	PageSize        int32                  `protobuf:"varint,9,opt,name=page_size,json=pageSize,proto3" json:"page_size,omitempty"`
	unknownFields   protoimpl.UnknownFields
	sizeCache       protoimpl.SizeCache
}

func (x *SearchRequest) Reset() {
	*x = SearchRequest{}
	mi := &file_flight_proto_msgTypes[9]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *SearchRequest) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*SearchRequest) ProtoMessage() {}

func (x *SearchRequest) ProtoReflect() protoreflect.Message {
	mi := &file_flight_proto_msgTypes[9]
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
	return file_flight_proto_rawDescGZIP(), []int{9}
}

func (x *SearchRequest) GetOriginCode() string {
	if x != nil {
		return x.OriginCode
	}
	return ""
}

func (x *SearchRequest) GetDestinationCode() string {
	if x != nil {
		return x.DestinationCode
	}
	return ""
}

func (x *SearchRequest) GetDepartureDate() string {
	if x != nil {
		return x.DepartureDate
	}
	return ""
}

func (x *SearchRequest) GetMaxTransits() int32 {
	if x != nil {
		return x.MaxTransits
	}
	return 0
}

func (x *SearchRequest) GetMinPrice() int64 {
	if x != nil {
		return x.MinPrice
	}
	return 0
}

func (x *SearchRequest) GetMaxPrice() int64 {
	if x != nil {
		return x.MaxPrice
	}
	return 0
}

func (x *SearchRequest) GetSort() FlightSort {
	if x != nil {
		return x.Sort
	}
	return FlightSort_FLIGHT_SORT_UNSPECIFIED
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

type SearchResponse struct {
	state         protoimpl.MessageState `protogen:"open.v1"`
	Flights       []*Flight              `protobuf:"bytes,1,rep,name=flights,proto3" json:"flights,omitempty"`
	Page          int32                  `protobuf:"varint,2,opt,name=page,proto3" json:"page,omitempty"`
	PageSize      int32                  `protobuf:"varint,3,opt,name=page_size,json=pageSize,proto3" json:"page_size,omitempty"`
	Total         int32                  `protobuf:"varint,4,opt,name=total,proto3" json:"total,omitempty"`
	unknownFields protoimpl.UnknownFields
	sizeCache     protoimpl.SizeCache
}

func (x *SearchResponse) Reset() {
	*x = SearchResponse{}
	mi := &file_flight_proto_msgTypes[10]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *SearchResponse) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*SearchResponse) ProtoMessage() {}

func (x *SearchResponse) ProtoReflect() protoreflect.Message {
	mi := &file_flight_proto_msgTypes[10]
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
	return file_flight_proto_rawDescGZIP(), []int{10}
}

func (x *SearchResponse) GetFlights() []*Flight {
	if x != nil {
		return x.Flights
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

type GetFlightRequest struct {
	state         protoimpl.MessageState `protogen:"open.v1"`
	Id            string                 `protobuf:"bytes,1,opt,name=id,proto3" json:"id,omitempty"`
	unknownFields protoimpl.UnknownFields
	sizeCache     protoimpl.SizeCache
}

func (x *GetFlightRequest) Reset() {
	*x = GetFlightRequest{}
	mi := &file_flight_proto_msgTypes[11]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *GetFlightRequest) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*GetFlightRequest) ProtoMessage() {}

func (x *GetFlightRequest) ProtoReflect() protoreflect.Message {
	mi := &file_flight_proto_msgTypes[11]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}


func (*GetFlightRequest) Descriptor() ([]byte, []int) {
	return file_flight_proto_rawDescGZIP(), []int{11}
}

func (x *GetFlightRequest) GetId() string {
	if x != nil {
		return x.Id
	}
	return ""
}

type GetSeatMapRequest struct {
	state         protoimpl.MessageState `protogen:"open.v1"`
	FlightId      string                 `protobuf:"bytes,1,opt,name=flight_id,json=flightId,proto3" json:"flight_id,omitempty"`
	unknownFields protoimpl.UnknownFields
	sizeCache     protoimpl.SizeCache
}

func (x *GetSeatMapRequest) Reset() {
	*x = GetSeatMapRequest{}
	mi := &file_flight_proto_msgTypes[12]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *GetSeatMapRequest) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*GetSeatMapRequest) ProtoMessage() {}

func (x *GetSeatMapRequest) ProtoReflect() protoreflect.Message {
	mi := &file_flight_proto_msgTypes[12]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}


func (*GetSeatMapRequest) Descriptor() ([]byte, []int) {
	return file_flight_proto_rawDescGZIP(), []int{12}
}

func (x *GetSeatMapRequest) GetFlightId() string {
	if x != nil {
		return x.FlightId
	}
	return ""
}

type GetLuggageOptionsRequest struct {
	state         protoimpl.MessageState `protogen:"open.v1"`
	FlightId      string                 `protobuf:"bytes,1,opt,name=flight_id,json=flightId,proto3" json:"flight_id,omitempty"`
	unknownFields protoimpl.UnknownFields
	sizeCache     protoimpl.SizeCache
}

func (x *GetLuggageOptionsRequest) Reset() {
	*x = GetLuggageOptionsRequest{}
	mi := &file_flight_proto_msgTypes[13]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *GetLuggageOptionsRequest) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*GetLuggageOptionsRequest) ProtoMessage() {}

func (x *GetLuggageOptionsRequest) ProtoReflect() protoreflect.Message {
	mi := &file_flight_proto_msgTypes[13]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}


func (*GetLuggageOptionsRequest) Descriptor() ([]byte, []int) {
	return file_flight_proto_rawDescGZIP(), []int{13}
}

func (x *GetLuggageOptionsRequest) GetFlightId() string {
	if x != nil {
		return x.FlightId
	}
	return ""
}

type GetPopularDestinationsRequest struct {
	state         protoimpl.MessageState `protogen:"open.v1"`
	Limit         int32                  `protobuf:"varint,1,opt,name=limit,proto3" json:"limit,omitempty"`
	unknownFields protoimpl.UnknownFields
	sizeCache     protoimpl.SizeCache
}

func (x *GetPopularDestinationsRequest) Reset() {
	*x = GetPopularDestinationsRequest{}
	mi := &file_flight_proto_msgTypes[14]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *GetPopularDestinationsRequest) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*GetPopularDestinationsRequest) ProtoMessage() {}

func (x *GetPopularDestinationsRequest) ProtoReflect() protoreflect.Message {
	mi := &file_flight_proto_msgTypes[14]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}


func (*GetPopularDestinationsRequest) Descriptor() ([]byte, []int) {
	return file_flight_proto_rawDescGZIP(), []int{14}
}

func (x *GetPopularDestinationsRequest) GetLimit() int32 {
	if x != nil {
		return x.Limit
	}
	return 0
}

type ListAirlinesResponse struct {
	state         protoimpl.MessageState `protogen:"open.v1"`
	Airlines      []*Airline             `protobuf:"bytes,1,rep,name=airlines,proto3" json:"airlines,omitempty"`
	unknownFields protoimpl.UnknownFields
	sizeCache     protoimpl.SizeCache
}

func (x *ListAirlinesResponse) Reset() {
	*x = ListAirlinesResponse{}
	mi := &file_flight_proto_msgTypes[15]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *ListAirlinesResponse) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*ListAirlinesResponse) ProtoMessage() {}

func (x *ListAirlinesResponse) ProtoReflect() protoreflect.Message {
	mi := &file_flight_proto_msgTypes[15]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}


func (*ListAirlinesResponse) Descriptor() ([]byte, []int) {
	return file_flight_proto_rawDescGZIP(), []int{15}
}

func (x *ListAirlinesResponse) GetAirlines() []*Airline {
	if x != nil {
		return x.Airlines
	}
	return nil
}

type ListAirportsResponse struct {
	state         protoimpl.MessageState `protogen:"open.v1"`
	Airports      []*Airport             `protobuf:"bytes,1,rep,name=airports,proto3" json:"airports,omitempty"`
	unknownFields protoimpl.UnknownFields
	sizeCache     protoimpl.SizeCache
}

func (x *ListAirportsResponse) Reset() {
	*x = ListAirportsResponse{}
	mi := &file_flight_proto_msgTypes[16]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *ListAirportsResponse) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*ListAirportsResponse) ProtoMessage() {}

func (x *ListAirportsResponse) ProtoReflect() protoreflect.Message {
	mi := &file_flight_proto_msgTypes[16]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}


func (*ListAirportsResponse) Descriptor() ([]byte, []int) {
	return file_flight_proto_rawDescGZIP(), []int{16}
}

func (x *ListAirportsResponse) GetAirports() []*Airport {
	if x != nil {
		return x.Airports
	}
	return nil
}

type LuggageOptionsResponse struct {
	state         protoimpl.MessageState `protogen:"open.v1"`
	Options       []*LuggageOption       `protobuf:"bytes,1,rep,name=options,proto3" json:"options,omitempty"`
	unknownFields protoimpl.UnknownFields
	sizeCache     protoimpl.SizeCache
}

func (x *LuggageOptionsResponse) Reset() {
	*x = LuggageOptionsResponse{}
	mi := &file_flight_proto_msgTypes[17]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *LuggageOptionsResponse) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*LuggageOptionsResponse) ProtoMessage() {}

func (x *LuggageOptionsResponse) ProtoReflect() protoreflect.Message {
	mi := &file_flight_proto_msgTypes[17]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}


func (*LuggageOptionsResponse) Descriptor() ([]byte, []int) {
	return file_flight_proto_rawDescGZIP(), []int{17}
}

func (x *LuggageOptionsResponse) GetOptions() []*LuggageOption {
	if x != nil {
		return x.Options
	}
	return nil
}

type PopularDestinationsResponse struct {
	state         protoimpl.MessageState `protogen:"open.v1"`
	Destinations  []*PopularDestination  `protobuf:"bytes,1,rep,name=destinations,proto3" json:"destinations,omitempty"`
	unknownFields protoimpl.UnknownFields
	sizeCache     protoimpl.SizeCache
}

func (x *PopularDestinationsResponse) Reset() {
	*x = PopularDestinationsResponse{}
	mi := &file_flight_proto_msgTypes[18]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *PopularDestinationsResponse) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*PopularDestinationsResponse) ProtoMessage() {}

func (x *PopularDestinationsResponse) ProtoReflect() protoreflect.Message {
	mi := &file_flight_proto_msgTypes[18]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}


func (*PopularDestinationsResponse) Descriptor() ([]byte, []int) {
	return file_flight_proto_rawDescGZIP(), []int{18}
}

func (x *PopularDestinationsResponse) GetDestinations() []*PopularDestination {
	if x != nil {
		return x.Destinations
	}
	return nil
}

var File_flight_proto protoreflect.FileDescriptor

const file_flight_proto_rawDesc = "" +
	"\n" +
	"\fflight.proto\x12\x10travelohi.flight\x1a\fcommon.proto\"\xa2\x01\n" +
	"\x14InsertAirlineRequest\x12\x12\n" +
	"\x04code\x18\x01 \x01(\tR\x04code\x12\x12\n" +
	"\x04name\x18\x02 \x01(\tR\x04name\x12\x19\n" +
	"\blogo_url\x18\x03 \x01(\tR\alogoUrl\x12\x1b\n" +
	"\tlogo_data\x18\x04 \x01(\fR\blogoData\x12*\n" +
	"\x11logo_content_type\x18\x05 \x01(\tR\x0flogoContentType\"(\n" +
	"\fPingResponse\x12\x18\n" +
	"\amessage\x18\x01 \x01(\tR\amessage\"\\\n" +
	"\aAirline\x12\x0e\n" +
	"\x02id\x18\x01 \x01(\tR\x02id\x12\x12\n" +
	"\x04code\x18\x02 \x01(\tR\x04code\x12\x12\n" +
	"\x04name\x18\x03 \x01(\tR\x04name\x12\x19\n" +
	"\blogo_url\x18\x04 \x01(\tR\alogoUrl\"o\n" +
	"\aAirport\x12\x0e\n" +
	"\x02id\x18\x01 \x01(\tR\x02id\x12\x12\n" +
	"\x04code\x18\x02 \x01(\tR\x04code\x12\x12\n" +
	"\x04name\x18\x03 \x01(\tR\x04name\x12\x12\n" +
	"\x04city\x18\x04 \x01(\tR\x04city\x12\x18\n" +
	"\acountry\x18\x05 \x01(\tR\acountry\"\xce\x03\n" +
	"\x06Flight\x12\x0e\n" +
	"\x02id\x18\x01 \x01(\tR\x02id\x123\n" +
	"\aairline\x18\x02 \x01(\v2\x19.travelohi.flight.AirlineR\aairline\x12#\n" +
	"\rflight_number\x18\x03 \x01(\tR\fflightNumber\x121\n" +
	"\x06origin\x18\x04 \x01(\v2\x19.travelohi.flight.AirportR\x06origin\x12;\n" +
	"\vdestination\x18\x05 \x01(\v2\x19.travelohi.flight.AirportR\vdestination\x12!\n" +
	"\fdeparture_at\x18\x06 \x01(\x03R\vdepartureAt\x12\x1d\n" +
	"\n" +
	"arrival_at\x18\a \x01(\x03R\tarrivalAt\x12#\n" +
	"\rtransit_count\x18\b \x01(\x05R\ftransitCount\x12\x1d\n" +
	"\n" +
	"base_price\x18\t \x01(\x03R\tbasePrice\x12\x1a\n" +
	"\bcurrency\x18\n" +
	" \x01(\tR\bcurrency\x12\x1f\n" +
	"\vtotal_seats\x18\v \x01(\x05R\n" +
	"totalSeats\x12'\n" +
	"\x0favailable_seats\x18\f \x01(\x05R\x0eavailableSeats\"\xc6\x01\n" +
	"\x04Seat\x12\x0e\n" +
	"\x02id\x18\x01 \x01(\tR\x02id\x12\x1b\n" +
	"\tflight_id\x18\x02 \x01(\tR\bflightId\x12\x10\n" +
	"\x03row\x18\x03 \x01(\x05R\x03row\x12\x10\n" +
	"\x03col\x18\x04 \x01(\tR\x03col\x121\n" +
	"\x05class\x18\x05 \x01(\x0e2\x1b.travelohi.flight.SeatClassR\x05class\x12\x1f\n" +
	"\vprice_addon\x18\x06 \x01(\x03R\n" +
	"priceAddon\x12\x19\n" +
	"\bis_taken\x18\a \x01(\bR\aisTaken\"|\n" +
	"\aSeatMap\x12\x1b\n" +
	"\tflight_id\x18\x01 \x01(\tR\bflightId\x12\x12\n" +
	"\x04rows\x18\x02 \x01(\x05R\x04rows\x12\x12\n" +
	"\x04cols\x18\x03 \x03(\tR\x04cols\x12,\n" +
	"\x05seats\x18\x04 \x03(\v2\x16.travelohi.flight.SeatR\x05seats\"\x8b\x01\n" +
	"\rLuggageOption\x12\x0e\n" +
	"\x02id\x18\x01 \x01(\tR\x02id\x12\x1b\n" +
	"\tflight_id\x18\x02 \x01(\tR\bflightId\x12\x1b\n" +
	"\tweight_kg\x18\x03 \x01(\x05R\bweightKg\x12\x14\n" +
	"\x05price\x18\x04 \x01(\x03R\x05price\x12\x1a\n" +
	"\bcurrency\x18\x05 \x01(\tR\bcurrency\"]\n" +
	"\x12PopularDestination\x123\n" +
	"\aairport\x18\x01 \x01(\v2\x19.travelohi.flight.AirportR\aairport\x12\x12\n" +
	"\x04rank\x18\x02 \x01(\x05R\x04rank\"\xc2\x02\n" +
	"\rSearchRequest\x12\x1f\n" +
	"\vorigin_code\x18\x01 \x01(\tR\n" +
	"originCode\x12)\n" +
	"\x10destination_code\x18\x02 \x01(\tR\x0fdestinationCode\x12%\n" +
	"\x0edeparture_date\x18\x03 \x01(\tR\rdepartureDate\x12!\n" +
	"\fmax_transits\x18\x04 \x01(\x05R\vmaxTransits\x12\x1b\n" +
	"\tmin_price\x18\x05 \x01(\x03R\bminPrice\x12\x1b\n" +
	"\tmax_price\x18\x06 \x01(\x03R\bmaxPrice\x120\n" +
	"\x04sort\x18\a \x01(\x0e2\x1c.travelohi.flight.FlightSortR\x04sort\x12\x12\n" +
	"\x04page\x18\b \x01(\x05R\x04page\x12\x1b\n" +
	"\tpage_size\x18\t \x01(\x05R\bpageSize\"\x8b\x01\n" +
	"\x0eSearchResponse\x122\n" +
	"\aflights\x18\x01 \x03(\v2\x18.travelohi.flight.FlightR\aflights\x12\x12\n" +
	"\x04page\x18\x02 \x01(\x05R\x04page\x12\x1b\n" +
	"\tpage_size\x18\x03 \x01(\x05R\bpageSize\x12\x14\n" +
	"\x05total\x18\x04 \x01(\x05R\x05total\"\"\n" +
	"\x10GetFlightRequest\x12\x0e\n" +
	"\x02id\x18\x01 \x01(\tR\x02id\"0\n" +
	"\x11GetSeatMapRequest\x12\x1b\n" +
	"\tflight_id\x18\x01 \x01(\tR\bflightId\"7\n" +
	"\x18GetLuggageOptionsRequest\x12\x1b\n" +
	"\tflight_id\x18\x01 \x01(\tR\bflightId\"5\n" +
	"\x1dGetPopularDestinationsRequest\x12\x14\n" +
	"\x05limit\x18\x01 \x01(\x05R\x05limit\"M\n" +
	"\x14ListAirlinesResponse\x125\n" +
	"\bairlines\x18\x01 \x03(\v2\x19.travelohi.flight.AirlineR\bairlines\"M\n" +
	"\x14ListAirportsResponse\x125\n" +
	"\bairports\x18\x01 \x03(\v2\x19.travelohi.flight.AirportR\bairports\"S\n" +
	"\x16LuggageOptionsResponse\x129\n" +
	"\aoptions\x18\x01 \x03(\v2\x1f.travelohi.flight.LuggageOptionR\aoptions\"g\n" +
	"\x1bPopularDestinationsResponse\x12H\n" +
	"\fdestinations\x18\x01 \x03(\v2$.travelohi.flight.PopularDestinationR\fdestinations*M\n" +
	"\tSeatClass\x12\x1a\n" +
	"\x16SEAT_CLASS_UNSPECIFIED\x10\x00\x12\v\n" +
	"\aECONOMY\x10\x01\x12\f\n" +
	"\bBUSINESS\x10\x02\x12\t\n" +
	"\x05FIRST\x10\x03*\x8f\x01\n" +
	"\n" +
	"FlightSort\x12\x1b\n" +
	"\x17FLIGHT_SORT_UNSPECIFIED\x10\x00\x12\r\n" +
	"\tPRICE_ASC\x10\x01\x12\x0e\n" +
	"\n" +
	"PRICE_DESC\x10\x02\x12\x10\n" +
	"\fDURATION_ASC\x10\x03\x12\x11\n" +
	"\rDURATION_DESC\x10\x04\x12\x10\n" +
	"\fTRANSITS_ASC\x10\x05\x12\x0e\n" +
	"\n" +
	"DEPART_ASC\x10\x062\x91\x06\n" +
	"\rFlightService\x12?\n" +
	"\x04Ping\x12\x17.travelohi.common.Empty\x1a\x1e.travelohi.flight.PingResponse\x12K\n" +
	"\x06Search\x12\x1f.travelohi.flight.SearchRequest\x1a .travelohi.flight.SearchResponse\x12I\n" +
	"\tGetFlight\x12\".travelohi.flight.GetFlightRequest\x1a\x18.travelohi.flight.Flight\x12L\n" +
	"\n" +
	"GetSeatMap\x12#.travelohi.flight.GetSeatMapRequest\x1a\x19.travelohi.flight.SeatMap\x12O\n" +
	"\fListAirlines\x12\x17.travelohi.common.Empty\x1a&.travelohi.flight.ListAirlinesResponse\x12O\n" +
	"\fListAirports\x12\x17.travelohi.common.Empty\x1a&.travelohi.flight.ListAirportsResponse\x12i\n" +
	"\x11GetLuggageOptions\x12*.travelohi.flight.GetLuggageOptionsRequest\x1a(.travelohi.flight.LuggageOptionsResponse\x12x\n" +
	"\x16GetPopularDestinations\x12/.travelohi.flight.GetPopularDestinationsRequest\x1a-.travelohi.flight.PopularDestinationsResponse\x12R\n" +
	"\rInsertAirline\x12&.travelohi.flight.InsertAirlineRequest\x1a\x19.travelohi.flight.AirlineB#Z!github.com/travelohi/proto/flightb\x06proto3"

var (
	file_flight_proto_rawDescOnce sync.Once
	file_flight_proto_rawDescData []byte
)

func file_flight_proto_rawDescGZIP() []byte {
	file_flight_proto_rawDescOnce.Do(func() {
		file_flight_proto_rawDescData = protoimpl.X.CompressGZIP(unsafe.Slice(unsafe.StringData(file_flight_proto_rawDesc), len(file_flight_proto_rawDesc)))
	})
	return file_flight_proto_rawDescData
}

var file_flight_proto_enumTypes = make([]protoimpl.EnumInfo, 2)
var file_flight_proto_msgTypes = make([]protoimpl.MessageInfo, 19)
var file_flight_proto_goTypes = []any{
	(SeatClass)(0),                        
	(FlightSort)(0),                       
	(*InsertAirlineRequest)(nil),          
	(*PingResponse)(nil),                  
	(*Airline)(nil),                       
	(*Airport)(nil),                       
	(*Flight)(nil),                        
	(*Seat)(nil),                          
	(*SeatMap)(nil),                       
	(*LuggageOption)(nil),                 
	(*PopularDestination)(nil),            
	(*SearchRequest)(nil),                 
	(*SearchResponse)(nil),                
	(*GetFlightRequest)(nil),              
	(*GetSeatMapRequest)(nil),             
	(*GetLuggageOptionsRequest)(nil),      
	(*GetPopularDestinationsRequest)(nil), 
	(*ListAirlinesResponse)(nil),          
	(*ListAirportsResponse)(nil),          
	(*LuggageOptionsResponse)(nil),        
	(*PopularDestinationsResponse)(nil),   
	(*common.Empty)(nil),                  
}
var file_flight_proto_depIdxs = []int32{
	4,  
	5,  
	5,  
	0,  
	7,  
	5,  
	1,  
	6,  
	4,  
	5,  
	9,  
	10, 
	21, 
	11, 
	13, 
	14, 
	21, 
	21, 
	15, 
	16, 
	2,  
	3,  
	12, 
	6,  
	8,  
	17, 
	18, 
	19, 
	20, 
	4,  
	21, 
	12, 
	12, 
	12, 
	0,  
}

func init() { file_flight_proto_init() }
func file_flight_proto_init() {
	if File_flight_proto != nil {
		return
	}
	type x struct{}
	out := protoimpl.TypeBuilder{
		File: protoimpl.DescBuilder{
			GoPackagePath: reflect.TypeOf(x{}).PkgPath(),
			RawDescriptor: unsafe.Slice(unsafe.StringData(file_flight_proto_rawDesc), len(file_flight_proto_rawDesc)),
			NumEnums:      2,
			NumMessages:   19,
			NumExtensions: 0,
			NumServices:   1,
		},
		GoTypes:           file_flight_proto_goTypes,
		DependencyIndexes: file_flight_proto_depIdxs,
		EnumInfos:         file_flight_proto_enumTypes,
		MessageInfos:      file_flight_proto_msgTypes,
	}.Build()
	File_flight_proto = out.File
	file_flight_proto_goTypes = nil
	file_flight_proto_depIdxs = nil
}
