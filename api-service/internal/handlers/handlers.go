package handlers

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"time"

	"github.com/gorilla/mux"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	statspb "github.com/example/stats-project/proto"
)


type Handlers struct {
	stats statspb.StatsServiceClient
}

func New(stats statspb.StatsServiceClient) *Handlers {
	return &Handlers{stats: stats}
}



func writeJSON(w http.ResponseWriter, statusCode int, body any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(statusCode)
	_ = json.NewEncoder(w).Encode(body)
}

type errorBody struct {
	Error string `json:"error"`
}


func writeGRPCError(w http.ResponseWriter, err error) {
	st, ok := status.FromError(err)
	if !ok {
		writeJSON(w, http.StatusInternalServerError, errorBody{Error: err.Error()})
		return
	}
	switch st.Code() {
	case codes.InvalidArgument, codes.FailedPrecondition:
		writeJSON(w, http.StatusBadRequest, errorBody{Error: st.Message()})
	case codes.NotFound:
		writeJSON(w, http.StatusNotFound, errorBody{Error: st.Message()})
	case codes.Unauthenticated:
		writeJSON(w, http.StatusUnauthorized, errorBody{Error: st.Message()})
	case codes.PermissionDenied:
		writeJSON(w, http.StatusForbidden, errorBody{Error: st.Message()})
	case codes.DeadlineExceeded:
		writeJSON(w, http.StatusGatewayTimeout, errorBody{Error: st.Message()})
	case codes.Unavailable:
		writeJSON(w, http.StatusServiceUnavailable, errorBody{Error: st.Message()})
	default:
		writeJSON(w, http.StatusInternalServerError, errorBody{Error: st.Message()})
	}
}

func (h *Handlers) ctx(r *http.Request) (context.Context, context.CancelFunc) {
	return context.WithTimeout(r.Context(), 10*time.Second)
}


func pathParam(r *http.Request, key string) (string, error) {
	v, ok := mux.Vars(r)[key]
	if !ok || v == "" {
		return "", errors.New("missing path parameter: " + key)
	}
	return v, nil
}



type countersDTO struct {
	Views    uint64 `json:"views"`
	Likes    uint64 `json:"likes"`
	Comments uint64 `json:"comments"`
	Clicks   uint64 `json:"clicks"`
}

type dynamicsPointDTO struct {
	Date  string `json:"date"`
	Count uint64 `json:"count"`
}

type dynamicsDTO struct {
	Points []dynamicsPointDTO `json:"points"`
}

type topPostDTO struct {
	PostID string `json:"post_id"`
	Count  uint64 `json:"count"`
}

type topPromoDTO struct {
	PromoID string `json:"promo_id"`
	Count   uint64 `json:"count"`
}

type topUserDTO struct {
	UserID string `json:"user_id"`
	Count  uint64 `json:"count"`
}

type topPostsDTO struct {
	Entries []topPostDTO `json:"entries"`
}

type topPromosDTO struct {
	Entries []topPromoDTO `json:"entries"`
}

type topUsersDTO struct {
	Entries []topUserDTO `json:"entries"`
}

func dynamicsFromProto(resp *statspb.DynamicsResponse) dynamicsDTO {
	out := dynamicsDTO{Points: make([]dynamicsPointDTO, 0, len(resp.GetPoints()))}
	for _, p := range resp.GetPoints() {
		out.Points = append(out.Points, dynamicsPointDTO{Date: p.GetDate(), Count: p.GetCount()})
	}
	return out
}




func (h *Handlers) GetPostStats(w http.ResponseWriter, r *http.Request) {
	id, err := pathParam(r, "id")
	if err != nil {
		writeJSON(w, http.StatusBadRequest, errorBody{Error: err.Error()})
		return
	}
	ctx, cancel := h.ctx(r)
	defer cancel()
	resp, err := h.stats.GetPostStats(ctx, &statspb.PostRequest{PostId: id})
	if err != nil {
		writeGRPCError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, countersDTO{
		Views: resp.GetViews(), Likes: resp.GetLikes(),
		Comments: resp.GetComments(), Clicks: resp.GetClicks(),
	})
}


func (h *Handlers) GetPostViewsDynamics(w http.ResponseWriter, r *http.Request) {
	h.postDynamics(w, r, "views")
}


func (h *Handlers) GetPostLikesDynamics(w http.ResponseWriter, r *http.Request) {
	h.postDynamics(w, r, "likes")
}


func (h *Handlers) GetPostCommentsDynamics(w http.ResponseWriter, r *http.Request) {
	h.postDynamics(w, r, "comments")
}

func (h *Handlers) postDynamics(w http.ResponseWriter, r *http.Request, kind string) {
	id, err := pathParam(r, "id")
	if err != nil {
		writeJSON(w, http.StatusBadRequest, errorBody{Error: err.Error()})
		return
	}
	ctx, cancel := h.ctx(r)
	defer cancel()

	req := &statspb.PostRequest{PostId: id}
	var resp *statspb.DynamicsResponse
	switch kind {
	case "views":
		resp, err = h.stats.GetPostViewsDynamics(ctx, req)
	case "likes":
		resp, err = h.stats.GetPostLikesDynamics(ctx, req)
	case "comments":
		resp, err = h.stats.GetPostCommentsDynamics(ctx, req)
	default:
		writeJSON(w, http.StatusBadRequest, errorBody{Error: "unknown dynamics type"})
		return
	}
	if err != nil {
		writeGRPCError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, dynamicsFromProto(resp))
}


func (h *Handlers) GetTopPosts(w http.ResponseWriter, r *http.Request) {
	metric := r.URL.Query().Get("metric")
	if metric == "" {
		writeJSON(w, http.StatusBadRequest, errorBody{Error: "metric query parameter is required (view|like|comment)"})
		return
	}
	ctx, cancel := h.ctx(r)
	defer cancel()
	resp, err := h.stats.GetTopPosts(ctx, &statspb.TopRequest{Metric: metric})
	if err != nil {
		writeGRPCError(w, err)
		return
	}
	out := topPostsDTO{Entries: make([]topPostDTO, 0, len(resp.GetEntries()))}
	for _, e := range resp.GetEntries() {
		out.Entries = append(out.Entries, topPostDTO{PostID: e.GetPostId(), Count: e.GetCount()})
	}
	writeJSON(w, http.StatusOK, out)
}


func (h *Handlers) GetTopUsersByPosts(w http.ResponseWriter, r *http.Request) {
	metric := r.URL.Query().Get("metric")
	if metric == "" {
		writeJSON(w, http.StatusBadRequest, errorBody{Error: "metric query parameter is required (view|like|comment)"})
		return
	}
	ctx, cancel := h.ctx(r)
	defer cancel()
	resp, err := h.stats.GetTopUsersByPosts(ctx, &statspb.TopRequest{Metric: metric})
	if err != nil {
		writeGRPCError(w, err)
		return
	}
	out := topUsersDTO{Entries: make([]topUserDTO, 0, len(resp.GetEntries()))}
	for _, e := range resp.GetEntries() {
		out.Entries = append(out.Entries, topUserDTO{UserID: e.GetUserId(), Count: e.GetCount()})
	}
	writeJSON(w, http.StatusOK, out)
}




func (h *Handlers) GetPromoStats(w http.ResponseWriter, r *http.Request) {
	id, err := pathParam(r, "id")
	if err != nil {
		writeJSON(w, http.StatusBadRequest, errorBody{Error: err.Error()})
		return
	}
	ctx, cancel := h.ctx(r)
	defer cancel()
	resp, err := h.stats.GetPromoStats(ctx, &statspb.PromoRequest{PromoId: id})
	if err != nil {
		writeGRPCError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, countersDTO{
		Views: resp.GetViews(), Likes: resp.GetLikes(),
		Comments: resp.GetComments(), Clicks: resp.GetClicks(),
	})
}

func (h *Handlers) GetPromoViewsDynamics(w http.ResponseWriter, r *http.Request) {
	h.promoDynamics(w, r, "views")
}

func (h *Handlers) GetPromoClicksDynamics(w http.ResponseWriter, r *http.Request) {
	h.promoDynamics(w, r, "clicks")
}

func (h *Handlers) GetPromoCommentsDynamics(w http.ResponseWriter, r *http.Request) {
	h.promoDynamics(w, r, "comments")
}

func (h *Handlers) promoDynamics(w http.ResponseWriter, r *http.Request, kind string) {
	id, err := pathParam(r, "id")
	if err != nil {
		writeJSON(w, http.StatusBadRequest, errorBody{Error: err.Error()})
		return
	}
	ctx, cancel := h.ctx(r)
	defer cancel()

	req := &statspb.PromoRequest{PromoId: id}
	var resp *statspb.DynamicsResponse
	switch kind {
	case "views":
		resp, err = h.stats.GetPromoViewsDynamics(ctx, req)
	case "clicks":
		resp, err = h.stats.GetPromoClicksDynamics(ctx, req)
	case "comments":
		resp, err = h.stats.GetPromoCommentsDynamics(ctx, req)
	default:
		writeJSON(w, http.StatusBadRequest, errorBody{Error: "unknown dynamics type"})
		return
	}
	if err != nil {
		writeGRPCError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, dynamicsFromProto(resp))
}


func (h *Handlers) GetTopPromos(w http.ResponseWriter, r *http.Request) {
	metric := r.URL.Query().Get("metric")
	if metric == "" {
		writeJSON(w, http.StatusBadRequest, errorBody{Error: "metric query parameter is required (view|click|comment)"})
		return
	}
	ctx, cancel := h.ctx(r)
	defer cancel()
	resp, err := h.stats.GetTopPromos(ctx, &statspb.TopRequest{Metric: metric})
	if err != nil {
		writeGRPCError(w, err)
		return
	}
	out := topPromosDTO{Entries: make([]topPromoDTO, 0, len(resp.GetEntries()))}
	for _, e := range resp.GetEntries() {
		out.Entries = append(out.Entries, topPromoDTO{PromoID: e.GetPromoId(), Count: e.GetCount()})
	}
	writeJSON(w, http.StatusOK, out)
}


func (h *Handlers) GetTopUsersByPromos(w http.ResponseWriter, r *http.Request) {
	metric := r.URL.Query().Get("metric")
	if metric == "" {
		writeJSON(w, http.StatusBadRequest, errorBody{Error: "metric query parameter is required (view|click|comment)"})
		return
	}
	ctx, cancel := h.ctx(r)
	defer cancel()
	resp, err := h.stats.GetTopUsersByPromos(ctx, &statspb.TopRequest{Metric: metric})
	if err != nil {
		writeGRPCError(w, err)
		return
	}
	out := topUsersDTO{Entries: make([]topUserDTO, 0, len(resp.GetEntries()))}
	for _, e := range resp.GetEntries() {
		out.Entries = append(out.Entries, topUserDTO{UserID: e.GetUserId(), Count: e.GetCount()})
	}
	writeJSON(w, http.StatusOK, out)
}




func (h *Handlers) Healthz(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}
