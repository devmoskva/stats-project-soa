package handlers

import "github.com/gorilla/mux"


func Register(r *mux.Router, h *Handlers) {
	r.HandleFunc("/healthz", h.Healthz).Methods("GET")

	api := r.PathPrefix("/api/v1").Subrouter()

	
	
	
	
	api.HandleFunc("/posts/top", h.GetTopPosts).Methods("GET")
	api.HandleFunc("/posts/top-users", h.GetTopUsersByPosts).Methods("GET")
	api.HandleFunc("/posts/{id}/stats", h.GetPostStats).Methods("GET")
	api.HandleFunc("/posts/{id}/dynamics/views", h.GetPostViewsDynamics).Methods("GET")
	api.HandleFunc("/posts/{id}/dynamics/likes", h.GetPostLikesDynamics).Methods("GET")
	api.HandleFunc("/posts/{id}/dynamics/comments", h.GetPostCommentsDynamics).Methods("GET")

	
	api.HandleFunc("/promos/top", h.GetTopPromos).Methods("GET")
	api.HandleFunc("/promos/top-users", h.GetTopUsersByPromos).Methods("GET")
	api.HandleFunc("/promos/{id}/stats", h.GetPromoStats).Methods("GET")
	api.HandleFunc("/promos/{id}/dynamics/views", h.GetPromoViewsDynamics).Methods("GET")
	api.HandleFunc("/promos/{id}/dynamics/clicks", h.GetPromoClicksDynamics).Methods("GET")
	api.HandleFunc("/promos/{id}/dynamics/comments", h.GetPromoCommentsDynamics).Methods("GET")
}
