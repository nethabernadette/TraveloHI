

package search

import (
	context "context"
	common "github.com/travelohi/services/search/internal/pb/common"
	grpc "google.golang.org/grpc"
	codes "google.golang.org/grpc/codes"
	status "google.golang.org/grpc/status"
)


const _ = grpc.SupportPackageIsVersion9

const (
	SearchService_Ping_FullMethodName               = "/travelohi.search.SearchService/Ping"
	SearchService_Search_FullMethodName             = "/travelohi.search.SearchService/Search"
	SearchService_RecordSearch_FullMethodName       = "/travelohi.search.SearchService/RecordSearch"
	SearchService_GetPopularSearches_FullMethodName = "/travelohi.search.SearchService/GetPopularSearches"
	SearchService_GetUserHistory_FullMethodName     = "/travelohi.search.SearchService/GetUserHistory"
)


type SearchServiceClient interface {
	Ping(ctx context.Context, in *common.Empty, opts ...grpc.CallOption) (*PingResponse, error)
	Search(ctx context.Context, in *SearchRequest, opts ...grpc.CallOption) (*SearchResponse, error)
	RecordSearch(ctx context.Context, in *RecordSearchRequest, opts ...grpc.CallOption) (*common.Empty, error)
	GetPopularSearches(ctx context.Context, in *GetPopularSearchesRequest, opts ...grpc.CallOption) (*PopularSearchesResponse, error)
	GetUserHistory(ctx context.Context, in *GetUserHistoryRequest, opts ...grpc.CallOption) (*UserHistoryResponse, error)
}

type searchServiceClient struct {
	cc grpc.ClientConnInterface
}

func NewSearchServiceClient(cc grpc.ClientConnInterface) SearchServiceClient {
	return &searchServiceClient{cc}
}

func (c *searchServiceClient) Ping(ctx context.Context, in *common.Empty, opts ...grpc.CallOption) (*PingResponse, error) {
	cOpts := append([]grpc.CallOption{grpc.StaticMethod()}, opts...)
	out := new(PingResponse)
	err := c.cc.Invoke(ctx, SearchService_Ping_FullMethodName, in, out, cOpts...)
	if err != nil {
		return nil, err
	}
	return out, nil
}

func (c *searchServiceClient) Search(ctx context.Context, in *SearchRequest, opts ...grpc.CallOption) (*SearchResponse, error) {
	cOpts := append([]grpc.CallOption{grpc.StaticMethod()}, opts...)
	out := new(SearchResponse)
	err := c.cc.Invoke(ctx, SearchService_Search_FullMethodName, in, out, cOpts...)
	if err != nil {
		return nil, err
	}
	return out, nil
}

func (c *searchServiceClient) RecordSearch(ctx context.Context, in *RecordSearchRequest, opts ...grpc.CallOption) (*common.Empty, error) {
	cOpts := append([]grpc.CallOption{grpc.StaticMethod()}, opts...)
	out := new(common.Empty)
	err := c.cc.Invoke(ctx, SearchService_RecordSearch_FullMethodName, in, out, cOpts...)
	if err != nil {
		return nil, err
	}
	return out, nil
}

func (c *searchServiceClient) GetPopularSearches(ctx context.Context, in *GetPopularSearchesRequest, opts ...grpc.CallOption) (*PopularSearchesResponse, error) {
	cOpts := append([]grpc.CallOption{grpc.StaticMethod()}, opts...)
	out := new(PopularSearchesResponse)
	err := c.cc.Invoke(ctx, SearchService_GetPopularSearches_FullMethodName, in, out, cOpts...)
	if err != nil {
		return nil, err
	}
	return out, nil
}

func (c *searchServiceClient) GetUserHistory(ctx context.Context, in *GetUserHistoryRequest, opts ...grpc.CallOption) (*UserHistoryResponse, error) {
	cOpts := append([]grpc.CallOption{grpc.StaticMethod()}, opts...)
	out := new(UserHistoryResponse)
	err := c.cc.Invoke(ctx, SearchService_GetUserHistory_FullMethodName, in, out, cOpts...)
	if err != nil {
		return nil, err
	}
	return out, nil
}


type SearchServiceServer interface {
	Ping(context.Context, *common.Empty) (*PingResponse, error)
	Search(context.Context, *SearchRequest) (*SearchResponse, error)
	RecordSearch(context.Context, *RecordSearchRequest) (*common.Empty, error)
	GetPopularSearches(context.Context, *GetPopularSearchesRequest) (*PopularSearchesResponse, error)
	GetUserHistory(context.Context, *GetUserHistoryRequest) (*UserHistoryResponse, error)
	mustEmbedUnimplementedSearchServiceServer()
}


type UnimplementedSearchServiceServer struct{}

func (UnimplementedSearchServiceServer) Ping(context.Context, *common.Empty) (*PingResponse, error) {
	return nil, status.Error(codes.Unimplemented, "method Ping not implemented")
}
func (UnimplementedSearchServiceServer) Search(context.Context, *SearchRequest) (*SearchResponse, error) {
	return nil, status.Error(codes.Unimplemented, "method Search not implemented")
}
func (UnimplementedSearchServiceServer) RecordSearch(context.Context, *RecordSearchRequest) (*common.Empty, error) {
	return nil, status.Error(codes.Unimplemented, "method RecordSearch not implemented")
}
func (UnimplementedSearchServiceServer) GetPopularSearches(context.Context, *GetPopularSearchesRequest) (*PopularSearchesResponse, error) {
	return nil, status.Error(codes.Unimplemented, "method GetPopularSearches not implemented")
}
func (UnimplementedSearchServiceServer) GetUserHistory(context.Context, *GetUserHistoryRequest) (*UserHistoryResponse, error) {
	return nil, status.Error(codes.Unimplemented, "method GetUserHistory not implemented")
}
func (UnimplementedSearchServiceServer) mustEmbedUnimplementedSearchServiceServer() {}
func (UnimplementedSearchServiceServer) testEmbeddedByValue()                       {}


type UnsafeSearchServiceServer interface {
	mustEmbedUnimplementedSearchServiceServer()
}

func RegisterSearchServiceServer(s grpc.ServiceRegistrar, srv SearchServiceServer) {


	if t, ok := srv.(interface{ testEmbeddedByValue() }); ok {
		t.testEmbeddedByValue()
	}
	s.RegisterService(&SearchService_ServiceDesc, srv)
}

func _SearchService_Ping_Handler(srv interface{}, ctx context.Context, dec func(interface{}) error, interceptor grpc.UnaryServerInterceptor) (interface{}, error) {
	in := new(common.Empty)
	if err := dec(in); err != nil {
		return nil, err
	}
	if interceptor == nil {
		return srv.(SearchServiceServer).Ping(ctx, in)
	}
	info := &grpc.UnaryServerInfo{
		Server:     srv,
		FullMethod: SearchService_Ping_FullMethodName,
	}
	handler := func(ctx context.Context, req interface{}) (interface{}, error) {
		return srv.(SearchServiceServer).Ping(ctx, req.(*common.Empty))
	}
	return interceptor(ctx, in, info, handler)
}

func _SearchService_Search_Handler(srv interface{}, ctx context.Context, dec func(interface{}) error, interceptor grpc.UnaryServerInterceptor) (interface{}, error) {
	in := new(SearchRequest)
	if err := dec(in); err != nil {
		return nil, err
	}
	if interceptor == nil {
		return srv.(SearchServiceServer).Search(ctx, in)
	}
	info := &grpc.UnaryServerInfo{
		Server:     srv,
		FullMethod: SearchService_Search_FullMethodName,
	}
	handler := func(ctx context.Context, req interface{}) (interface{}, error) {
		return srv.(SearchServiceServer).Search(ctx, req.(*SearchRequest))
	}
	return interceptor(ctx, in, info, handler)
}

func _SearchService_RecordSearch_Handler(srv interface{}, ctx context.Context, dec func(interface{}) error, interceptor grpc.UnaryServerInterceptor) (interface{}, error) {
	in := new(RecordSearchRequest)
	if err := dec(in); err != nil {
		return nil, err
	}
	if interceptor == nil {
		return srv.(SearchServiceServer).RecordSearch(ctx, in)
	}
	info := &grpc.UnaryServerInfo{
		Server:     srv,
		FullMethod: SearchService_RecordSearch_FullMethodName,
	}
	handler := func(ctx context.Context, req interface{}) (interface{}, error) {
		return srv.(SearchServiceServer).RecordSearch(ctx, req.(*RecordSearchRequest))
	}
	return interceptor(ctx, in, info, handler)
}

func _SearchService_GetPopularSearches_Handler(srv interface{}, ctx context.Context, dec func(interface{}) error, interceptor grpc.UnaryServerInterceptor) (interface{}, error) {
	in := new(GetPopularSearchesRequest)
	if err := dec(in); err != nil {
		return nil, err
	}
	if interceptor == nil {
		return srv.(SearchServiceServer).GetPopularSearches(ctx, in)
	}
	info := &grpc.UnaryServerInfo{
		Server:     srv,
		FullMethod: SearchService_GetPopularSearches_FullMethodName,
	}
	handler := func(ctx context.Context, req interface{}) (interface{}, error) {
		return srv.(SearchServiceServer).GetPopularSearches(ctx, req.(*GetPopularSearchesRequest))
	}
	return interceptor(ctx, in, info, handler)
}

func _SearchService_GetUserHistory_Handler(srv interface{}, ctx context.Context, dec func(interface{}) error, interceptor grpc.UnaryServerInterceptor) (interface{}, error) {
	in := new(GetUserHistoryRequest)
	if err := dec(in); err != nil {
		return nil, err
	}
	if interceptor == nil {
		return srv.(SearchServiceServer).GetUserHistory(ctx, in)
	}
	info := &grpc.UnaryServerInfo{
		Server:     srv,
		FullMethod: SearchService_GetUserHistory_FullMethodName,
	}
	handler := func(ctx context.Context, req interface{}) (interface{}, error) {
		return srv.(SearchServiceServer).GetUserHistory(ctx, req.(*GetUserHistoryRequest))
	}
	return interceptor(ctx, in, info, handler)
}


var SearchService_ServiceDesc = grpc.ServiceDesc{
	ServiceName: "travelohi.search.SearchService",
	HandlerType: (*SearchServiceServer)(nil),
	Methods: []grpc.MethodDesc{
		{
			MethodName: "Ping",
			Handler:    _SearchService_Ping_Handler,
		},
		{
			MethodName: "Search",
			Handler:    _SearchService_Search_Handler,
		},
		{
			MethodName: "RecordSearch",
			Handler:    _SearchService_RecordSearch_Handler,
		},
		{
			MethodName: "GetPopularSearches",
			Handler:    _SearchService_GetPopularSearches_Handler,
		},
		{
			MethodName: "GetUserHistory",
			Handler:    _SearchService_GetUserHistory_Handler,
		},
	},
	Streams:  []grpc.StreamDesc{},
	Metadata: "search.proto",
}
