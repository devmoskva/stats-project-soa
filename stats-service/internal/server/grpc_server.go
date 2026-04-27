package server

import (
	"context"
	"time"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	statspb "github.com/example/stats-project/proto"
	"github.com/example/stats-project/stats-service/internal/models"
	"github.com/example/stats-project/stats-service/internal/repository"
	"github.com/example/stats-project/stats-service/internal/service"
)


type GRPCServer struct {
	statspb.UnimplementedStatsServiceServer
	svc *service.StatsService
}

func New(svc *service.StatsService) *GRPCServer {
	return &GRPCServer{svc: svc}
}



func dynamicsToProto(points []repository.DailyPoint) *statspb.DynamicsResponse {
	out := &statspb.DynamicsResponse{
		Points: make([]*statspb.DynamicsPoint, 0, len(points)),
	}
	for _, p := range points {
		out.Points = append(out.Points, &statspb.DynamicsPoint{
			Date:  p.Date.Format("2006-01-02"),
			Count: p.Count,
		})
	}
	return out
}

func countersToProto(c repository.Counters) *statspb.StatsCounters {
	return &statspb.StatsCounters{
		Views:    c.Views,
		Likes:    c.Likes,
		Comments: c.Comments,
		Clicks:   c.Clicks,
	}
}



func (s *GRPCServer) GetPostStats(ctx context.Context, req *statspb.PostRequest) (*statspb.StatsCounters, error) {
	if req.GetPostId() == "" {
		return nil, status.Error(codes.InvalidArgument, "post_id is required")
	}
	c, err := s.svc.Counters(ctx, models.EntityPost, req.GetPostId())
	if err != nil {
		return nil, status.Errorf(codes.Internal, "counters: %v", err)
	}
	return countersToProto(c), nil
}

func (s *GRPCServer) GetPostViewsDynamics(ctx context.Context, req *statspb.PostRequest) (*statspb.DynamicsResponse, error) {
	return s.postDynamics(ctx, req.GetPostId(), models.ActionView)
}

func (s *GRPCServer) GetPostLikesDynamics(ctx context.Context, req *statspb.PostRequest) (*statspb.DynamicsResponse, error) {
	return s.postDynamics(ctx, req.GetPostId(), models.ActionLike)
}

func (s *GRPCServer) GetPostCommentsDynamics(ctx context.Context, req *statspb.PostRequest) (*statspb.DynamicsResponse, error) {
	return s.postDynamics(ctx, req.GetPostId(), models.ActionComment)
}

func (s *GRPCServer) postDynamics(ctx context.Context, id string, action models.Action) (*statspb.DynamicsResponse, error) {
	if id == "" {
		return nil, status.Error(codes.InvalidArgument, "post_id is required")
	}
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	points, err := s.svc.Dynamics(ctx, models.EntityPost, id, action)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "dynamics: %v", err)
	}
	return dynamicsToProto(points), nil
}

func (s *GRPCServer) GetTopPosts(ctx context.Context, req *statspb.TopRequest) (*statspb.TopPostsResponse, error) {
	entries, err := s.svc.TopEntities(ctx, models.EntityPost, req.GetMetric())
	if err != nil {
		return nil, status.Errorf(codes.InvalidArgument, "top posts: %v", err)
	}
	out := &statspb.TopPostsResponse{Entries: make([]*statspb.TopPostEntry, 0, len(entries))}
	for _, e := range entries {
		out.Entries = append(out.Entries, &statspb.TopPostEntry{PostId: e.ID, Count: e.Count})
	}
	return out, nil
}

func (s *GRPCServer) GetTopUsersByPosts(ctx context.Context, req *statspb.TopRequest) (*statspb.TopUsersResponse, error) {
	entries, err := s.svc.TopUsers(ctx, models.EntityPost, req.GetMetric())
	if err != nil {
		return nil, status.Errorf(codes.InvalidArgument, "top users by posts: %v", err)
	}
	out := &statspb.TopUsersResponse{Entries: make([]*statspb.TopUserEntry, 0, len(entries))}
	for _, e := range entries {
		out.Entries = append(out.Entries, &statspb.TopUserEntry{UserId: e.ID, Count: e.Count})
	}
	return out, nil
}



func (s *GRPCServer) GetPromoStats(ctx context.Context, req *statspb.PromoRequest) (*statspb.StatsCounters, error) {
	if req.GetPromoId() == "" {
		return nil, status.Error(codes.InvalidArgument, "promo_id is required")
	}
	c, err := s.svc.Counters(ctx, models.EntityPromo, req.GetPromoId())
	if err != nil {
		return nil, status.Errorf(codes.Internal, "counters: %v", err)
	}
	return countersToProto(c), nil
}

func (s *GRPCServer) GetPromoViewsDynamics(ctx context.Context, req *statspb.PromoRequest) (*statspb.DynamicsResponse, error) {
	return s.promoDynamics(ctx, req.GetPromoId(), models.ActionView)
}

func (s *GRPCServer) GetPromoClicksDynamics(ctx context.Context, req *statspb.PromoRequest) (*statspb.DynamicsResponse, error) {
	return s.promoDynamics(ctx, req.GetPromoId(), models.ActionClick)
}

func (s *GRPCServer) GetPromoCommentsDynamics(ctx context.Context, req *statspb.PromoRequest) (*statspb.DynamicsResponse, error) {
	return s.promoDynamics(ctx, req.GetPromoId(), models.ActionComment)
}

func (s *GRPCServer) promoDynamics(ctx context.Context, id string, action models.Action) (*statspb.DynamicsResponse, error) {
	if id == "" {
		return nil, status.Error(codes.InvalidArgument, "promo_id is required")
	}
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	points, err := s.svc.Dynamics(ctx, models.EntityPromo, id, action)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "dynamics: %v", err)
	}
	return dynamicsToProto(points), nil
}

func (s *GRPCServer) GetTopPromos(ctx context.Context, req *statspb.TopRequest) (*statspb.TopPromosResponse, error) {
	entries, err := s.svc.TopEntities(ctx, models.EntityPromo, req.GetMetric())
	if err != nil {
		return nil, status.Errorf(codes.InvalidArgument, "top promos: %v", err)
	}
	out := &statspb.TopPromosResponse{Entries: make([]*statspb.TopPromoEntry, 0, len(entries))}
	for _, e := range entries {
		out.Entries = append(out.Entries, &statspb.TopPromoEntry{PromoId: e.ID, Count: e.Count})
	}
	return out, nil
}

func (s *GRPCServer) GetTopUsersByPromos(ctx context.Context, req *statspb.TopRequest) (*statspb.TopUsersResponse, error) {
	entries, err := s.svc.TopUsers(ctx, models.EntityPromo, req.GetMetric())
	if err != nil {
		return nil, status.Errorf(codes.InvalidArgument, "top users by promos: %v", err)
	}
	out := &statspb.TopUsersResponse{Entries: make([]*statspb.TopUserEntry, 0, len(entries))}
	for _, e := range entries {
		out.Entries = append(out.Entries, &statspb.TopUserEntry{UserId: e.ID, Count: e.Count})
	}
	return out, nil
}
