

package statspb

import (
	context "context"
	grpc "google.golang.org/grpc"
	codes "google.golang.org/grpc/codes"
	status "google.golang.org/grpc/status"
)



const _ = grpc.SupportPackageIsVersion7




type StatsServiceClient interface {
	
	GetPostStats(ctx context.Context, in *PostRequest, opts ...grpc.CallOption) (*StatsCounters, error)
	GetPostViewsDynamics(ctx context.Context, in *PostRequest, opts ...grpc.CallOption) (*DynamicsResponse, error)
	GetPostLikesDynamics(ctx context.Context, in *PostRequest, opts ...grpc.CallOption) (*DynamicsResponse, error)
	GetPostCommentsDynamics(ctx context.Context, in *PostRequest, opts ...grpc.CallOption) (*DynamicsResponse, error)
	GetTopPosts(ctx context.Context, in *TopRequest, opts ...grpc.CallOption) (*TopPostsResponse, error)
	GetTopUsersByPosts(ctx context.Context, in *TopRequest, opts ...grpc.CallOption) (*TopUsersResponse, error)
	
	GetPromoStats(ctx context.Context, in *PromoRequest, opts ...grpc.CallOption) (*StatsCounters, error)
	GetPromoViewsDynamics(ctx context.Context, in *PromoRequest, opts ...grpc.CallOption) (*DynamicsResponse, error)
	GetPromoClicksDynamics(ctx context.Context, in *PromoRequest, opts ...grpc.CallOption) (*DynamicsResponse, error)
	GetPromoCommentsDynamics(ctx context.Context, in *PromoRequest, opts ...grpc.CallOption) (*DynamicsResponse, error)
	GetTopPromos(ctx context.Context, in *TopRequest, opts ...grpc.CallOption) (*TopPromosResponse, error)
	GetTopUsersByPromos(ctx context.Context, in *TopRequest, opts ...grpc.CallOption) (*TopUsersResponse, error)
}

type statsServiceClient struct {
	cc grpc.ClientConnInterface
}

func NewStatsServiceClient(cc grpc.ClientConnInterface) StatsServiceClient {
	return &statsServiceClient{cc}
}

func (c *statsServiceClient) GetPostStats(ctx context.Context, in *PostRequest, opts ...grpc.CallOption) (*StatsCounters, error) {
	out := new(StatsCounters)
	err := c.cc.Invoke(ctx, "/stats.StatsService/GetPostStats", in, out, opts...)
	if err != nil {
		return nil, err
	}
	return out, nil
}

func (c *statsServiceClient) GetPostViewsDynamics(ctx context.Context, in *PostRequest, opts ...grpc.CallOption) (*DynamicsResponse, error) {
	out := new(DynamicsResponse)
	err := c.cc.Invoke(ctx, "/stats.StatsService/GetPostViewsDynamics", in, out, opts...)
	if err != nil {
		return nil, err
	}
	return out, nil
}

func (c *statsServiceClient) GetPostLikesDynamics(ctx context.Context, in *PostRequest, opts ...grpc.CallOption) (*DynamicsResponse, error) {
	out := new(DynamicsResponse)
	err := c.cc.Invoke(ctx, "/stats.StatsService/GetPostLikesDynamics", in, out, opts...)
	if err != nil {
		return nil, err
	}
	return out, nil
}

func (c *statsServiceClient) GetPostCommentsDynamics(ctx context.Context, in *PostRequest, opts ...grpc.CallOption) (*DynamicsResponse, error) {
	out := new(DynamicsResponse)
	err := c.cc.Invoke(ctx, "/stats.StatsService/GetPostCommentsDynamics", in, out, opts...)
	if err != nil {
		return nil, err
	}
	return out, nil
}

func (c *statsServiceClient) GetTopPosts(ctx context.Context, in *TopRequest, opts ...grpc.CallOption) (*TopPostsResponse, error) {
	out := new(TopPostsResponse)
	err := c.cc.Invoke(ctx, "/stats.StatsService/GetTopPosts", in, out, opts...)
	if err != nil {
		return nil, err
	}
	return out, nil
}

func (c *statsServiceClient) GetTopUsersByPosts(ctx context.Context, in *TopRequest, opts ...grpc.CallOption) (*TopUsersResponse, error) {
	out := new(TopUsersResponse)
	err := c.cc.Invoke(ctx, "/stats.StatsService/GetTopUsersByPosts", in, out, opts...)
	if err != nil {
		return nil, err
	}
	return out, nil
}

func (c *statsServiceClient) GetPromoStats(ctx context.Context, in *PromoRequest, opts ...grpc.CallOption) (*StatsCounters, error) {
	out := new(StatsCounters)
	err := c.cc.Invoke(ctx, "/stats.StatsService/GetPromoStats", in, out, opts...)
	if err != nil {
		return nil, err
	}
	return out, nil
}

func (c *statsServiceClient) GetPromoViewsDynamics(ctx context.Context, in *PromoRequest, opts ...grpc.CallOption) (*DynamicsResponse, error) {
	out := new(DynamicsResponse)
	err := c.cc.Invoke(ctx, "/stats.StatsService/GetPromoViewsDynamics", in, out, opts...)
	if err != nil {
		return nil, err
	}
	return out, nil
}

func (c *statsServiceClient) GetPromoClicksDynamics(ctx context.Context, in *PromoRequest, opts ...grpc.CallOption) (*DynamicsResponse, error) {
	out := new(DynamicsResponse)
	err := c.cc.Invoke(ctx, "/stats.StatsService/GetPromoClicksDynamics", in, out, opts...)
	if err != nil {
		return nil, err
	}
	return out, nil
}

func (c *statsServiceClient) GetPromoCommentsDynamics(ctx context.Context, in *PromoRequest, opts ...grpc.CallOption) (*DynamicsResponse, error) {
	out := new(DynamicsResponse)
	err := c.cc.Invoke(ctx, "/stats.StatsService/GetPromoCommentsDynamics", in, out, opts...)
	if err != nil {
		return nil, err
	}
	return out, nil
}

func (c *statsServiceClient) GetTopPromos(ctx context.Context, in *TopRequest, opts ...grpc.CallOption) (*TopPromosResponse, error) {
	out := new(TopPromosResponse)
	err := c.cc.Invoke(ctx, "/stats.StatsService/GetTopPromos", in, out, opts...)
	if err != nil {
		return nil, err
	}
	return out, nil
}

func (c *statsServiceClient) GetTopUsersByPromos(ctx context.Context, in *TopRequest, opts ...grpc.CallOption) (*TopUsersResponse, error) {
	out := new(TopUsersResponse)
	err := c.cc.Invoke(ctx, "/stats.StatsService/GetTopUsersByPromos", in, out, opts...)
	if err != nil {
		return nil, err
	}
	return out, nil
}




type StatsServiceServer interface {
	
	GetPostStats(context.Context, *PostRequest) (*StatsCounters, error)
	GetPostViewsDynamics(context.Context, *PostRequest) (*DynamicsResponse, error)
	GetPostLikesDynamics(context.Context, *PostRequest) (*DynamicsResponse, error)
	GetPostCommentsDynamics(context.Context, *PostRequest) (*DynamicsResponse, error)
	GetTopPosts(context.Context, *TopRequest) (*TopPostsResponse, error)
	GetTopUsersByPosts(context.Context, *TopRequest) (*TopUsersResponse, error)
	
	GetPromoStats(context.Context, *PromoRequest) (*StatsCounters, error)
	GetPromoViewsDynamics(context.Context, *PromoRequest) (*DynamicsResponse, error)
	GetPromoClicksDynamics(context.Context, *PromoRequest) (*DynamicsResponse, error)
	GetPromoCommentsDynamics(context.Context, *PromoRequest) (*DynamicsResponse, error)
	GetTopPromos(context.Context, *TopRequest) (*TopPromosResponse, error)
	GetTopUsersByPromos(context.Context, *TopRequest) (*TopUsersResponse, error)
	mustEmbedUnimplementedStatsServiceServer()
}


type UnimplementedStatsServiceServer struct {
}

func (UnimplementedStatsServiceServer) GetPostStats(context.Context, *PostRequest) (*StatsCounters, error) {
	return nil, status.Errorf(codes.Unimplemented, "method GetPostStats not implemented")
}
func (UnimplementedStatsServiceServer) GetPostViewsDynamics(context.Context, *PostRequest) (*DynamicsResponse, error) {
	return nil, status.Errorf(codes.Unimplemented, "method GetPostViewsDynamics not implemented")
}
func (UnimplementedStatsServiceServer) GetPostLikesDynamics(context.Context, *PostRequest) (*DynamicsResponse, error) {
	return nil, status.Errorf(codes.Unimplemented, "method GetPostLikesDynamics not implemented")
}
func (UnimplementedStatsServiceServer) GetPostCommentsDynamics(context.Context, *PostRequest) (*DynamicsResponse, error) {
	return nil, status.Errorf(codes.Unimplemented, "method GetPostCommentsDynamics not implemented")
}
func (UnimplementedStatsServiceServer) GetTopPosts(context.Context, *TopRequest) (*TopPostsResponse, error) {
	return nil, status.Errorf(codes.Unimplemented, "method GetTopPosts not implemented")
}
func (UnimplementedStatsServiceServer) GetTopUsersByPosts(context.Context, *TopRequest) (*TopUsersResponse, error) {
	return nil, status.Errorf(codes.Unimplemented, "method GetTopUsersByPosts not implemented")
}
func (UnimplementedStatsServiceServer) GetPromoStats(context.Context, *PromoRequest) (*StatsCounters, error) {
	return nil, status.Errorf(codes.Unimplemented, "method GetPromoStats not implemented")
}
func (UnimplementedStatsServiceServer) GetPromoViewsDynamics(context.Context, *PromoRequest) (*DynamicsResponse, error) {
	return nil, status.Errorf(codes.Unimplemented, "method GetPromoViewsDynamics not implemented")
}
func (UnimplementedStatsServiceServer) GetPromoClicksDynamics(context.Context, *PromoRequest) (*DynamicsResponse, error) {
	return nil, status.Errorf(codes.Unimplemented, "method GetPromoClicksDynamics not implemented")
}
func (UnimplementedStatsServiceServer) GetPromoCommentsDynamics(context.Context, *PromoRequest) (*DynamicsResponse, error) {
	return nil, status.Errorf(codes.Unimplemented, "method GetPromoCommentsDynamics not implemented")
}
func (UnimplementedStatsServiceServer) GetTopPromos(context.Context, *TopRequest) (*TopPromosResponse, error) {
	return nil, status.Errorf(codes.Unimplemented, "method GetTopPromos not implemented")
}
func (UnimplementedStatsServiceServer) GetTopUsersByPromos(context.Context, *TopRequest) (*TopUsersResponse, error) {
	return nil, status.Errorf(codes.Unimplemented, "method GetTopUsersByPromos not implemented")
}
func (UnimplementedStatsServiceServer) mustEmbedUnimplementedStatsServiceServer() {}




type UnsafeStatsServiceServer interface {
	mustEmbedUnimplementedStatsServiceServer()
}

func RegisterStatsServiceServer(s *grpc.Server, srv StatsServiceServer) {
	s.RegisterService(&_StatsService_serviceDesc, srv)
}

func _StatsService_GetPostStats_Handler(srv interface{}, ctx context.Context, dec func(interface{}) error, interceptor grpc.UnaryServerInterceptor) (interface{}, error) {
	in := new(PostRequest)
	if err := dec(in); err != nil {
		return nil, err
	}
	if interceptor == nil {
		return srv.(StatsServiceServer).GetPostStats(ctx, in)
	}
	info := &grpc.UnaryServerInfo{
		Server:     srv,
		FullMethod: "/stats.StatsService/GetPostStats",
	}
	handler := func(ctx context.Context, req interface{}) (interface{}, error) {
		return srv.(StatsServiceServer).GetPostStats(ctx, req.(*PostRequest))
	}
	return interceptor(ctx, in, info, handler)
}

func _StatsService_GetPostViewsDynamics_Handler(srv interface{}, ctx context.Context, dec func(interface{}) error, interceptor grpc.UnaryServerInterceptor) (interface{}, error) {
	in := new(PostRequest)
	if err := dec(in); err != nil {
		return nil, err
	}
	if interceptor == nil {
		return srv.(StatsServiceServer).GetPostViewsDynamics(ctx, in)
	}
	info := &grpc.UnaryServerInfo{
		Server:     srv,
		FullMethod: "/stats.StatsService/GetPostViewsDynamics",
	}
	handler := func(ctx context.Context, req interface{}) (interface{}, error) {
		return srv.(StatsServiceServer).GetPostViewsDynamics(ctx, req.(*PostRequest))
	}
	return interceptor(ctx, in, info, handler)
}

func _StatsService_GetPostLikesDynamics_Handler(srv interface{}, ctx context.Context, dec func(interface{}) error, interceptor grpc.UnaryServerInterceptor) (interface{}, error) {
	in := new(PostRequest)
	if err := dec(in); err != nil {
		return nil, err
	}
	if interceptor == nil {
		return srv.(StatsServiceServer).GetPostLikesDynamics(ctx, in)
	}
	info := &grpc.UnaryServerInfo{
		Server:     srv,
		FullMethod: "/stats.StatsService/GetPostLikesDynamics",
	}
	handler := func(ctx context.Context, req interface{}) (interface{}, error) {
		return srv.(StatsServiceServer).GetPostLikesDynamics(ctx, req.(*PostRequest))
	}
	return interceptor(ctx, in, info, handler)
}

func _StatsService_GetPostCommentsDynamics_Handler(srv interface{}, ctx context.Context, dec func(interface{}) error, interceptor grpc.UnaryServerInterceptor) (interface{}, error) {
	in := new(PostRequest)
	if err := dec(in); err != nil {
		return nil, err
	}
	if interceptor == nil {
		return srv.(StatsServiceServer).GetPostCommentsDynamics(ctx, in)
	}
	info := &grpc.UnaryServerInfo{
		Server:     srv,
		FullMethod: "/stats.StatsService/GetPostCommentsDynamics",
	}
	handler := func(ctx context.Context, req interface{}) (interface{}, error) {
		return srv.(StatsServiceServer).GetPostCommentsDynamics(ctx, req.(*PostRequest))
	}
	return interceptor(ctx, in, info, handler)
}

func _StatsService_GetTopPosts_Handler(srv interface{}, ctx context.Context, dec func(interface{}) error, interceptor grpc.UnaryServerInterceptor) (interface{}, error) {
	in := new(TopRequest)
	if err := dec(in); err != nil {
		return nil, err
	}
	if interceptor == nil {
		return srv.(StatsServiceServer).GetTopPosts(ctx, in)
	}
	info := &grpc.UnaryServerInfo{
		Server:     srv,
		FullMethod: "/stats.StatsService/GetTopPosts",
	}
	handler := func(ctx context.Context, req interface{}) (interface{}, error) {
		return srv.(StatsServiceServer).GetTopPosts(ctx, req.(*TopRequest))
	}
	return interceptor(ctx, in, info, handler)
}

func _StatsService_GetTopUsersByPosts_Handler(srv interface{}, ctx context.Context, dec func(interface{}) error, interceptor grpc.UnaryServerInterceptor) (interface{}, error) {
	in := new(TopRequest)
	if err := dec(in); err != nil {
		return nil, err
	}
	if interceptor == nil {
		return srv.(StatsServiceServer).GetTopUsersByPosts(ctx, in)
	}
	info := &grpc.UnaryServerInfo{
		Server:     srv,
		FullMethod: "/stats.StatsService/GetTopUsersByPosts",
	}
	handler := func(ctx context.Context, req interface{}) (interface{}, error) {
		return srv.(StatsServiceServer).GetTopUsersByPosts(ctx, req.(*TopRequest))
	}
	return interceptor(ctx, in, info, handler)
}

func _StatsService_GetPromoStats_Handler(srv interface{}, ctx context.Context, dec func(interface{}) error, interceptor grpc.UnaryServerInterceptor) (interface{}, error) {
	in := new(PromoRequest)
	if err := dec(in); err != nil {
		return nil, err
	}
	if interceptor == nil {
		return srv.(StatsServiceServer).GetPromoStats(ctx, in)
	}
	info := &grpc.UnaryServerInfo{
		Server:     srv,
		FullMethod: "/stats.StatsService/GetPromoStats",
	}
	handler := func(ctx context.Context, req interface{}) (interface{}, error) {
		return srv.(StatsServiceServer).GetPromoStats(ctx, req.(*PromoRequest))
	}
	return interceptor(ctx, in, info, handler)
}

func _StatsService_GetPromoViewsDynamics_Handler(srv interface{}, ctx context.Context, dec func(interface{}) error, interceptor grpc.UnaryServerInterceptor) (interface{}, error) {
	in := new(PromoRequest)
	if err := dec(in); err != nil {
		return nil, err
	}
	if interceptor == nil {
		return srv.(StatsServiceServer).GetPromoViewsDynamics(ctx, in)
	}
	info := &grpc.UnaryServerInfo{
		Server:     srv,
		FullMethod: "/stats.StatsService/GetPromoViewsDynamics",
	}
	handler := func(ctx context.Context, req interface{}) (interface{}, error) {
		return srv.(StatsServiceServer).GetPromoViewsDynamics(ctx, req.(*PromoRequest))
	}
	return interceptor(ctx, in, info, handler)
}

func _StatsService_GetPromoClicksDynamics_Handler(srv interface{}, ctx context.Context, dec func(interface{}) error, interceptor grpc.UnaryServerInterceptor) (interface{}, error) {
	in := new(PromoRequest)
	if err := dec(in); err != nil {
		return nil, err
	}
	if interceptor == nil {
		return srv.(StatsServiceServer).GetPromoClicksDynamics(ctx, in)
	}
	info := &grpc.UnaryServerInfo{
		Server:     srv,
		FullMethod: "/stats.StatsService/GetPromoClicksDynamics",
	}
	handler := func(ctx context.Context, req interface{}) (interface{}, error) {
		return srv.(StatsServiceServer).GetPromoClicksDynamics(ctx, req.(*PromoRequest))
	}
	return interceptor(ctx, in, info, handler)
}

func _StatsService_GetPromoCommentsDynamics_Handler(srv interface{}, ctx context.Context, dec func(interface{}) error, interceptor grpc.UnaryServerInterceptor) (interface{}, error) {
	in := new(PromoRequest)
	if err := dec(in); err != nil {
		return nil, err
	}
	if interceptor == nil {
		return srv.(StatsServiceServer).GetPromoCommentsDynamics(ctx, in)
	}
	info := &grpc.UnaryServerInfo{
		Server:     srv,
		FullMethod: "/stats.StatsService/GetPromoCommentsDynamics",
	}
	handler := func(ctx context.Context, req interface{}) (interface{}, error) {
		return srv.(StatsServiceServer).GetPromoCommentsDynamics(ctx, req.(*PromoRequest))
	}
	return interceptor(ctx, in, info, handler)
}

func _StatsService_GetTopPromos_Handler(srv interface{}, ctx context.Context, dec func(interface{}) error, interceptor grpc.UnaryServerInterceptor) (interface{}, error) {
	in := new(TopRequest)
	if err := dec(in); err != nil {
		return nil, err
	}
	if interceptor == nil {
		return srv.(StatsServiceServer).GetTopPromos(ctx, in)
	}
	info := &grpc.UnaryServerInfo{
		Server:     srv,
		FullMethod: "/stats.StatsService/GetTopPromos",
	}
	handler := func(ctx context.Context, req interface{}) (interface{}, error) {
		return srv.(StatsServiceServer).GetTopPromos(ctx, req.(*TopRequest))
	}
	return interceptor(ctx, in, info, handler)
}

func _StatsService_GetTopUsersByPromos_Handler(srv interface{}, ctx context.Context, dec func(interface{}) error, interceptor grpc.UnaryServerInterceptor) (interface{}, error) {
	in := new(TopRequest)
	if err := dec(in); err != nil {
		return nil, err
	}
	if interceptor == nil {
		return srv.(StatsServiceServer).GetTopUsersByPromos(ctx, in)
	}
	info := &grpc.UnaryServerInfo{
		Server:     srv,
		FullMethod: "/stats.StatsService/GetTopUsersByPromos",
	}
	handler := func(ctx context.Context, req interface{}) (interface{}, error) {
		return srv.(StatsServiceServer).GetTopUsersByPromos(ctx, req.(*TopRequest))
	}
	return interceptor(ctx, in, info, handler)
}

var _StatsService_serviceDesc = grpc.ServiceDesc{
	ServiceName: "stats.StatsService",
	HandlerType: (*StatsServiceServer)(nil),
	Methods: []grpc.MethodDesc{
		{
			MethodName: "GetPostStats",
			Handler:    _StatsService_GetPostStats_Handler,
		},
		{
			MethodName: "GetPostViewsDynamics",
			Handler:    _StatsService_GetPostViewsDynamics_Handler,
		},
		{
			MethodName: "GetPostLikesDynamics",
			Handler:    _StatsService_GetPostLikesDynamics_Handler,
		},
		{
			MethodName: "GetPostCommentsDynamics",
			Handler:    _StatsService_GetPostCommentsDynamics_Handler,
		},
		{
			MethodName: "GetTopPosts",
			Handler:    _StatsService_GetTopPosts_Handler,
		},
		{
			MethodName: "GetTopUsersByPosts",
			Handler:    _StatsService_GetTopUsersByPosts_Handler,
		},
		{
			MethodName: "GetPromoStats",
			Handler:    _StatsService_GetPromoStats_Handler,
		},
		{
			MethodName: "GetPromoViewsDynamics",
			Handler:    _StatsService_GetPromoViewsDynamics_Handler,
		},
		{
			MethodName: "GetPromoClicksDynamics",
			Handler:    _StatsService_GetPromoClicksDynamics_Handler,
		},
		{
			MethodName: "GetPromoCommentsDynamics",
			Handler:    _StatsService_GetPromoCommentsDynamics_Handler,
		},
		{
			MethodName: "GetTopPromos",
			Handler:    _StatsService_GetTopPromos_Handler,
		},
		{
			MethodName: "GetTopUsersByPromos",
			Handler:    _StatsService_GetTopUsersByPromos_Handler,
		},
	},
	Streams:  []grpc.StreamDesc{},
	Metadata: "proto/stats.proto",
}
