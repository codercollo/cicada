package cluster

import (
	"context"
	"encoding/json"
	"net/http"
	"time"
)

type Server struct {
	coord *Coordinator
}

func NewServer(coord *Coordinator) *Server {
	return &Server{coord: coord}
}

func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /cluster/topology", s.handleTopology)
	mux.HandleFunc("POST /cluster/leases/claim", s.handleClaimLease)
	return mux
}

func (s *Server) handleTopology(w http.ResponseWriter, _ *http.Request) {
	leaderID, term, _ := s.coord.raft.State()
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]any{
		"leader_id": leaderID,
		"term":      term,
		"nodes":     s.coord.membership.AliveMembers(),
		"leases":    s.coord.raft.FSM().Leases(),
	})
}

func (s *Server) handleClaimLease(w http.ResponseWriter, r *http.Request) {
	var req struct {
		ShopID int64  `json:"shop_id"`
		Slug   string `json:"slug"`
		TTLSec int    `json:"ttl_sec"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid body", http.StatusBadRequest)
		return
	}
	ttl := time.Duration(req.TTLSec) * time.Second
	if ttl <= 0 {
		ttl = 30 * time.Second
	}
	lease, err := s.coord.AssignShop(req.ShopID, req.Slug, ttl, time.Now().UTC())
	if err != nil {
		http.Error(w, err.Error(), http.StatusConflict)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	_ = json.NewEncoder(w).Encode(lease)
}

func (s *Server) ServeContext(ctx context.Context, srv *http.Server) error {
	errCh := make(chan error, 1)
	go func() { errCh <- srv.ListenAndServe() }()
	select {
	case <-ctx.Done():
		_ = srv.Close()
		return ctx.Err()
	case err := <-errCh:
		return err
	}
}
