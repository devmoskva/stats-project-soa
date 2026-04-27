package handlers_test

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gorilla/mux"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	statspb "github.com/example/stats-project/proto"

	"github.com/example/stats-project/api-service/internal/handlers"
)


type fakeStatsClient struct {
	
	postStats     *statspb.StatsCounters
	postStatsErr  error
	promoStats    *statspb.StatsCounters
	promoStatsErr error
	dynamics      *statspb.DynamicsResponse
	dynamicsErr   error
	topPosts      *statspb.TopPostsResponse
	topPostsErr   error
	topPromos     *statspb.TopPromosResponse
	topPromosErr  error
	topUsers      *statspb.TopUsersResponse
	topUsersErr   error

	
	lastMetric   string
	lastPostID   string
	lastPromoID  string
	calledMethod string
}

func (f *fakeStatsClient) GetPostStats(ctx context.Context, in *statspb.PostRequest, opts ...grpc.CallOption) (*statspb.StatsCounters, error) {
	f.calledMethod = "GetPostStats"
	f.lastPostID = in.GetPostId()
	return f.postStats, f.postStatsErr
}
func (f *fakeStatsClient) GetPostViewsDynamics(ctx context.Context, in *statspb.PostRequest, opts ...grpc.CallOption) (*statspb.DynamicsResponse, error) {
	f.calledMethod = "GetPostViewsDynamics"
	f.lastPostID = in.GetPostId()
	return f.dynamics, f.dynamicsErr
}
func (f *fakeStatsClient) GetPostLikesDynamics(ctx context.Context, in *statspb.PostRequest, opts ...grpc.CallOption) (*statspb.DynamicsResponse, error) {
	f.calledMethod = "GetPostLikesDynamics"
	f.lastPostID = in.GetPostId()
	return f.dynamics, f.dynamicsErr
}
func (f *fakeStatsClient) GetPostCommentsDynamics(ctx context.Context, in *statspb.PostRequest, opts ...grpc.CallOption) (*statspb.DynamicsResponse, error) {
	f.calledMethod = "GetPostCommentsDynamics"
	f.lastPostID = in.GetPostId()
	return f.dynamics, f.dynamicsErr
}
func (f *fakeStatsClient) GetTopPosts(ctx context.Context, in *statspb.TopRequest, opts ...grpc.CallOption) (*statspb.TopPostsResponse, error) {
	f.calledMethod = "GetTopPosts"
	f.lastMetric = in.GetMetric()
	return f.topPosts, f.topPostsErr
}
func (f *fakeStatsClient) GetTopUsersByPosts(ctx context.Context, in *statspb.TopRequest, opts ...grpc.CallOption) (*statspb.TopUsersResponse, error) {
	f.calledMethod = "GetTopUsersByPosts"
	f.lastMetric = in.GetMetric()
	return f.topUsers, f.topUsersErr
}
func (f *fakeStatsClient) GetPromoStats(ctx context.Context, in *statspb.PromoRequest, opts ...grpc.CallOption) (*statspb.StatsCounters, error) {
	f.calledMethod = "GetPromoStats"
	f.lastPromoID = in.GetPromoId()
	return f.promoStats, f.promoStatsErr
}
func (f *fakeStatsClient) GetPromoViewsDynamics(ctx context.Context, in *statspb.PromoRequest, opts ...grpc.CallOption) (*statspb.DynamicsResponse, error) {
	f.calledMethod = "GetPromoViewsDynamics"
	f.lastPromoID = in.GetPromoId()
	return f.dynamics, f.dynamicsErr
}
func (f *fakeStatsClient) GetPromoClicksDynamics(ctx context.Context, in *statspb.PromoRequest, opts ...grpc.CallOption) (*statspb.DynamicsResponse, error) {
	f.calledMethod = "GetPromoClicksDynamics"
	f.lastPromoID = in.GetPromoId()
	return f.dynamics, f.dynamicsErr
}
func (f *fakeStatsClient) GetPromoCommentsDynamics(ctx context.Context, in *statspb.PromoRequest, opts ...grpc.CallOption) (*statspb.DynamicsResponse, error) {
	f.calledMethod = "GetPromoCommentsDynamics"
	f.lastPromoID = in.GetPromoId()
	return f.dynamics, f.dynamicsErr
}
func (f *fakeStatsClient) GetTopPromos(ctx context.Context, in *statspb.TopRequest, opts ...grpc.CallOption) (*statspb.TopPromosResponse, error) {
	f.calledMethod = "GetTopPromos"
	f.lastMetric = in.GetMetric()
	return f.topPromos, f.topPromosErr
}
func (f *fakeStatsClient) GetTopUsersByPromos(ctx context.Context, in *statspb.TopRequest, opts ...grpc.CallOption) (*statspb.TopUsersResponse, error) {
	f.calledMethod = "GetTopUsersByPromos"
	f.lastMetric = in.GetMetric()
	return f.topUsers, f.topUsersErr
}



func newTestRouter(f *fakeStatsClient) *mux.Router {
	r := mux.NewRouter()
	handlers.Register(r, handlers.New(f))
	return r
}

func do(t *testing.T, r http.Handler, method, path string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(method, path, nil)
	rr := httptest.NewRecorder()
	r.ServeHTTP(rr, req)
	return rr
}



func TestGetPostStats_OK(t *testing.T) {
	f := &fakeStatsClient{
		postStats: &statspb.StatsCounters{Views: 10, Likes: 2, Comments: 1},
	}
	rr := do(t, newTestRouter(f), "GET", "/api/v1/posts/p-1/stats")

	require.Equal(t, http.StatusOK, rr.Code)
	var body struct {
		Views    uint64 `json:"views"`
		Likes    uint64 `json:"likes"`
		Comments uint64 `json:"comments"`
	}
	require.NoError(t, json.Unmarshal(rr.Body.Bytes(), &body))
	assert.Equal(t, uint64(10), body.Views)
	assert.Equal(t, uint64(2), body.Likes)
	assert.Equal(t, uint64(1), body.Comments)
	assert.Equal(t, "p-1", f.lastPostID)
}

func TestGetPostStats_UpstreamInvalidArgMappedTo400(t *testing.T) {
	f := &fakeStatsClient{
		postStatsErr: status.Error(codes.InvalidArgument, "bad id"),
	}
	rr := do(t, newTestRouter(f), "GET", "/api/v1/posts/anything/stats")
	assert.Equal(t, http.StatusBadRequest, rr.Code)
}

func TestGetPostStats_UpstreamInternalMappedTo500(t *testing.T) {
	f := &fakeStatsClient{
		postStatsErr: errors.New("generic non-grpc error"),
	}
	rr := do(t, newTestRouter(f), "GET", "/api/v1/posts/p-1/stats")
	assert.Equal(t, http.StatusInternalServerError, rr.Code)
}

func TestGetPostStats_UpstreamUnavailableMappedTo503(t *testing.T) {
	f := &fakeStatsClient{
		postStatsErr: status.Error(codes.Unavailable, "down"),
	}
	rr := do(t, newTestRouter(f), "GET", "/api/v1/posts/p-1/stats")
	assert.Equal(t, http.StatusServiceUnavailable, rr.Code)
}

func TestGetPostLikesDynamics_OK(t *testing.T) {
	f := &fakeStatsClient{
		dynamics: &statspb.DynamicsResponse{
			Points: []*statspb.DynamicsPoint{
				{Date: "2026-04-01", Count: 5},
				{Date: "2026-04-02", Count: 3},
			},
		},
	}
	rr := do(t, newTestRouter(f), "GET", "/api/v1/posts/p-1/dynamics/likes")
	require.Equal(t, http.StatusOK, rr.Code)
	assert.Equal(t, "GetPostLikesDynamics", f.calledMethod)

	var body struct {
		Points []struct {
			Date  string `json:"date"`
			Count uint64 `json:"count"`
		} `json:"points"`
	}
	require.NoError(t, json.Unmarshal(rr.Body.Bytes(), &body))
	require.Len(t, body.Points, 2)
	assert.Equal(t, "2026-04-01", body.Points[0].Date)
	assert.Equal(t, uint64(5), body.Points[0].Count)
}

func TestGetTopPosts_RequiresMetric(t *testing.T) {
	f := &fakeStatsClient{}
	rr := do(t, newTestRouter(f), "GET", "/api/v1/posts/top")
	assert.Equal(t, http.StatusBadRequest, rr.Code)
	assert.Empty(t, f.calledMethod, "client should not be called without metric")
}

func TestGetTopPosts_PassesMetricThrough(t *testing.T) {
	f := &fakeStatsClient{
		topPosts: &statspb.TopPostsResponse{
			Entries: []*statspb.TopPostEntry{{PostId: "p-1", Count: 99}},
		},
	}
	rr := do(t, newTestRouter(f), "GET", "/api/v1/posts/top?metric=like")
	require.Equal(t, http.StatusOK, rr.Code)
	assert.Equal(t, "like", f.lastMetric)

	var body struct {
		Entries []struct {
			PostID string `json:"post_id"`
			Count  uint64 `json:"count"`
		} `json:"entries"`
	}
	require.NoError(t, json.Unmarshal(rr.Body.Bytes(), &body))
	require.Len(t, body.Entries, 1)
	assert.Equal(t, "p-1", body.Entries[0].PostID)
	assert.Equal(t, uint64(99), body.Entries[0].Count)
}

func TestGetTopPosts_DoesNotSwallowId(t *testing.T) {
	
	
	f := &fakeStatsClient{
		topPosts: &statspb.TopPostsResponse{},
	}
	_ = do(t, newTestRouter(f), "GET", "/api/v1/posts/top?metric=view")
	assert.Equal(t, "GetTopPosts", f.calledMethod)
}

func TestGetPromoStats_OK(t *testing.T) {
	f := &fakeStatsClient{
		promoStats: &statspb.StatsCounters{Views: 50, Clicks: 12, Comments: 3},
	}
	rr := do(t, newTestRouter(f), "GET", "/api/v1/promos/pr-1/stats")
	require.Equal(t, http.StatusOK, rr.Code)

	var body struct {
		Clicks uint64 `json:"clicks"`
	}
	require.NoError(t, json.Unmarshal(rr.Body.Bytes(), &body))
	assert.Equal(t, uint64(12), body.Clicks)
	assert.Equal(t, "pr-1", f.lastPromoID)
}

func TestGetPromoClicksDynamics_OK(t *testing.T) {
	f := &fakeStatsClient{
		dynamics: &statspb.DynamicsResponse{
			Points: []*statspb.DynamicsPoint{{Date: "2026-04-02", Count: 7}},
		},
	}
	rr := do(t, newTestRouter(f), "GET", "/api/v1/promos/pr-1/dynamics/clicks")
	require.Equal(t, http.StatusOK, rr.Code)
	assert.Equal(t, "GetPromoClicksDynamics", f.calledMethod)
}

func TestGetTopUsersByPromos_RequiresMetric(t *testing.T) {
	f := &fakeStatsClient{}
	rr := do(t, newTestRouter(f), "GET", "/api/v1/promos/top-users")
	assert.Equal(t, http.StatusBadRequest, rr.Code)
}

func TestGetTopUsersByPromos_OK(t *testing.T) {
	f := &fakeStatsClient{
		topUsers: &statspb.TopUsersResponse{
			Entries: []*statspb.TopUserEntry{{UserId: "u-7", Count: 42}},
		},
	}
	rr := do(t, newTestRouter(f), "GET", "/api/v1/promos/top-users?metric=click")
	require.Equal(t, http.StatusOK, rr.Code)
	assert.Equal(t, "click", f.lastMetric)

	var body struct {
		Entries []struct {
			UserID string `json:"user_id"`
			Count  uint64 `json:"count"`
		} `json:"entries"`
	}
	require.NoError(t, json.Unmarshal(rr.Body.Bytes(), &body))
	require.Len(t, body.Entries, 1)
	assert.Equal(t, "u-7", body.Entries[0].UserID)
}

func TestHealthz(t *testing.T) {
	f := &fakeStatsClient{}
	rr := do(t, newTestRouter(f), "GET", "/healthz")
	assert.Equal(t, http.StatusOK, rr.Code)
}
