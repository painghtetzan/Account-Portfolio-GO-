package account

import (
	"context"
	"encoding/json"
	"net/http"
	"time"

	"account-portfolio/auth"
)

type Handler struct {
	repo    *Repo
	timeout time.Duration
}

func NewHandler(repo *Repo, timeout time.Duration) *Handler {
	if timeout <= 0 {
		timeout = 5 * time.Second
	}
	return &Handler{
		repo:    repo,
		timeout: timeout,
	}
}

func (h *Handler) RegisterRoutes(mux *http.ServeMux, requireAuth func(http.Handler) http.Handler) {
	mux.Handle("GET /account-real", requireAuth(http.HandlerFunc(h.GetRealAccountHandler)))
	mux.Handle("GET /account-fake", requireAuth(http.HandlerFunc(h.GetDemoAccountHandler)))
}

func (h *Handler) GetRealAccountHandler(w http.ResponseWriter, r *http.Request) {
	userID, ok := auth.UserIDFromContext(r.Context())
	if !ok {
		writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "unauthorized"})
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), h.timeout)
	defer cancel()

	account, err := h.repo.GetRealByUserID(ctx, userID)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "failed to load real account"})
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{"account": account})
}

func (h *Handler) GetDemoAccountHandler(w http.ResponseWriter, r *http.Request) {
	userID, ok := auth.UserIDFromContext(r.Context())
	if !ok {
		writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "unauthorized"})
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), h.timeout)
	defer cancel()

	account, err := h.repo.GetDemoByUserID(ctx, userID)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "failed to load demo account"})
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{"account": account})
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}
