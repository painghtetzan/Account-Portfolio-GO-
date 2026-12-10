package portfolio

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"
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
	mux.Handle("GET /portfolio-real", requireAuth(http.HandlerFunc(h.GetRealPortfolioHandler)))
	mux.Handle("GET /portfolio-fake", requireAuth(http.HandlerFunc(h.GetDemoPortfolioHandler)))
}

func (h *Handler) GetRealPortfolioHandler(w http.ResponseWriter, r *http.Request) {
	userID, ok := auth.UserIDFromContext(r.Context())
	if !ok {
		writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "unauthorized"})
		return
	}

	accountID := strings.TrimSpace(r.URL.Query().Get("account_id"))

	ctx, cancel := context.WithTimeout(r.Context(), h.timeout)
	defer cancel()

	positions, err := h.repo.GetRealByUserID(ctx, userID, accountID)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "failed to load real portfolio"})
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{"positions": positions})
}

func (h *Handler) GetDemoPortfolioHandler(w http.ResponseWriter, r *http.Request) {
	userID, ok := auth.UserIDFromContext(r.Context())
	if !ok {
		writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "unauthorized"})
		return
	}

	accountID := strings.TrimSpace(r.URL.Query().Get("account_id"))

	ctx, cancel := context.WithTimeout(r.Context(), h.timeout)
	defer cancel()

	positions, err := h.repo.GetDemoByUserID(ctx, userID, accountID)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "failed to load demo portfolio"})
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{"positions": positions})
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}
