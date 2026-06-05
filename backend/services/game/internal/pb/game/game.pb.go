

package game

import (
	common "github.com/travelohi/services/game/internal/pb/common"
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

type MatchPhase int32

const (
	MatchPhase_MATCH_PHASE_UNSPECIFIED MatchPhase = 0
	MatchPhase_WAITING_FOR_OPPONENT    MatchPhase = 1
	MatchPhase_IN_PROGRESS             MatchPhase = 2
	MatchPhase_FINISHED                MatchPhase = 3
)


var (
	MatchPhase_name = map[int32]string{
		0: "MATCH_PHASE_UNSPECIFIED",
		1: "WAITING_FOR_OPPONENT",
		2: "IN_PROGRESS",
		3: "FINISHED",
	}
	MatchPhase_value = map[string]int32{
		"MATCH_PHASE_UNSPECIFIED": 0,
		"WAITING_FOR_OPPONENT":    1,
		"IN_PROGRESS":             2,
		"FINISHED":                3,
	}
)

func (x MatchPhase) Enum() *MatchPhase {
	p := new(MatchPhase)
	*p = x
	return p
}

func (x MatchPhase) String() string {
	return protoimpl.X.EnumStringOf(x.Descriptor(), protoreflect.EnumNumber(x))
}

func (MatchPhase) Descriptor() protoreflect.EnumDescriptor {
	return file_game_proto_enumTypes[0].Descriptor()
}

func (MatchPhase) Type() protoreflect.EnumType {
	return &file_game_proto_enumTypes[0]
}

func (x MatchPhase) Number() protoreflect.EnumNumber {
	return protoreflect.EnumNumber(x)
}


func (MatchPhase) EnumDescriptor() ([]byte, []int) {
	return file_game_proto_rawDescGZIP(), []int{0}
}

type PingResponse struct {
	state         protoimpl.MessageState `protogen:"open.v1"`
	Message       string                 `protobuf:"bytes,1,opt,name=message,proto3" json:"message,omitempty"`
	unknownFields protoimpl.UnknownFields
	sizeCache     protoimpl.SizeCache
}

func (x *PingResponse) Reset() {
	*x = PingResponse{}
	mi := &file_game_proto_msgTypes[0]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *PingResponse) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*PingResponse) ProtoMessage() {}

func (x *PingResponse) ProtoReflect() protoreflect.Message {
	mi := &file_game_proto_msgTypes[0]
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
	return file_game_proto_rawDescGZIP(), []int{0}
}

func (x *PingResponse) GetMessage() string {
	if x != nil {
		return x.Message
	}
	return ""
}


type PlayerInput struct {
	state         protoimpl.MessageState `protogen:"open.v1"`
	MoveX         int32                  `protobuf:"varint,1,opt,name=move_x,json=moveX,proto3" json:"move_x,omitempty"` 
	MoveY         int32                  `protobuf:"varint,2,opt,name=move_y,json=moveY,proto3" json:"move_y,omitempty"` 
	Attack        bool                   `protobuf:"varint,3,opt,name=attack,proto3" json:"attack,omitempty"`
	unknownFields protoimpl.UnknownFields
	sizeCache     protoimpl.SizeCache
}

func (x *PlayerInput) Reset() {
	*x = PlayerInput{}
	mi := &file_game_proto_msgTypes[1]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *PlayerInput) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*PlayerInput) ProtoMessage() {}

func (x *PlayerInput) ProtoReflect() protoreflect.Message {
	mi := &file_game_proto_msgTypes[1]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}


func (*PlayerInput) Descriptor() ([]byte, []int) {
	return file_game_proto_rawDescGZIP(), []int{1}
}

func (x *PlayerInput) GetMoveX() int32 {
	if x != nil {
		return x.MoveX
	}
	return 0
}

func (x *PlayerInput) GetMoveY() int32 {
	if x != nil {
		return x.MoveY
	}
	return 0
}

func (x *PlayerInput) GetAttack() bool {
	if x != nil {
		return x.Attack
	}
	return false
}

type ClientFrame struct {
	state protoimpl.MessageState `protogen:"open.v1"`


	Payload       isClientFrame_Payload `protobuf_oneof:"payload"`
	unknownFields protoimpl.UnknownFields
	sizeCache     protoimpl.SizeCache
}

func (x *ClientFrame) Reset() {
	*x = ClientFrame{}
	mi := &file_game_proto_msgTypes[2]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *ClientFrame) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*ClientFrame) ProtoMessage() {}

func (x *ClientFrame) ProtoReflect() protoreflect.Message {
	mi := &file_game_proto_msgTypes[2]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}


func (*ClientFrame) Descriptor() ([]byte, []int) {
	return file_game_proto_rawDescGZIP(), []int{2}
}

func (x *ClientFrame) GetPayload() isClientFrame_Payload {
	if x != nil {
		return x.Payload
	}
	return nil
}

func (x *ClientFrame) GetInput() *PlayerInput {
	if x != nil {
		if x, ok := x.Payload.(*ClientFrame_Input); ok {
			return x.Input
		}
	}
	return nil
}

type isClientFrame_Payload interface {
	isClientFrame_Payload()
}

type ClientFrame_Input struct {
	Input *PlayerInput `protobuf:"bytes,1,opt,name=input,proto3,oneof"`
}

func (*ClientFrame_Input) isClientFrame_Payload() {}

type PlayerState struct {
	state         protoimpl.MessageState `protogen:"open.v1"`
	UserId        string                 `protobuf:"bytes,1,opt,name=user_id,json=userId,proto3" json:"user_id,omitempty"`
	DisplayName   string                 `protobuf:"bytes,2,opt,name=display_name,json=displayName,proto3" json:"display_name,omitempty"`
	X             float32                `protobuf:"fixed32,3,opt,name=x,proto3" json:"x,omitempty"`
	Y             float32                `protobuf:"fixed32,4,opt,name=y,proto3" json:"y,omitempty"`
	Hp            int32                  `protobuf:"varint,5,opt,name=hp,proto3" json:"hp,omitempty"`
	Facing        int32                  `protobuf:"varint,6,opt,name=facing,proto3" json:"facing,omitempty"` 
	Attacking     bool                   `protobuf:"varint,7,opt,name=attacking,proto3" json:"attacking,omitempty"`
	LastInputMs   int64                  `protobuf:"varint,8,opt,name=last_input_ms,json=lastInputMs,proto3" json:"last_input_ms,omitempty"`
	unknownFields protoimpl.UnknownFields
	sizeCache     protoimpl.SizeCache
}

func (x *PlayerState) Reset() {
	*x = PlayerState{}
	mi := &file_game_proto_msgTypes[3]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *PlayerState) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*PlayerState) ProtoMessage() {}

func (x *PlayerState) ProtoReflect() protoreflect.Message {
	mi := &file_game_proto_msgTypes[3]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}


func (*PlayerState) Descriptor() ([]byte, []int) {
	return file_game_proto_rawDescGZIP(), []int{3}
}

func (x *PlayerState) GetUserId() string {
	if x != nil {
		return x.UserId
	}
	return ""
}

func (x *PlayerState) GetDisplayName() string {
	if x != nil {
		return x.DisplayName
	}
	return ""
}

func (x *PlayerState) GetX() float32 {
	if x != nil {
		return x.X
	}
	return 0
}

func (x *PlayerState) GetY() float32 {
	if x != nil {
		return x.Y
	}
	return 0
}

func (x *PlayerState) GetHp() int32 {
	if x != nil {
		return x.Hp
	}
	return 0
}

func (x *PlayerState) GetFacing() int32 {
	if x != nil {
		return x.Facing
	}
	return 0
}

func (x *PlayerState) GetAttacking() bool {
	if x != nil {
		return x.Attacking
	}
	return false
}

func (x *PlayerState) GetLastInputMs() int64 {
	if x != nil {
		return x.LastInputMs
	}
	return 0
}

type GameState struct {
	state         protoimpl.MessageState `protogen:"open.v1"`
	MatchId       string                 `protobuf:"bytes,1,opt,name=match_id,json=matchId,proto3" json:"match_id,omitempty"`
	Phase         MatchPhase             `protobuf:"varint,2,opt,name=phase,proto3,enum=travelohi.game.MatchPhase" json:"phase,omitempty"`
	Tick          int64                  `protobuf:"varint,3,opt,name=tick,proto3" json:"tick,omitempty"`
	RemainingMs   int64                  `protobuf:"varint,4,opt,name=remaining_ms,json=remainingMs,proto3" json:"remaining_ms,omitempty"`
	You           *PlayerState           `protobuf:"bytes,5,opt,name=you,proto3" json:"you,omitempty"`
	Opponent      *PlayerState           `protobuf:"bytes,6,opt,name=opponent,proto3" json:"opponent,omitempty"`
	WinnerUserId  string                 `protobuf:"bytes,7,opt,name=winner_user_id,json=winnerUserId,proto3" json:"winner_user_id,omitempty"` 
	PrizeAmount   int64                  `protobuf:"varint,8,opt,name=prize_amount,json=prizeAmount,proto3" json:"prize_amount,omitempty"`     
	unknownFields protoimpl.UnknownFields
	sizeCache     protoimpl.SizeCache
}

func (x *GameState) Reset() {
	*x = GameState{}
	mi := &file_game_proto_msgTypes[4]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *GameState) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*GameState) ProtoMessage() {}

func (x *GameState) ProtoReflect() protoreflect.Message {
	mi := &file_game_proto_msgTypes[4]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}


func (*GameState) Descriptor() ([]byte, []int) {
	return file_game_proto_rawDescGZIP(), []int{4}
}

func (x *GameState) GetMatchId() string {
	if x != nil {
		return x.MatchId
	}
	return ""
}

func (x *GameState) GetPhase() MatchPhase {
	if x != nil {
		return x.Phase
	}
	return MatchPhase_MATCH_PHASE_UNSPECIFIED
}

func (x *GameState) GetTick() int64 {
	if x != nil {
		return x.Tick
	}
	return 0
}

func (x *GameState) GetRemainingMs() int64 {
	if x != nil {
		return x.RemainingMs
	}
	return 0
}

func (x *GameState) GetYou() *PlayerState {
	if x != nil {
		return x.You
	}
	return nil
}

func (x *GameState) GetOpponent() *PlayerState {
	if x != nil {
		return x.Opponent
	}
	return nil
}

func (x *GameState) GetWinnerUserId() string {
	if x != nil {
		return x.WinnerUserId
	}
	return ""
}

func (x *GameState) GetPrizeAmount() int64 {
	if x != nil {
		return x.PrizeAmount
	}
	return 0
}

type ServerFrame struct {
	state protoimpl.MessageState `protogen:"open.v1"`


	Payload       isServerFrame_Payload `protobuf_oneof:"payload"`
	unknownFields protoimpl.UnknownFields
	sizeCache     protoimpl.SizeCache
}

func (x *ServerFrame) Reset() {
	*x = ServerFrame{}
	mi := &file_game_proto_msgTypes[5]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *ServerFrame) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*ServerFrame) ProtoMessage() {}

func (x *ServerFrame) ProtoReflect() protoreflect.Message {
	mi := &file_game_proto_msgTypes[5]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}


func (*ServerFrame) Descriptor() ([]byte, []int) {
	return file_game_proto_rawDescGZIP(), []int{5}
}

func (x *ServerFrame) GetPayload() isServerFrame_Payload {
	if x != nil {
		return x.Payload
	}
	return nil
}

func (x *ServerFrame) GetState() *GameState {
	if x != nil {
		if x, ok := x.Payload.(*ServerFrame_State); ok {
			return x.State
		}
	}
	return nil
}

type isServerFrame_Payload interface {
	isServerFrame_Payload()
}

type ServerFrame_State struct {
	State *GameState `protobuf:"bytes,1,opt,name=state,proto3,oneof"`
}

func (*ServerFrame_State) isServerFrame_Payload() {}

type RateLimitInfo struct {
	state         protoimpl.MessageState `protogen:"open.v1"`
	PlaysInWindow int32                  `protobuf:"varint,1,opt,name=plays_in_window,json=playsInWindow,proto3" json:"plays_in_window,omitempty"`
	Limit         int32                  `protobuf:"varint,2,opt,name=limit,proto3" json:"limit,omitempty"`
	WindowSeconds int64                  `protobuf:"varint,3,opt,name=window_seconds,json=windowSeconds,proto3" json:"window_seconds,omitempty"`
	unknownFields protoimpl.UnknownFields
	sizeCache     protoimpl.SizeCache
}

func (x *RateLimitInfo) Reset() {
	*x = RateLimitInfo{}
	mi := &file_game_proto_msgTypes[6]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *RateLimitInfo) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*RateLimitInfo) ProtoMessage() {}

func (x *RateLimitInfo) ProtoReflect() protoreflect.Message {
	mi := &file_game_proto_msgTypes[6]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}


func (*RateLimitInfo) Descriptor() ([]byte, []int) {
	return file_game_proto_rawDescGZIP(), []int{6}
}

func (x *RateLimitInfo) GetPlaysInWindow() int32 {
	if x != nil {
		return x.PlaysInWindow
	}
	return 0
}

func (x *RateLimitInfo) GetLimit() int32 {
	if x != nil {
		return x.Limit
	}
	return 0
}

func (x *RateLimitInfo) GetWindowSeconds() int64 {
	if x != nil {
		return x.WindowSeconds
	}
	return 0
}

var File_game_proto protoreflect.FileDescriptor

const file_game_proto_rawDesc = "" +
	"\n" +
	"\n" +
	"game.proto\x12\x0etravelohi.game\x1a\fcommon.proto\"(\n" +
	"\fPingResponse\x12\x18\n" +
	"\amessage\x18\x01 \x01(\tR\amessage\"S\n" +
	"\vPlayerInput\x12\x15\n" +
	"\x06move_x\x18\x01 \x01(\x05R\x05moveX\x12\x15\n" +
	"\x06move_y\x18\x02 \x01(\x05R\x05moveY\x12\x16\n" +
	"\x06attack\x18\x03 \x01(\bR\x06attack\"M\n" +
	"\vClientFrame\x123\n" +
	"\x05input\x18\x01 \x01(\v2\x1b.travelohi.game.PlayerInputH\x00R\x05inputB\t\n" +
	"\apayload\"\xcf\x01\n" +
	"\vPlayerState\x12\x17\n" +
	"\auser_id\x18\x01 \x01(\tR\x06userId\x12!\n" +
	"\fdisplay_name\x18\x02 \x01(\tR\vdisplayName\x12\f\n" +
	"\x01x\x18\x03 \x01(\x02R\x01x\x12\f\n" +
	"\x01y\x18\x04 \x01(\x02R\x01y\x12\x0e\n" +
	"\x02hp\x18\x05 \x01(\x05R\x02hp\x12\x16\n" +
	"\x06facing\x18\x06 \x01(\x05R\x06facing\x12\x1c\n" +
	"\tattacking\x18\a \x01(\bR\tattacking\x12\"\n" +
	"\rlast_input_ms\x18\b \x01(\x03R\vlastInputMs\"\xc0\x02\n" +
	"\tGameState\x12\x19\n" +
	"\bmatch_id\x18\x01 \x01(\tR\amatchId\x120\n" +
	"\x05phase\x18\x02 \x01(\x0e2\x1a.travelohi.game.MatchPhaseR\x05phase\x12\x12\n" +
	"\x04tick\x18\x03 \x01(\x03R\x04tick\x12!\n" +
	"\fremaining_ms\x18\x04 \x01(\x03R\vremainingMs\x12-\n" +
	"\x03you\x18\x05 \x01(\v2\x1b.travelohi.game.PlayerStateR\x03you\x127\n" +
	"\bopponent\x18\x06 \x01(\v2\x1b.travelohi.game.PlayerStateR\bopponent\x12$\n" +
	"\x0ewinner_user_id\x18\a \x01(\tR\fwinnerUserId\x12!\n" +
	"\fprize_amount\x18\b \x01(\x03R\vprizeAmount\"K\n" +
	"\vServerFrame\x121\n" +
	"\x05state\x18\x01 \x01(\v2\x19.travelohi.game.GameStateH\x00R\x05stateB\t\n" +
	"\apayload\"t\n" +
	"\rRateLimitInfo\x12&\n" +
	"\x0fplays_in_window\x18\x01 \x01(\x05R\rplaysInWindow\x12\x14\n" +
	"\x05limit\x18\x02 \x01(\x05R\x05limit\x12%\n" +
	"\x0ewindow_seconds\x18\x03 \x01(\x03R\rwindowSeconds*b\n" +
	"\n" +
	"MatchPhase\x12\x1b\n" +
	"\x17MATCH_PHASE_UNSPECIFIED\x10\x00\x12\x18\n" +
	"\x14WAITING_FOR_OPPONENT\x10\x01\x12\x0f\n" +
	"\vIN_PROGRESS\x10\x02\x12\f\n" +
	"\bFINISHED\x10\x032\xde\x01\n" +
	"\vGameService\x12=\n" +
	"\x04Ping\x12\x17.travelohi.common.Empty\x1a\x1c.travelohi.game.PingResponse\x12H\n" +
	"\bJoinRoom\x12\x1b.travelohi.game.ClientFrame\x1a\x1b.travelohi.game.ServerFrame(\x010\x01\x12F\n" +
	"\fGetRateLimit\x12\x17.travelohi.common.Empty\x1a\x1d.travelohi.game.RateLimitInfoB!Z\x1fgithub.com/travelohi/proto/gameb\x06proto3"

var (
	file_game_proto_rawDescOnce sync.Once
	file_game_proto_rawDescData []byte
)

func file_game_proto_rawDescGZIP() []byte {
	file_game_proto_rawDescOnce.Do(func() {
		file_game_proto_rawDescData = protoimpl.X.CompressGZIP(unsafe.Slice(unsafe.StringData(file_game_proto_rawDesc), len(file_game_proto_rawDesc)))
	})
	return file_game_proto_rawDescData
}

var file_game_proto_enumTypes = make([]protoimpl.EnumInfo, 1)
var file_game_proto_msgTypes = make([]protoimpl.MessageInfo, 7)
var file_game_proto_goTypes = []any{
	(MatchPhase)(0),       
	(*PingResponse)(nil),  
	(*PlayerInput)(nil),   
	(*ClientFrame)(nil),   
	(*PlayerState)(nil),   
	(*GameState)(nil),     
	(*ServerFrame)(nil),   
	(*RateLimitInfo)(nil), 
	(*common.Empty)(nil),  
}
var file_game_proto_depIdxs = []int32{
	2, 
	0, 
	4, 
	4, 
	5, 
	8, 
	3, 
	8, 
	1, 
	6, 
	7, 
	8, 
	5, 
	5, 
	5, 
	0, 
}

func init() { file_game_proto_init() }
func file_game_proto_init() {
	if File_game_proto != nil {
		return
	}
	file_game_proto_msgTypes[2].OneofWrappers = []any{
		(*ClientFrame_Input)(nil),
	}
	file_game_proto_msgTypes[5].OneofWrappers = []any{
		(*ServerFrame_State)(nil),
	}
	type x struct{}
	out := protoimpl.TypeBuilder{
		File: protoimpl.DescBuilder{
			GoPackagePath: reflect.TypeOf(x{}).PkgPath(),
			RawDescriptor: unsafe.Slice(unsafe.StringData(file_game_proto_rawDesc), len(file_game_proto_rawDesc)),
			NumEnums:      1,
			NumMessages:   7,
			NumExtensions: 0,
			NumServices:   1,
		},
		GoTypes:           file_game_proto_goTypes,
		DependencyIndexes: file_game_proto_depIdxs,
		EnumInfos:         file_game_proto_enumTypes,
		MessageInfos:      file_game_proto_msgTypes,
	}.Build()
	File_game_proto = out.File
	file_game_proto_goTypes = nil
	file_game_proto_depIdxs = nil
}
