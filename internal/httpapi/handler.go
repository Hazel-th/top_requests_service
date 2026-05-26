package httpapi

import (
	"encoding/json"
	"net/http"
	"time"

	"top_req_service/internal/domain"
	"top_req_service/internal/top"
)

type TopProvider interface {
	Top(limit int) top.CachedTop
}

type StopListManager interface {
	Add(query string) (string, error)
	Remove(query string) (string, error)
	Snapshot() []string
}

type Handler struct {
	topProvider    TopProvider
	stopList       StopListManager
	windowSeconds  int
	limitValidator LimitValidator
}

type topSearchesResponse struct {
	Items         []domain.TopItem `json:"items"`
	WindowSeconds int              `json:"window_seconds"`
	GeneratedAt   string           `json:"generated_at"`
}

type stopListRequest struct {
	Query string `json:"query"`
}

type stopListResponse struct {
	Items []string `json:"items"`
	Count int      `json:"count"`
}

type stopListMutationResponse struct {
	Query string `json:"query"`
}

type healthResponse struct {
	Status string `json:"status"`
}

type errorResponse struct {
	Error string `json:"error"`
}

func NewHandler(topProvider TopProvider, stopList StopListManager, windowSeconds, defaultLimit, maxLimit int) *Handler {
	return &Handler{
		topProvider:    topProvider,
		stopList:       stopList,
		windowSeconds:  windowSeconds,
		limitValidator: NewLimitValidator(defaultLimit, maxLimit),
	}
}

func (h *Handler) Routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", h.handleHealth)
	mux.HandleFunc("GET /v1/top-searches", h.handleTopSearches)
	mux.HandleFunc("GET /v1/stop-list", h.handleGetStopList)
	mux.HandleFunc("POST /v1/stop-list", h.handleAddStopListQuery)
	mux.HandleFunc("DELETE /v1/stop-list", h.handleDeleteStopListQuery)
	return mux
}

func (h *Handler) handleHealth(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, healthResponse{Status: "ok"})
}

func (h *Handler) handleTopSearches(w http.ResponseWriter, r *http.Request) {
	limit, err := h.limitValidator.Parse(r.URL.Query().Get("limit"))
	if err != nil {
		writeJSON(w, http.StatusBadRequest, errorResponse{Error: "limit must be an integer between 1 and 1000"})
		return
	}

	cachedTop := h.topProvider.Top(limit)
	items := cachedTop.Items
	if items == nil {
		items = []domain.TopItem{}
	}

	writeJSON(w, http.StatusOK, topSearchesResponse{
		Items:         items,
		WindowSeconds: h.windowSeconds,
		GeneratedAt:   cachedTop.GeneratedAt.UTC().Format(time.RFC3339Nano),
	})
}

func (h *Handler) handleGetStopList(w http.ResponseWriter, r *http.Request) {
	items := h.stopList.Snapshot()
	if items == nil {
		items = []string{}
	}

	writeJSON(w, http.StatusOK, stopListResponse{
		Items: items,
		Count: len(items),
	})
}

func (h *Handler) handleAddStopListQuery(w http.ResponseWriter, r *http.Request) {
	var payload stopListRequest
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		writeJSON(w, http.StatusBadRequest, errorResponse{Error: "invalid json"})
		return
	}

	query, err := h.stopList.Add(payload.Query)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, errorResponse{Error: err.Error()})
		return
	}

	writeJSON(w, http.StatusOK, stopListMutationResponse{Query: query})
}

func (h *Handler) handleDeleteStopListQuery(w http.ResponseWriter, r *http.Request) {
	_, err := h.stopList.Remove(r.URL.Query().Get("query"))
	if err != nil {
		writeJSON(w, http.StatusBadRequest, errorResponse{Error: err.Error()})
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}
